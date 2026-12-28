package gui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"pvfforge/internal/app"
	fx "pvfforge/internal/presenter/presentertest"
	"pvfforge/internal/pvf"
)

const (
	pagesANI    = "character/swordman/animation/slash.ani"
	pagesOrphan = "stackable/lost.stk"
	pagesReview = "map/lost/lonely.act"
	pagesTroll  = "monster/troll.mob"

	pagesANIText = "#PVF_File\r\n[LOOP]\r\n1\r\n[FRAME MAX]\r\n3\r\n" +
		"[FRAME000]\r\n[IMAGE]\r\n`Item/Weapon/sword.img`\t0\r\n[IMAGE POS]\r\n-10\t-20\r\n[DELAY]\r\n1000\r\n" +
		"[FRAME001]\r\n[IMAGE]\r\n`Item/Weapon/sword.img`\t1\r\n[IMAGE POS]\r\n10\t-20\r\n[DELAY]\r\n2000\r\n" +
		"[FRAME002]\r\n[IMAGE]\r\n`Item/Weapon/gone.img`\t0\r\n[IMAGE POS]\r\n0\t0\r\n[DELAY]\r\n1000\r\n"
)

func startPages(t *testing.T, client bool) *harness {
	t.Helper()
	dir := t.TempDir()
	cfg := app.Config{
		PVFPath: fx.WritePVF(t, dir, "Script.pvf", func(s map[string]string) {
			s[pagesANI] = pagesANIText
			s[pagesOrphan] = "#PVF_File\r\n[name]\r\n`遗失的药水`\r\n"
			s[pagesReview] = "#PVF_File\r\n[note]\r\n1\r\n"
			s["monster/monster.lst"] = "#PVF_File\r\n1\t`gone.mob`\r\n"
		}),
		SessionDir: filepath.Join(dir, "session"), Encoding: pvf.EncodingUTF8,
	}
	if client {
		cfg.ClientDir = fx.WriteClient(t, dir)
	}
	return startWith(t, cfg, filepath.Join(dir, "config.json"))
}

func pagesRef(t *testing.T) string {
	return fx.WritePVF(t, t.TempDir(), "ref.pvf", func(s map[string]string) {
		s[fx.Coat] = strings.Replace(s[fx.Coat], "羊毛背心", "丝绸背心", 1)
		s[pagesTroll] = "#PVF_File\r\n[name]\r\n`巨魔`\r\n[animation]\r\n`troll/walk.ani`\r\n"
		s["monster/troll/walk.ani"] = pagesANIText
		s["monster/monster.lst"] = "#PVF_File\r\n7\t`troll.mob`\r\n"
		delete(s, fx.Shop)
	})
}

func (h *harness) goTo(page int) {
	h.t.Helper()
	h.a.page.Set(page)
	h.settle()
}

func TestPagesWithoutResources(t *testing.T) {
	h := startWith(t, app.Config{}, filepath.Join(t.TempDir(), "config.json"))
	h.click("贴图与动画")
	h.wants("还没有客户端贴图", "选择客户端 ImagePacks2 目录")
	h.click("ANI 动画浏览")
	h.wants("还没有打开 PVF")
	h.click("双包对比与搬运")
	h.wants("先打开主 PVF")
	h.click("体检与瘦身")
	h.wants("还没有打开 PVF")

	h.click("贴图与动画")
	h.click("NPK 贴图浏览")
	h.dialogs.dir = fx.WriteClient(t, t.TempDir())
	h.click("选择客户端 ImagePacks2 目录")
	h.wants("item/weapon/sword.img", "1 张贴图")
}

func TestTopBarFits(t *testing.T) {
	h := start(t, true)
	for _, width := range []float32{1360, 1040} {
		h.Resize(width, 700)
		h.settle()
		last := float32(0)
		for _, name := range []string{"浏览与编辑", "贴图与动画", "双包对比与搬运", "体检与瘦身", "素材商店", "变更与打包", "知识库", "设置与 MCP", "打开 PVF"} {
			box, ok := h.Find(name)
			if !ok {
				t.Fatalf("no %s at %v", name, width)
			}
			if box.X < last || box.X+box.W > width {
				t.Errorf("at %v: %s covers %v to %v, the one before ends at %v", width, name, box.X, box.X+box.W, last)
			}
			last = box.X + box.W
		}
	}

	h.click("NPK 图标")
	if h.a.page.Peek() != pageMedia {
		t.Errorf("page %d", h.a.page.Peek())
	}
}

func TestMediaImages(t *testing.T) {
	h := startPages(t, true)
	h.click("贴图与动画")
	h.wants("item/weapon/sword.img", "sprite_item_weapon.NPK", "1 张贴图", "选择左侧的贴图")
	h.fill("筛选贴图", "axe")
	h.settle()
	h.wants("没有符合条件的内容")
	h.fill("筛选贴图", "WEAPON sword")
	h.settle()
	h.click("item/weapon/sword.img")
	h.wants("28 × 28", "ARGB8888", "v2", "/ 1")
	d := h.a.media.npkCur.Peek()
	first := d.bitmap.Peek()
	if first == nil {
		t.Fatal("no picture")
	}
	stage, ok := h.Find("贴图画面")
	if !ok || stage.W != 56 || stage.H != 56 {
		t.Errorf("stage %+v", stage)
	}
	h.click("4x")
	if stage, _ = h.Find("贴图画面"); stage.W != 112 {
		t.Errorf("stage %+v at 4x", stage)
	}
	h.shot("media-npk")
	for _, name := range []string{"深色", "浅色", "棋盘格"} {
		h.click(name)
	}

	h.click("下一帧")
	if d.frame.Peek() != 1 || d.bitmap.Peek() == nil || d.bitmap.Peek() == first {
		t.Errorf("frame %d", d.frame.Peek())
	}
	h.fill("帧序号", "0")
	h.Key(0, ui.KeyEnter)
	h.settle()
	if d.frame.Peek() != 0 {
		t.Errorf("frame %d after entering 0", d.frame.Peek())
	}
	h.fill("帧序号", "99")
	h.Key(0, ui.KeyEnter)
	h.settle()
	if d.frame.Peek() != 1 || d.number.Peek() != "1" {
		t.Errorf("frame %d, field %s after entering 99", d.frame.Peek(), d.number.Peek())
	}

	h.dialogs.save = filepath.Join(t.TempDir(), "sword.png")
	h.click("导出当前帧 PNG")
	if _, err := os.Stat(h.dialogs.save); err != nil {
		t.Error(err)
	}
	h.wants("已导出 sword.png")
}

func TestMediaAnimation(t *testing.T) {
	h := startPages(t, true)
	h.click("贴图与动画")
	h.click("ANI 动画浏览")
	h.wants("slash.ani", "1 个动画")
	h.click("slash.ani")
	h.wants("1 / 3", "1000 ms", "(-10, -20)", "48 × 28", "Item/Weapon/sword.img　第 0 帧")
	pl := h.a.media.aniCur.Peek()
	if stage, ok := h.Find("动画画面"); !ok || stage.W != 96 || stage.H != 56 {
		t.Errorf("stage %+v", stage)
	}
	h.shot("media-ani")

	h.click("上一帧")
	h.wants("3 / 3", "客户端缺少贴图 Item/Weapon/gone.img")
	h.click("下一帧")
	h.wants("1 / 3")
	h.lacks("客户端缺少贴图 Item/Weapon/gone.img")

	play := func() {
		t.Helper()
		if err := h.Click("播放"); err != nil {
			t.Fatal(err)
		}
		h.settle()
	}
	at := func(when string, want int) {
		t.Helper()
		if got := pl.frame.Peek(); got != want {
			t.Errorf("%s: frame %d, want %d", when, got, want)
		}
	}
	play()
	at("0.3 s", 0)
	h.Advance(time.Second)
	at("1.3 s", 1)
	h.Advance(time.Second)
	at("2.3 s", 1)
	h.Advance(time.Second)
	at("3.3 s", 2)
	h.Advance(time.Second)
	at("4.3 s", 0)
	h.click("暂停")
	if pl.playing.Peek() {
		t.Error("still playing")
	}
	stopped := pl.frame.Peek()
	h.Advance(5 * time.Second)
	at("paused", stopped)

	h.click("循环播放")
	h.click("2x")
	play()
	h.Advance(1500 * time.Millisecond)
	at("twice as fast", 2)
	h.Advance(time.Second)
	at("at the end", 2)
	if pl.playing.Peek() {
		t.Error("playing on after the end")
	}
	play()
	at("started over", 0)

	h.goTo(pageKB)
	if pl.playing.Peek() {
		t.Error("playing while the page is closed")
	}
	h.click("贴图与动画")
	h.click("在浏览页打开")
	if d := h.a.browse.cur.Peek(); h.a.page.Peek() != pageBrowse || d == nil || d.path != pagesANI {
		t.Errorf("page %d shows %+v", h.a.page.Peek(), d)
	}
}

func TestMediaAnimationWithoutClient(t *testing.T) {
	h := startPages(t, false)
	h.click("贴图与动画")
	h.click("ANI 动画浏览")
	h.click("slash.ani")
	h.wants("未配置客户端贴图，只能查看帧数据，不能显示画面。", "1 / 3", "1000 ms")
	h.click("下一帧")
	h.wants("2 / 3", "2000 ms")
}

func TestCompareFiles(t *testing.T) {
	h := startPages(t, true)
	h.click("双包对比与搬运")
	h.wants("还没有挂载参考 PVF")
	h.dialogs.open = pagesRef(t)
	h.click("挂载参考 PVF")
	h.wants(fx.Coat, pagesTroll, fx.Shop, "参考新增", "内容不同", "主包独有")
	res := h.a.diffs.result.Peek()
	if res == nil || res.AddedInRef != 2 || res.Unchanged == 0 {
		t.Fatalf("result %+v", res)
	}

	h.a.diffs.kind.Set("only_in_primary")
	h.settle()
	h.wants(fx.Shop)
	h.lacks(fx.Coat, pagesTroll)
	h.a.diffs.kind.Set("")
	h.fill("筛选差异文件", "jacket")
	h.settle()
	h.wants("1 个文件")
	h.click(fx.Coat)
	d := h.a.diffs.file.Peek()
	if d == nil || d.diff == nil {
		t.Fatalf("no comparison: %+v", d)
	}
	if added, deleted := d.diff.Stats(); added != 1 || deleted != 1 {
		t.Errorf("+%d −%d", added, deleted)
	}
	h.shot("compare-split")
	h.click("Unified")
	h.shot("compare-unified")

	if _, err := h.p.SaveScriptText(fx.Coat, d.Ref); err != nil {
		t.Fatal(err)
	}
	h.click("刷新对比")
	h.wants("没有符合条件的内容")

	h.click("打开主包文件")
	if d := h.a.browse.cur.Peek(); h.a.page.Peek() != pageBrowse || d == nil || d.path != fx.Coat {
		t.Errorf("page %d shows %+v", h.a.page.Peek(), d)
	}
}

func TestComparePortItem(t *testing.T) {
	h := startPages(t, true)
	h.dialogs.open = pagesRef(t)
	h.click("双包对比与搬运")
	h.click("挂载参考 PVF")
	h.click("跨端搜物与一键搬运")
	h.wants("丝绸背心", "巨魔", "选择左侧参考包中的条目")
	h.fill("搜索参考包", "巨魔")
	h.settle()
	h.wants("1 项")
	h.click(pagesTroll)
	h.wants("搬运计划", "7，写入 monster/monster.lst", "将复制的文件 · 2", "客户端缺少的贴图 · 1")
	if st := h.p.Status(); !st.Clean {
		t.Fatalf("the plan staged %+v", st)
	}

	h.fill("自定义目标编号", "abc")
	h.settle()
	h.wants("自定义编号不能使用")
	h.click("一键搬运到暂存区")
	if !h.p.Status().Clean {
		t.Fatal("ported in spite of an invalid code")
	}
	h.fill("自定义目标编号", "4242")
	h.settle()
	h.wants("4242（参考包中为 7），写入 monster/monster.lst")
	h.shot("compare-port")
	h.click("一键搬运到暂存区")
	h.wants("已搬运 2 个文件到暂存区，编号 4242")
	if !strings.Contains(h.text(pagesTroll), "巨魔") {
		t.Error("not staged")
	}
	h.click("查看变更打包")
	if h.a.page.Peek() != pageChanges {
		t.Errorf("page %d", h.a.page.Peek())
	}
	h.wants(pagesTroll)

	h.goTo(pageCompare)
	h.fill("搜索参考包", "丝绸")
	h.settle()
	h.click("丝绸背心")
	h.wants("将覆盖主包文件")
	h.click("一键搬运到暂存区")
	h.wants("覆盖主包中的同名文件？")
	if strings.Contains(h.text(fx.Coat), "丝绸背心") {
		t.Fatal("replaced without an answer")
	}
	h.click("覆盖并搬运")
	if !strings.Contains(h.text(fx.Coat), "丝绸背心") {
		t.Error("not replaced")
	}
}

func TestSlimmingPVF(t *testing.T) {
	h := startPages(t, false)
	h.click("体检与瘦身")
	h.click("开始体检扫描")
	h.wants("总文件数", "安全可删孤儿", "需复核文件", "受保护已跳过", "僵尸 .lst 注册项", "未引用字符串", pagesOrphan)
	h.lacks(pagesReview)
	st := &h.a.slim
	h.click("勾选 " + pagesOrphan)
	if !st.files.PeekHas(pagesOrphan) {
		t.Fatal("not chosen")
	}
	h.click("清空勾选")
	if st.files.PeekLen() != 0 {
		t.Fatal("still chosen")
	}
	h.click("全选安全孤儿")
	h.click("全选僵尸注册项")
	if !slices.Contains(st.files.PeekKeys(), pagesOrphan) || st.files.PeekHas(pagesReview) || st.regs.PeekLen() != 1 {
		t.Fatalf("chosen %v and %v", st.files.PeekKeys(), st.regs.PeekKeys())
	}
	h.shot("slim-pvf")
	h.click("需复核")
	h.wants(pagesReview)
	h.click("僵尸注册项")
	h.wants("monster/monster.lst　1 → gone.mob")
	h.click("受保护")
	h.wants("sqr/**")
	h.click("安全孤儿")

	h.click("预览清理 (Dry-Run)")
	h.wants("清理预览（未做任何改动）")
	h.click("知道了")
	if !h.p.Status().Clean {
		t.Fatal("the preview staged something")
	}
	h.click("写入暂存区")
	h.wants("把清理写入暂存区？")
	h.click("取消")
	if !h.p.Status().Clean {
		t.Fatal("staged in spite of cancelling")
	}
	h.click("写入暂存区")
	h.click("确认写入")
	if n := len(h.p.Status().Files); n != 3 {
		t.Errorf("%d files staged", n)
	}
	h.lacks(pagesOrphan)
	if st.files.PeekLen()+st.regs.PeekLen() != 0 {
		t.Error("the choice outlived the clean-up")
	}

	h.click("需复核")
	h.click(pagesReview)
	if d := h.a.browse.cur.Peek(); h.a.page.Peek() != pageBrowse || d == nil || d.path != pagesReview {
		t.Errorf("page %d shows %+v", h.a.page.Peek(), d)
	}

	h.click("体检与瘦身")
	h.wants(pagesReview)
	h.fill("额外保留前缀", "map/")
	h.click("开始体检扫描")
	h.lacks(pagesReview)
}

func TestSlimmingClient(t *testing.T) {
	h := startPages(t, true)
	h.click("体检与瘦身")
	h.click("客户端体检与瘦身 (实验性)")
	h.click("开始扫描客户端")
	h.wants("客户端 NPK / IMG", "PVF 实际引用", "白名单保留", "PVF 缺失贴图", "可裁剪贴图", "sprite/item/weapon/gone.img", pagesANI)
	h.click("可瘦身 NPK 清单")
	h.wants("没有符合条件的内容")
	h.click("缺失贴图体检")

	h.click("执行安全导出")
	out := filepath.Join(t.TempDir(), "out")
	h.dialogs.dir = out
	h.click("选择导出新目录")
	h.click("预览导出 (Dry-Run)")
	if r := h.a.slim.exported.Peek(); r == nil || !r.DryRun {
		t.Fatalf("preview %+v", r)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("the preview wrote files")
	}
	h.shot("slim-client")
	h.click("增量补丁包 (patch)")
	if h.a.slim.exported.Peek() != nil {
		t.Error("the result of the other mode is still shown")
	}
	h.click("执行安全导出")
	if r := h.a.slim.exported.Peek(); r == nil || r.DryRun || r.Images != 1 {
		t.Fatalf("export %+v", r)
	}
	revealed := ""
	h.a.reveal = func(p string) { revealed = p }
	h.click(slimRevealLabel(goos))
	if revealed != out {
		t.Errorf("revealed %q", revealed)
	}

	h.click(pagesANI)
	if d := h.a.browse.cur.Peek(); h.a.page.Peek() != pageBrowse || d == nil || d.path != pagesANI {
		t.Errorf("page %d shows %+v", h.a.page.Peek(), d)
	}
}

func TestPagesForgetOldPVF(t *testing.T) {
	h := startPages(t, true)
	h.dialogs.open = pagesRef(t)
	h.click("双包对比与搬运")
	h.click("挂载参考 PVF")
	h.click("体检与瘦身")
	h.click("开始体检扫描")
	h.click("贴图与动画")
	h.click("ANI 动画浏览")
	h.click("slash.ani")

	cfg, _ := fx.Config(t, false)
	h.dialogs.open = cfg.PVFPath
	h.click("打开 PVF")
	h.wants("没有符合条件的内容", "选择左侧的动画")
	if h.a.slim.report.Peek() != nil || h.a.diffs.result.Peek() != nil || h.a.media.aniCur.Peek() != nil {
		t.Error("something of the old PVF is left")
	}
}
