package gui

import (
	"errors"
	"fmt"
	"path"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"pvfforge/internal/presenter"
	"pvfforge/internal/workspace"
)

type changesState struct {
	width  *ui.Signal[float32]
	files  *ui.Signal[[]workspace.FileStatus]
	sel    *ui.Signal[string]
	seq    int
	cmp    *ui.Signal[*comparison]
	look   *ui.Signal[int]
	layout *ui.Signal[int]
	report *ui.Signal[*workspace.ValidationReport]
}

type comparison struct {
	*presenter.FileComparison
	diff                  *editor.DiffState
	beforeIcon, afterIcon *ui.Bitmap
}

func (c *changesState) init() {
	c.width = ui.NewSignal[float32](360)
	c.files = ui.NewSignalFunc[[]workspace.FileStatus](nil, nil)
	c.sel, c.cmp = ui.NewSignal(""), ui.NewSignal[*comparison](nil)
	c.look, c.layout = ui.NewSignal(0), ui.NewSignal(0)
	c.report = ui.NewSignal[*workspace.ValidationReport](nil)
}

func (c *changesState) reset() {
	c.seq++
	c.files.Set(nil)
	c.sel.Set("")
	c.cmp.Set(nil)
	c.report.Set(nil)
}

func (a *App) loadChanges() {
	c := &a.changes
	a.bg(func() func() {
		files := a.p.Status().Files
		return func() {
			c.files.Set(files)
			sel := ""
			for _, f := range files {
				if f.Path == c.sel.Peek() {
					sel = f.Path
				}
			}
			if sel == "" && len(files) > 0 {
				sel = files[0].Path
			}
			c.sel.Set(sel)
			a.compare(sel)
		}
	})
}

func (a *App) compare(file string) {
	c := &a.changes
	c.seq++
	seq := c.seq
	if file == "" {
		c.cmp.Set(nil)
		return
	}
	a.bg(func() func() {
		fc, err := a.p.FileBeforeAfter(file)
		return func() {
			if seq != c.seq {
				return
			}
			if err != nil {
				c.cmp.Set(nil)
				a.fail("无法比较文件", err)
				return
			}
			script := fc.BeforeTip != nil || fc.AfterTip != nil || path.Ext(file) != ".nut" && path.Ext(file) != ".str"
			before, after := editor.NewBuffer(fc.Before), editor.NewBuffer(fc.After)
			before.SetLanguage(languageFor(file, script))
			after.SetLanguage(languageFor(file, script))
			c.cmp.Set(&comparison{
				FileComparison: fc,
				diff:           &editor.DiffState{Old: before, New: after, Theme: a.codeTheme, Font: codeFont(goos)},
				beforeIcon:     iconBitmap(&presenter.ItemView{Icon: fc.BeforeIcon}),
				afterIcon:      iconBitmap(&presenter.ItemView{Icon: fc.AfterIcon}),
			})
		}
	})
}

func (a *App) change(title string, work func() error, then func()) {
	if a.busy() {
		return
	}
	a.saving.Set(true)
	a.bg(func() func() {
		err := work()
		return func() {
			a.saving.Set(false)
			if err != nil {
				a.fail(title, err)
			} else {
				then()
			}
			a.changes.report.Set(nil)
			a.reloadDocs()
			a.loadChanges()
			a.stagingChanged()
		}
	})
}

func (a *App) rollbackFile(file string) {
	a.ask.Set(&question{
		title: "撤销此文件的修改？", detail: file + "\n\n文件将恢复为原始 PVF 中的内容；新增的文件会被移除。",
		yes: "撤销此文件", no: "取消", danger: true,
		do: func() {
			a.change("撤销失败", func() error { return a.p.RollbackFile(file) }, func() { a.c.Toast("已撤销 " + path.Base(file)) })
		},
	})
}

func (a *App) rollbackAll() {
	n := len(a.changes.files.Peek())
	a.ask.Set(&question{
		title: "回滚全部修改？", detail: fmt.Sprintf("暂存区中 %d 个文件的修改都会被丢弃，无法恢复。", n),
		yes: "全部回滚", no: "取消", danger: true,
		do: func() {
			a.change("回滚失败", a.p.RollbackAll, func() { a.c.Toast("已回滚全部修改") })
		},
	})
}

func (a *App) validate() {
	if a.busy() {
		return
	}
	a.saving.Set(true)
	a.bg(func() func() {
		r, err := a.p.Validate()
		return func() {
			a.saving.Set(false)
			if err != nil {
				a.fail("校验失败", err)
				return
			}
			a.changes.report.Set(&r)
		}
	})
}

func (a *App) export() {
	if a.busy() {
		return
	}
	a.confirmDrafts(func() {
		suggested := a.p.SuggestedOutput(time.Now())
		a.pick(func() (string, error) { return a.dialogs.SaveFile("导出新的 PVF", suggested, "PVF 文件", "pvf") },
			func(dest string) { a.repack(dest, false) })
	})
}

func (a *App) confirmDrafts(next func()) {
	if drafts := a.drafts(); len(drafts) > 0 {
		a.ask.Set(&question{
			title: "有未保存的代码修改", detail: "以下文件的代码修改还没有保存到暂存，不会包含在导出的 PVF 中：\n" + listPaths(drafts, 8),
			yes: "仍然继续", no: "取消", do: next,
		})
		return
	}
	next()
}

func (a *App) repack(dest string, force bool) {
	if a.busy() {
		return
	}
	a.saving.Set(true)
	a.opening.Set("正在导出 " + path.Base(dest))
	a.bg(func() func() {
		res, err := a.p.Repack(dest, force)
		return func() {
			a.saving.Set(false)
			a.opening.Set("")
			if res != nil {
				a.changes.report.Set(&res.Validation)
			}
			switch {
			case errors.Is(err, workspace.ErrValidation) && !force:
				if res == nil {
					a.validate()
				}
				a.ask.Set(&question{
					title:  "暂存内容没有通过校验",
					detail: "导出的 PVF 可能无法在游戏中正常使用。详细问题列在页面下方的校验报告中。",
					yes:    "仍然导出", no: "返回检查", danger: true,
					do: func() { a.repack(dest, true) },
				})
			case err != nil:
				a.ask.Set(&question{title: "导出失败", detail: err.Error() + "\n\n原 PVF 没有改动，暂存内容仍然保留。", yes: "知道了"})
			default:
				a.ask.Set(&question{
					title: "导出完成",
					detail: fmt.Sprintf("%s\n\n共 %s 个文件，%.1f MB，写入 %d 处暂存修改。原 PVF 没有改动。",
						res.OutputPath, thousands(res.FileCount), float64(res.Size)/(1<<20), res.Applied),
					yes: "在文件夹中显示", no: "关闭",
					do: func() { a.reveal(res.OutputPath) },
				})
			}
		}
	})
}

func (a *App) changesView() {
	c := &a.changes
	ui.Watch(c.sel.Get, func(file, _ string) { a.compare(file) })
	none := func() bool { return len(c.files.Get()) == 0 }
	idle := func() bool { return none() || a.saving.Get() || a.opening.Get() != "" }
	ui.Row().Style(stToolbar).Children(func() {
		ui.Text(func() string {
			n := len(c.files.Get())
			if n == 0 {
				return "暂存区为空"
			}
			return fmt.Sprintf("%d 个文件有暂存修改", n)
		}).Style(s.Grow(1), stOneLine, s.FontWeight(s.Semibold))
		ui.Show(a.saving, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
		ui.Button("校验暂存").OnClick(a.validate).Disabled(idle)
		ui.Button("全部回滚").OnClick(a.rollbackAll).Disabled(idle).Style(s.TextColor(s.Palette.Danger))
		ui.Button("重打包并推送到 AradGate").Tooltip("重打包后上传到 AradGate，并可立即部署、重启频道").OnClick(a.publish).Disabled(idle)
		ui.PrimaryButton("安全重打包导出").Tooltip("写出一份新的 PVF，不覆盖原文件").OnClick(a.export).Disabled(idle)
	})
	ui.Show(none, func() {
		emptyState("还没有修改", "在“浏览与编辑”中直接修改预览或保存代码后，改动会列在这里，供检查、撤销和导出。", func() {
			ui.Button("去浏览与编辑").OnClick(func() { a.page.Set(pageBrowse) })
		})
	}, func() {
		ui.Split(c.width, a.stagedList, a.comparisonPane).Reset(360).Label("调整文件列表宽度").
			Limits(ui.SplitLimits{FirstMin: 260, SecondMin: 520}).Style(stGrow)
	})
	ui.Show(func() bool { return c.report.Get() != nil }, a.reportPane)
}

func (a *App) stagedList() {
	c := &a.changes
	ui.List(c.files, func(f workspace.FileStatus) string { return f.Path }, func(f workspace.FileStatus, _ ui.ListRow) {
		ui.Row().Style(stFill, s.Padding(0, 12), s.Gap(10), s.Align(s.Center)).Children(func() {
			statusTag(f.Status)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(path.Base(f.Path)).Style(stOneLine, s.FontWeight(s.Medium))
				ui.Text(path.Dir(f.Path)).Style(stOneLine, stSmall).Tooltip(f.Path)
			})
		})
	}).Select(c.sel).RowHeight(48).RowLabel(func(f workspace.FileStatus) string { return f.Path }).
		SelectionColor(colSelected).SelectionTextColor(s.Palette.Text).
		OnActivate(func(f workspace.FileStatus) {
			if f.Status != "deleted" {
				a.jump(f.Path)
			}
		}).Label("暂存文件").Style(stFill, s.Background(colBar))
}

func (a *App) comparisonPane() {
	c := &a.changes
	ui.DynamicOn(c.cmp.Get, func(cmp *comparison) {
		if cmp == nil {
			emptyState("选择左侧的文件查看改动", "", nil)
			return
		}
		cards := func() bool { return cmp.HasTooltips && c.look.Get() == 1 }
		ui.Column().Style(stFill).Children(func() {
			ui.Row().Style(stToolbar).Children(func() {
				if cmp.HasTooltips {
					ui.Segmented(c.look, "代码差异", "效果对比").Label("比较方式")
				}
				ui.Text(cmp.Path).Style(s.Grow(1), stOneLine, stSmall).Tooltip(cmp.Path).Selectable()
				ui.Show(func() bool { return !cards() }, func() {
					ui.Text(func() string {
						added, deleted := cmp.diff.Stats()
						return fmt.Sprintf("+%d　−%d", added, deleted)
					}).Style(stSmall, s.NoWrap(true))
					ui.Segmented(c.layout, "Split", "Unified").Label("差异布局")
				})
				if cmp.Status != "deleted" {
					ui.Button("打开文件").OnClick(func() { a.jump(cmp.Path) })
				}
				ui.Button("撤销此文件").Style(s.TextColor(s.Palette.Danger)).Disabled(a.saving).
					OnClick(func() { a.rollbackFile(cmp.Path) })
			})
			if cmp.Note != "" {
				ui.Text(cmp.Note).Style(s.Width(s.Fill), s.Padding(8, 12), stMuted)
			}
			ui.Show(cards, func() { cardsBeforeAfter(cmp) }, func() {
				ui.DynamicOn(c.layout.Get, func(layout int) {
					cmp.diff.Layout = editor.DiffSplit
					if layout == 1 {
						cmp.diff.Layout = editor.DiffUnified
					}
					editor.DiffView(cmp.diff).Style(stGrow)
				})
			})
		})
	})
}

func cardsBeforeAfter(cmp *comparison) {
	side := func(title string, tip *presenter.TooltipView, icon *ui.Bitmap, missing string) {
		ui.Column().Style(s.Gap(10), s.Width(cardWidth)).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Semibold), stMuted)
			if tip == nil {
				ui.Text(missing).Style(stMuted)
				return
			}
			itemCard(tip, icon, "", nil)
		})
	}
	ui.ScrollView().Style(stGrow).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(28), s.Padding(20), s.Align(s.Start), s.Justify(s.Center), s.Wrap(true)).Children(func() {
			side("修改前", cmp.BeforeTip, cmp.beforeIcon, "原始 PVF 中没有这个文件")
			side("修改后", cmp.AfterTip, cmp.afterIcon, "文件已删除")
		})
	})
}

func (a *App) reportPane() {
	c := &a.changes
	ui.Column().Label("校验报告").Style(s.Width(s.Fill), s.MaxHeight(240), s.NoShrink(true), s.Background(colBar),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.DynamicOn(c.report.Get, func(r *workspace.ValidationReport) {
			if r == nil {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(12), s.Padding(8, 12), s.Align(s.Center)).Children(func() {
				title, color := "校验通过，可以导出", s.Palette.Success
				if !r.OK {
					title, color = "校验未通过", s.Palette.Danger
				}
				ui.Text(title).Style(s.FontWeight(s.Semibold), s.TextColor(color), s.NoWrap(true))
				ui.Text(fmt.Sprintf("检查 %d 个文件，%d 个错误，%d 个警告", r.Checked, r.Errors, r.Warnings)).Style(s.Grow(1), stOneLine, stMuted)
				ui.Button("收起报告").OnClick(func() { c.report.Set(nil) })
			})
			if len(r.Issues) == 0 {
				return
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.Padding(0, 6, 8, 6)).Children(func() {
				for i, is := range r.Issues {
					if i == 300 {
						ui.Text(fmt.Sprintf("… 共 %d 条", len(r.Issues))).Style(stMuted, s.Padding(4, 6))
						break
					}
					ui.ButtonBase().OnClick(func() {
						if is.Path != "" {
							a.changes.sel.Set(is.Path)
						}
					}).Style(s.Width(s.Fill), s.Justify(s.Start), s.Align(s.Start), s.Gap(10), s.Padding(4, 6), s.Radius(4),
						s.TextAlign(s.Start), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
						if is.Severity == workspace.SeverityError {
							tag("错误", s.Hex("#F0645C"))
						} else {
							tag("警告", s.Hex("#E9B04A"))
						}
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text(is.Message).Style(s.LineHeight(1.5))
							ui.Text(is.Path).Style(stSmall, stOneLine)
						})
					})
				}
			})
		})
	})
}
