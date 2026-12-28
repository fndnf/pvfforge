package cli

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pvfforge/internal/app"
	"pvfforge/internal/aradgate"
	mock "pvfforge/internal/aradgate/aradgatetest"
	"pvfforge/internal/mcp/ops/opstest"
	"pvfforge/internal/pvf"
)

func newAradEnv(t *testing.T) (cliEnv, *mock.Server) {
	t.Helper()
	e := newEnv(t)
	// Leftover temporary archives show up here.
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	t.Cleanup(func() {
		if left, _ := filepath.Glob(filepath.Join(tmp, "pvfforge-*")); len(left) > 0 {
			t.Errorf("left behind: %v", left)
		}
	})
	srv := mock.New(t, []byte("live"))
	if _, err := app.SaveAradGate(e.ConfigFile, srv.URL, mock.Token); err != nil {
		t.Fatal(err)
	}
	return e, srv
}

func TestAradGateLogin(t *testing.T) {
	e := newEnv(t)
	srv := mock.New(t, nil)
	opened := ""
	old := openBrowser
	t.Cleanup(func() { openBrowser = old })
	openBrowser = func(url string) error { opened = url; return errors.New("no desktop") }

	_, errOut := e.run(1, "", "aradgate", "status")
	wantContains(t, errOut, "not connected", "aradgate login")
	e.run(exitUsage, "", "aradgate", "login")
	_, errOut = e.run(exitUsage, "", "aradgate", "login", "gate.example.com")
	wantContains(t, errOut, "invalid AradGate URL")

	srv.SetLogin("denied")
	_, errOut = e.run(1, "", "aradgate", "login", srv.URL, "--no-browser")
	if wantContains(t, errOut, "denied", mock.UserCode); opened != "" {
		t.Error("--no-browser opened", opened)
	}
	srv.SetLogin("approved")
	out, errOut := e.run(0, "", "aradgate", "login", srv.URL+"/", "--json")
	wantContains(t, errOut, mock.UserCode, srv.URL+"/cli-auth?code=", "could not be started")
	wantContains(t, out, `"url": "`+srv.URL+`"`, "ops:channel")
	if strings.Contains(out+errOut, mock.Token) {
		t.Error("the token was printed")
	}
	if !strings.HasPrefix(opened, srv.URL+"/cli-auth") {
		t.Errorf("opened %q", opened)
	}
	raw, _ := os.ReadFile(e.ConfigFile)
	if strings.Contains(string(raw), mock.Token) || strings.Contains(string(raw), "pvf_path") {
		t.Errorf("config: %s", raw)
	}
	wantContains(t, e.ok("aradgate", "status"), srv.URL, "PvfForge", "Live PVF", "MySQL")
}

func TestAradGateStatusAndLogs(t *testing.T) {
	e, srv := newAradEnv(t)
	id := srv.Add([]byte("one"), "第一版")
	st := runJSON[aradStatusResult](e, 0, "aradgate", "status")
	if st.Actor.Name != "PvfForge" || st.Live.SHA256 != mock.Sum([]byte("live")) || st.Versions != 1 || !st.Channel.Database.Connected || st.Warnings != nil {
		t.Errorf("%+v", st)
	}
	srv.Answer("GET ops/channel/status", func(w http.ResponseWriter, _ *http.Request) { mock.Fail(w, 403, "INSUFFICIENT_SCOPE", "no scope") })
	wantContains(t, e.ok("aradgate", "status"), "channel: AradGate: no scope")
	wantContains(t, e.ok("aradgate", "versions"), "live  sha256 ", id, "第一版")
	if l := runJSON[aradgate.VersionList](e, 0, "aradgate", "versions"); len(l.Versions) != 1 || !l.Live.Exists {
		t.Errorf("%+v", l)
	}

	const logs = "channel start\nGeoIP Allow Country Code\n"
	if out := e.ok("aradgate", "logs", "--tail", "5"); out != logs {
		t.Errorf("logs %q", out)
	}
	if out := e.ok("aradgate", "logs", "--follow"); out != logs {
		t.Errorf("followed %q", out)
	}
	if out := e.ok("aradgate", "logs", "--follow", "--json"); strings.Count(out, "\n") != 2 || !strings.HasPrefix(out, `{"stream":"stdout","line":"channel start"}`) {
		t.Errorf("followed JSON %q", out)
	}
	e.run(exitUsage, "", "aradgate", "logs", "--tail", "-1")

	t.Setenv(app.EnvAradGateToken, "wrong")
	if got := runJSON[jsonError](e, 1, "aradgate", "status"); !strings.Contains(got.Error, "UNAUTHENTICATED") {
		t.Errorf("%+v", got)
	}
}

func TestAradGatePull(t *testing.T) {
	e, srv := newAradEnv(t)
	id := srv.Add([]byte("one"), "")
	out := filepath.Join(e.Dir, "pulled", "Script.pvf")
	d := runJSON[aradgate.Download](e, 0, "aradgate", "pull", "--out", out)
	if got, _ := os.ReadFile(out); string(got) != "live" || !d.Verified || d.VersionID != "live" {
		t.Errorf("%q %+v", got, d)
	}
	_, errOut := e.run(1, "", "aradgate", "pull", "--out", out)
	wantContains(t, errOut, "already exists")
	wantContains(t, e.ok("aradgate", "pull", "--version", id, "--out", out, "--overwrite"), "Written", mock.Sum([]byte("one")))
	for _, used := range []string{e.PVF, e.Ref} {
		_, errOut = e.run(1, "", "aradgate", "pull", "--out", used, "--overwrite")
		wantContains(t, errOut, "in use")
	}
	e.run(exitUsage, "", "aradgate", "pull")
	_, errOut = e.run(1, "", "aradgate", "pull", "--version", "nope", "--out", out, "--overwrite")
	wantContains(t, errOut, "PVF_NOT_FOUND")
}

func TestAradGatePush(t *testing.T) {
	e, srv := newAradEnv(t)
	_, errOut := e.run(1, "", "aradgate", "push")
	wantContains(t, errOut, "nothing is staged")
	e.run(exitUsage, "", "aradgate", "push", "--restart")
	e.run(exitUsage, "", "aradgate", "push", "--file", "x", "--force")

	e.ok("stage", "patch-fields", opstest.Sword, "--patch-json", `{"section":"[minimum level]","ints":[61]}`)
	res := runJSON[aradPushResult](e, 0, "aradgate", "push")
	if res.Version.Note != "PvfForge: 1处修改" || res.Version.Filename != "Script.pvf" || res.Applied != 1 || res.Deploy != nil || string(srv.Live()) != "live" {
		t.Errorf("%+v", res)
	}
	res = runJSON[aradPushResult](e, 0, "aradgate", "push", "--note", "升级", "--deploy", "--restart")
	if res.Version.Note != "升级" || res.BackupVersionID == "" || !res.Deploy.Restart.OK || srv.Restarts() != 1 {
		t.Errorf("%+v", res)
	}
	deployed := filepath.Join(e.Dir, "deployed.pvf")
	if err := os.WriteFile(deployed, srv.Live(), 0o644); err != nil {
		t.Fatal(err)
	}
	arc, err := pvf.Open(deployed, pvf.OpenOptions{Encoding: pvf.EncodingTW})
	if err != nil {
		t.Fatal(err)
	}
	if arc.FileCount() != 11 {
		t.Errorf("%d files deployed", arc.FileCount())
	}
	_ = arc.Close()

	plan := runJSON[aradgate.DeployPlan](e, 0, "aradgate", "rollback", res.BackupVersionID, "--dry-run")
	if !plan.DryRun || string(srv.Live()) == "live" {
		t.Errorf("%+v", plan)
	}
	wantContains(t, e.ok("aradgate", "rollback", res.BackupVersionID, "--restart"), "Live", res.BackupVersionID, "restarted (exec)")
	if string(srv.Live()) != "live" || srv.Restarts() != 2 {
		t.Error("not rolled back")
	}
	e.run(exitUsage, "", "aradgate", "rollback")

	out, errOut := e.run(0, "", "aradgate", "push", "--file", deployed, "--deploy")
	wantContains(t, out, "Uploaded", "Undo", "aradgate rollback")
	wantContains(t, errOut, "Uploaded 100%")
}

func TestAradGatePushFailures(t *testing.T) {
	e, srv := newAradEnv(t)
	e.ok("stage", "patch-lst", "equipment/equipment.lst", "--ops-json", `{"action":"set","code":30000,"rel_path":"weapon/missing.equ"}`)
	failed := runJSON[jsonError](e, 1, "aradgate", "push")
	if !strings.Contains(string(failed.Details), "weapon/missing.equ") || srv.Called("POST ops") != 0 {
		t.Errorf("%+v", failed)
	}
	_, errOut := e.run(1, "", "aradgate", "push")
	wantContains(t, errOut, "FAILED")
	e.ok("aradgate", "push", "--force")

	const deploy = "POST ops/pvf/versions/20260101-000000-00000002/deploy"
	srv.Answer(deploy, func(w http.ResponseWriter, _ *http.Request) {
		mock.Fail(w, 409, "DEPLOY_IN_PROGRESS", "another deployment")
	})
	failed = runJSON[jsonError](e, 1, "aradgate", "push", "--force", "--deploy")
	var details aradPushResult
	if err := json.Unmarshal(failed.Details, &details); err != nil || details.Version.ID != "20260101-000000-00000002" || !strings.Contains(failed.Error, "not deployed") {
		t.Errorf("%+v %v", failed, err)
	}
	srv.Answer("POST ops/pvf/versions/20260101-000000-00000003/deploy", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"action":"deploy","version":{"id":"v3"},"backup_version_id":"b1","restart":{"ok":false,"error":"no docker"}}`)
	})
	failed = runJSON[jsonError](e, 1, "aradgate", "push", "--force", "--deploy", "--restart")
	if err := json.Unmarshal(failed.Details, &details); err != nil || details.BackupVersionID != "b1" || !strings.Contains(failed.Error, "did not restart: no docker") {
		t.Errorf("%+v %v", failed, err)
	}
	srv.Answer("POST ops/pvf/versions", func(w http.ResponseWriter, _ *http.Request) { mock.Fail(w, 413, "PVF_TOO_LARGE", "too large") })
	_, errOut = e.run(1, "", "aradgate", "push", "--force")
	wantContains(t, errOut, "PVF_TOO_LARGE")
}
