package gui

import (
	"errors"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"pvfforge/internal/app"
	"pvfforge/internal/domain"
	"pvfforge/internal/presenter"
	fx "pvfforge/internal/presenter/presentertest"
	"pvfforge/internal/pvf"
)

type fakeDialogs struct{ open, dir, save string }

func (f *fakeDialogs) OpenFile(string, string, ...string) (string, error) { return f.open, nil }
func (f *fakeDialogs) OpenDir(string) (string, error)                     { return f.dir, nil }
func (f *fakeDialogs) SaveFile(_, suggested, _ string, _ ...string) (string, error) {
	if f.save == "?" {
		return "", errors.New("no dialog")
	}
	return f.save, nil
}

type harness struct {
	*ui.Tester
	t       *testing.T
	a       *App
	p       *presenter.Presenter
	dialogs *fakeDialogs
	cfg     app.Config
	cfgPath string
}

func startWith(t *testing.T, cfg app.Config, cfgPath string) *harness {
	t.Helper()
	t.Setenv(app.EnvAradGateURL, "")
	t.Setenv(app.EnvAradGateToken, "")
	h := &harness{t: t, p: presenter.New(app.New(cfg, cfgPath)), dialogs: &fakeDialogs{}, cfg: cfg, cfgPath: cfgPath}
	h.a = New(h.p, Resolve(cfg, Flags{}), h.dialogs)
	h.Tester = ui.NewTesterWith(h.a.View, 1360, 860, ui.TesterOptions{Dark: true, ReduceMotion: true})
	h.SetLocale("zh-Hans")
	t.Cleanup(func() {
		h.settle()
		if u := h.Untracked(); len(u) > 0 {
			t.Errorf("untracked signal reads: %v", u)
		}
		if w := h.OwnedWrites(); len(w) > 0 {
			t.Errorf("signals written while building views: %v", w)
		}
		h.Close()
		if err := h.p.Close(); err != nil {
			t.Error(err)
		}
	})
	h.settle()
	return h
}

func start(t *testing.T, all bool) *harness {
	t.Helper()
	cfg, cfgPath := fx.Config(t, all)
	return startWith(t, cfg, cfgPath)
}

func (h *harness) settle() {
	h.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		h.Frame()
		h.Frame()
		if h.a.pending == 0 && h.a.started {
			h.Advance(300 * time.Millisecond)
			if h.a.pending == 0 {
				return
			}
		}
		if time.Now().After(deadline) {
			h.t.Fatalf("still %d background jobs", h.a.pending)
		}
		time.Sleep(time.Millisecond)
	}
}

// reveal scrolls the page when the element is above or below the window.
func (h *harness) reveal(name string) {
	const height = 860
	if r, ok := h.Find(name); ok && (r.Y < 0 || r.Y+r.H > height) {
		h.Scroll(ui.Point{X: r.Center().X, Y: height / 2}, 0, r.Center().Y-height/2)
	}
}

func (h *harness) click(name string) {
	h.t.Helper()
	h.reveal(name)
	if err := h.Click(name); err != nil {
		h.t.Fatalf("click %q: %v\nshown: %q", name, err, h.Texts())
	}
	h.settle()
}

func (h *harness) wants(texts ...string) {
	h.t.Helper()
	for _, w := range texts {
		if !h.HasText(w) {
			h.t.Fatalf("%q is not shown\nshown: %q", w, h.Texts())
		}
	}
}

func (h *harness) lacks(texts ...string) {
	h.t.Helper()
	for _, w := range texts {
		if h.HasText(w) {
			h.t.Fatalf("%q is shown\nshown: %q", w, h.Texts())
		}
	}
}

func (h *harness) fill(label, text string) {
	h.t.Helper()
	if err := h.Focus(label); err != nil {
		h.t.Fatal(err)
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.Type(text)
}

func (h *harness) shot(name string) {
	h.t.Helper()
	dir := os.Getenv("GUI_SHOTS")
	if dir == "" {
		return
	}
	h.Advance(time.Second)
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		h.t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, h.Image()); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) text(path string) string {
	h.t.Helper()
	it, err := h.p.LoadItem(path)
	if err != nil {
		h.t.Fatal(err)
	}
	return it.Text
}

func TestEmptyWindow(t *testing.T) {
	h := startWith(t, app.Config{}, filepath.Join(t.TempDir(), "config.json"))
	h.wants("打开一个 PVF 开始编辑", "未打开 PVF", "内置")
	h.shot("empty")
	h.click("变更与打包")
	h.wants("还没有修改")
	h.a.page.Set(pageKB)
	h.settle()
	h.wants("输入关键字搜索教程和问答")

	cfg, _ := fx.Config(t, true)
	h.dialogs.open, h.dialogs.dir = cfg.PVFPath, cfg.KBDir
	h.a.page.Set(pageSettings)
	h.settle()
	h.click("选择外部目录")
	h.wants("外部")
	h.a.page.Set(pageBrowse)
	h.settle()
	h.click("打开 PVF")
	h.wants("无影剑-艾雷诺", "羊毛背心")
	h.dialogs.dir = cfg.ClientDir
	h.click("设置与 MCP")
	h.click("选择贴图目录")
	saved := app.LoadConfig(h.cfgPath)
	if saved.PVFPath != cfg.PVFPath || saved.KBDir != cfg.KBDir || saved.ClientDir != cfg.ClientDir {
		t.Errorf("saved config %+v", saved)
	}
}

func TestOpenFailure(t *testing.T) {
	h := startWith(t, app.Config{PVFPath: filepath.Join(t.TempDir(), "missing.pvf"), KBDir: "/nonexistent"},
		filepath.Join(t.TempDir(), "config.json"))
	h.wants("无法打开", "打开一个 PVF 开始编辑", "知识库无法使用")
	h.click("关闭提示")
	h.lacks("missing.pvf")
}

func TestNkpiIsMarkedAsExperimental(t *testing.T) {
	h := startWith(t, app.Config{PVFPath: "../pvf/testdata/nkpi.bin", SessionDir: t.TempDir()}, filepath.Join(t.TempDir(), "config.json"))
	h.wants("NKPI 试验", "utf8")
	h.shot("nkpi")
}

func TestBrowseAndIcon(t *testing.T) {
	h := start(t, true)
	h.wants("装备", "道具/礼盒", "技能", "怪物", "NPC", "商店", "任务", "副本", "地图", "宠物", "20001", "2 项")
	h.click("无影剑-艾雷诺")
	h.wants("物理攻击力", "520", "攻击速度", "Lv.50", "攻击时有 3% 的几率施放裂波斩", "传说中看不见剑身的光剑", "里·鬼剑术", fx.Sword)
	h.lacks("护甲类型")
	if _, ok := h.Find("物品图标"); !ok {
		t.Error("no icon")
	}
	h.shot("preview")

	h.click("羊毛背心")
	h.wants("上衣", "护甲类型", "布甲")
	h.click("无影剑-艾雷诺")
	h.wants("物理攻击力")

	h.fill("搜索物品", "羊毛")
	h.settle()
	h.wants("1 项")
	h.fill("搜索物品", "")
	h.settle()
	h.click("道具/礼盒")
	h.wants("冒险家礼盒", "体力药水")
	h.click("冒险家礼盒")
	h.wants("包含物品", "× 5")
	h.shot("gift")
	h.click("返回")
	h.wants("物理攻击力")

	h.click("原始目录")
	h.wants("equipment", "stackable", "sqr")
	h.fill("筛选路径", "custom nut")
	h.settle()
	h.click("custom.nut")
	h.wants("这个文件没有物品预览")
	h.shot("tree")
	h.fill("筛选路径", "raw")
	h.settle()
	h.click("raw.bin")
	h.click("代码视图")
	h.wants("无法以文本显示这个文件")
}

func TestClickToEdit(t *testing.T) {
	h := start(t, true)
	h.click("无影剑-艾雷诺")

	h.click("修改物理攻击力")
	h.wants("[equipment physical attack]")
	h.fill("输入物理攻击力上限", "777")
	h.fill("输入物理攻击力下限", "700")
	h.shot("edit")
	h.click("应用到暂存")
	h.wants("777", "修改")
	h.lacks("应用到暂存")
	if text := h.text(fx.Sword); !strings.Contains(text, "[equipment physical attack]\r\n777\t700") {
		t.Fatalf("not staged:\n%s", text)
	}
	d := h.a.browse.cur.Peek()
	if !strings.Contains(d.buf.String(), "777\t700") || d.buf.Modified() {
		t.Errorf("the code view did not follow: modified %v\n%s", d.buf.Modified(), d.buf)
	}
	if n := h.a.info.Peek().StagedFiles; n != 1 {
		t.Errorf("%d staged files", n)
	}

	h.click("修改名称")
	h.fill("输入名称", "屠龙宝刀")
	h.Key(0, ui.KeyEnter)
	h.settle()
	if n := strings.Count(strings.Join(h.Texts(), "\n"), "屠龙宝刀"); n < 2 {
		t.Errorf("the new name shows %d times", n)
	}

	h.click("修改品级")
	h.click("神器")
	h.click("应用到暂存")
	if !strings.Contains(h.text(fx.Sword), "[rarity]\r\n3") {
		t.Error("rarity not staged")
	}
	h.click("修改力量")
	h.fill("输入力量", "abc")
	h.click("应用到暂存")
	h.wants("应用到暂存", "abc")
	if h.a.browse.cur.Peek().card.err.Peek() == "" {
		t.Error("no error for an invalid number")
	}
	h.Key(0, ui.KeyEscape)
	h.settle()
	h.lacks("应用到暂存")

	h.click("新增属性")
	h.fill("筛选属性", "移动")
	h.settle()
	h.shot("add")
	h.click("新增移动速度")
	h.fill("输入移动速度", "30")
	h.click("应用到暂存")
	h.wants("移动速度")
	if !strings.Contains(h.text(fx.Sword), "[move speed]\r\n30") {
		t.Error("attribute not added")
	}
	h.click("修改移动速度")
	h.click("删除")
	if strings.Contains(h.text(fx.Sword), "[move speed]") {
		t.Error("attribute not deleted")
	}

	h.click("修改基本说明")
	h.fill("输入基本说明", "第一行\n第二行")
	h.click("应用到暂存")
	h.wants("第一行\n第二行")

	h.Advance(reindexPause + time.Second)
	h.settle()
	h.fill("搜索物品", "屠龙")
	h.settle()
	h.wants("1 项")
}

func TestCodeView(t *testing.T) {
	h := start(t, true)
	h.click("无影剑-艾雷诺")
	h.click("代码视图")
	d := h.a.browse.cur.Peek()
	before := h.text(fx.Sword)
	replace := func(old, new string) {
		t.Helper()
		i := strings.Index(d.buf.String(), old)
		if i < 0 {
			t.Fatalf("%q not in\n%s", old, d.buf)
		}
		d.buf.Edit(editor.Edit{Start: i, End: i + len(old), Text: new})
		h.settle()
	}
	replace("无影剑-艾雷诺", "代码改名")
	h.wants("未保存")
	h.shot("code")

	h.click("仿游戏预览 & 直改")
	h.wants("代码视图里有未保存的修改")
	h.click("修改名称")
	h.lacks("应用到暂存")
	h.click("羊毛背心")
	h.click("返回")
	if h.a.browse.cur.Peek() != d || !d.buf.Modified() {
		t.Fatal("the draft is gone")
	}
	h.click("前往代码视图")
	if err := h.Focus("代码"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Cmd, ui.KeyS)
	h.settle()
	h.lacks("未保存")
	if text := h.text(fx.Sword); text != strings.Replace(before, "无影剑-艾雷诺", "代码改名", 1) {
		t.Errorf("saved text differs beyond the edit:\n%q", text)
	}
	h.click("仿游戏预览 & 直改")
	h.wants("代码改名")

	h.click("代码视图")
	replace("[rarity]", "[rarity")
	h.click("保存到暂存")
	h.wants("未保存到暂存", "第")
	if len(d.st.Diagnostics()) == 0 {
		t.Error("no diagnostics")
	}
	h.shot("errors")
	if strings.Contains(h.text(fx.Sword), "[rarity\r") {
		t.Error("broken code was staged")
	}
	h.click("还原")
	h.lacks("未保存")
}

func TestReferences(t *testing.T) {
	h := start(t, false)
	h.click("无影剑-艾雷诺")
	h.click("引用反查")
	h.wants("处引用", "冒险家礼盒", fx.Shop)
	h.shot("refs")
	h.click("冒险家礼盒")
	if d := h.a.browse.cur.Peek(); d.path != fx.Gift {
		t.Errorf("jumped to %s", d.path)
	}
}

func TestChangesAndExport(t *testing.T) {
	h := start(t, true)
	original, err := os.ReadFile(h.cfg.PVFPath)
	if err != nil {
		t.Fatal(err)
	}
	h.click("无影剑-艾雷诺")
	h.click("修改使用等级")
	h.fill("输入使用等级", "60")
	h.click("应用到暂存")
	h.click("羊毛背心")
	h.click("修改名称")
	h.fill("输入名称", "丝绸背心")
	h.click("应用到暂存")

	h.click("变更与打包")
	h.wants("2 个文件有暂存修改", "sword.equ", "coat.equ", "Split")
	h.click("sword.equ")
	h.shot("diff-split")
	h.click("Unified")
	h.shot("diff-unified")
	h.click("效果对比")
	h.wants("修改前", "修改后", "Lv.50", "Lv.60")
	h.shot("compare")
	h.click("校验暂存")
	h.wants("校验通过")
	h.shot("report")

	h.click("撤销此文件")
	h.wants("撤销此文件的修改？")
	h.shot("confirm")
	h.a.ask.Peek().do()
	h.a.ask.Set(nil)
	h.settle()
	h.wants("1 个文件有暂存修改")
	if strings.Contains(h.text(fx.Sword), "\r\n60\r\n") {
		t.Error("not rolled back")
	}

	h.dialogs.save = h.cfg.PVFPath
	h.click("安全重打包导出")
	h.wants("导出失败")
	h.click("知道了")
	h.dialogs.save = filepath.Join(t.TempDir(), "out.pvf")
	h.click("安全重打包导出")
	h.wants("导出完成")
	revealed := ""
	h.a.reveal = func(p string) { revealed = p }
	h.click("在文件夹中显示")
	if revealed != h.dialogs.save {
		t.Errorf("revealed %q", revealed)
	}
	if now, _ := os.ReadFile(h.cfg.PVFPath); !slices.Equal(now, original) {
		t.Error("the original PVF changed")
	}
	out := presenter.New(app.New(app.Config{}, filepath.Join(t.TempDir(), "c.json")))
	defer out.Close()
	if err := out.OpenPVFWith(h.dialogs.save, "", filepath.Join(t.TempDir(), "s"), pvf.EncodingUTF8); err != nil {
		t.Fatal(err)
	}
	if it, err := out.LoadItem(fx.Coat); err != nil || it.Tooltip.Name != "丝绸背心" {
		t.Errorf("exported %v, %v", it, err)
	}

	h.click("全部回滚")
	h.a.ask.Peek().do()
	h.a.ask.Set(nil)
	h.settle()
	h.wants("还没有修改")
	h.click("去浏览与编辑")
	h.wants("羊毛背心")
}

func TestKnowledgeBase(t *testing.T) {
	h := start(t, true)
	h.click("知识库")
	h.fill("搜索知识库", "暴击")
	h.settle()
	h.wants("暴击率公式", "暴击怎么改")
	h.click("暴击率公式")
	h.wants("物理暴击")
	h.shot("kb")
	h.click("Nut API")
	h.fill("搜索知识库", "passive")
	h.settle()
	h.click("sq_AddPassiveObject")
	h.wants("sq_AddPassiveObject(obj, id)", "obj 角色, id 编号", "bool")
	h.shot("nut")
	h.click("字段词典")
	h.fill("搜索知识库", "[minimum level]")
	h.settle()
	h.click("字段注释词典")
	h.wants("匹配内容", "等级限制")
}

func TestReferencePVF(t *testing.T) {
	h := start(t, false)
	h.click("无影剑-艾雷诺")
	h.dialogs.open = fx.WritePVF(t, t.TempDir(), "ref.pvf", func(m map[string]string) {
		m[fx.Sword] = strings.Replace(m[fx.Sword], "128000", "999", 1)
	})
	h.click("设置与 MCP")
	h.click("选择参考 PVF")
	h.click("浏览与编辑")
	h.click("代码视图")
	h.wants("对比")
	h.a.browse.cur.Peek().vsRef.Set(true)
	h.a.browse.cur.Peek().rebase()
	if b := h.a.browse.cur.Peek().base.String(); !strings.Contains(b, "999") {
		t.Errorf("base is not the reference:\n%s", b)
	}
}

func TestSettingsAndEmbeddedMCP(t *testing.T) {
	h := start(t, false)
	t.Cleanup(func() { h.a.stopMCP() })
	h.click("设置与 MCP")
	h.wants("内置 MCP 服务（AI Agent 接入）", "启动 MCP 服务", "CORS 允许来源")
	h.a.mcp.portText.Set("0")

	h.a.mcp.portText.Set("27891")
	h.click("启动 MCP 服务")
	h.wants("停止 MCP 服务", "http://127.0.0.1:27891/mcp")
	h.a.mcp.originsText.Set("https://studio.example.com, *")
	h.click("应用 CORS")
	if got := h.a.mcp.server.AllowedOrigins(); len(got) != 2 || got[0] != "https://studio.example.com" || got[1] != "*" {
		t.Fatalf("live AllowedOrigins = %v", got)
	}
	h.click("停止 MCP 服务")
	h.wants("启动 MCP 服务")
}

func TestEmbeddedAPI(t *testing.T) {
	h := start(t, false)
	t.Cleanup(func() { h.a.stopMCP() })
	h.click("羊毛背心")
	h.click("设置与 MCP")
	h.a.mcp.portText.Set("27892")
	h.click("启动 MCP 服务")

	copied := ""
	h.a.copyText = func(text string) error { copied = text; return nil }
	h.click("REST / pvfUtility")
	h.click("复制 curl 示例")
	for _, want := range []string{"/api/v1/search?", "/api/v1/icon?", "/api/v1/openapi.json", "/Api/PvfUtiltiy/getVersion"} {
		if !strings.Contains(copied, "http://127.0.0.1:27892"+want) {
			t.Errorf("curl example lacks %s:\n%s", want, copied)
		}
	}
	h.click("复制 Python 示例")
	if !strings.Contains(copied, `BASE = "http://127.0.0.1:27892"`) {
		t.Errorf("python example:\n%s", copied)
	}

	// The window has to keep running while a request waits for it.
	request := func(method, target, body string) string {
		t.Helper()
		done := make(chan string, 1)
		go func() {
			req, _ := http.NewRequest(method, "http://127.0.0.1:27892"+target, strings.NewReader(body))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				done <- err.Error()
				return
			}
			defer resp.Body.Close()
			data, _ := io.ReadAll(resp.Body)
			done <- string(data)
		}()
		deadline := time.After(20 * time.Second)
		for {
			select {
			case got := <-done:
				h.settle()
				return got
			case <-deadline:
				t.Fatalf("%s %s: no answer", method, target)
			case <-time.After(time.Millisecond):
				h.Frame()
			}
		}
	}
	expect := func(method, target, body, want string) {
		t.Helper()
		if got := request(method, target, body); !strings.Contains(got, want) {
			t.Errorf("%s %s = %.300s, want %s", method, target, got, want)
		}
	}
	expect("GET", "/health", "", "rest_api")
	expect("GET", "/Api/PvfUtiltiy/GetActiveDocumentFilePath", "", `"Data":"`+fx.Coat+`"`)
	expect("GET", "/Api/PvfUtiltiy/GetTreeSelectedFiles", "", `"Data":["`+fx.Coat+`"]`)
	h.wants("GET /Api/PvfUtiltiy/GetActiveDocumentFilePath")

	expect("POST", "/api/v1/stage/edit", `{"path":"sqr/api_test.nut","text":"local x = 1;"}`, `"ok":true`)
	if h.a.info.Peek().StagingClean {
		t.Error("the window did not notice the edit")
	}
	expect("GET", "/Api/PvfUtiltiy/goToTreeListNode?filePath=sqr/api_test.nut", "", `"IsError":false`)
	if b := &h.a.browse; h.a.page.Peek() != pageBrowse || b.mode.Peek() != modeTree || b.selNode.Peek() != "sqr/" || b.cur.Peek().path != fx.Coat {
		t.Errorf("page %d, mode %d, node %q, document %s", h.a.page.Peek(), b.mode.Peek(), b.selNode.Peek(), b.cur.Peek().path)
	}
	expect("GET", "/Api/PvfUtiltiy/goToTreeListNode?openTextDocument=1&filePath=sqr/api_test.nut", "", `"IsError":false`)
	expect("GET", "/Api/PvfUtiltiy/GetTreeListFocusedFilePath", "", `"Data":"sqr/api_test.nut"`)
	expect("GET", "/Api/PvfUtiltiy/SaveAsPvfFile?filePath=/x.pvf", "", `"IsError":true`)
}

func TestSwitchPVFGuardsDrafts(t *testing.T) {
	h := start(t, false)
	h.click("羊毛背心")
	d := h.a.browse.cur.Peek()
	d.buf.Edit(editor.Edit{Text: "x"})
	h.settle()
	other := fx.WritePVF(t, t.TempDir(), "other.pvf", func(m map[string]string) {
		m[fx.Coat] = strings.Replace(m[fx.Coat], "羊毛背心", "另一件背心", 1)
	})
	h.dialogs.open = other
	h.click("打开 PVF")
	h.wants("有未应用的修改")
	h.click("取消")
	h.wants("羊毛背心")
	t.Setenv("HOME", t.TempDir())
	h.click("打开 PVF")
	h.click("丢弃并继续")
	h.wants("另一件背心")
	if h.a.browse.cur.Peek() != nil || len(h.a.browse.docs) != 0 {
		t.Error("the old file still shows")
	}
}

// The usual way to publish an edit: export a new PVF, then copy it over the original.
func TestOpenReplacedPVF(t *testing.T) {
	stage := func(t *testing.T) (cfg app.Config, cfgPath string) {
		t.Helper()
		cfg, cfgPath = fx.Config(t, false)
		p := presenter.New(app.New(cfg, cfgPath))
		defer p.Close()
		if err := p.OpenPVF(cfg.PVFPath); err != nil {
			t.Fatal(err)
		}
		it, err := p.LoadItem(fx.Coat)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.SaveScriptText(fx.Coat, strings.Replace(it.Text, "羊毛背心", "丝绸背心", 1)); err != nil {
			t.Fatal(err)
		}
		return cfg, cfgPath
	}
	replace := func(t *testing.T, cfg app.Config) {
		t.Helper()
		fx.WritePVF(t, filepath.Dir(cfg.PVFPath), filepath.Base(cfg.PVFPath), func(m map[string]string) {
			m[fx.Coat] = strings.Replace(m[fx.Coat], "羊毛背心", "替换后的背心", 1)
		})
	}

	t.Run("staged", func(t *testing.T) {
		cfg, cfgPath := stage(t)
		original, err := os.ReadFile(cfg.PVFPath)
		if err != nil {
			t.Fatal(err)
		}
		replace(t, cfg)
		h := startWith(t, cfg, cfgPath)
		h.wants("暂存区的修改属于另一份 PVF", "新建会话并打开")
		h.shot("replaced")
		h.click("取消")
		h.wants("未打开 PVF", "重新打开它可以新建会话")
		if kept, _ := filepath.Glob(cfg.SessionDir + "-old-*"); len(kept) != 0 {
			t.Fatalf("cancel moved the session: %v", kept)
		}

		h.dialogs.open = cfg.PVFPath
		h.click("打开 PVF")
		h.click("新建会话并打开")
		h.wants("替换后的背心", "旧的暂存内容已保留")
		h.lacks("重新打开它可以新建会话")
		if n := h.p.Info().StagedFiles; n != 0 {
			t.Errorf("%d files are staged in the new session", n)
		}

		kept, _ := filepath.Glob(cfg.SessionDir + "-old-*")
		if len(kept) != 1 {
			t.Fatalf("kept sessions: %v", kept)
		}
		old := filepath.Join(t.TempDir(), "Script.pvf")
		if err := os.WriteFile(old, original, 0o644); err != nil {
			t.Fatal(err)
		}
		p := presenter.New(app.New(app.Config{}, filepath.Join(t.TempDir(), "c.json")))
		defer p.Close()
		if err := p.OpenPVFWith(old, "", kept[0], cfg.Encoding); err != nil {
			t.Fatal(err)
		}
		if it, err := p.LoadItem(fx.Coat); err != nil || it.Tooltip.Name != "丝绸背心" {
			t.Errorf("kept session: %v, %v", it, err)
		}
	})

	t.Run("nothing staged", func(t *testing.T) {
		cfg, cfgPath := stage(t)
		p := presenter.New(app.New(cfg, cfgPath))
		if err := errors.Join(p.OpenPVF(cfg.PVFPath), p.RollbackAll(), p.Close()); err != nil {
			t.Fatal(err)
		}
		replace(t, cfg)
		h := startWith(t, cfg, cfgPath)
		h.wants("替换后的背心")
		h.lacks("暂存区的修改属于另一份 PVF")
	})
}

func TestQuitWithDrafts(t *testing.T) {
	// begin leaves a draft in the code view of the coat and one in the editor of the gift box.
	begin := func(t *testing.T) (h *harness, coat, gift *doc, quits *int) {
		t.Helper()
		h = start(t, false)
		h.click("羊毛背心")
		coat = h.a.browse.cur.Peek()
		replaceDraft(h, coat, "羊毛背心", "丝绸背心")
		h.click("道具/礼盒")
		h.click("冒险家礼盒")
		gift = h.a.browse.cur.Peek()
		gift.editor.model.(*presenter.GiftBoxView).Data.Package[0].Count = 7
		gift.editor.change()
		h.settle()
		return h, coat, gift, new(int)
	}
	quit := func(h *harness, n *int) {
		h.a.guardQuit(func() { *n++ })
		h.settle()
	}
	staged := func(h *harness) string {
		var out []string
		for _, f := range h.p.Status().Files {
			out = append(out, f.Path)
		}
		return strings.Join(out, " ")
	}

	t.Run("nothing to ask", func(t *testing.T) {
		h, n := start(t, false), 0
		if quit(h, &n); n != 1 || h.a.ask.Peek() != nil {
			t.Errorf("quit %d times", n)
		}
	})

	t.Run("cancel and discard", func(t *testing.T) {
		h, _, _, n := begin(t)
		quit(h, n)
		h.wants("有未应用的修改", fx.Coat, fx.Gift, "应用并退出", "丢弃并退出")
		h.shot("quit")
		h.click("取消")
		if *n != 0 || len(h.a.drafts()) != 2 {
			t.Fatalf("cancel: quit %d times, drafts %v", *n, h.a.drafts())
		}
		quit(h, n)
		h.click("丢弃并退出")
		if *n != 1 || staged(h) != "" {
			t.Errorf("discard: quit %d times, staged %q", *n, staged(h))
		}
	})

	t.Run("apply", func(t *testing.T) {
		h, _, _, n := begin(t)
		quit(h, n)
		h.click("应用并退出")
		if want := fx.Coat + " " + fx.Gift; *n != 1 || staged(h) != want {
			t.Fatalf("quit %d times, staged %q", *n, staged(h))
		}

		// What the next start shows comes from disk.
		p := presenter.New(app.New(h.cfg, h.cfgPath))
		defer p.Close()
		if err := p.OpenPVF(h.cfg.PVFPath); err != nil {
			t.Fatal(err)
		}
		if it, err := p.LoadItem(fx.Coat); err != nil || it.Tooltip.Name != "丝绸背心" {
			t.Errorf("coat: %v, %v", it, err)
		}
		if g, err := p.LoadGiftBox(fx.Gift); err != nil || g.Data.Package[0].Count != 7 {
			t.Errorf("gift: %+v, %v", g, err)
		}
	})

	t.Run("broken code", func(t *testing.T) {
		h, coat, _, n := begin(t)
		replaceDraft(h, coat, "[rarity]", "[rarity")
		quit(h, n)
		h.click("应用并退出")
		h.wants("没有退出，有修改未能应用", "未保存到暂存")
		h.shot("quit-failed")
		if *n != 0 || h.a.browse.cur.Peek() != coat || len(h.a.drafts()) != 2 {
			t.Fatalf("quit %d times, drafts %v", *n, h.a.drafts())
		}
		replaceDraft(h, coat, "[rarity", "[rarity]")
		quit(h, n)
		h.click("应用并退出")
		if *n != 1 || len(h.p.Status().Files) != 2 {
			t.Errorf("after the fix: quit %d times, staged %q", *n, staged(h))
		}
	})

	t.Run("editor conflict", func(t *testing.T) {
		h, coat, gift, n := begin(t)
		replaceDraft(h, gift, "冒险家礼盒", "新手礼盒")
		h.click("返回")
		quit(h, n)
		h.click("应用并退出")
		h.wants("没有退出，有修改未能应用", "代码视图中有未保存的修改")
		if *n != 0 || h.a.browse.cur.Peek() != gift || !gift.unsaved() || coat.unsaved() {
			t.Errorf("quit %d times, drafts %v", *n, h.a.drafts())
		}
	})

	t.Run("edit while applying", func(t *testing.T) {
		h, coat, _, n := begin(t)
		h.a.guardQuit(func() { *n++ })
		h.a.ask.Peek().do()
		h.a.ask.Set(nil)
		replaceDraft(h, coat, "丝绸背心", "棉布背心")
		if *n != 0 || h.a.ask.Peek() == nil {
			t.Fatalf("quit %d times without asking about the new edit", *n)
		}
		h.click("应用并退出")
		if *n != 1 || !strings.Contains(h.text(fx.Coat), "棉布背心") {
			t.Errorf("quit %d times, coat:\n%s", *n, h.text(fx.Coat))
		}
	})
}

func replaceDraft(h *harness, d *doc, old, new string) {
	h.t.Helper()
	i := strings.Index(d.buf.String(), old)
	if i < 0 {
		h.t.Fatalf("%q not in\n%s", old, d.buf)
	}
	d.buf.Edit(editor.Edit{Start: i, End: i + len(old), Text: new})
	h.settle()
}

func TestResolve(t *testing.T) {
	cfg := app.Config{PVFPath: "/a.pvf", SessionDir: "/s", Encoding: pvf.EncodingTW, KBDir: "/kb"}
	if st := Resolve(cfg, Flags{}); st.Session != "/s" || st.Encoding != pvf.EncodingTW || st.KB != "/kb" {
		t.Errorf("%+v", st)
	}
	if st := Resolve(cfg, Flags{PVF: "/b.pvf"}); st.PVF != "/b.pvf" || st.Session != "" || st.Encoding != pvf.EncodingAuto {
		t.Errorf("%+v", st)
	}
	if st := Resolve(cfg, Flags{PVF: "/b.pvf", Session: "/t", Encoding: pvf.EncodingCN}); st.Session != "/t" || st.Encoding != pvf.EncodingCN {
		t.Errorf("%+v", st)
	}
}

func TestTokenizePVF(t *testing.T) {
	var kinds []editor.TokenKind
	var state uint64
	for _, line := range []string{"#PVF_File", "[name]", "`多行", "文字` 12\t-3", "`[swordman]`", "[broken", "`"} {
		var toks []editor.Token
		toks, state = tokenizePVF(line, state, nil)
		end := 0
		for _, tk := range toks {
			if tk.End <= end {
				t.Fatalf("%q: tokens %v do not advance", line, toks)
			}
			end = tk.End
			if tk.Kind != editor.TokenText {
				kinds = append(kinds, tk.Kind)
			}
		}
		if end != len(line) {
			t.Fatalf("%q: tokens end at %d", line, end)
		}
	}
	want := []editor.TokenKind{editor.TokenMeta, editor.TokenTag, editor.TokenString, editor.TokenString, editor.TokenNumber,
		editor.TokenNumber, editor.TokenConstant, editor.TokenTag, editor.TokenString}
	if !slices.Equal(kinds, want) || state != pvfInString {
		t.Errorf("kinds %v, state %d", kinds, state)
	}
}

func TestLabels(t *testing.T) {
	if got := thousands(1234567) + thousands(999) + thousands(0); got != "1,234,5679990" {
		t.Error(got)
	}
	if rowPath("a/b"+rowKeySep+"2") != "a/b" || domain.CategoryLabel(domain.CategoryEquipment) == "" {
		t.Error("row path")
	}
}

func TestEmbeddedServerLANAndReadOnly(t *testing.T) {
	h := start(t, false)
	defer h.a.stopMCP()

	// Pick an unused port via ephemeral bind.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	h.a.mcp.portText.Set(strconv.Itoa(port))
	h.a.mcp.host.Set("0.0.0.0")
	h.a.mcp.token.Set("")
	h.a.mcp.readOnly.Set(true)

	// 0.0.0.0 without a token MUST be refused.
	h.a.startMCP()
	if h.a.mcp.running.Peek() {
		t.Fatal("0.0.0.0 started without token")
	}

	// Setting a token lets 0.0.0.0 + read-only start cleanly.
	h.a.mcp.token.Set("test-lan-token-123")
	h.a.startMCP()
	if !h.a.mcp.running.Peek() {
		t.Fatal("0.0.0.0 with token failed to start")
	}
	if !strings.Contains(h.a.mcpHTTPJSON(), "Bearer test-lan-token-123") || !strings.Contains(h.a.apiCurlExample(), "Bearer test-lan-token-123") {
		t.Fatalf("snippets missing auth header:\n%s\n%s", h.a.mcpHTTPJSON(), h.a.apiCurlExample())
	}

	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	// Without token -> 401
	resp, err := http.Get(base + "/api/v1/info")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", resp.StatusCode)
	}

	// With token -> 200 on read
	req, _ := http.NewRequest("GET", base+"/api/v1/info", nil)
	req.Header.Set("Authorization", "Bearer test-lan-token-123")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("authenticated read status = %d, want 200", resp.StatusCode)
	}

	// Read-only mode -> 403 on write even with valid token
	wreq, _ := http.NewRequest("POST", base+"/api/v1/stage/edit", strings.NewReader(`{"path":"sqr/ro.nut","text":"local x = 1;"}`))
	wreq.Header.Set("Authorization", "Bearer test-lan-token-123")
	wreq.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(wreq)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("read-only write status = %d, want 403", resp.StatusCode)
	}
}

func TestCreatureGUI(t *testing.T) {
	h := start(t, true)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := h.p.SaveScriptText("creature/creature.lst", "#PVF_File\r\n11165\t`sd/mage.cre`\r\n")
	must(err)
	_, err = h.p.SaveScriptText("creature/sd/animation/stand.ani",
		"#PVF_File\r\n[LOOP]\r\n1\r\n[FRAME MAX]\r\n2\r\n"+
			"[FRAME000]\r\n\t[IMAGE]\r\n\t\t`Item/Weapon/sword.img`\t1\r\n\t[IMAGE POS]\r\n\t\t-10\t-20\r\n\t[DELAY]\r\n\t\t100\r\n"+
			"[FRAME001]\r\n\t[IMAGE]\r\n\t\t`Item/Weapon/sword.img`\t0\r\n\t[IMAGE POS]\r\n\t\t-10\t-20\r\n\t[DELAY]\r\n\t\t100\r\n")
	must(err)
	_, err = h.p.SaveScriptText("creature/sd/animation/walk.ani",
		"#PVF_File\r\n[LOOP]\r\n1\r\n[FRAME MAX]\r\n1\r\n"+
			"[FRAME000]\r\n\t[IMAGE]\r\n\t\t`Item/Weapon/sword.img`\t0\r\n\t[IMAGE POS]\r\n\t\t-10\t-20\r\n\t[DELAY]\r\n\t\t100\r\n")
	must(err)
	_, err = h.p.SaveScriptText("creature/sd/mage.cre", "#PVF_File\r\n"+
		"[name]\r\n`SD 女法師寵物`\r\n"+
		"[move speed]\r\n286\t238\t114\t95\t70\r\n"+
		"[start level]\r\n1\r\n[permission level]\r\n1\r\n[max level]\r\n50\r\n"+
		"[artifact slot]\r\n`red`\r\n`blue`\r\n`green`\r\n[/artifact slot]\r\n"+
		"[basic motion]\r\n`Animation/stand.ani`\r\n"+
		"[walk motion]\r\n`Animation/walk.ani`\r\n"+
		"[skill list]\r\n[skill node]\r\n0\r\n[skill type]\r\n`general skill`\r\n[skill name]\r\n`SD 世界的玩具`\r\n"+
		"[skill explain]\r\n`解除所有异常状态。`\r\n[skill recovery time]\r\n60000\r\n[learn skill level]\r\n1\r\n[skill mp]\r\n10\r\n"+
		"[/skill node]\r\n[/skill list]\r\n")
	must(err)
	_, err = h.p.SaveScriptText("equipment/creature/sd_mage.equ", "#PVF_File\r\n"+
		"[name]\r\n`SD 女法師道具`\r\n[rarity]\r\n2\r\n[equipment type]\r\n`[creature]`\r\n0\r\n[sub type]\r\n0\r\n[creature species]\r\n11165\r\n")
	must(err)
	_, err = h.p.SaveScriptText("equipment/equipment.lst", "#PVF_File\r\n"+
		"20001\t`character/swordman/weapon/sword.equ`\r\n"+
		"20002\t`character/common/jacket/coat.equ`\r\n"+
		"63202\t`creature/sd_mage.equ`\r\n")
	must(err)
	must(h.p.RefreshIndex())

	h.a.choose("creature/sd/mage.cre")
	h.settle()

	h.wants("SD 女法師寵物", "Lv.1 ~ Lv.50", "红 / 蓝 / 绿", "286 / 238 / 114 / 95 / 70",
		"宠物技能（1）", "普通技能", "SD 世界的玩具", "解除所有异常状态",
		"宠物动作预览", "待机", "行走", "关联宠物道具（1）", "SD 女法師道具")
	h.lacks("无图标", "+28.6%")
	if _, ok := h.Find("物品图标"); !ok {
		t.Error("expected creature sprite icon")
	}
	if _, ok := h.Find("动画画面"); !ok {
		t.Error("expected inline creature animation stage")
	}

	h.click("动作 行走")
	h.wants("1 / 1")

	h.click("查看SD 女法師道具")
	h.wants("宠物本体", "SD 女法師寵物 (#11165)")
}
