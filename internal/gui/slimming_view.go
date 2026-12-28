package gui

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/presenter"
	"pvfforge/internal/slimming"
)

const (
	slimPVF = iota
	slimClient
)

const (
	slimSafe = iota
	slimReview
	slimZombies
	slimProtected
)

const (
	slimMissing = iota
	slimPacks
)

type slimState struct {
	tab *ui.Signal[int]

	seq      int
	report   *ui.Signal[*slimming.PVFHealthReport]
	keep     *ui.Signal[string]
	keepUsed []string
	list     *ui.Signal[int]
	query    *ui.Signal[string]
	rows     *ui.Signal[[]slimRow]
	total    *ui.Signal[int]
	limit    int
	files    *ui.Set[string]
	regs     *ui.Set[slimming.LstRef]
	size     map[string]int64

	clientSeq   int
	whitelist   *ui.Signal[string]
	client      *ui.Signal[*slimming.ClientHealthReport]
	clientList  *ui.Signal[int]
	clientQuery *ui.Signal[string]
	missing     *ui.Signal[[]slimming.MissingImage]
	packs       *ui.Signal[[]slimming.ReclaimableNPK]
	clientTotal *ui.Signal[int]
	clientLimit int
	outDir      *ui.Signal[string]
	mode        *ui.Signal[int]
	exporting   *ui.Signal[bool]
	exported    *ui.Signal[*slimming.ClientExportResult]
}

type slimRow struct {
	key    string
	file   string
	text   string
	note   string
	size   int64
	zombie bool
	reg    slimming.LstRef
	locked bool
}

func (st *slimState) init() {
	st.tab = ui.NewSignal(slimPVF)
	st.report, st.keep, st.list = ui.NewSignal[*slimming.PVFHealthReport](nil), ui.NewSignal(""), ui.NewSignal(slimSafe)
	st.query, st.rows = ui.NewSignal(""), ui.NewSignalFunc[[]slimRow](nil, nil)
	st.total, st.limit = ui.NewSignal(0), pageRows
	st.files, st.regs = ui.NewSet[string](), ui.NewSet[slimming.LstRef]()
	st.whitelist, st.client = ui.NewSignal(""), ui.NewSignal[*slimming.ClientHealthReport](nil)
	st.clientList, st.clientQuery = ui.NewSignal(slimMissing), ui.NewSignal("")
	st.missing, st.packs = ui.NewSignalFunc[[]slimming.MissingImage](nil, nil), ui.NewSignalFunc[[]slimming.ReclaimableNPK](nil, nil)
	st.clientTotal, st.clientLimit = ui.NewSignal(0), pageRows
	st.outDir, st.mode = ui.NewSignal(""), ui.NewSignal(0)
	st.exporting, st.exported = ui.NewSignal(false), ui.NewSignal[*slimming.ClientExportResult](nil)
}

func (st *slimState) reset() {
	st.seq++
	st.setReport(nil)
	st.resetClient()
}

func (st *slimState) setReport(r *slimming.PVFHealthReport) {
	st.report.Set(r)
	st.files.Clear()
	st.regs.Clear()
	st.size = map[string]int64{}
	if r != nil {
		for _, o := range r.Orphans {
			st.size[o.Path] = o.Packed
		}
	}
	st.filter()
}

func (st *slimState) resetClient() {
	st.clientSeq++
	st.client.Set(nil)
	st.exported.Set(nil)
	st.filterClient()
}

func (st *slimState) filter() {
	r := st.report.Peek()
	if r == nil {
		st.rows.Set(nil)
		st.total.Set(0)
		return
	}
	terms := strings.Fields(strings.ToLower(st.query.Peek()))
	var rows []slimRow
	total := 0
	add := func(row slimRow) {
		text := strings.ToLower(row.text + "\n" + row.note)
		for _, t := range terms {
			if !strings.Contains(text, t) {
				return
			}
		}
		if total++; len(rows) < st.limit {
			row.key = fmt.Sprintf("%s#%d", row.key, total)
			rows = append(rows, row)
		}
	}
	switch list := st.list.Peek(); list {
	case slimZombies:
		for _, z := range r.ZombieLstEntries {
			reason := presenter.SlimLockReason(z)
			add(slimRow{
				key: fmt.Sprintf("%s:%d", z.LstPath, z.Code), file: z.LstPath, text: fmt.Sprintf("%s　%d → %s", z.LstPath, z.Code, z.RelPath),
				note: cmp.Or(reason, "登记的文件不存在"), size: -1, zombie: true, reg: slimming.LstRef{LstPath: z.LstPath, Code: z.Code}, locked: reason != "",
			})
		}
	case slimProtected:
		for _, p := range presenter.SlimProtectedRules(st.keepUsed) {
			add(slimRow{key: p.Scope, text: p.Scope, note: p.Reason, size: -1, locked: true})
		}
	default:
		tier, note := slimming.TierSafe, "未注册，游戏无法加载"
		if list == slimReview {
			tier, note = slimming.TierReview, "没有发现引用，可能由程序拼接路径加载"
		}
		for _, o := range r.Orphans {
			if o.Tier == tier {
				add(slimRow{key: o.Path, file: o.Path, text: o.Path, note: note, size: o.Packed})
			}
		}
	}
	st.rows.Set(rows)
	st.total.Set(total)
}

func (a *App) slimScanPVF() {
	st := &a.slim
	st.seq++
	seq := st.seq
	keep := presenter.SlimParsePrefixes(st.keep.Peek())
	a.scan("正在体检 PVF", func() func() {
		r, err := a.p.SlimAnalyzePVF(keep)
		return func() {
			if seq != st.seq {
				return
			}
			if err != nil {
				a.fail("体检失败", err)
				return
			}
			st.keepUsed, st.limit = keep, pageRows
			st.setReport(r)
		}
	})
}

func (st *slimState) slimPickSafe() {
	if r := st.report.Peek(); r != nil {
		pick := st.files.PeekKeys()
		for _, o := range r.Orphans {
			if o.Tier == slimming.TierSafe && !st.files.PeekHas(o.Path) {
				pick = append(pick, o.Path)
			}
		}
		st.files.Replace(pick...)
	}
}

func (st *slimState) slimPickZombies() {
	if r := st.report.Peek(); r != nil {
		var pick []slimming.LstRef
		for _, z := range r.ZombieLstEntries {
			if z.Locked == "" {
				pick = append(pick, slimming.LstRef{LstPath: z.LstPath, Code: z.Code})
			}
		}
		st.regs.Replace(pick...)
	}
}

func (st *slimState) slimRequest(dry bool) slimming.PVFSlimRequest {
	return slimming.PVFSlimRequest{
		Orphans: st.files.PeekKeys(), Zombies: st.regs.PeekKeys(), DryRun: dry,
		ExtraKeepPrefixes: append(presenter.SlimParsePrefixes(st.keep.Peek()), st.keepUsed...),
	}
}

func slimSummary(r *slimming.PVFSlimResult) string {
	text := fmt.Sprintf("删除 %s 个文件，移除 %s 条僵尸注册项，预计节省 %s。",
		thousands(len(r.Deleted)), thousands(len(r.ZombiesRemoved)), mediaBytes(r.ReclaimedBytes))
	if len(r.Skipped) > 0 {
		text += fmt.Sprintf("\n\n跳过 %d 项（已被引用或已不存在）：", len(r.Skipped))
		for i, sk := range r.Skipped {
			if i == 5 {
				text += "\n…"
				break
			}
			text += "\n· " + sk.Path
		}
	}
	return text
}

func (a *App) slimPreviewPVF() {
	req, seq := a.slim.slimRequest(true), a.slim.seq
	started := a.scan("正在核对清理内容", func() func() {
		r, err := a.p.SlimApplyPVF(req)
		return func() {
			switch {
			case seq != a.slim.seq:
			case err != nil:
				a.fail("无法清理", err)
			default:
				a.ask.Set(&question{title: "清理预览（未做任何改动）", detail: slimSummary(r) + "\n" + listPaths(r.Deleted, 8), yes: "知道了"})
			}
		}
	})
	if !started {
		a.busyScanning()
	}
}

func (a *App) slimApplyPVF() {
	st := &a.slim
	req := st.slimRequest(false)
	a.ask.Set(&question{
		title: "把清理写入暂存区？",
		detail: fmt.Sprintf("将暂存删除 %s 个文件和 %s 条僵尸注册项。写入前会按当前内容再核对一次，已被引用的文件会跳过。\n\n原 PVF 不会改动，可以在“变更打包”中检查和撤销。",
			thousands(len(req.Orphans)), thousands(len(req.Zombies))),
		yes: "确认写入", no: "取消", danger: true,
		do: func() {
			var res *slimming.PVFSlimResult
			a.change("清理没有全部完成", func() (err error) {
				res, err = a.p.SlimApplyPVF(req)
				return err
			}, func() {
				title := fmt.Sprintf("已暂存删除 %s 个文件、%s 条注册项，节省 %s",
					thousands(len(res.Deleted)), thousands(len(res.ZombiesRemoved)), mediaBytes(res.ReclaimedBytes))
				a.c.ToastAction(title, "查看变更打包", func() { a.page.Set(pageChanges) })
				a.slimScanPVF()
			})
		},
	})
}

func (st *slimState) filterClient() {
	r := st.client.Peek()
	var missing []slimming.MissingImage
	var packs []slimming.ReclaimableNPK
	total := 0
	if r != nil {
		terms := strings.Fields(strings.ToLower(st.clientQuery.Peek()))
		matches := func(texts ...string) bool {
			text := strings.ToLower(strings.Join(texts, "\n"))
			for _, t := range terms {
				if !strings.Contains(text, t) {
					return false
				}
			}
			return true
		}
		if st.clientList.Peek() == slimMissing {
			for _, m := range r.MissingImages {
				if matches(append([]string{m.Path}, m.Samples...)...) {
					if total++; len(missing) < st.clientLimit {
						missing = append(missing, m)
					}
				}
			}
		} else {
			for _, n := range r.ReclaimableNPKs {
				if matches(n.NPK) {
					if total++; len(packs) < st.clientLimit {
						packs = append(packs, n)
					}
				}
			}
		}
	}
	st.missing.Set(missing)
	st.packs.Set(packs)
	st.clientTotal.Set(total)
}

func (a *App) slimScanClient() {
	st := &a.slim
	st.clientSeq++
	seq := st.clientSeq
	list := st.whitelist.Peek()
	a.scan("正在扫描客户端贴图", func() func() {
		r, err := a.p.SlimAnalyzeClient(list)
		return func() {
			if seq != st.clientSeq {
				return
			}
			if err != nil {
				a.fail("客户端扫描失败", err)
				return
			}
			st.clientLimit = pageRows
			st.exported.Set(nil)
			st.client.Set(r)
			st.filterClient()
		}
	})
}

func (a *App) slimChooseWhitelist() {
	a.pick(func() (string, error) {
		return a.dialogs.OpenFile("选择白名单（每行一个 IMG 路径）", "文本文件", "txt")
	}, func(file string) {
		a.slim.whitelist.Set(file)
		a.slim.resetClient()
	})
}

func (a *App) slimChooseOutDir() {
	a.pick(func() (string, error) {
		return a.dialogs.OpenDir("选择导出新目录（不能是客户端目录）")
	}, func(dir string) {
		a.slim.outDir.Set(dir)
		a.slim.exported.Set(nil)
	})
}

func (a *App) slimExport(dry bool) {
	st := &a.slim
	report, dir := st.client.Peek(), st.outDir.Peek()
	switch {
	case st.exporting.Peek():
		return
	case report == nil:
		a.fail("无法导出", errors.New("请先扫描客户端"))
		return
	case dir == "":
		a.fail("无法导出", errors.New("请先选择导出目录"))
		return
	}
	mode := slimming.ExportSlim
	if st.mode.Peek() == 1 {
		mode = slimming.ExportPatch
	}
	seq := st.clientSeq
	st.exporting.Set(true)
	st.exported.Set(nil)
	a.bg(func() func() {

		ok := false
		defer func() {
			if !ok {
				a.c.Post(func() { st.exporting.Set(false) })
			}
		}()
		r, err := a.p.SlimExportClient(report, mode, dir, dry)
		ok = true
		return func() {
			st.exporting.Set(false)
			if err != nil {
				if !dry {
					err = fmt.Errorf("%w\n客户端原文件没有改动；导出目录中可能留有已写出的文件。", err)
				}
				a.fail("导出失败", err)
				return
			}
			if seq == st.clientSeq {
				st.exported.Set(r)
			}
			if !dry {
				a.c.Toast("客户端导出完成")
			}
		}
	})
}

func slimExportSummary(r *slimming.ClientExportResult) string {
	verb := "已写出"
	if r.DryRun {
		verb = "预览：将写出"
	}
	text := fmt.Sprintf("%s %s 个 NPK、%s 张贴图，共 %s", verb, thousands(r.Files), thousands(r.Images), mediaBytes(r.OutputBytes))
	if r.Mode == slimming.ExportSlim {
		text += fmt.Sprintf("，比原客户端节省 %s（原样复制 %d，重打包 %d，整包去除 %d）",
			mediaBytes(r.SavedBytes), r.CopiedNPKs, r.RepackedNPKs, r.DroppedNPKs)
	}
	if n := len(r.Warnings); n > 0 {
		text += fmt.Sprintf("；%d 条提示", n)
	}
	return text
}

func slimRevealLabel(goos string) string {
	switch goos {
	case "darwin":
		return "在访达中打开"
	case "windows":
		return "在资源管理器中打开"
	}
	return "在文件管理器中打开"
}

func (a *App) slimmingView() {
	st := &a.slim
	ui.Show(func() bool { return a.info.Get().FileCount > 0 }, func() {
		ui.Row().Style(stToolbar).Children(func() {
			ui.Segmented(st.tab, "PVF 自身体检与瘦身", "客户端体检与瘦身 (实验性)").Label("体检对象")
			ui.Text(func() string {
				if st.tab.Get() == slimClient {
					return "实验性功能：仅覆盖 ImagePacks2 贴图（不含音效），始终导出到新目录不改原客户端，请进游戏实测后再替换"
				}
				return "找出没有引用的文件和失效的注册项，清理只写入暂存区"
			}).Style(s.Grow(1), stOneLine, stSmall)
		})
		ui.DynamicOn(st.tab.Get, func(tab int) {
			ui.Column().Style(stGrow).Children(func() {
				if tab == slimClient {
					a.slimClientPage()
				} else {
					a.slimPVFPage()
				}
			})
		})
	}, func() {
		emptyState("还没有打开 PVF", "打开 PVF 后，可以检查无引用文件、失效注册项和缺失的客户端贴图。", func() {
			ui.PrimaryButton("选择 Script.pvf").OnClick(a.choosePVF)
		})
	})
}

func (a *App) slimPVFPage() {
	st := &a.slim
	scanning := func() bool { return a.scanning.Get() != "" }
	nothing := func() bool { return st.files.Len()+st.regs.Len() == 0 || scanning() || a.saving.Get() }
	ui.Row().Style(stToolbar, s.Wrap(true)).Children(func() {
		ui.PrimaryButton("开始体检扫描").OnClick(a.slimScanPVF).Disabled(scanning)
		ui.TextInput(st.keep).Placeholder("额外保留的目录前缀，逗号分隔").OnSubmit(a.slimScanPVF).
			Label("额外保留前缀").Style(s.Grow(1), s.MinWidth(200), s.MaxWidth(360))
		ui.Spacer()
		none := func() bool { return st.report.Get() == nil }
		ui.Button("全选安全孤儿").OnClick(st.slimPickSafe).Disabled(none)
		ui.Button("全选僵尸注册项").OnClick(st.slimPickZombies).Disabled(none)
		ui.Button("清空勾选").OnClick(func() { st.files.Clear(); st.regs.Clear() }).
			Disabled(func() bool { return st.files.Len()+st.regs.Len() == 0 })
		ui.Button("预览清理 (Dry-Run)").OnClick(a.slimPreviewPVF).Disabled(nothing)
		ui.Button("写入暂存区").Style(s.TextColor(s.Palette.Danger)).OnClick(a.slimApplyPVF).Disabled(nothing)
	})
	ui.DynamicOn(st.report.Get, func(r *slimming.PVFHealthReport) {
		if r == nil {
			ui.Show(scanning, slimWaiting, func() {
				emptyState("检查 PVF 的健康状况", "扫描全部脚本，列出没有任何引用的文件、指向不存在文件的注册项和未引用的字符串。扫描本身不做任何改动。", nil)
			})
			return
		}
		slimCards(func() {
			slimCard("总文件数", thousands(r.TotalFiles), mediaBytes(r.TotalBytes), s.Palette.Text)
			slimCard("安全可删孤儿", thousands(r.SafeCount), mediaBytes(r.SafeBytes), s.Palette.Success)
			slimCard("需复核文件", thousands(r.ReviewCount), mediaBytes(r.ReviewBytes), s.Palette.Warning)
			slimCard("受保护已跳过", thousands(r.ProtectedSkippedCount), "由保护规则保留", s.Palette.Text)
			slimCard("僵尸 .lst 注册项", thousands(len(r.ZombieLstEntries)), "登记的文件不存在", s.Palette.Warning)
			slimCard("未引用字符串", thousands(r.UnusedStringCount), mediaBytes(r.UnusedStringBytes)+"，仅供参考", s.Palette.Text)
		})
		a.slimPVFList()
	})
}

func (a *App) slimPVFList() {
	st := &a.slim
	refresh := func() { st.limit = pageRows; st.filter() }
	a.afterTyping(st.query, refresh)
	ui.Watch(st.list.Get, func(int, int) { refresh() })
	ui.Row().Style(stToolbar).Children(func() {
		ui.Segmented(st.list, "安全孤儿", "需复核", "僵尸注册项", "受保护").Label("体检结果")
		ui.SearchField(st.query).Placeholder("筛选路径").Label("筛选体检结果").Style(s.Width(240), s.MinWidth(120))
		ui.Text(func() string {
			var size int64
			files := st.files.Keys()
			for _, f := range files {
				size += st.size[f]
			}
			if n := st.regs.Len(); len(files)+n > 0 {
				return fmt.Sprintf("已勾选 %s 个文件（%s）、%s 条注册项", thousands(len(files)), mediaBytes(size), thousands(n))
			}
			switch st.list.Get() {
			case slimReview:
				return "请逐个确认：点击路径可打开文件检查"
			case slimProtected:
				return "这些范围内未发现引用的文件不会列为可删"
			}
			return "尚未勾选"
		}).Style(s.Grow(1), stOneLine, stMuted, s.TextAlign(s.End))
	})
	ui.Table(st.rows, func(r slimRow) string { return r.key }, []ui.TableColumn{
		{Title: "勾选", Width: 52, Fixed: true}, {Title: "内容", MinWidth: 320}, {Title: "说明", Width: 300}, {Title: "占用", Width: 88, Align: s.End},
	}, func(r slimRow, col int) {
		switch col {
		case 0:
			if !r.locked {
				st.slimPick(r)
			}
		case 1:
			if r.file == "" {
				ui.Text(r.text).Style(stOneLine)
			} else {
				slimLink(r.text, func() { a.jumpToBrowsePath(r.file) })
			}
		case 2:
			ui.Text(r.note).Style(stOneLine, stSmall).Tooltip(r.note)
		case 3:
			if r.size >= 0 {
				ui.Text(mediaBytes(r.size)).Style(stSmall, s.NoWrap(true))
			}
		}
	}).RowHeight(28).RowLabel(func(r slimRow) string { return r.text + "，" + r.note }).Label("体检结果列表").Style(stGrow)
	mediaFooter("项", func() int { return len(st.rows.Get()) }, st.total.Get, nil, func() { st.limit *= 4; st.filter() })
}

func (st *slimState) slimPick(r slimRow) {
	chosen := func() bool {
		if r.zombie {
			return st.regs.Has(r.reg)
		}
		return st.files.Has(r.file)
	}
	on := ui.NewSignal(false)
	ui.Watch(chosen, func(v, _ bool) { on.Set(v) })
	ui.Checkbox(on, "").Label("勾选 " + r.text).OnChange(func() {
		if r.zombie {
			st.regs.Set(r.reg, on.Peek())
		} else {
			st.files.Set(r.file, on.Peek())
		}
	})
}

func slimLink(text string, open func()) {
	ui.ButtonBase().Label(text).OnClick(open).Tooltip("在浏览编辑页打开："+text).
		Style(s.MinWidth(0), s.MaxWidth(s.Fill), s.Radius(4), s.Justify(s.Start), s.Hover(s.Background(s.Palette.SurfaceHover))).
		Children(func() { ui.Text(text).Style(stOneLine, s.TextColor(colLink)) })
}

func slimWaiting() {
	ui.Column().Style(stGrow, s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		ui.Spinner()
		ui.Text("正在扫描，通常需要几秒…").Style(stMuted)
	})
}

func slimCards(cards func()) {
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Padding(12), s.Align(s.Stretch)).Children(cards)
}

func slimCard(title, value, note string, c s.Color) {
	ui.Column().Style(s.Grow(1), s.Width(0), s.MinWidth(0), s.Gap(3), s.Padding(10, 12), s.Radius(8), s.Background(colBar),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Text(title).Style(stSmall, stOneLine).Tooltip(title)
		ui.Text(value).Style(s.FontSize(19), s.FontWeight(s.Bold), s.TextColor(c), stOneLine).Tooltip(value)
		ui.Text(note).Style(stSmall, stOneLine).Tooltip(note)
	})
}

func (a *App) slimClientPage() {
	ui.Show(func() bool { return a.info.Get().ClientLoaded }, a.slimClientBody, func() {
		emptyState("还没有客户端贴图目录", "选择客户端目录或其中的 ImagePacks2 后，可以检查 PVF 引用但客户端缺失的贴图，并导出精简客户端。原客户端只读。", func() {
			ui.PrimaryButton("选择客户端 ImagePacks2 目录").OnClick(a.chooseClient)
		})
	})
}

func (a *App) slimClientBody() {
	st := &a.slim
	scanning := func() bool { return a.scanning.Get() != "" }
	ui.Row().Style(stToolbar).Children(func() {
		ui.PrimaryButton("开始扫描客户端").OnClick(a.slimScanClient).Disabled(scanning).Style(s.NoShrink(true))
		ui.Button("选择白名单").Tooltip("例如 通用台服客户端的img.txt：每行一个客户端自身需要、不能删除的 IMG 路径").
			OnClick(a.slimChooseWhitelist).Disabled(scanning).Style(s.NoShrink(true))
		ui.Text(func() string {
			if f := st.whitelist.Get(); f != "" {
				return "白名单：" + f
			}
			return "未选择白名单：按内置目录保留界面、地图、物品等贴图，建议选择 通用台服客户端的img.txt 以更精确地保护"
		}).Style(s.Grow(1), stOneLine, stSmall).Tooltip(st.whitelist.Get)
		ui.Show(func() bool { return st.whitelist.Get() != "" }, func() {
			ui.Button("改用内置规则").Disabled(scanning).Style(s.NoShrink(true)).OnClick(func() { st.whitelist.Set(""); st.resetClient() })
		})
	})
	ui.DynamicOn(st.client.Get, func(r *slimming.ClientHealthReport) {
		if r == nil {
			ui.Show(scanning, slimWaiting, func() {
				emptyState("核对客户端贴图", "统计 PVF 实际引用的贴图，找出客户端缺失的和可以裁剪的。扫描本身不做任何改动。", nil)
			})
			return
		}
		missing := 0
		for _, m := range r.MissingImages {
			if !m.Template {
				missing++
			}
		}
		color := s.Palette.Success
		if missing > 0 {
			color = s.Palette.Danger
		}
		slimCards(func() {
			slimCard("客户端 NPK / IMG", thousands(r.TotalClientNPKs)+" / "+thousands(r.TotalClientIMGs), mediaBytes(r.TotalClientBytes), s.Palette.Text)
			slimCard("PVF 实际引用", thousands(r.ReferencedCount), fmt.Sprintf("PVF 中 %s 个路径", thousands(r.PVFImageRefs)), s.Palette.Text)
			slimCard("白名单保留", thousands(r.WhitelistedCount), fmt.Sprintf("%s 条规则", thousands(r.WhitelistEntries)), s.Palette.Text)
			slimCard("PVF 缺失贴图", thousands(missing), fmt.Sprintf("另有 %d 个模板无匹配", len(r.MissingImages)-missing), color)
			slimCard("可裁剪贴图", thousands(len(r.ReclaimableImages)), "可节省 "+mediaBytes(r.ReclaimableBytes), s.Palette.Success)
		})
		a.slimClientList()
		a.slimExportBar()
	})
}

func (a *App) slimClientList() {
	st := &a.slim
	refresh := func() { st.clientLimit = pageRows; st.filterClient() }
	a.afterTyping(st.clientQuery, refresh)
	ui.Watch(st.clientList.Get, func(int, int) { refresh() })
	ui.Row().Style(stToolbar).Children(func() {
		ui.Segmented(st.clientList, "缺失贴图体检", "可瘦身 NPK 清单").Label("客户端体检结果")
		ui.SearchField(st.clientQuery).Placeholder("筛选贴图、NPK 或引用文件").Label("筛选客户端结果").Style(s.Width(260), s.MinWidth(120))
		ui.Text(func() string {
			if st.clientList.Get() == slimMissing {
				return "点击引用源可在浏览编辑页打开；“模板”由游戏填入编号，没有匹配通常无妨"
			}
			return "按可节省体积从大到小排列"
		}).Style(s.Grow(1), stOneLine, stSmall, s.TextAlign(s.End))
	})
	ui.DynamicOn(st.clientList.Get, func(list int) {
		if list == slimMissing {
			ui.Table(st.missing, func(m slimming.MissingImage) string { return m.Path }, []ui.TableColumn{
				{Title: "缺失 IMG 路径", MinWidth: 280}, {Title: "引用次数", Width: 84, Align: s.End}, {Title: "引用源 PVF 文件", MinWidth: 280},
			}, func(m slimming.MissingImage, col int) {
				open := func() {
					if len(m.Samples) > 0 {
						a.jumpToBrowsePath(m.Samples[0])
					}
				}
				switch col {
				case 0:
					if m.Template {
						tag("模板", s.Hex("#949CAF"))
					}
					slimLink(m.Path, open)
				case 1:
					ui.Text(thousands(m.RefCount)).Style(stSmall)
				case 2:
					if len(m.Samples) > 0 {
						slimLink(m.Samples[0], open)
						if m.RefCount > 1 {
							ui.Text(fmt.Sprintf("等 %s 个", thousands(m.RefCount))).Style(stSmall, s.NoShrink(true)).Tooltip(strings.Join(m.Samples, "\n"))
						}
					}
				}
			}).RowHeight(28).RowLabel(func(m slimming.MissingImage) string { return fmt.Sprintf("%s，引用 %d 次", m.Path, m.RefCount) }).Label("缺失贴图").Style(stGrow)
			return
		}
		ui.Table(st.packs, func(n slimming.ReclaimableNPK) string { return n.NPK }, []ui.TableColumn{
			{Title: "NPK 文件", MinWidth: 260}, {Title: "总 IMG", Width: 90, Align: s.End}, {Title: "保留", Width: 90, Align: s.End},
			{Title: "可删", Width: 90, Align: s.End}, {Title: "节省体积", Width: 110, Align: s.End},
		}, func(n slimming.ReclaimableNPK, col int) {
			switch col {
			case 0:
				ui.Text(n.NPK).Style(stOneLine).Tooltip(n.NPK)
				if n.Drop {
					tag("整包可去除", s.Hex("#58C08A"))
				}
			case 1, 2, 3:
				ui.Text(thousands([]int{n.TotalIMGs, n.KeptIMGs, n.RemovableIMGs}[col-1])).Style(stSmall)
			case 4:
				ui.Text(mediaBytes(n.ReclaimableBytes)).Style(s.NoWrap(true))
			}
		}).RowHeight(28).RowLabel(func(n slimming.ReclaimableNPK) string { return n.NPK }).Label("可瘦身 NPK").Style(stGrow)
	})
	mediaFooter("项", func() int { return len(st.missing.Get()) + len(st.packs.Get()) }, st.clientTotal.Get, nil,
		func() { st.clientLimit *= 4; st.filterClient() })
}

func (a *App) slimExportBar() {
	st := &a.slim
	cannot := func() bool { return st.exporting.Get() || st.outDir.Get() == "" }
	ui.Watch(st.mode.Get, func(mode, prev int) {
		if mode != prev {
			st.exported.Set(nil)
		}
	})
	ui.Column().Label("安全导出").Style(s.Width(s.Fill), s.NoShrink(true), s.Background(colBar), s.Padding(10, 12), s.Gap(8),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Segmented(st.mode, "精简客户端包 (slim)", "增量补丁包 (patch)").Label("导出方式").Disabled(st.exporting)
			ui.Button("选择导出新目录").OnClick(a.slimChooseOutDir).Disabled(st.exporting).Style(s.NoShrink(true))
			ui.Text(func() string { return cmp.Or(st.outDir.Get(), "未选择导出目录（不会覆盖原客户端）") }).
				Style(s.Grow(1), stOneLine, stSmall).Tooltip(st.outDir.Get)
			ui.Show(st.exporting, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
			ui.Button("预览导出 (Dry-Run)").OnClick(func() { a.slimExport(true) }).Disabled(cannot).Style(s.NoShrink(true))
			ui.PrimaryButton("执行安全导出").OnClick(func() { a.slimExport(false) }).Disabled(cannot).Style(s.NoShrink(true))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.MinHeight(24)).Children(func() {
			ui.Text(func() string {
				if r := st.exported.Get(); r != nil {
					return slimExportSummary(r)
				}
				if st.exporting.Get() {
					return "正在处理…导出大客户端可能需要几分钟，期间可以继续使用其他页面。"
				}
				if st.mode.Get() == 1 {
					return "把 PVF 引用的贴图打成新的补丁 NPK。"
				}
				return "复制完整客户端贴图包，去掉可裁剪的贴图；目录中不能已有 NPK 文件。"
			}).Style(s.Grow(1), stOneLine, stMuted).Tooltip(func() string {
				if r := st.exported.Get(); r != nil {
					return strings.Join(r.Warnings, "\n")
				}
				return ""
			})
			ui.Show(func() bool { r := st.exported.Get(); return r != nil && !r.DryRun }, func() {
				ui.Button(slimRevealLabel(goos)).Style(s.NoShrink(true)).OnClick(func() {
					if r := st.exported.Peek(); r != nil {
						a.reveal(filepath.Clean(r.OutputDir))
					}
				})
			})
		})
	})
}
