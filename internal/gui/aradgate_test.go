package gui

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"pvfforge/internal/app"
	mock "pvfforge/internal/aradgate/aradgatetest"
	fx "pvfforge/internal/presenter/presentertest"
)

func startArad(t *testing.T, connected bool) (*harness, *mock.Server) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	t.Cleanup(func() {
		if left, _ := filepath.Glob(filepath.Join(tmp, "pvfforge-*")); len(left) > 0 {
			t.Errorf("left behind: %v", left)
		}
	})
	srv := mock.New(t, []byte("live"))
	cfg, cfgPath := fx.Config(t, false)
	if connected {
		conn, err := app.SaveAradGate(cfgPath, srv.URL, mock.Token)
		if err != nil {
			t.Fatal(err)
		}
		cfg.AradGateURL = conn.URL
	}
	return startWith(t, cfg, cfgPath), srv
}

// until draws frames while other goroutines work, which settle would wait for.
func (h *harness) until(what string, cond func() bool) {
	h.t.Helper()
	for deadline := time.Now().Add(15 * time.Second); !cond(); time.Sleep(time.Millisecond) {
		if h.Frame(); time.Now().After(deadline) {
			h.t.Fatalf("no %s\nshown: %q", what, h.Texts())
		}
	}
}

func (h *harness) stage() {
	h.t.Helper()
	h.click("无影剑-艾雷诺")
	h.click("修改使用等级")
	h.fill("输入使用等级", "60")
	h.click("应用到暂存")
	h.click("变更与打包")
}

func TestAradGateDeviceLogin(t *testing.T) {
	h, srv := startArad(t, false)
	h.click("设置与 MCP")
	h.wants("AradGate 网关", "○ 未连接")
	h.shot("arad-disconnected")
	h.click("浏览器授权登录")
	if h.a.arad.login.Peek() != nil {
		t.Fatal("a login started without a URL")
	}
	h.fill("AradGate 网关地址", srv.URL)
	h.click("浏览器授权登录")
	h.wants(mock.UserCode, "取消授权")
	h.shot("arad-login")
	if urls := h.OpenedURLs(); len(urls) != 1 || urls[0] != srv.URL+"/cli-auth?code="+mock.UserCode {
		t.Errorf("opened %q", urls)
	}
	copied := ""
	h.a.copyText = func(text string) error { copied = text; return nil }
	if h.click("复制确认码"); copied != mock.UserCode {
		t.Errorf("copied %q", copied)
	}
	h.click("取消授权")
	h.lacks(mock.UserCode)

	h.click("浏览器授权登录")
	srv.SetLogin("denied")
	h.until("denial", func() bool { return h.a.arad.login.Peek() == nil })
	h.wants("已在 AradGate 中被拒绝", "○ 未连接")

	srv.SetLogin("pending")
	h.click("浏览器授权登录")
	srv.SetLogin("approved")
	h.until("approval", func() bool { return h.a.arad.login.Peek() == nil })
	h.settle()
	h.wants("● 已连接", "PvfForge（ops:pvf、ops:channel）", mock.Sum([]byte("live")), "dnf running", "已连接（1.5 ms）")
	h.lacks(mock.Token)
	h.shot("arad-connected")
	raw, _ := os.ReadFile(h.cfgPath)
	if !strings.Contains(string(raw), srv.URL) || strings.Contains(string(raw), mock.Token) {
		t.Errorf("config %s", raw)
	}

	h.click("断开连接")
	h.wants("○ 未连接")
	if h.p.AradGate().Connected() {
		t.Error("the token is still saved")
	}
}

func TestAradGateManualToken(t *testing.T) {
	h, srv := startArad(t, false)
	h.click("设置与 MCP")
	h.fill("AradGate 网关地址", srv.URL)
	h.click("测试连接")
	h.wants("尚未配置 Token")
	h.fill("AradGate API Token", "wrong")
	h.click("测试连接")
	h.wants("Token 未保存", "Token 无效、已过期或已被撤销")
	if h.p.AradGate().Connected() {
		t.Error("a refused token was saved")
	}
	h.fill("AradGate API Token", mock.Token)
	h.lacks(mock.Token)
	h.click("测试连接")
	h.wants("● 已连接", "API Token（已配置）")
	if h.a.arad.token.Peek() != "" {
		t.Error("the token stays in its field")
	}
	srv.Answer("GET ops/channel/status", func(w http.ResponseWriter, _ *http.Request) { mock.Fail(w, 403, "INSUFFICIENT_SCOPE", "x") })
	h.click("测试连接")
	h.wants("连接正常：PvfForge", "Token 缺少所需权限")

	calls := srv.Called("")
	h.fill("AradGate 网关地址", "https://other.invalid")
	h.click("测试连接")
	h.wants("不会发送给新地址")
	if srv.Called("") != calls {
		t.Error("the server was called")
	}
}

func TestAradGatePull(t *testing.T) {
	h, srv := startArad(t, true)
	other, err := os.ReadFile(fx.WritePVF(t, t.TempDir(), "o.pvf", func(m map[string]string) {
		m[fx.Coat] = strings.Replace(m[fx.Coat], "羊毛背心", "线上背心", 1)
	}))
	if err != nil {
		t.Fatal(err)
	}
	id := srv.Add(other, "线上版本")
	h.click("设置与 MCP")
	h.click("从 AradGate 拉取 PVF")
	h.wants("当前线上 PVF（live）", "线上版本", id)
	h.shot("arad-pull")
	h.click(id)
	h.dialogs.save = h.cfg.PVFPath
	h.click("选择保存位置并下载")
	h.wants("不能覆盖正在使用的 PVF")

	h.dialogs.save = filepath.Join(t.TempDir(), "pulled")
	srv.Answer("GET ops/pvf/versions/"+id+"/download", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("ETag", `"`+strings.Repeat("0", 64)+`"`)
		_, _ = io.WriteString(w, "damaged")
	})
	h.click("选择保存位置并下载")
	h.wants("下载未完成", "damaged")

	srv.Answer("GET ops/pvf/versions/"+id+"/download", nil)
	h.click("选择保存位置并下载")
	h.wants("SHA-256 校验一致", "pulled.pvf")
	h.shot("arad-pulled")
	t.Setenv("HOME", t.TempDir())
	h.click("在 PvfForge 中打开")
	h.click("浏览与编辑")
	h.wants("线上背心")
	if cfg := app.LoadConfig(h.cfgPath); cfg.PVFPath != h.dialogs.save+".pvf" || cfg.AradGateURL != srv.URL {
		t.Errorf("saved %+v", cfg)
	}
}

func TestAradGatePullCancel(t *testing.T) {
	h, srv := startArad(t, true)
	srv.Answer("GET ops/pvf/versions/live/download", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, "part")
		_ = http.NewResponseController(w).Flush()
		<-r.Context().Done()
	})
	h.click("设置与 MCP")
	h.click("从 AradGate 拉取 PVF")
	dir := t.TempDir()
	h.dialogs.save = filepath.Join(dir, "x.pvf")
	if err := h.Click("选择保存位置并下载"); err != nil {
		t.Fatal(err)
	}
	h.until("download", func() bool { return h.HasText("取消下载") })
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.wants("正在下载")
	h.click("取消下载")
	h.wants("已取消")
	if files, _ := os.ReadDir(dir); len(files) != 0 {
		t.Errorf("left behind: %v", files)
	}
	h.click("关闭")
	h.lacks("已取消")
}

func TestAradGatePublish(t *testing.T) {
	h, srv := startArad(t, true)
	h.stage()
	h.click("重打包并推送到 AradGate")
	h.wants("版本备注", "上传后立即部署并重启频道", srv.URL)
	if note := h.a.arad.publish.Peek().note.Peek(); note != "PvfForge: 1处修改" {
		t.Errorf("note %q", note)
	}
	h.shot("publish-ready")
	h.fill("推送版本备注", "提高等级")
	h.click("开始推送")
	h.wants("部署完成", "提高等级", "已触发重建", "已完成（exec）", "restart 1 with 提高等级", "一键回滚到上一版本")
	h.shot("publish-done")
	if string(srv.Live()) == "live" || srv.Restarts() != 1 {
		t.Error("not deployed")
	}
	calls := srv.Called("GET ops/channel/logs")
	if h.click("刷新日志"); srv.Called("GET ops/channel/logs") != calls+1 {
		t.Error("the logs were not read again")
	}
	h.click("一键回滚到上一版本")
	h.wants("已回滚", "restart 2 with backup")
	h.lacks("一键回滚到上一版本")
	if string(srv.Live()) != "live" {
		t.Error("not rolled back")
	}
	h.click("关闭")
	h.lacks("已回滚")
	h.wants("1 个文件有暂存修改")
}

func TestAradGatePublishRecovers(t *testing.T) {
	h, srv := startArad(t, true)
	h.stage()
	h.click("重打包并推送到 AradGate")
	srv.Answer("POST ops/pvf/versions", func(w http.ResponseWriter, _ *http.Request) { mock.Fail(w, 413, "PVF_TOO_LARGE", "too large") })
	h.click("开始推送")
	h.wants("推送未完成", "too large", "重试")

	started := make(chan struct{})
	srv.Answer("POST ops/pvf/versions", func(_ http.ResponseWriter, r *http.Request) {
		_, _ = r.Body.Read(make([]byte, 1))
		close(started)
		<-time.After(50 * time.Millisecond)
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	})
	if err := h.Click("重试"); err != nil {
		t.Fatal(err)
	}
	<-started
	h.until("upload", func() bool { return h.HasText("上传中") })
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.click("取消推送")
	h.wants("推送未完成：已取消")

	srv.Answer("POST ops/pvf/versions", nil)
	h.click("上传后立即部署并重启频道")
	h.click("重试")
	h.wants("上传完成，尚未部署")
	if srv.Called("POST ops/pvf/versions/") != 0 {
		t.Error("deployed without being asked")
	}
	const deploy = "POST ops/pvf/versions/20260101-000000-00000001/deploy"
	srv.Answer(deploy, func(w http.ResponseWriter, _ *http.Request) {
		mock.Fail(w, 409, "DEPLOY_IN_PROGRESS", "another deployment")
	})
	h.click("部署并重启频道")
	h.wants("已上传，但部署失败", "another deployment")
	srv.Answer(deploy, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"action":"deploy","version":{"id":"v1"},"restart":{"ok":false,"error":"no docker"}}`)
	})
	h.click("部署并重启频道")
	h.wants("频道重启失败：no docker", "channel start")
	h.lacks("一键回滚到上一版本")
	if n := srv.Called("POST ops/pvf/versions"); n != 5 {
		t.Errorf("%d uploads and deployments", n)
	}
}

func TestAradGatePublishGates(t *testing.T) {
	h, srv := startArad(t, false)
	h.stage()
	h.click("重打包并推送到 AradGate")
	h.wants("尚未连接 AradGate")
	h.click("前往设置")
	if h.a.page.Peek() != pageSettings {
		t.Error("the settings did not open")
	}
	if err := h.p.SetAradGate(srv.URL, mock.Token); err != nil {
		t.Fatal(err)
	}
	h.click("浏览与编辑")
	h.a.browse.cur.Peek().buf.Edit(editor.Edit{Text: "x"})
	h.settle()
	h.click("变更与打包")
	h.click("重打包并推送到 AradGate")
	h.wants("有未保存的代码修改", fx.Sword)
	h.click("仍然继续")
	h.wants("开始推送")
	h.click("关闭")

	ws, err := h.p.Service().Workspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.StageDelete(fx.Coat, ""); err != nil {
		t.Fatal(err)
	}
	h.click("重打包并推送到 AradGate")
	h.click("仍然继续")
	h.wants("暂存内容没有通过校验")
	h.click("返回检查")
	h.lacks("开始推送")
	h.click("重打包并推送到 AradGate")
	h.click("仍然继续")
	h.click("仍然推送")
	h.click("开始推送")
	h.wants("部署完成")
	if h.a.saving.Peek() {
		t.Error("still saving")
	}
}

func TestAradGateFromEnvironment(t *testing.T) {
	h, srv := startArad(t, false)
	t.Setenv(app.EnvAradGateURL, srv.URL)
	t.Setenv(app.EnvAradGateToken, mock.Token)
	h.a.arad.conn.Set(h.p.AradGate())
	h.click("设置与 MCP")
	h.wants("● 已连接", app.EnvAradGateToken)
	h.lacks(mock.Token)
}
