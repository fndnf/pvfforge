package aradgate_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pvfforge/internal/aradgate"
	mock "pvfforge/internal/aradgate/aradgatetest"
)

var ctx = context.Background()

func setup(t *testing.T, live []byte) (*mock.Server, *aradgate.Client) {
	t.Helper()
	srv := mock.New(t, live)
	return srv, client(t, srv.URL, mock.Token)
}

func client(t *testing.T, url, token string) *aradgate.Client {
	t.Helper()
	c, err := aradgate.New(url, token)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func apiError(t *testing.T, err error, status int, code string) *aradgate.APIError {
	t.Helper()
	var e *aradgate.APIError
	if !errors.As(err, &e) || e.Status != status || e.Code != code {
		t.Fatalf("error %v, want HTTP %d %s", err, status, code)
	}
	return e
}

func write(t *testing.T, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "New.pvf")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseURL(t *testing.T) {
	for raw, want := range map[string]string{
		" https://Gate.Example.com/ ": "https://gate.example.com", "http://10.0.0.2:8080": "http://10.0.0.2:8080", "https://a.b/gate/": "https://a.b/gate",
	} {
		if got, err := aradgate.ParseURL(raw); got != want || err != nil {
			t.Errorf("%q = %q, %v", raw, got, err)
		}
	}
	for _, raw := range []string{"", "gate.example.com:8080", "ftp://a.b", "https://user:pw@a.b", "https://a.b?x=1", "https://a.b#x", "file:///etc/passwd"} {
		if got, err := aradgate.ParseURL(raw); err == nil {
			t.Errorf("%q accepted as %q", raw, got)
		}
	}
	for url, want := range map[string]bool{"http://127.0.0.1:1": false, "http://localhost": false, "http://[::1]:2": false, "https://a.b": false, "http://a.b": true, "http://10.0.0.2": true} {
		if aradgate.Unencrypted(url) != want {
			t.Errorf("Unencrypted(%s) != %v", url, want)
		}
	}
	if _, err := aradgate.New("http://a.b", "secret\r\nX: y"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("bad token: %v", err)
	}
}

func TestDeviceLogin(t *testing.T) {
	srv := mock.New(t, nil)
	c := client(t, srv.URL, "")
	begin := func() *aradgate.DeviceAuth {
		t.Helper()
		d, err := c.StartDeviceAuth(ctx, "PvfForge", aradgate.Scopes)
		if err != nil {
			t.Fatal(err)
		}
		if d.UserCode != mock.UserCode || d.Interval != time.Second || d.ExpiresIn != 10*time.Minute || !strings.HasPrefix(d.VerificationURL, srv.URL+"/cli-auth?code=") {
			t.Fatalf("%+v", d)
		}
		d.Interval = time.Millisecond
		return d
	}

	d := begin()
	failures := 0
	srv.Answer("POST cli-auth/poll", func(w http.ResponseWriter, _ *http.Request) {
		if failures++; failures == 3 {
			srv.Answer("POST cli-auth/poll", nil)
			srv.SetLogin("approved")
		}
		mock.Fail(w, []int{429, 502, 500}[failures-1], "X", "later")
	})
	g, err := c.WaitDeviceAuth(ctx, d)
	if err != nil || g.Token != mock.Token || g.Name != "PvfForge" || len(g.Scopes) != 2 {
		t.Fatalf("%+v, %v", g, err)
	}

	for status, want := range map[string]error{"denied": aradgate.ErrLoginDenied, "expired": aradgate.ErrLoginExpired} {
		srv.SetLogin(status)
		if _, err := c.WaitDeviceAuth(ctx, begin()); !errors.Is(err, want) {
			t.Errorf("%s: %v", status, err)
		}
	}
	srv.SetLogin("pending")
	d = begin()
	d.ExpiresIn = 20 * time.Millisecond
	if _, err := c.WaitDeviceAuth(ctx, d); !errors.Is(err, aradgate.ErrLoginExpired) {
		t.Errorf("timeout: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	time.AfterFunc(20*time.Millisecond, cancel)
	if _, err := c.WaitDeviceAuth(cancelled, begin()); !errors.Is(err, context.Canceled) {
		t.Errorf("cancel: %v", err)
	}
	srv.Answer("POST cli-auth/poll", func(w http.ResponseWriter, _ *http.Request) { mock.Fail(w, 403, "SETUP_REQUIRED", "set up first") })
	_, err = c.WaitDeviceAuth(ctx, begin())
	apiError(t, err, 403, "SETUP_REQUIRED")
}

func TestDeviceStartVariants(t *testing.T) {
	srv := mock.New(t, nil)
	c := client(t, srv.URL, "")
	start := func(body string) (*aradgate.DeviceAuth, error) {
		srv.Answer("POST cli-auth/start", func(w http.ResponseWriter, r *http.Request) {
			in, _ := io.ReadAll(r.Body)
			if string(in) != `{"device_name":"PvfForge","requested_scopes":["ops:pvf","ops:channel"]}` {
				t.Errorf("request %s", in)
			}
			_, _ = io.WriteString(w, body)
		})
		return c.StartDeviceAuth(ctx, "PvfForge", aradgate.Scopes)
	}
	d, err := start(`{"device_code":"d","user_code":"u","verification_uri":"https://g/cli-auth","interval_seconds":7,"interval":1}`)
	if err != nil || d.VerificationURL != "https://g/cli-auth" || d.Interval != 7*time.Second || d.ExpiresIn != 10*time.Minute {
		t.Errorf("%+v, %v", d, err)
	}
	for _, url := range []string{"", "file:///Applications/Calculator.app", "javascript:alert(1)", "https://"} {
		if d, err := start(`{"device_code":"d","user_code":"u","verification_url":"` + url + `"}`); err == nil {
			t.Errorf("%q accepted: %+v", url, d)
		}
	}
}

func TestStatusCalls(t *testing.T) {
	srv, c := setup(t, []byte("live"))
	id := srv.Add([]byte("one"), "first")
	if me, err := c.Me(ctx); err != nil || me.Name != "PvfForge" || len(me.Scopes) != 2 {
		t.Errorf("%+v, %v", me, err)
	}
	l, err := c.Versions(ctx)
	if err != nil || len(l.Versions) != 1 || l.Versions[0].ID != id || l.Versions[0].Note != "first" || !l.Live.Exists || l.Live.SHA256 != mock.Sum([]byte("live")) || l.Live.SizeBytes != 4 {
		t.Errorf("%+v, %v", l, err)
	}
	if st, err := c.ChannelStatus(ctx); err != nil || !st.Container.Running || !st.Database.Connected {
		t.Errorf("%+v, %v", st, err)
	}
}

func TestErrors(t *testing.T) {
	srv, c := setup(t, nil)
	_, err := client(t, srv.URL, "wrong").Me(ctx)
	if e := apiError(t, err, 401, "UNAUTHENTICATED"); !aradgate.IsAuth(err) || !strings.Contains(e.Error(), "authentication required") {
		t.Error(e)
	}
	answer := func(status int, body string) error {
		srv.Answer("GET auth/me", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		})
		_, err := c.Me(ctx)
		return err
	}
	if e := apiError(t, answer(403, `{"error":"no scope","code":"INSUFFICIENT_SCOPE","details":{"a":1}}`), 403, "INSUFFICIENT_SCOPE"); e.Message != "no scope" || string(e.Details) != `{"a":1}` {
		t.Errorf("%+v", e)
	}
	apiError(t, answer(502, "<html>bad gateway</html>"), 502, "HTTP_ERROR")
	apiError(t, answer(200, "<html>hello</html>"), 200, "INVALID_RESPONSE")
	if err := answer(400, `{"code":"X","message":"bad header Bearer `+mock.Token+`"}`); strings.Contains(err.Error(), mock.Token) {
		t.Errorf("the token leaks: %v", err)
	}

	stolen := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { stolen = true }))
	defer other.Close()
	srv.Answer("GET auth/me", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL+"/x?q=1", 302) })
	_, err = c.Me(ctx)
	if e := apiError(t, err, 302, "REDIRECTED"); stolen || !strings.Contains(e.Message, other.URL) {
		t.Errorf("followed %v: %v", stolen, e)
	}

	srv.Close()
	if _, err := c.Me(ctx); err == nil || strings.Contains(err.Error(), mock.Token) || !strings.Contains(err.Error(), "cannot reach") {
		t.Errorf("unreachable: %v", err)
	}
}

func TestUpload(t *testing.T) {
	srv, c := setup(t, nil)
	data := bytes.Repeat([]byte("0123456789abcdef"), 200<<10/2)
	file := write(t, data)
	var last, calls int64
	v, err := c.Upload(ctx, file, "", "说明", func(done, total int64) {
		if done < last || total != int64(len(data)) {
			t.Errorf("progress %d of %d after %d", done, total, last)
		}
		last = done
		calls++
	})
	if err != nil || v.SHA256 != mock.Sum(data) || v.Filename != "New.pvf" || v.Note != "说明" || v.SizeBytes != int64(len(data)) {
		t.Fatalf("%+v, %v", v, err)
	}
	if last != int64(len(data)) || calls < 3 {
		t.Errorf("progress stopped at %d after %d calls", last, calls)
	}
	if v, err := c.Upload(ctx, file, "Script.pvf", "", nil); err != nil || v.Filename != "Script.pvf" {
		t.Errorf("%+v, %v", v, err)
	}

	// The token is refused before the file is sent.
	sent := int64(0)
	_, err = client(t, srv.URL, "wrong").Upload(ctx, file, "", "", func(done, _ int64) { sent = done })
	if apiError(t, err, 401, "UNAUTHENTICATED"); sent != 0 {
		t.Errorf("%d bytes sent", sent)
	}

	srv.Answer("POST ops/pvf/versions", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(201)
		_, _ = io.WriteString(w, `{"id":"x","sha256":"00"}`)
	})
	if _, err := c.Upload(ctx, file, "", "", nil); err == nil || !strings.Contains(err.Error(), "archived something else") {
		t.Errorf("wrong checksum: %v", err)
	}

	stop, cancel := context.WithCancel(ctx)
	srv.Answer("POST ops/pvf/versions", func(_ http.ResponseWriter, r *http.Request) {
		_, _ = r.Body.Read(make([]byte, 1))
		cancel()
		_, _ = io.Copy(io.Discard, r.Body)
	})
	if _, err := c.Upload(stop, file, "", "", nil); !errors.Is(err, context.Canceled) {
		t.Errorf("cancel: %v", err)
	}
	for _, bad := range []string{filepath.Join(t.TempDir(), "missing"), t.TempDir(), write(t, nil)} {
		if _, err := c.Upload(ctx, bad, "", "", nil); err == nil {
			t.Errorf("%s uploaded", bad)
		}
	}
}

func TestDownload(t *testing.T) {
	live := bytes.Repeat([]byte("live"), 300<<10)
	srv, c := setup(t, live)
	id := srv.Add([]byte("archived"), "")
	dir := t.TempDir()
	dest := filepath.Join(dir, "sub", "Script.pvf")
	var last int64
	d, err := c.Download(ctx, aradgate.Live, dest, func(done, total int64) {
		if last = done; total != int64(len(live)) {
			t.Errorf("total %d", total)
		}
	})
	if err != nil || !d.Verified || d.SHA256 != mock.Sum(live) || d.SizeBytes != int64(len(live)) || last != d.SizeBytes || d.Path != dest {
		t.Fatalf("%+v, %v", d, err)
	}
	if got, _ := os.ReadFile(dest); !bytes.Equal(got, live) {
		t.Error("the file differs")
	}
	if _, err := c.Download(ctx, id, dest, nil); err != nil {
		t.Fatal(err)
	}
	intact := func(what string) {
		t.Helper()
		files, _ := os.ReadDir(filepath.Dir(dest))
		if got, _ := os.ReadFile(dest); string(got) != "archived" || len(files) != 1 {
			t.Errorf("%s: %q, files %v", what, got, files)
		}
	}
	intact("replaced")

	send := func(etag, contentType string, size int, body string) error {
		srv.Answer("GET ops/pvf/versions/live/download", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", contentType)
			w.Header().Set("Content-Length", fmt.Sprint(size))
			if etag != "" {
				w.Header().Set("ETag", etag)
			}
			_, _ = io.WriteString(w, body)
		})
		d, err = c.Download(ctx, aradgate.Live, dest, nil)
		return err
	}
	const binary = "application/octet-stream"
	sum := mock.Sum([]byte("archived"))
	if err := send(`"`+strings.Repeat("0", 64)+`"`, binary, 8, "archived"); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Errorf("wrong ETag: %v", err)
	}
	intact("wrong ETag")
	if err := send(`"`+sum+`"`, binary, 100, "archived"); err == nil || !strings.Contains(err.Error(), "interrupted") {
		t.Errorf("short: %v", err)
	}
	intact("short")
	apiError(t, send("", "text/html", 6, "<html>"), 200, "INVALID_RESPONSE")
	if err := send("", binary, 0, ""); err == nil {
		t.Error("an empty file was accepted")
	}
	intact("invalid")
	for etag, verified := range map[string]bool{"": false, `"abc"`: false, `W/"` + strings.ToUpper(sum) + `"`: true} {
		if err := send(etag, binary, 8, "archived"); err != nil || d.Verified != verified {
			t.Errorf("ETag %s: %+v, %v", etag, d, err)
		}
	}

	stop, cancel := context.WithCancel(ctx)
	srv.Answer("GET ops/pvf/versions/live/download", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", binary)
		_, _ = io.WriteString(w, "part")
		_ = http.NewResponseController(w).Flush()
		cancel()
		<-r.Context().Done()
	})
	if _, err := c.Download(stop, aradgate.Live, dest, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("cancel: %v", err)
	}
	intact("cancelled")

	_, err = c.Download(ctx, "nope", dest, nil)
	apiError(t, err, 404, "PVF_NOT_FOUND")
	srv.Answer("GET ops/pvf/versions/old/download", func(w http.ResponseWriter, _ *http.Request) { mock.Fail(w, 404, "NOT_FOUND", "no such API endpoint") })
	if _, err = c.Download(ctx, "old", dest, nil); !strings.Contains(apiError(t, err, 404, "NOT_FOUND").Message, "too old") {
		t.Error(err)
	}
	for _, bad := range []string{"", ".", ".."} {
		if _, err := c.Download(ctx, bad, dest, nil); err == nil {
			t.Errorf("ID %q accepted", bad)
		}
	}
}

func TestDeployAndRollback(t *testing.T) {
	srv, c := setup(t, []byte("old"))
	id := srv.Add([]byte("new"), "note")
	plan, err := c.Plan(ctx, aradgate.ActionDeploy, id, true)
	if err != nil || plan.AffectedCount != 1 || len(plan.Warnings) != 1 || string(srv.Live()) != "old" || srv.Restarts() != 0 {
		t.Fatalf("%+v, %v", plan, err)
	}
	r, err := c.Deploy(ctx, id, true)
	if err != nil || r.Action != "deploy" || r.Version.ID != id || r.BackupVersionID == "" || !r.BackupCreated || !r.IndexTriggered ||
		r.Restart == nil || !r.Restart.OK || !r.Restart.Completed || r.Restart.Mode != "exec" || string(srv.Live()) != "new" || srv.Restarts() != 1 {
		t.Fatalf("%+v, %v", r, err)
	}
	r, err = c.Rollback(ctx, r.BackupVersionID, false)
	if err != nil || r.Action != "rollback" || r.Restart != nil || string(srv.Live()) != "old" || srv.Restarts() != 1 {
		t.Fatalf("%+v, %v", r, err)
	}
	_, err = c.Deploy(ctx, "missing", false)
	if apiError(t, err, 404, "NOT_FOUND"); strings.Contains(err.Error(), "may still") {
		t.Error(err)
	}
	for _, h := range []http.HandlerFunc{
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(504) },
		func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) },
	} {
		srv.Answer("POST ops/pvf/versions/"+id+"/deploy", h)
		if _, err := c.Deploy(ctx, id, false); err == nil || !strings.Contains(err.Error(), "may still have finished") {
			t.Errorf("unclear outcome: %v", err)
		}
	}
	srv.Answer("POST ops/pvf/versions/"+id+"/deploy", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"action":"deploy","live_sha256":"x","restart":{"ok":false,"code":"DOCKER_ERROR","error":"no docker"}}`)
	})
	if r, err := c.Deploy(ctx, id, true); err != nil || r.Restart.OK || r.Restart.Error != "no docker" {
		t.Errorf("failed restart: %+v, %v", r, err)
	}
	if _, err := c.Plan(ctx, aradgate.ActionDeploy, id, true); err == nil {
		t.Error("an answer without dry_run passed as a plan")
	}
}

func TestLogs(t *testing.T) {
	srv, c := setup(t, nil)
	s, err := c.Logs(ctx, 200)
	if err != nil || s.Container != "dnf" || len(s.Lines) != 2 || s.Lines[0].Line != "channel start" || s.Lines[0].Stream != "stdout" {
		t.Fatalf("%+v, %v", s, err)
	}
	var got []string
	collect := func(l aradgate.LogLine) error {
		got = append(got, l.TS+l.Line)
		return nil
	}
	if err := c.FollowLogs(ctx, 200, collect); err != nil || len(got) != 2 || got[1] != "GeoIP Allow Country Code" {
		t.Fatalf("%q, %v", got, err)
	}

	stream := func(ctx context.Context, body string, after func(r *http.Request)) error {
		got = nil
		srv.Answer("GET ops/channel/logs", func(w http.ResponseWriter, r *http.Request) {
			if q := r.URL.Query(); q.Get("tail") != "5" || q.Get("follow") != "true" {
				t.Errorf("query %v", q)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, body)
			_ = http.NewResponseController(w).Flush()
			if after != nil {
				after(r)
			}
		})
		return c.FollowLogs(ctx, 5, collect)
	}
	if err := stream(ctx, "data: {\"ts\":\"1 \",\ndata: \"text\":\"a\\u0007\\u001b]0;x\\u0007b\"}\n\n", nil); !errors.Is(err, aradgate.ErrLogStreamClosed) || len(got) != 1 || got[0] != "1 ab" {
		t.Errorf("%q, %v", got, err)
	}
	if err := stream(ctx, "event: stream-error\ndata: {\"message\":\"docker is gone\"}\n\n", nil); err == nil || !strings.Contains(err.Error(), "docker is gone") {
		t.Error(err)
	}
	if err := stream(ctx, "data: nonsense\n\n", nil); err == nil {
		t.Error("an invalid event was accepted")
	}
	stop, cancel := context.WithCancel(ctx)
	if err := stream(stop, "data: {\"line\":\"x\"}\n\n", func(r *http.Request) { cancel(); <-r.Context().Done() }); !errors.Is(err, context.Canceled) {
		t.Errorf("cancel: %v", err)
	}
	srv.Answer("GET ops/channel/logs", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "{}") })
	apiError(t, c.FollowLogs(ctx, 5, collect), 200, "INVALID_RESPONSE")
}
