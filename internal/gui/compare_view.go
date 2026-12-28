package gui

import (
	"cmp"
	"fmt"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/presenter"
	"pvfforge/internal/workspace"
)

const (
	compareFiles = iota
	comparePort
)

const compareDiffBytes = 2 << 20

var compareKinds = []string{"", presenter.CompareAddedInRef, presenter.CompareModified, presenter.CompareOnlyInPrimary}

func compareKindName(status string) string {
	switch status {
	case presenter.CompareAddedInRef:
		return "仅参考包新增"
	case presenter.CompareModified:
		return "内容不同"
	case presenter.CompareOnlyInPrimary:
		return "仅主包存在"
	}
	return "全部"
}

type compareState struct {
	tab   *ui.Signal[int]
	width *ui.Signal[float32]
	seq   int

	result  *ui.Signal[*presenter.CompareResult]
	query   *ui.Signal[string]
	kind    *ui.Signal[string]
	rows    *ui.Signal[[]index.ArchiveDiffEntry]
	total   *ui.Signal[int]
	limit   int
	sel     *ui.Signal[string]
	fileSeq int
	file    *ui.Signal[*compareDoc]
	layout  *ui.Signal[int]

	refQuery *ui.Signal[string]
	refCat   *ui.Signal[string]
	refRows  *ui.Signal[[]itemRow]
	refTotal *ui.Signal[int]
	refLimit int
	refSeq   int
	refBusy  *ui.Signal[bool]
	refSel   *ui.Signal[string]
	planSeq  int
	plan     *ui.Signal[*presenter.ComparePortPlan]
	planErr  *ui.Signal[string]
	planBusy *ui.Signal[bool]
	code     *ui.Signal[string]
}

type compareDoc struct {
	*presenter.CompareFile
	diff *editor.DiffState
	note string
}

func (c *compareState) init() {
	c.tab, c.width = ui.NewSignal(compareFiles), ui.NewSignal[float32](520)
	c.result = ui.NewSignal[*presenter.CompareResult](nil)
	c.query, c.kind = ui.NewSignal(""), ui.NewSignal("")
	c.rows, c.total, c.limit = ui.NewSignalFunc[[]index.ArchiveDiffEntry](nil, nil), ui.NewSignal(0), pageRows
	c.sel, c.file, c.layout = ui.NewSignal(""), ui.NewSignal[*compareDoc](nil), ui.NewSignal(0)
	c.refQuery, c.refCat = ui.NewSignal(""), ui.NewSignal("")
	c.refRows, c.refTotal, c.refLimit = ui.NewSignalFunc[[]itemRow](nil, nil), ui.NewSignal(0), pageRows
	c.refBusy, c.refSel = ui.NewSignal(false), ui.NewSignal("")
	c.plan, c.planErr, c.planBusy = ui.NewSignal[*presenter.ComparePortPlan](nil), ui.NewSignal(""), ui.NewSignal(false)
	c.code = ui.NewSignal("")
}

func (c *compareState) reset() {
	c.resetFiles()
	c.refSeq++
	c.planSeq++
	c.refRows.Set(nil)
	c.refTotal.Set(0)
	c.refBusy.Set(false)
	c.refSel.Set("")
	c.plan.Set(nil)
	c.planErr.Set("")
	c.planBusy.Set(false)
	c.code.Set("")
}

func (c *compareState) resetFiles() {
	c.seq++
	c.fileSeq++
	c.result.Set(nil)
	c.rows.Set(nil)
	c.total.Set(0)
	c.sel.Set("")
	c.file.Set(nil)
}

func (a *App) compareReady() bool {
	in := a.info.Get()
	return in.FileCount > 0 && in.RefPVFPath != ""
}

func (a *App) compareLoad() {
	c := &a.diffs
	if in := a.info.Peek(); in.FileCount == 0 || in.RefPVFPath == "" {
		return
	}
	switch c.tab.Peek() {
	case compareFiles:
		if c.result.Peek() == nil {
			a.compareRun()
		}
	case comparePort:
		if len(c.refRows.Peek()) == 0 && !c.refBusy.Peek() {
			a.compareSearch()
		}
	}
}

func (a *App) compareRun() {
	c := &a.diffs
	seq := c.seq
	a.scan("正在对比两份 PVF", func() func() {
		res, err := a.p.CompareWithRef()
		return func() {
			if seq != c.seq {
				a.loadPage()
				return
			}
			if err != nil {
				a.fail("无法对比", err)
				return
			}
			c.result.Set(res)
			a.compareFilter()
			if file := c.sel.Peek(); file != "" {
				a.compareOpen(file)
			}
		}
	})
}

func (a *App) compareFilter() {
	c := &a.diffs
	if res := c.result.Peek(); res != nil {
		rows, total := res.Filter(c.query.Peek(), c.kind.Peek(), c.limit)
		c.rows.Set(rows)
		c.total.Set(total)
	}
}

func (a *App) compareOpen(file string) {
	c := &a.diffs
	c.fileSeq++
	seq := c.fileSeq
	if file == "" {
		return
	}
	a.bg(func() func() {
		f, err := a.p.CompareTexts(file)
		return func() {
			if seq != c.fileSeq {
				return
			}
			if err != nil {
				c.file.Set(nil)
				a.fail("无法比较文件", err)
				return
			}
			c.file.Set(a.newCompareDoc(f))
		}
	})
}

func (a *App) newCompareDoc(f *presenter.CompareFile) *compareDoc {
	d := &compareDoc{CompareFile: f}
	switch problem := cmp.Or(f.PrimaryErr, f.RefErr); {
	case problem != "":
		d.note = "无法以文本比较：" + problem
		return d
	case len(f.Primary) > compareDiffBytes || len(f.Ref) > compareDiffBytes:
		d.note = fmt.Sprintf("文件过大（主包 %s，参考包 %s 文本），不逐行比较。可以打开主包文件查看，或用“跨端搜物与一键搬运”按物品搬运。",
			mediaBytes(int64(len(f.Primary))), mediaBytes(int64(len(f.Ref))))
		return d
	case !f.InPrimary:
		d.note = "主包中没有这个文件"
	case !f.InRef:
		d.note = "参考包中没有这个文件"
	case f.Primary == f.Ref:
		d.note = "两边显示的文本相同，差异在文本以外的数据中"
	}
	before, after := editor.NewBuffer(f.Primary), editor.NewBuffer(f.Ref)
	before.SetLanguage(languageFor(f.Path, f.IsScript))
	after.SetLanguage(languageFor(f.Path, f.IsScript))
	d.diff = &editor.DiffState{Old: before, New: after, Theme: a.codeTheme, Font: codeFont(goos)}
	return d
}

func (a *App) compareSearch() {
	c := &a.diffs
	if in := a.info.Peek(); in.FileCount == 0 || in.RefPVFPath == "" {
		return
	}
	q := index.SearchQuery{Query: strings.TrimSpace(c.refQuery.Peek()), Category: domain.Category(c.refCat.Peek()), Limit: c.refLimit}
	c.refSeq++
	seq := c.refSeq
	c.refBusy.Set(true)
	a.bg(func() func() {
		res, err := a.p.CompareSearchRef(q)
		rows := make([]itemRow, len(res.Items))
		seen := map[string]int{}
		for i, it := range res.Items {
			rows[i] = itemRow{it, it.Path}
			if n := seen[it.Path]; n > 0 {
				rows[i].key += rowKeySep + strconv.Itoa(n)
			}
			seen[it.Path]++
		}
		return func() {
			if seq != c.refSeq {
				return
			}
			c.refBusy.Set(false)
			if err != nil {
				a.fail("参考包搜索失败", err)
				return
			}
			c.refRows.Set(rows)
			c.refTotal.Set(res.Total)
		}
	})
}

func (c *compareState) compareCode() (*int32, error) {
	text := strings.TrimSpace(c.code.Peek())
	if text == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(text, 10, 32)
	if err != nil || n < 0 {
		return nil, fmt.Errorf("目标编号 %q 不是有效的非负整数", text)
	}
	code := int32(n)
	return &code, nil
}

func (a *App) comparePlan() {
	c := &a.diffs
	c.planSeq++
	seq := c.planSeq
	file := rowPath(c.refSel.Peek())
	if file == "" {
		c.plan.Set(nil)
		return
	}
	code, codeErr := c.compareCode()
	c.planBusy.Set(true)
	a.bg(func() func() {
		plan, err := a.p.ComparePlanPort(file, code)
		return func() {
			if seq != c.planSeq {
				return
			}
			c.planBusy.Set(false)
			c.planErr.Set("")
			if err != nil {
				c.plan.Set(nil)
				c.planErr.Set("无法生成搬运计划：" + err.Error())
				return
			}
			if codeErr != nil {
				plan.CodeErr = codeErr.Error()
			}
			c.plan.Set(plan)
		}
	})
}

func (a *App) comparePortNow(plan *presenter.ComparePortPlan) {
	c := &a.diffs
	code, err := c.compareCode()
	if err != nil {
		a.fail("无法搬运", err)
		return
	}
	run := func() {
		var res *workspace.PortResult
		a.change("搬运失败", func() (err error) {
			res, err = a.p.ComparePort(plan.TargetPath, code)
			return err
		}, func() {
			c.resetFiles()
			a.comparePlan()
			title := fmt.Sprintf("已搬运 %d 个文件到暂存区", len(res.Copied))
			if res.LstPath != "" {
				title += fmt.Sprintf("，编号 %d", res.Code)
			}
			a.c.ToastAction(title, "查看变更打包", func() {
				a.page.Set(pageChanges)
				a.changes.sel.Set(res.TargetPath)
			})
		})
	}
	if !plan.Replaces {
		run()
		return
	}
	a.ask.Set(&question{
		title: "覆盖主包中的同名文件？", detail: plan.TargetPath + "\n\n主包中已有这个文件，搬运会用参考包的版本替换它的内容。改动只进入暂存区，可以在“变更打包”中撤销。",
		yes: "覆盖并搬运", no: "取消", danger: true, do: run,
	})
}

func (a *App) compareView() {
	c := &a.diffs
	ui.Show(a.compareReady, func() {
		ui.Watch(c.tab.Get, func(int, int) { a.compareLoad() })
		ui.Row().Style(stToolbar).Children(func() {
			ui.Segmented(c.tab, "文件差异对比", "跨端搜物与一键搬运").Label("对比方式")
			ui.Text(func() string { return "参考包：" + a.info.Get().RefPVFPath }).Style(s.Grow(1), stOneLine, stSmall).
				Tooltip(func() string { return a.info.Get().RefPVFPath })
			ui.Button("更换参考 PVF").OnClick(a.chooseRef).Style(s.NoShrink(true))
		})
		ui.DynamicOn(c.tab.Get, func(tab int) {
			ui.Column().Style(stGrow).Children(func() {
				if tab == comparePort {
					a.comparePortPage()
				} else {
					a.compareFilesPage()
				}
			})
		})
	}, func() {
		ui.Show(func() bool { return a.info.Get().FileCount == 0 }, func() {
			emptyState("先打开主 PVF", "对比需要两份 PVF：主包用于编辑，参考包只读。", func() {
				ui.PrimaryButton("选择 Script.pvf").OnClick(a.choosePVF)
			})
		}, func() {
			emptyState("还没有挂载参考 PVF", "挂载另一份 PVF 后，可以逐个文件查看差异，并把其中的装备、道具、技能等连同依赖一键搬运到当前 PVF 的暂存区。参考包只读，不会被改动。", func() {
				ui.PrimaryButton("挂载参考 PVF").OnClick(a.chooseRef)
			})
		})
	})
}

func (a *App) compareFilesPage() {
	c := &a.diffs
	a.afterTyping(c.query, func() { c.limit = pageRows; a.compareFilter() })
	ui.Watch(c.kind.Get, func(string, string) { c.limit = pageRows; a.compareFilter() })
	ui.Watch(c.sel.Get, func(file, _ string) {
		if d := c.file.Peek(); d == nil || d.Path != file {
			a.compareOpen(file)
		}
	})
	comparing := func() bool { return a.scanning.Get() != "" }
	ui.Row().Style(stToolbar).Children(func() {
		ui.SearchField(c.query).Placeholder("文件路径，空格分隔关键字").Label("筛选差异文件").Style(s.Width(300), s.MinWidth(120))
		ui.SelectNamed(c.kind, compareKinds, compareKindName).Label("差异类型").Style(s.Width(140), s.NoShrink(true))
		ui.Text(func() string {
			r := c.result.Get()
			switch {
			case r == nil && comparing():
				return "正在对比全部文件…"
			case r == nil:
				return ""
			}
			return fmt.Sprintf("参考新增 %s　内容不同 %s　主包独有 %s　相同 %s",
				thousands(r.AddedInRef), thousands(r.Modified), thousands(r.OnlyInPrimary), thousands(r.Unchanged))
		}).Style(s.Grow(1), stOneLine, stMuted)
		ui.Button("刷新对比").Tooltip("按当前暂存内容重新对比").OnClick(a.compareRun).Disabled(comparing).Style(s.NoShrink(true))
	})
	ui.Split(c.width, func() {
		ui.Column().Style(stFill, s.Background(colBar)).Children(func() {
			table := ui.Table(c.rows, func(e index.ArchiveDiffEntry) string { return e.Path }, []ui.TableColumn{
				{Title: "状态", Width: 84}, {Title: "文件路径", MinWidth: 200}, {Title: "大小差异", Width: 90, Align: s.End},
			}, func(e index.ArchiveDiffEntry, col int) {
				switch col {
				case 0:
					compareTag(e.Status)
				case 1:
					ui.Text(e.Path).Style(stOneLine).Tooltip(e.Path)
				case 2:
					ui.Text(compareDelta(e)).Style(stSmall, s.NoWrap(true)).
						Tooltip(fmt.Sprintf("主包 %s，参考包 %s", mediaBytes(int64(e.PrimarySize)), mediaBytes(int64(e.RefSize))))
				}
			}).Select(c.sel).RowHeight(28).RowLabel(func(e index.ArchiveDiffEntry) string { return e.Path }).Label("差异文件").Style(stGrow)
			table.Rows.SelectionColor(colSelected).SelectionTextColor(s.Palette.Text)
			mediaFooter("个文件", func() int { return len(c.rows.Get()) }, c.total.Get, comparing,
				func() { c.limit *= 4; a.compareFilter() })
		})
	}, a.compareDiffPane).Reset(520).Label("调整差异列表宽度").Limits(ui.SplitLimits{FirstMin: 340, SecondMin: 480}).Style(stGrow)
}

func compareTag(status string) {
	switch status {
	case presenter.CompareAddedInRef:
		tag("参考新增", s.Hex("#58C08A"))
	case presenter.CompareOnlyInPrimary:
		tag("主包独有", s.Hex("#7FB2FF"))
	default:
		tag("内容不同", s.Hex("#E9B04A"))
	}
}

func compareDelta(e index.ArchiveDiffEntry) string {
	switch d := int64(e.RefSize - e.PrimarySize); {
	case d > 0:
		return "+" + mediaBytes(d)
	case d < 0:
		return mediaBytes(d)
	}
	return "大小相同"
}

func (a *App) compareDiffPane() {
	c := &a.diffs
	ui.DynamicOn(c.file.Get, func(d *compareDoc) {
		if d == nil {
			emptyState("选择左侧的文件查看差异", "左边是主包（含暂存修改），右边是参考包。", nil)
			return
		}
		ui.Column().Style(stFill).Children(func() {
			ui.Row().Style(stToolbar).Children(func() {
				ui.Text(d.Path).Style(s.Grow(1), stOneLine, stSmall).Tooltip(d.Path).Selectable()
				if d.diff != nil {
					ui.Text(func() string {
						added, deleted := d.diff.Stats()
						return fmt.Sprintf("+%d　−%d", added, deleted)
					}).Style(stSmall, s.NoWrap(true))
					ui.Segmented(c.layout, "Split", "Unified").Label("差异布局")
				}
				if d.InPrimary {
					ui.Button("打开主包文件").Style(s.NoShrink(true)).OnClick(func() { a.jumpToBrowsePath(d.Path) })
				}
				if d.InRef {
					ui.Button("搬运此文件").Tooltip("生成把参考包版本搬到主包的计划").Style(s.NoShrink(true)).OnClick(func() {
						c.refQuery.Set(d.Path)
						c.refCat.Set("")
						c.refLimit = pageRows
						c.code.Set("")
						c.refSel.Set(d.Path)
						c.tab.Set(comparePort)
						a.compareSearch()
					})
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(5, 12), s.Gap(12), s.Background(colBar)).Children(func() {
				ui.Text(func() string {
					return "左：主包 " + filepath.Base(a.info.Get().PVFPath) + "　右：参考包 " + filepath.Base(a.info.Get().RefPVFPath)
				}).
					Style(stSmall, stOneLine, s.Grow(1))
				if d.note != "" && d.diff != nil {
					ui.Text(d.note).Style(s.FontSize(12), s.TextColor(s.Palette.Warning), stOneLine)
				}
			})
			if d.diff == nil {
				emptyState("无法显示逐行差异", d.note, nil)
				return
			}
			ui.DynamicOn(c.layout.Get, func(layout int) {
				d.diff.Layout = editor.DiffSplit
				if layout == 1 {
					d.diff.Layout = editor.DiffUnified
				}
				editor.DiffView(d.diff).Style(stGrow)
			})
		})
	})
}

func (a *App) comparePortPage() {
	c := &a.diffs
	a.afterTyping(c.refQuery, func() { c.refLimit = pageRows; a.compareSearch() })
	ui.Watch(c.refCat.Get, func(cat, prev string) {
		if cat != prev {
			c.refLimit = pageRows
			a.compareSearch()
		}
	})
	ui.Watch(c.refSel.Get, func(key, prev string) {
		if plan := c.plan.Peek(); plan == nil || plan.TargetPath != rowPath(key) {
			c.code.Set("")
			a.comparePlan()
		}
	})
	a.afterTyping(c.code, a.comparePlan)
	ui.Split(c.width, func() {
		ui.Column().Style(stFill, s.Background(colBar)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.SearchField(c.refQuery).Placeholder("在参考包中搜索 ID、名称（简繁皆可）或路径").Label("搜索参考包").Style(s.Grow(1), s.MinWidth(0))
				options := []string{""}
				for _, cat := range domain.AllBusinessCategories {
					options = append(options, string(cat))
				}
				ui.SelectNamed(c.refCat, options, func(v string) string {
					if v == "" {
						return "全部分类"
					}
					return domain.CategoryLabel(domain.Category(v))
				}).Label("参考包分类").Style(s.Width(116), s.NoShrink(true))
				ui.Show(c.refBusy, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
			})
			table := ui.Table(c.refRows, func(r itemRow) string { return r.key }, []ui.TableColumn{
				{Title: "ID", Width: 88}, {Title: "名称", MinWidth: 130}, {Title: "分类", Width: 84}, {Title: "路径", MinWidth: 110},
			}, func(r itemRow, col int) {
				switch col {
				case 0:
					ui.Text(strconv.Itoa(int(r.Code))).Style(stOneLine, stSmall)
				case 1:
					name := ui.Text(cmp.Or(r.Name, "（未命名）")).Style(stOneLine)
					if categoryHasRarity(r.Category) {
						name.Style(s.TextColor(rarityColor(domain.RarityMeta(r.Rarity).Color)))
					}
				case 2:
					ui.Text(domain.CategoryLabel(r.Category)).Style(stOneLine, stSmall)
				case 3:
					ui.Text(r.Path).Style(stOneLine, stSmall).Tooltip(r.Path)
				}
			}).Select(c.refSel).RowHeight(28).RowLabel(func(r itemRow) string { return r.Name }).Label("参考包物品").Style(stGrow)
			table.Rows.SelectionColor(colSelected).SelectionTextColor(s.Palette.Text)
			mediaFooter("项", func() int { return len(c.refRows.Get()) }, c.refTotal.Get, c.refBusy.Get,
				func() { c.refLimit *= 4; a.compareSearch() })
		})
	}, a.comparePlanPane).Reset(520).Label("调整物品列表宽度").Limits(ui.SplitLimits{FirstMin: 380, SecondMin: 460}).Style(stGrow)
}

func (a *App) comparePlanPane() {
	c := &a.diffs
	ui.Show(func() bool { return c.refSel.Get() == "" || c.plan.Get() == nil }, func() {
		ui.Show(func() bool { return c.planErr.Get() != "" }, func() {
			ui.Column().Style(stFill, s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
				ui.Text(c.planErr).Style(stMuted, s.TextAlign(s.Center), s.LineHeight(1.6)).Selectable()
			})
		}, func() {
			ui.Show(c.planBusy, func() {
				ui.Column().Style(stFill, s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
					ui.Spinner()
					ui.Text("正在生成搬运计划…").Style(stMuted)
				})
			}, func() {
				emptyState("选择左侧参考包中的条目", "这里会列出搬运计划：目标编号、要复制的文件、编号冲突和需要的客户端贴图。", nil)
			})
		})
	}, func() {
		ui.Column().Style(stFill).Children(func() {
			ui.Row().Style(stToolbar).Children(func() {
				ui.Text("搬运计划").Style(s.FontSize(15), s.FontWeight(s.Semibold), s.NoWrap(true))
				ui.Show(c.planBusy, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
				ui.Spacer()
				ui.Text("目标编号").Style(stMuted, s.NoWrap(true))
				ui.TextInput(c.code).Label("自定义目标编号").Placeholder("自动").Style(s.Width(110), s.NoShrink(true))
				ui.Button("生成搬运计划").OnClick(a.comparePlan).Disabled(c.planBusy).Style(s.NoShrink(true))
				ui.PrimaryButton("一键搬运到暂存区").Style(s.NoShrink(true)).
					Disabled(func() bool {
						plan := c.plan.Get()
						return c.planBusy.Get() || a.saving.Get() || plan == nil || plan.CodeErr != ""
					}).
					OnClick(func() {
						if plan := c.plan.Peek(); plan != nil {
							a.comparePortNow(plan)
						}
					})
			})
			ui.ScrollView().Style(stGrow).Children(func() {
				ui.DynamicOn(c.plan.Get, func(plan *presenter.ComparePortPlan) {
					if plan != nil {
						a.comparePlanBody(plan)
					}
				})
			})
		})
	})
}

func (a *App) comparePlanBody(plan *presenter.ComparePortPlan) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(14)).Children(func() {
		if it := plan.Item; it != nil {
			ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Text(cmp.Or(it.Name, "（未命名）")).Style(s.FontSize(17), s.FontWeight(s.Bold)).Selectable()
				ui.Text(domain.CategoryLabel(it.Category)).Style(stMuted, s.NoWrap(true))
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			mediaFact("目标路径", plan.TargetPath)
			switch {
			case plan.LstPath == "":
				mediaFact("目标编号", "没有注册编号，只复制文件")
			case plan.CodeRemapped:
				mediaFact("目标编号", fmt.Sprintf("%d（参考包中为 %d），写入 %s", plan.Code, plan.RefCode, plan.LstPath))
			default:
				mediaFact("目标编号", fmt.Sprintf("%d，写入 %s", plan.Code, plan.LstPath))
			}
		})
		if plan.CodeErr != "" {
			compareNotice("自定义编号不能使用", plan.CodeErr, s.Palette.Danger)
		}
		if plan.Occupant != "" {
			text := fmt.Sprintf("编号 %d 在主包中属于 %s", plan.RefCode, plan.Occupant)
			if plan.CodeRemapped {
				text += fmt.Sprintf("，将改用 %d。其他文件若按编号引用此物品，需要相应调整。", plan.Code)
			}
			compareNotice("编号冲突", text, s.Palette.Warning)
		}
		if plan.Replaces {
			compareNotice("将覆盖主包文件", "主包中已有同名文件，搬运后内容以参考包为准（可在“变更打包”中撤销）。", s.Palette.Warning)
		}
		compareList("将复制的文件", plan.Copied, nil)
		compareList("主包已有、保持不变的依赖", plan.Existing, a.jumpToBrowsePath)
		var missing, templates []string
		for _, m := range plan.Missing {
			if strings.Contains(m, "%") {
				templates = append(templates, m)
			} else {
				missing = append(missing, m)
			}
		}
		compareList("两份 PVF 都没有的引用", missing, nil)
		title := "需要的客户端贴图"
		switch {
		case len(plan.ClientImages) == 0:
		case !plan.HasClient:
			title += "（未配置客户端，无法核对）"
		case len(plan.MissingImages) == 0:
			title += "（客户端都有）"
		}
		compareList(title, plan.ClientImages, nil)
		compareList("客户端缺少的贴图", plan.MissingImages, nil)
		compareList("需要的客户端音效", plan.ClientSounds, nil)
		compareList("注意事项", plan.Warnings, nil)
		compareList("由游戏填入名称的引用，无法核对", templates, nil)
	})
}

func compareNotice(title, text string, c s.Color) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(10, 12), s.Radius(6), s.Background(colCard),
		s.BorderWidth(1), s.BorderColor(colCardLine)).Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Semibold), s.TextColor(c))
		ui.Text(text).Style(s.LineHeight(1.5), s.Width(s.Fill)).Selectable()
	})
}

func compareList(title string, items []string, open func(string)) {
	if len(items) == 0 {
		return
	}
	const most = 100
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Text(fmt.Sprintf("%s · %d", title, len(items))).Style(s.FontWeight(s.Semibold))
		for i, it := range items {
			if i == most {
				ui.Text(fmt.Sprintf("… 等 %d 项", len(items))).Style(stSmall)
				break
			}
			if open == nil || path.Ext(it) == "" {
				ui.Text(it).Style(stSmall, s.Width(s.Fill)).Selectable()
				continue
			}
			slimLink(it, func() { open(it) })
		}
	})
}
