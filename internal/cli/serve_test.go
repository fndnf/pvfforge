package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/mcp/ops/opstest"
)

func TestServeRefusesOpenNetwork(t *testing.T) {
	t.Setenv(tokenEnv, "")
	e := newEnv(t)
	for _, host := range []string{"0.0.0.0", "::", "192.168.1.5", "example.com"} {
		_, errOut := e.run(exitUsage, "", "serve", "--port", "0", "--host", host)
		wantContains(t, errOut, "without authentication", "--token", "--allow-insecure-no-auth")
	}
	e.run(exitUsage, "", "serve", "--port", "0", "--host", "0.0.0.0", "--token", "  ")
	e.run(exitUsage, "", "serve", "--port", "70000")
	e.run(exitUsage, "", "serve", "extra")

	for _, ok := range []serveOptions{
		{}, {host: "localhost"}, {host: "[::1]"}, {host: "0.0.0.0", token: "t"}, {host: "0.0.0.0", insecureNoAuth: true},
	} {
		if err := ok.check(); err != nil {
			t.Errorf("%+v: %v", ok, err)
		}
	}
}

func TestServe(t *testing.T) {
	fx := newEnv(t)
	ses := ops.NewSession(fx.Config(), "")
	defer ses.Close()
	pr, pw := io.Pipe()
	var errOut bytes.Buffer
	e := &env{globals: globals{json: true}, stderr: &errOut, out: bufio.NewWriter(pw), ses: ses}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, e, serveOptions{host: "0.0.0.0", token: "tok", readOnly: true, allowRepack: true})
		pw.Close()
	}()
	var info serveInfo
	if err := json.NewDecoder(pr).Decode(&info); err != nil {
		t.Fatalf("%v: %v", err, <-done)
	}
	if info.PVF != fx.PVF || info.FileCount != 11 || !info.Auth || !info.ReadOnly {
		t.Errorf("info = %+v", info)
	}
	go io.Copy(io.Discard, pr)

	request := func(method, url, body, token string) (int, string) {
		t.Helper()
		req, err := http.NewRequest(method, url, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(data)
	}
	list := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	for _, tc := range []struct {
		method, url, body, token string
		status                   int
		want                     string
	}{
		{"GET", info.Health, "", "", 200, "rest_api"},
		{"GET", info.OpenAPI, "", "", 200, "3.1.0"},
		{"GET", info.REST + "info", "", "", 401, "unauthorized"},
		{"GET", info.REST + "info", "", "tok", 200, "file_count"},
		{"GET", info.PvfUtil + "getVersion", "", "tok", 200, "2023"},
		{"POST", info.REST + "stage/edit", `{"path":"` + opstest.Script + `","text":"x"}`, "tok", 403, "read_only"},
		{"POST", info.MCP, list, "", 401, ""},
		{"POST", info.MCP, list, "tok", 200, "pvf_search"},
	} {
		status, body := request(tc.method, tc.url, tc.body, tc.token)
		if status != tc.status || !strings.Contains(body, tc.want) {
			t.Errorf("%s %s: %d %.300s", tc.method, tc.url, status, body)
		}
	}
	if _, body := request("POST", info.MCP, list, "tok"); strings.Contains(body, "pvf_stage_edit") || strings.Contains(body, "pvf_repack") {
		t.Error("a read-only server offers MCP tools that write")
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("serve did not stop")
	}
	wantContains(t, errOut.String(), "read-only", "shutting down")

	var text strings.Builder
	info.print(&text)
	wantContains(t, text.String(), info.REST, info.OpenAPI, info.PvfUtil, info.MCP, info.Health, "read-only")
}
