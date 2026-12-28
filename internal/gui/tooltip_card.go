package gui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/domain"
	"pvfforge/internal/presenter"
)

const cardWidth = 400

var pencilIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" ` +
	`stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>`))

type cardState struct {
	key    *ui.Signal[string]
	v1, v2 *ui.Signal[string]
	err    *ui.Signal[string]
	adding *ui.Signal[bool]
	filter *ui.Signal[string]
}

func newCardState() cardState {
	return cardState{
		key: ui.NewSignal(""), v1: ui.NewSignal(""), v2: ui.NewSignal(""), err: ui.NewSignal(""),
		adding: ui.NewSignal(false), filter: ui.NewSignal(""),
	}
}

func (st cardState) begin(f presenter.EditableField) {
	text := strings.ReplaceAll(f.Value, "\r\n", "\n")
	if f.Kind == presenter.KindMultiline {
		text = strings.ReplaceAll(text, `\n`, "\n")
	}
	st.v1.Set(text)
	st.v2.Set(f.Value2)
	st.err.Set("")
	st.key.Set(f.Key)
}

func (a *App) previewTab(d *doc) {
	type look struct {
		kind string
		card bool
	}
	ui.DynamicOn(func() look { return look{d.editor.kind.Get(), d.item.Get().Tooltip != nil} }, func(l look) {
		switch {
		case l.kind == presenter.EditorANI:
			d.ani.tab()
			return
		case l.kind == "" && !l.card:
			emptyState("这个文件没有物品预览", "只有编译后的 PVF 脚本（装备、道具、技能等）可以预览。", func() {
				ui.Button("打开代码视图").OnClick(func() { a.browse.tab.Set(tabCode) })
			})
			return
		}
		if l.kind != "" {
			d.editor.bar(l.kind)
		}
		ui.Show(d.modified, func() {
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(12), s.Padding(8, 16), s.Align(s.Center),
				s.Background(s.Hex("#1B2740"))).Children(func() {
				ui.Text("代码视图里有未保存的修改，这里显示的是暂存内容。保存或还原代码后才能直接修改。").Style(s.Grow(1), s.MinWidth(0), s.LineHeight(1.5))
				ui.Button("前往代码视图").OnClick(func() { a.browse.tab.Set(tabCode) })
			})
		})
		ui.ScrollView().Style(stGrow).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(28), s.Padding(24), s.Align(s.Start), s.Justify(s.Center), s.Wrap(true)).Children(func() {
				if l.kind != "" {
					ui.Column().Style(s.Grow(1), s.Basis(560), s.MinWidth(0), s.MaxWidth(1100)).Children(d.editor.content)
				}
				if !withCard(l.kind) {
					return
				}
				ui.DynamicOn(d.item.Get, func(it *presenter.ItemView) {
					if it.Tooltip == nil {
						return
					}
					itemCard(it.Tooltip, d.icon, it.IconNote, &cardEditor{a, d})
					fileFacts(it)
				})
			})
		})
	})
}

type cardEditor struct {
	a *App
	d *doc
}

func itemCard(tip *presenter.TooltipView, icon *ui.Bitmap, iconNote string, ed *cardEditor) {
	rarity := rarityColor(tip.RarityColor)
	section := func() { ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(colCardLine), s.Margin(6, 0)) }
	ui.Column().Label("物品预览").Style(s.Width(cardWidth), s.NoShrink(true), s.Background(colCard), s.BorderWidth(1),
		s.BorderColor(rarity.Alpha(0.55)), s.Radius(4), s.Overflow(s.Clip),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: s.RGBA(0, 0, 0, 0.45)})).Children(func() {

		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Padding(12), s.Align(s.Center), s.Background(rarity.Alpha(0.10)),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(rarity.Alpha(0.35))).Children(func() {
			iconBox(icon, iconNote, rarity)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				if f, ok := tip.Field("[name]"); ok {
					ed.line(f, func() {
						ui.Text(orAdd(f)).Style(s.FontSize(17), s.FontWeight(s.Bold), s.LineHeight(1.35), s.MinWidth(0), s.TextColor(rarity))
					})
				} else {
					ui.Text(fallbackName(tip)).Style(s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(rarity))
				}
				if tip.Name2 != "" {
					ui.Text(tip.Name2).Style(stSmall, s.Padding(0, 6))
				}
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 8, 12, 8), s.LineHeight(1.5)).Children(func() {
			for _, f := range tip.Fields(presenter.GroupHeader) {
				if f.Section == "[name]" {
					continue
				}
				ed.line(f, func() {
					c := s.Palette.Text
					if f.Section == "[rarity]" {
						c = rarity
					}
					pair(f.Label, orAdd(f), c, f.Present)
				})
				if f.Section == "[rarity]" {
					fact("类型", tip.EquipTypeLabel)
					fact("交易", tip.AttachTypeLabel)
				}
			}
			fact("可用职业", strings.Join(tip.UsableJobs, "、"))
			fact("耐久度", numberOr(tip.Durability, "", ""))
			fact("重量", numberOr(tip.Weight, "", " g"))
			fact("修理费", numberOr(tip.RepairPrice, "", " 金币"))
			fact("冷却时间", numberOr(tip.CoolTime, "", " ms"))
			for _, row := range tip.InfoRows {
				fact(row.Label, row.Value)
			}

			for _, g := range []string{presenter.GroupBase, presenter.GroupExtra} {
				fields := tip.Fields(g)
				if len(fields) == 0 {
					continue
				}
				section()
				for _, f := range fields {
					ed.line(f, func() {
						c := colValue
						if f.Color != "" {
							c = rarityColor(f.Color)
						} else if g == presenter.GroupExtra {
							c = s.Hex("#68D5ED")
						}
						pair(f.Label, orAdd(f), c, f.Present)
					})
				}
			}
			ed.addAttribute(tip)
			if len(tip.SkillBonuses) > 0 {
				section()
				for _, b := range tip.SkillBonuses {
					plain(b.Text(), s.Hex("#7FE0A8"))
				}
			}
			if tip.Set != nil {
				section()
				setBlock(tip.Set, tip.Path, ed)
			} else if tip.SetName != "" {
				section()
				plain("套装："+tip.SetName, s.Hex("#8CE07A"))
			}
			if len(tip.PackageItems) > 0 {
				section()
				plain("包含物品", s.Palette.TextMuted)
				for i, p := range tip.PackageItems {
					if i == 60 {
						plain(fmt.Sprintf("… 共 %d 种", len(tip.PackageItems)), s.Palette.TextMuted)
						break
					}
					packageLine(p)
				}
			}
			for _, f := range tip.Fields(presenter.GroupExplain) {
				if ed == nil && !f.Present {
					continue
				}
				section()
				ed.line(f, func() {
					ui.Text(orAdd(f)).Style(s.LineHeight(1.65), s.MinWidth(0), s.TextColor(func() s.Color {
						if !f.Present {
							return s.Palette.TextMuted
						}
						return rarityColor(f.Color)
					}))
				})
				if f.Section == "[basic explain]" && tip.DetailExplain != "" {
					plain(strings.ReplaceAll(tip.DetailExplain, "%%", "%"), s.Palette.TextMuted)
				}
			}
			if len(tip.Dialogs) > 0 {
				section()
				plain("台词与对话", s.Palette.TextMuted)
				for _, dlg := range tip.Dialogs {
					plain(strings.ReplaceAll(dlg, "%%", "%"), s.Hex("#D9C79E"))
				}
			}
		})
	})
}

func fallbackName(tip *presenter.TooltipView) string {
	if tip.Name != "" {
		return tip.Name
	}
	return "（未命名）"
}

func iconBox(icon *ui.Bitmap, note string, rarity s.Color) {
	w, h := float32(60), float32(60)
	if icon != nil {
		iw, ih := ui.ImageSize(icon)
		if ih > iw*1.25 && iw > 0 {
			w, h = 72, 108
		} else if iw > 40 || ih > 40 {
			w, h = 76, 76
		}
	}
	box := ui.Box().Style(s.Width(w), s.Height(h), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Hex("#07080B")), s.BorderWidth(1), s.BorderColor(rarity.Alpha(0.5)), s.Radius(3))
	if icon == nil {
		if note == "" {
			note = "脚本没有指定图标"
		}
		box.Tooltip(note).Label(note).Children(func() { ui.Text("无图标").Style(s.FontSize(11), stMuted) })
		return
	}
	box.Children(func() { ui.Image(icon).Fit(ui.Contain).Style(s.Width(w-4), s.Height(h-4)).Label("物品图标") })
}

func orAdd(f presenter.EditableField) string {
	switch {
	case !f.Present:
		return "+ 添加" + f.Label
	case f.DisplayValue == "":
		return "（空）"
	}
	return f.DisplayValue
}

func numberOr(n int, zero, unit string) string {
	if n == 0 {
		return zero
	}
	return thousands(n) + unit
}

func pair(label, value string, c s.Color, present bool) {
	if !present {
		ui.Text(value).Style(stMuted, s.NoWrap(true))
		return
	}
	ui.Text(label).Style(stMuted, s.Width(112), s.NoShrink(true))
	ui.Text(value).Style(s.Grow(1), s.MinWidth(0), s.TextColor(c), s.FontWeight(s.Medium))
}

func fact(label, value string) {
	if value == "" {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(2, 6), s.Align(s.Start)).Children(func() { pair(label, value, s.Palette.Text, true) })
}

func plain(text string, c s.Color) {
	ui.Text(text).Style(s.Width(s.Fill), s.Padding(2, 6), s.TextColor(c))
}

func packageLine(p domain.PackageRow) {
	name := p.Name
	if name == "" {
		name = "未登记的物品"
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(2, 6), s.Gap(8)).Children(func() {
		ui.Text(name).Style(s.Grow(1), stOneLine)
		ui.Text(fmt.Sprint(p.ItemCode)).Style(stSmall)
		ui.Text(fmt.Sprintf("× %d", p.Count)).Style(s.TextColor(colValue), s.NoWrap(true))
	})
}

func setBlock(set *domain.SetInfo, curPath string, ed *cardEditor) {
	colSetTitle := s.Hex("#8CE07A")
	colSetTier := s.Hex("#B8F29A")
	colSetText := s.Hex("#7FD488")

	title := set.Name
	if title == "" {
		title = "套装"
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(2, 6), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text("套装："+title).Style(s.Grow(1), s.MinWidth(0), s.TextColor(colSetTitle), s.FontWeight(s.Semibold))
		if ed != nil && set.SourcePath != "" && set.SourcePath != curPath {
			target := set.SourcePath
			ui.ButtonBase().Label("查看套装定义").OnClick(func() { ed.a.choose(target) }).Style(
				s.Padding(2, 6), s.Radius(4), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.RGBA(255, 255, 255, 0.08)))).Children(func() {
				ui.Text("查看套装文件 →").Style(s.FontSize(11), s.TextColor(colLink), s.NoWrap(true))
			})
		}
	})

	if len(set.Pieces) > 0 {
		ui.Column().Style(s.Width(s.Fill), s.Padding(2, 6, 4, 12), s.Gap(1)).Children(func() {
			for _, pc := range set.Pieces {
				label := pc.Name
				if label == "" && pc.Code > 0 {
					label = fmt.Sprintf("物品 #%d", pc.Code)
				}
				slot := pc.EquipTypeLabel
				isCur := pc.Current
				piecePath := pc.Path
				lineColor := s.Palette.TextMuted
				if isCur {
					lineColor = colSetTitle
				}
				renderPiece := func() {
					ui.Text(label).Style(s.Grow(1), stOneLine, s.TextColor(lineColor), s.When(func() bool { return isCur }, s.FontWeight(s.Semibold)))
					if slot != "" {
						ui.Text(slot).Style(s.FontSize(11), stMuted, s.NoWrap(true))
					}
				}
				if ed != nil && piecePath != "" && !isCur {
					ui.ButtonBase().Label("跳转到"+label).OnClick(func() { ed.a.choose(piecePath) }).Style(
						s.Width(s.Fill), s.Padding(1, 4), s.Radius(3), s.Gap(6), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(s.RGBA(255, 255, 255, 0.06)))).Children(renderPiece)
				} else {
					ui.Row().Style(s.Width(s.Fill), s.Padding(1, 4), s.Gap(6), s.Align(s.Center)).Children(renderPiece)
				}
			}
		})
	}

	for _, tier := range set.Bonuses {
		heading := "[套装效果]"
		if tier.PieceCount > 0 {
			heading = fmt.Sprintf("[%d] 套装效果", tier.PieceCount)
		}
		ui.Column().Style(s.Width(s.Fill), s.Padding(4, 6, 2, 6), s.Gap(2)).Children(func() {
			ui.Text(heading).Style(s.TextColor(colSetTier), s.FontWeight(s.Semibold))
			for _, st := range tier.Stats {
				c := colSetText
				if st.Color != "" {
					c = rarityColor(st.Color)
				}
				ui.Row().Style(s.Width(s.Fill), s.Padding(0, 6)).Children(func() {
					ui.Text(st.Label).Style(stMuted, s.Width(108), s.NoShrink(true))
					ui.Text(st.Value).Style(s.Grow(1), s.MinWidth(0), s.TextColor(c))
				})
			}
			for _, b := range tier.SkillBonuses {
				name := b.Label
				if name == "" {
					name = fmt.Sprintf("技能 #%d", b.SkillID)
				}
				txt := fmt.Sprintf("%s [%s] 技能等级 %+d", presenter.JobLabel(b.Job), name, b.Delta)
				ui.Text(txt).Style(s.Width(s.Fill), s.Padding(0, 6), s.TextColor(colSetText))
			}
			for _, ex := range tier.Explains {
				ui.Text(strings.ReplaceAll(ex, "%%", "%")).Style(s.Width(s.Fill), s.Padding(0, 6), s.LineHeight(1.55), s.TextColor(colSetText))
			}
		})
	}
}

func (ed *cardEditor) line(f presenter.EditableField, show func()) {
	if ed == nil {
		if f.Present {
			ui.Row().Style(s.Width(s.Fill), s.Padding(2, 6), s.Align(s.Start)).Children(show)
		}
		return
	}
	st := ed.d.card
	ui.Show(func() bool { return st.key.Get() == f.Key }, func() { ed.form(f) }, func() {
		ui.ButtonBase().Label("修改"+f.Label).Group().OnClick(func() { ed.begin(f) }).Style(
			s.Width(s.Fill), s.Padding(2, 6), s.Radius(3), s.Gap(6), s.Align(s.Start), s.Justify(s.Start),
			s.TextAlign(s.Start), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.07)))).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Start)).Children(show)
			ui.Icon(pencilIcon).Style(s.Width(12), s.Height(12), s.Margin(4, 0, 0, 0), s.NoShrink(true), stMuted,
				s.Opacity(0), s.GroupHover(s.Opacity(1)))
		})
	})
}

func (ed *cardEditor) begin(f presenter.EditableField) {
	if ed.d.buf.Modified() {
		ed.a.c.Toast("请先保存或还原代码视图中的修改")
		return
	}
	if ed.d.editor.dirty.Peek() {
		ed.a.c.Toast("请先应用或放弃可视化编辑中的修改")
		return
	}
	ed.d.card.begin(f)
}

func (ed *cardEditor) form(f presenter.EditableField) {
	a, st := ed.a, ed.d.card
	apply := func() { ed.apply(f, st.v1.Peek(), st.v2.Peek()) }
	cancel := func() { st.key.Set("") }
	box := ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(10), s.Margin(4, 0), s.Radius(5),
		s.Background(s.Hex("#1B202C")), s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.7)))
	ui.Shortcut(0, ui.KeyEscape, cancel)
	box.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(f.Label).Style(s.FontWeight(s.Semibold), s.NoWrap(true))
			ui.Text(f.Section).Style(stMono, stMuted, stOneLine)
		})
		switch f.Kind {
		case presenter.KindRarity:
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
				for _, r := range presenter.RarityOptions() {
					code, c := fmt.Sprint(r.Code), rarityColor(r.Color)
					on := func() bool { return st.v1.Get() == code }
					ui.ButtonBase().Label(r.Name).OnClick(func() { st.v1.Set(code) }).AccessSelected(on).Style(
						s.Padding(4, 10), s.Radius(4), s.BorderWidth(1), s.BorderColor(c.Alpha(0.25)),
						s.Hover(s.Background(c.Alpha(0.12))), s.When(on, s.Background(c.Alpha(0.22)), s.BorderColor(c))).Children(func() {
						ui.Text(r.Name).Style(s.TextColor(c), s.FontWeight(s.Medium))
					})
				}
			})
		case presenter.KindMultiline:
			ui.TextArea(st.v1).Lines(3, 10).OnSubmit(apply).Label("输入"+f.Label).Style(s.Width(s.Fill), s.LineHeight(1.6)).AutoFocus()
		case presenter.KindIntPair:
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(st.v1).OnSubmit(apply).Placeholder("上限").Label("输入"+f.Label+"上限").Style(s.Grow(1), s.MinWidth(0)).AutoFocus()
				ui.Text("~").Style(stMuted)
				ui.TextInput(st.v2).OnSubmit(apply).Placeholder("下限").Label("输入"+f.Label+"下限").Style(s.Grow(1), s.MinWidth(0))
			})
		default:
			ui.TextInput(st.v1).OnSubmit(apply).Label("输入" + f.Label).Style(s.Width(s.Fill)).AutoFocus()
		}
		if f.Hint != "" {
			ui.Text(f.Hint).Style(stSmall, s.LineHeight(1.5))
		}
		ui.Show(func() bool { return st.err.Get() != "" }, func() {
			ui.Text(st.err).Style(s.FontSize(12), s.LineHeight(1.5), s.TextColor(s.Palette.Danger))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.PrimaryButton("应用到暂存").OnClick(apply).Disabled(a.saving)
			ui.Button("取消").OnClick(cancel)
			ui.Spacer()
			if f.Present && f.Section != "[name]" && f.Section != "[rarity]" {
				ui.Button("删除").Tooltip("从脚本中删除 " + f.Section).Disabled(a.saving).Style(s.TextColor(s.Palette.Danger)).
					OnClick(func() {
						ed.stage(func() (*presenter.ItemView, error) { return a.p.RemoveTooltipField(ed.d.path, f) })
					})
			}
		})
	})
	box.ScrollIntoView(ui.ScrollIntoViewOptions{})
}

func (ed *cardEditor) apply(f presenter.EditableField, v1, v2 string) {
	ed.stage(func() (*presenter.ItemView, error) { return ed.a.p.ApplyTooltipFieldEdit(ed.d.path, f, v1, v2) })
}

func (ed *cardEditor) stage(work func() (*presenter.ItemView, error)) {
	st := ed.d.card
	if ed.d.buf.Modified() {
		st.err.Set("代码视图中有未保存的修改，请先保存或还原。")
		return
	}
	if ed.d.editor.dirty.Peek() {
		st.err.Set("可视化编辑中有未应用的修改，请先应用或放弃。")
		return
	}
	st.err.Set("")
	ed.a.edit(ed.d, work, func(err error) { st.err.Set(err.Error()) }, func() { st.key.Set("") })
}

func (ed *cardEditor) addAttribute(tip *presenter.TooltipView) {
	if ed == nil || tip.Category != domain.CategoryEquipment {
		return
	}
	st, missing := ed.d.card, presenter.MissingStats(*tip)
	ui.Dynamic(func() {
		key := st.key.Get()
		for _, f := range missing {
			if f.Key == key {
				ed.form(f)
			}
		}
	})
	btn := ui.ButtonBase().Label("新增属性").OnClick(func() {
		st.filter.Set("")
		st.adding.Set(!st.adding.Peek())
	}).Style(s.Width(s.Fill), s.Padding(6), s.Margin(6, 0, 0, 0), s.Radius(4), s.Justify(s.Center), s.BorderWidth(1),
		s.BorderStyle(s.Dashed), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.05)))).Children(func() {
		ui.Text("+ 新增属性").Style(stMuted)
	})
	ui.Popover(btn, st.adding, func(panel ui.Element) {
		panel.Style(s.Width(300), s.Padding(8), s.Gap(6)).Label("选择要新增的属性")
		ui.SearchField(st.filter).Placeholder("属性名或标签").Label("筛选属性").Style(s.Width(s.Fill)).AutoFocus()
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(280)).Children(func() {
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(st.filter.Get()))
				n := 0
				for _, f := range missing {
					if !strings.Contains(strings.ToLower(f.Label+f.Section), q) {
						continue
					}
					n++
					ui.ButtonBase().Label("新增"+f.Label).OnClick(func() {
						st.adding.Set(false)
						ed.begin(f)
					}).Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Gap(8), s.Padding(5, 8), s.Radius(4),
						s.Hover(s.Background(colSelected))).Children(func() {
						ui.Text(f.Label).Style(s.NoWrap(true))
						ui.Text(f.Section).Style(stMono, stMuted, stOneLine)
					})
				}
				if n == 0 {
					ui.Text("没有匹配的属性").Style(stMuted, s.Padding(8))
				}
			})
		})
	})
}

func fileFacts(it *presenter.ItemView) {
	tip := it.Tooltip
	row := func(label, value string) {
		if value == "" {
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Text(label).Style(stSmall)
			ui.Text(value).Style(s.Width(s.Fill), s.LineHeight(1.5)).Selectable()
		})
	}
	ui.Column().Style(s.Width(260), s.Gap(12), s.Padding(4, 0)).Children(func() {
		if it.Code > 0 {
			row("编号", fmt.Sprint(it.Code))
		}
		row("分类", domain.CategoryLabel(it.Category))
		row("文件", it.Path)
		if tip.IconPath != "" {
			row("图标", fmt.Sprintf("%s #%d", tip.IconPath, tip.IconIndex))
		}
		row("图标状态", it.IconNote)
		if len(it.Sections) > 0 {
			row(fmt.Sprintf("脚本标签（%d）", len(it.Sections)), strings.Join(it.Sections, " "))
		}
	})
}
