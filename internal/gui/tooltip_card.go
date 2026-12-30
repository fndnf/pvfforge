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
	key           *ui.Signal[string]
	v1, v2        *ui.Signal[string]
	err           *ui.Signal[string]
	adding        *ui.Signal[bool]
	filter        *ui.Signal[string]
	effScope      *ui.Signal[int]
	showAllTrigs  *ui.Signal[bool]
	showAllSkills *ui.Signal[bool]
	showAllTags   *ui.Signal[bool]
	creMotion     *ui.Signal[string]
}

func newCardState() cardState {
	return cardState{
		key: ui.NewSignal(""), v1: ui.NewSignal(""), v2: ui.NewSignal(""), err: ui.NewSignal(""),
		adding: ui.NewSignal(false), filter: ui.NewSignal(""),
		effScope: ui.NewSignal(0), showAllTrigs: ui.NewSignal(false),
		showAllSkills: ui.NewSignal(false), showAllTags: ui.NewSignal(false),
		creMotion: ui.NewSignal(""),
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
					ed := &cardEditor{a, d}
					itemCard(it.Tooltip, d.icon, it.IconNote, ed)
					sideColumn(it, ed)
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
					fact("护甲类型", tip.ArmorTypeLabel)
					fact("交易", tip.AttachTypeLabel)
					if tip.CreatureSpecies > 0 {
						label := fmt.Sprintf("#%d", tip.CreatureSpecies)
						if tip.CreatureSpeciesName != "" {
							label = fmt.Sprintf("%s (#%d)", tip.CreatureSpeciesName, tip.CreatureSpecies)
						}
						if ed != nil && tip.CreatureSpeciesPath != "" {
							factLink("宠物本体", label, tip.CreatureSpeciesPath, ed)
						} else {
							fact("宠物本体", label)
						}
					}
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
			if cre := tip.Creature; cre != nil {
				creatureFacts(cre, ed)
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
			if tip.Effects != nil && len(tip.Effects.ElementalProps) > 0 {
				section()
				for _, ep := range tip.Effects.ElementalProps {
					plain(ep, s.Hex("#FFCC66"))
				}
			}
			if len(tip.SkillBonuses) > 0 || (tip.Effects != nil && len(tip.Effects.AllSkillItems) > 0) {
				section()
				for _, b := range tip.SkillBonuses {
					plain(b.Text(), s.Hex("#7FE0A8"))
				}
				if tip.Effects != nil {
					for _, a := range tip.Effects.AllSkillItems {
						plain(a.Text, s.Hex("#7FE0A8"))
					}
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
			if tip.Creature != nil && len(tip.Creature.Skills) > 0 {
				section()
				creatureSkillsBlock(tip.Creature.Skills, ed)
			}
			detailShown := false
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
				if !detailShown && (f.Section == "[basic explain]" || f.Section == "[explain]") && tip.DetailExplain != "" {
					plain(strings.ReplaceAll(tip.DetailExplain, "%%", "%"), s.Palette.TextMuted)
					detailShown = true
				}
			}
			if len(tip.Dialogs) > 0 {
				section()
				plain("台词与对话", s.Palette.TextMuted)
				for _, dlg := range tip.Dialogs {
					plain(strings.ReplaceAll(dlg, "%%", "%"), s.Hex("#D9C79E"))
				}
			}
			if summary := presenter.EffectsSummary(tip.Effects); summary != "" {
				section()
				ui.Row().Style(s.Width(s.Fill), s.Padding(2, 6), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(summary).Style(s.FontSize(12), s.TextColor(colLink), s.Grow(1), s.MinWidth(0))
				})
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

func factLink(label, value, targetPath string, ed *cardEditor) {
	if value == "" {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(2, 6), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(stMuted, s.Width(112), s.NoShrink(true))
		ui.ButtonBase().Label("跳转到"+value).Tooltip(targetPath).OnClick(func() { ed.a.choose(targetPath) }).Style(
			s.Grow(1), s.MinWidth(0), s.Padding(1, 4), s.Radius(3), s.Justify(s.Start), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.RGBA(255, 255, 255, 0.08)))).Children(func() {
			ui.Text(value + " →").Style(s.TextColor(colLink), s.FontWeight(s.Medium), stOneLine)
		})
	})
}

func creatureFacts(cre *domain.CreatureInfo, ed *cardEditor) {
	if cre.StartLevel > 0 || cre.MaxLevel > 0 {
		if cre.MaxLevel > 0 && cre.StartLevel != cre.MaxLevel {
			fact("等级范围", fmt.Sprintf("Lv.%d ~ Lv.%d", cre.StartLevel, cre.MaxLevel))
		} else {
			lv := cre.MaxLevel
			if lv == 0 {
				lv = cre.StartLevel
			}
			fact("等级", fmt.Sprintf("Lv.%d", lv))
		}
	}
	if cre.PermissionLevel > 0 {
		fact("穿戴等级", fmt.Sprintf("Lv.%d 以上可以使用", cre.PermissionLevel))
	}
	if cre.ParentMaxLevel > 0 && cre.ParentMaxLevel != cre.MaxLevel {
		fact("进化上限", fmt.Sprintf("Lv.%d", cre.ParentMaxLevel))
	}
	if cre.LearnOverSkillLevel > 0 {
		fact("终结技等级", fmt.Sprintf("Lv.%d", cre.LearnOverSkillLevel))
	}
	if len(cre.ArtifactSlots) > 0 {
		fact("装备槽位", strings.Join(cre.ArtifactSlots, " / "))
	}
	if len(cre.MoveSpeed) > 0 {
		fact("移动速度", domain.FormatIntList(cre.MoveSpeed, " / "))
	}
	if len(cre.Width) >= 2 {
		v := fmt.Sprintf("%d × %d", cre.Width[0], cre.Width[1])
		if cre.FloatingHeight != 0 {
			v += fmt.Sprintf(" · 浮空 %d", cre.FloatingHeight)
		}
		fact("碰撞体型", v)
	} else if cre.FloatingHeight != 0 {
		fact("浮空高度", fmt.Sprint(cre.FloatingHeight))
	}
	if cre.Gravity > 0 {
		fact("重力", fmt.Sprint(cre.Gravity))
	}
	if cre.EvolutionCreatureID > 0 {
		label := fmt.Sprintf("#%d", cre.EvolutionCreatureID)
		if cre.EvolutionName != "" {
			label = fmt.Sprintf("%s (#%d)", cre.EvolutionName, cre.EvolutionCreatureID)
		}
		if ed != nil && cre.EvolutionPath != "" {
			factLink("进化目标", label, cre.EvolutionPath, ed)
		} else {
			fact("进化目标", label)
		}
	}
}

func cleanPercentEscapes(s string) string {
	for strings.Contains(s, "%%") {
		s = strings.ReplaceAll(s, "%%", "%")
	}
	return s
}

func creatureSkillsBlock(skills []domain.CreatureSkill, ed *cardEditor) {
	plain(fmt.Sprintf("宠物技能（%d）", len(skills)), s.Palette.TextMuted)
	ui.Column().Style(s.Width(s.Fill), s.Padding(2, 6), s.Gap(8)).Children(func() {
		for _, sk := range skills {
			skill := sk
			ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10), s.Radius(5), s.Gap(4),
				s.Background(s.RGBA(255, 255, 255, 0.03)), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.06))).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
					if skill.Type != "" {
						c := s.Hex("#68D5ED")
						if strings.EqualFold(skill.RawType, "over skill") {
							c = s.Hex("#FFB400")
						}
						tag(skill.Type, c)
					}
					title := skill.Name
					if title == "" {
						title = "未命名技能"
					}
					ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(colValue), s.Grow(1), s.MinWidth(0))
				})
				var meta []string
				if skill.LearnLevel > 0 {
					meta = append(meta, fmt.Sprintf("习得 Lv.%d", skill.LearnLevel))
				}
				if cd := domain.FormatCreatureCooldown(skill.RecoveryTime); cd != "" {
					meta = append(meta, "冷却 "+cd)
				}
				if skill.MP > 0 {
					meta = append(meta, fmt.Sprintf("MP %d", skill.MP))
				}
				if len(meta) > 0 {
					ui.Text(strings.Join(meta, " · ")).Style(s.FontSize(11), stMuted)
				}
				if skill.Explain != "" {
					ui.Text(cleanPercentEscapes(skill.Explain)).Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.55), s.TextColor(s.Hex("#8FD3FF")))
				}
				if ed != nil && (skill.SkillInfo != "" || skill.AttackInfo != "") {
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
						if skill.SkillInfo != "" {
							refJumpButton("查看技能脚本 →", skill.SkillInfo, ed)
						}
						if skill.AttackInfo != "" {
							refJumpButton("查看攻击判定 →", skill.AttackInfo, ed)
						}
					})
				}
			})
		}
	})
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
			if tier.Effects != nil && !tier.Effects.Empty() {
				for _, ep := range tier.Effects.ElementalProps {
					ui.Text(ep).Style(s.Width(s.Fill), s.Padding(0, 6), s.TextColor(s.Hex("#FFCC66")))
				}
				for _, a := range tier.Effects.AllSkillItems {
					ui.Text(a.Text).Style(s.Width(s.Fill), s.Padding(0, 6), s.TextColor(colSetText))
				}
				for _, g := range presenter.GroupSkillDataMods(tier.Effects.SkillDataMods) {
					name := g.SkillName
					if name == "" {
						name = fmt.Sprintf("技能 #%d", g.SkillID)
					}
					var parts []string
					for _, r := range g.Rows {
						parts = append(parts, r.Text)
					}
					ui.Text(fmt.Sprintf("%s [%s]：%s", g.JobLabel, name, strings.Join(parts, "；"))).
						Style(s.Width(s.Fill), s.Padding(0, 6), s.FontSize(12), s.LineHeight(1.5), s.TextColor(colSetText))
				}
				for _, tr := range tier.Effects.Triggers {
					ui.Text("触发："+compactTriggerLine(tr)).
						Style(s.Width(s.Fill), s.Padding(0, 6), s.FontSize(12), s.LineHeight(1.5), s.TextColor(s.Hex("#9CC8E8")))
				}
				for _, raw := range tier.Effects.RawEffects {
					txt := raw.Text
					if txt == "" {
						txt = raw.Raw
					}
					ui.Text(txt).Style(s.Width(s.Fill), s.Padding(0, 6), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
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
	ed.a.edit(ed.d, work, func(err error) { st.err.Set(err.Error()) }, func() { st.key.Set("") }, func(bool) {})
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

func hasPlayableMotion(cre *domain.CreatureInfo) bool {
	if cre == nil {
		return false
	}
	for _, m := range cre.Motions {
		if m.Path != "" {
			return true
		}
	}
	return false
}

func sideColumn(it *presenter.ItemView, ed *cardEditor) {
	eff := it.Tooltip.Effects
	cre := it.Tooltip.Creature
	hasEffects := eff != nil && !eff.Empty()
	hasCreature := cre != nil && (hasPlayableMotion(cre) || len(cre.LinkedItems) > 0)
	if !hasEffects && !hasCreature {
		fileFacts(it, ed, false)
		return
	}
	ui.Column().Style(s.Grow(1), s.Basis(400), s.MinWidth(320), s.MaxWidth(520), s.Gap(16)).Children(func() {
		if hasCreature {
			creaturePanel(cre, ed)
		}
		if hasEffects {
			effectsPanel(eff, ed)
		}
		fileFacts(it, ed, true)
	})
}

func creaturePanel(cre *domain.CreatureInfo, ed *cardEditor) {
	if hasPlayableMotion(cre) && ed != nil {
		pl, st := ed.d.ani, ed.d.card
		ui.OnCleanup(pl.pause)
		ui.Column().Label("宠物动作预览").Style(
			s.Width(s.Fill), s.Background(colCard), s.BorderWidth(1), s.BorderColor(colCardLine),
			s.Radius(6), s.Padding(12), s.Gap(10),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(1)).Children(func() {
					ui.Text("宠物动作预览").Style(s.FontSize(14), s.FontWeight(s.Semibold))
					ui.Text("切换待机、移动与技能动画，点击播放查看帧动画").Style(s.FontSize(11), stMuted)
				})
				ui.DynamicOn(st.creMotion.Get, func(cur string) {
					if cur != "" {
						refJumpButton("打开 ANI →", cur, ed)
					}
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
				for _, m := range cre.Motions {
					if m.Path == "" {
						continue
					}
					motion := m
					on := func() bool { return st.creMotion.Get() == motion.Path }
					ui.ButtonBase().Label("动作 "+motion.Kind).Tooltip(motion.Path).OnClick(func() {
						st.creMotion.Set(motion.Path)
						pl.origin.Set(false)
						pl.loop.Set(true)
						pl.loadFile(motion.Path)
					}).AccessSelected(on).Style(
						s.Padding(3, 9), s.Radius(4), s.BorderWidth(1), s.BorderColor(colCardLine),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.08))),
						s.When(on, s.Background(colSelected), s.BorderColor(colLink)),
					).Children(func() {
						ui.Text(motion.Kind).Style(s.FontSize(12), s.NoWrap(true), s.When(on, s.FontWeight(s.Semibold)))
					})
				}
			})

			type aniState struct {
				view *presenter.ANIView
				err  string
			}
			ui.DynamicOn(func() aniState { return aniState{pl.view.Get(), pl.err.Get()} }, func(as aniState) {
				if as.err != "" {
					ui.Text("动画加载失败："+as.err).Style(s.FontSize(12), s.TextColor(s.Palette.Warning))
					return
				}
				v := as.view
				if v == nil {
					ui.Row().Style(s.Width(s.Fill), s.Height(180), s.Align(s.Center), s.Justify(s.Center),
						s.Background(s.Hex("#0B0D12")), s.Radius(4), s.BorderWidth(1), s.BorderColor(colCardLine)).Children(func() {
						ui.Spinner()
					})
					return
				}
				if v.Note != "" {
					ui.Text(v.Note).Style(s.FontSize(11), s.TextColor(s.Palette.Warning))
				}
				pl.inlineStage(180)
				n := len(v.Anim.Frames)
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Button("上一帧").Disabled(n < 2).OnClick(func() { pl.step(-1) }).Style(s.FontSize(12), s.Padding(3, 8))
					ui.PrimaryButton(func() string {
						if pl.playing.Get() {
							return "暂停"
						}
						return "播放"
					}).Disabled(n < 2).OnClick(func() {
						if pl.playing.Peek() {
							pl.pause()
						} else {
							pl.play()
						}
					}).Style(s.FontSize(12), s.Padding(3, 10), s.MinWidth(56))
					ui.Button("下一帧").Disabled(n < 2).OnClick(func() { pl.step(1) }).Style(s.FontSize(12), s.Padding(3, 8))
					ui.Text(func() string {
						i := pl.frame.Get()
						if i >= n {
							return "无帧"
						}
						return fmt.Sprintf("%d / %d · %dms", i+1, n, aniDelay(v.Anim.Frames[i]).Milliseconds())
					}).Style(stSmall, s.NoWrap(true))
				})
			})
		})
	}

	if len(cre.LinkedItems) > 0 {
		ui.Column().Label("关联宠物道具").Style(
			s.Width(s.Fill), s.Background(colCard), s.BorderWidth(1), s.BorderColor(colCardLine),
			s.Radius(6), s.Padding(12), s.Gap(8),
		).Children(func() {
			ui.Column().Style(s.Gap(1)).Children(func() {
				ui.Text(fmt.Sprintf("关联宠物道具（%d）", len(cre.LinkedItems))).Style(s.FontSize(14), s.FontWeight(s.Semibold))
				ui.Text("查看对应的宠物装备属性、品级、图标与特效").Style(s.FontSize(11), stMuted)
			})
			for _, item := range cre.LinkedItems {
				link := item
				rar := domain.RarityMeta(link.Rarity)
				name := link.Name
				if name == "" {
					name = fmt.Sprintf("道具 #%d", link.Code)
				}
				renderRow := func() {
					ui.Text(name).Style(s.Grow(1), stOneLine, s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(rarityColor(rar.Color)))
					if link.IsEgg {
						tag("宠物蛋", s.Hex("#F2D388"))
					}
					ui.Text(fmt.Sprintf("#%d", link.Code)).Style(stMono, s.FontSize(11), stMuted, s.NoWrap(true))
				}
				if ed != nil && link.Path != "" {
					ui.ButtonBase().Label("查看"+name).Tooltip(link.Path).OnClick(func() { ed.a.choose(link.Path) }).Style(
						s.Width(s.Fill), s.Padding(5, 8), s.Radius(4), s.Gap(8), s.Align(s.Center),
						s.Background(s.RGBA(255, 255, 255, 0.03)), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(s.RGBA(255, 255, 255, 0.08)))).Children(renderRow)
				} else {
					ui.Row().Style(s.Width(s.Fill), s.Padding(5, 8), s.Radius(4), s.Gap(8), s.Align(s.Center),
						s.Background(s.RGBA(255, 255, 255, 0.03))).Children(renderRow)
				}
			}
		})
	}
}

func effectsPanel(eff *domain.EffectBundle, ed *cardEditor) {
	st := ed.d.card
	if !eff.HasPVP() && st.effScope.Peek() != 0 {
		st.effScope.Set(0)
	}
	ui.Column().Label("脚本特效").Style(
		s.Width(s.Fill), s.Background(colCard), s.BorderWidth(1), s.BorderColor(colCardLine),
		s.Radius(6), s.Padding(12), s.Gap(10),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Gap(1)).Children(func() {
				ui.Text("实际生效逻辑").Style(s.FontSize(14), s.FontWeight(s.Semibold))
				ui.Text("脚本解析 · 点击行号定位源码，点击链接查看关联文件").Style(s.FontSize(11), stMuted)
			})
			if eff.HasPVP() {
				ui.Segmented(st.effScope, "默认", "决斗场").Label("生效范围")
			}
		})

		ui.DynamicOn(st.effScope.Get, func(scope int) {
			if scope == 1 && eff.HasPVP() {
				pvpEffectsBody(eff, ed)
				return
			}
			pveEffectsBody(eff, ed)
		})
	})
}

func pveEffectsBody(eff *domain.EffectBundle, ed *cardEditor) {
	st := ed.d.card
	if len(eff.ElementalProps) > 0 || len(eff.AllSkillItems) > 0 {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			if len(eff.ElementalProps) > 0 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
					for _, ep := range eff.ElementalProps {
						tag(ep, s.Hex("#FFCC66"))
					}
				})
			}
			for _, a := range eff.AllSkillItems {
				span := a.Span
				effectRowBox(ed, span, func() {
					ui.Text(a.Text).Style(s.Grow(1), s.MinWidth(0), s.FontSize(12), s.TextColor(s.Hex("#7FE0A8")), s.LineHeight(1.45))
					lineJumpLabel(span)
				})
			}
		})
	}

	if len(eff.SkillDataMods) > 0 {
		skillModsSection("技能修正", eff.SkillDataMods, eff.SkillDataSpan, ed, st.showAllSkills)
	}

	if len(eff.Triggers) > 0 {
		triggersSection("触发特效", eff.Triggers, ed, st.showAllTrigs)
	}

	if len(eff.RawEffects) > 0 {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Text(fmt.Sprintf("其他脚本特效（%d）", len(eff.RawEffects))).Style(s.FontSize(12), s.FontWeight(s.Medium), stMuted)
			for _, raw := range eff.RawEffects {
				span := raw.Span
				effectRowBox(ed, span, func() {
					if raw.Text != "" {
						ui.Text(raw.Text).Style(s.Grow(1), s.MinWidth(0), s.FontSize(12), s.LineHeight(1.45))
					} else {
						ui.Text("⚠ "+raw.Raw).Style(s.Grow(1), s.MinWidth(0), stMono, s.FontSize(11), stMuted, s.LineHeight(1.45))
					}
					lineJumpLabel(span)
				})
			}
		})
	}
}

func pvpEffectsBody(eff *domain.EffectBundle, ed *cardEditor) {
	st := ed.d.card
	effectRowBox(ed, eff.PvpSpan, func() {
		ui.Text("决斗场（[pvp]）另有定义").Style(s.Grow(1), s.MinWidth(0), s.FontSize(12), s.TextColor(s.Hex("#E5B567")))
		lineJumpLabel(eff.PvpSpan)
	})
	if len(eff.PvpStats) > 0 {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Padding(6, 8), s.Radius(4), s.Background(s.RGBA(255, 255, 255, 0.03))).Children(func() {
			ui.Text("决斗场属性覆写").Style(s.FontSize(11), stMuted)
			for _, sf := range eff.PvpStats {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Text(sf.Label).Style(s.Width(112), s.NoShrink(true), s.FontSize(12), stMuted)
					ui.Text(sf.Value).Style(s.FontSize(12), s.TextColor(s.Hex("#68D5ED")))
				})
			}
		})
	}
	if len(eff.PvpSkillMods) > 0 {
		skillModsSection("决斗场技能修正", eff.PvpSkillMods, eff.PvpSpan, ed, st.showAllSkills)
	}
	if len(eff.PvpTriggers) > 0 {
		triggersSection("决斗场触发特效", eff.PvpTriggers, ed, st.showAllTrigs)
	}
}

func skillModsSection(title string, mods []domain.SkillDataMod, defaultSpan domain.LineSpan, ed *cardEditor, expanded *ui.Signal[bool]) {
	groups := presenter.GroupSkillDataMods(mods)
	const maxCollapsed = 6
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(fmt.Sprintf("%s（%d 组 / %d 项）", title, len(groups), len(mods))).Style(s.FontSize(12), s.FontWeight(s.Medium), stMuted)
			if defaultSpan.StartLine > 0 {
				ui.ButtonBase().Label("跳到技能修正代码").OnClick(func() { ed.a.jumpToCodeSpan(ed.d, defaultSpan) }).
					Style(s.Padding(1, 5), s.Radius(3), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.07)))).Children(func() {
					lineJumpLabel(defaultSpan)
				})
			}
		})
		ui.DynamicOn(expanded.Get, func(all bool) {
			shown := groups
			if !all && len(groups) > maxCollapsed {
				shown = groups[:maxCollapsed]
			}
			for _, g := range shown {
				span := defaultSpan
				if len(g.Rows) > 0 && g.Rows[0].Span.StartLine > 0 {
					span = g.Rows[0].Span
				}
				name := g.SkillName
				if name == "" {
					name = fmt.Sprintf("技能 #%d", g.SkillID)
				} else {
					name = fmt.Sprintf("%s (#%d)", name, g.SkillID)
				}
				skillPath := g.SkillPath
				effectCardSurface(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
						ui.Text(fmt.Sprintf("%s · %s", g.JobLabel, name)).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Hex("#7FE0A8")), s.Grow(1), s.MinWidth(0))
						ui.Row().Style(s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
							if ed != nil && skillPath != "" {
								refJumpButton("查看技能 →", skillPath, ed)
							}
							lineJumpButton(ed, span)
						})
					})
					for _, r := range g.Rows {
						ui.Text("· "+r.Text).Style(s.FontSize(12), s.LineHeight(1.45), s.TextColor(colValue))
					}
				})
			}
			if len(groups) > maxCollapsed {
				label := fmt.Sprintf("展开其余 %d 组技能修正", len(groups)-maxCollapsed)
				if all {
					label = "收起技能修正"
				}
				ui.Button(label).OnClick(func() { expanded.Set(!all) }).Style(s.FontSize(11), s.Padding(3, 8))
			}
		})
	})
}

func triggersSection(title string, trs []domain.TriggerEffect, ed *cardEditor, expanded *ui.Signal[bool]) {
	const maxCollapsed = 8
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(fmt.Sprintf("%s（%d）", title, len(trs))).Style(s.FontSize(12), s.FontWeight(s.Medium), stMuted)
		ui.DynamicOn(expanded.Get, func(all bool) {
			shown := trs
			if !all && len(trs) > maxCollapsed {
				shown = trs[:maxCollapsed]
			}
			for _, tr := range shown {
				triggerCard(tr, ed)
			}
			if len(trs) > maxCollapsed {
				label := fmt.Sprintf("展开其余 %d 条触发特效", len(trs)-maxCollapsed)
				if all {
					label = "收起触发特效"
				}
				ui.Button(label).OnClick(func() { expanded.Set(!all) }).Style(s.FontSize(11), s.Padding(3, 8))
			}
		})
	})
}

func triggerCard(tr domain.TriggerEffect, ed *cardEditor) {
	effectCardSurface(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(4), s.Align(s.Center), s.Wrap(true)).Children(func() {
				title := fmt.Sprintf("触发 #%d", tr.Index)
				if tr.IsMultiple {
					title += "（多分支随机）"
				}
				ui.Text(title).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colValue))
				if tr.Cooltime != "" {
					tag("冷却 "+tr.Cooltime, colLink)
				}
				if len(tr.Modules) > 0 {
					tag(summarizeModules(tr.Modules), s.Hex("#A5B4FC"))
				}
			})
			lineJumpButton(ed, tr.Span)
		})

		if len(tr.Conditions) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Start)).Children(func() {
				ui.Text("当").Style(s.FontSize(11), s.FontWeight(s.Semibold), stMuted, s.Width(18), s.NoShrink(true), s.Padding(2, 0, 0, 0))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					var known []string
					var refs []domain.EffectAtom
					var unknown []domain.EffectAtom
					for _, c := range tr.Conditions {
						if c.Text != "" {
							known = append(known, c.Text)
							if c.RefPath != "" || c.RefCount >= 2 {
								refs = append(refs, c)
							}
						} else {
							unknown = append(unknown, c)
						}
					}
					if len(known) > 0 {
						ui.Text(strings.Join(known, " · ")).Style(s.FontSize(12), s.LineHeight(1.45), s.TextColor(s.Palette.Text))
					}
					for _, r := range refs {
						atomRefRow(r, ed)
					}
					for _, u := range unknown {
						ui.Text("⚠ "+u.Raw).Style(stMono, s.FontSize(11), stMuted, s.LineHeight(1.4))
					}
				})
			})
		}

		for bi, br := range tr.Branches {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Start)).Children(func() {
				prefix := "则"
				if tr.IsMultiple {
					prefix = fmt.Sprintf("#%d", bi+1)
				}
				ui.Text(prefix).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#68D5ED")), s.Width(18), s.NoShrink(true), s.Padding(2, 0, 0, 0))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					if br.Weight != nil || br.Probability != nil || br.Target != "" || br.Duration != "" || len(br.PvpNotes) > 0 {
						ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Wrap(true)).Children(func() {
							if br.Weight != nil {
								tag(fmt.Sprintf("分支权重 %g%%", *br.Weight), s.Hex("#C4B5FD"))
							}
							if br.Probability != nil {
								tag(fmt.Sprintf("几率 %d%%", *br.Probability), s.Hex("#7FE0A8"))
							}
							if br.Target != "" {
								tag("目标："+br.Target, s.Hex("#94A3B8"))
							}
							if br.Duration != "" {
								tag("持续 "+br.Duration, s.Hex("#F2D388"))
							}
							for _, note := range br.PvpNotes {
								tag(note, s.Hex("#E5B567"))
							}
						})
					}
					for _, act := range br.Actions {
						if act.Text != "" {
							c := s.Hex("#8FD3FF")
							if act.Kind == "damage" {
								c = s.Hex("#F2D388")
							} else if act.Kind == "stat" || act.Kind == "buff" {
								c = s.Hex("#7FE0A8")
							}
							ui.Text(act.Text).Style(s.FontSize(12), s.LineHeight(1.45), s.TextColor(c))
							if act.RefPath != "" || act.RefCount >= 2 {
								atomRefRow(act, ed)
							}
						} else {
							ui.Text("⚠ "+act.Raw).Style(stMono, s.FontSize(11), stMuted, s.LineHeight(1.4))
						}
					}
				})
			})
		}

		for _, iss := range tr.Issues {
			ui.Text("⚠ "+iss).Style(s.FontSize(11), s.TextColor(s.Hex("#E5B567")), s.LineHeight(1.4))
		}
	})
}

func effectCardSurface(body func()) {
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(8, 10), s.Radius(5), s.Gap(5),
		s.Background(s.RGBA(255, 255, 255, 0.03)), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.06)),
	).Children(body)
}

func atomRefRow(a domain.EffectAtom, ed *cardEditor) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
		if a.RefCount >= 2 {
			tag(fmt.Sprintf("共享 · 被 %d 处引用", a.RefCount), s.Hex("#E5B567"))
		}
		if ed != nil && a.RefPath != "" {
			refJumpButton(refJumpText(a.RefKind), a.RefPath, ed)
		}
	})
}

func refJumpText(kind string) string {
	switch kind {
	case "appendage":
		return "查看 .apd →"
	case "passive_object":
		return "查看 .obj →"
	case "skill":
		return "查看技能 →"
	case "monster":
		return "查看怪物 →"
	case "apc":
		return "查看人偶 →"
	case "item":
		return "查看物品 →"
	default:
		return "查看关联文件 →"
	}
}

func refJumpButton(label, targetPath string, ed *cardEditor) {
	if ed == nil || targetPath == "" {
		return
	}
	target := targetPath
	ui.ButtonBase().Label(label).Tooltip(target).OnClick(func() { ed.a.choose(target) }).Style(
		s.Padding(1, 5), s.Radius(3), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.RGBA(255, 255, 255, 0.08)))).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.TextColor(colLink), s.NoWrap(true))
	})
}

func lineJumpButton(ed *cardEditor, span domain.LineSpan) {
	if span.StartLine <= 0 {
		return
	}
	if ed == nil {
		lineJumpLabel(span)
		return
	}
	ui.ButtonBase().Label(fmt.Sprintf("跳到第 %d 行", span.StartLine)).
		Tooltip(fmt.Sprintf("在代码视图定位到第 %d 行", span.StartLine)).
		OnClick(func() { ed.a.jumpToCodeSpan(ed.d, span) }).
		Style(s.Padding(1, 5), s.Radius(3), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.RGBA(255, 255, 255, 0.08)))).
		Children(func() { lineJumpLabel(span) })
}

func effectRowBox(ed *cardEditor, span domain.LineSpan, body func()) {
	rowStyle := []s.Attr{
		s.Width(s.Fill), s.Padding(4, 8), s.Radius(4), s.Gap(6), s.Align(s.Center),
		s.Background(s.RGBA(255, 255, 255, 0.03)),
	}
	if ed != nil && span.StartLine > 0 {
		ui.ButtonBase().Label(fmt.Sprintf("跳到第 %d 行", span.StartLine)).
			OnClick(func() { ed.a.jumpToCodeSpan(ed.d, span) }).
			Style(append(rowStyle, s.Cursor(s.CursorPointer), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.07))))...).
			Children(body)
		return
	}
	ui.Row().Style(rowStyle...).Children(body)
}

func lineJumpLabel(span domain.LineSpan) {
	if span.StartLine <= 0 {
		return
	}
	ui.Text(fmt.Sprintf("L%d ↗", span.StartLine)).Style(stMono, s.FontSize(11), s.TextColor(colLink), s.NoWrap(true), s.NoShrink(true))
}

func summarizeModules(mods []string) string {
	if len(mods) == 1 {
		return "仅" + mods[0]
	}
	if len(mods) <= 2 {
		return strings.Join(mods, "/")
	}
	hasPVP := false
	for _, m := range mods {
		if m == "决斗场" {
			hasPVP = true
			break
		}
	}
	if !hasPVP {
		return fmt.Sprintf("PVE 模式（%d 项，决斗场不生效）", len(mods))
	}
	return fmt.Sprintf("%s 等 %d 场景", mods[0], len(mods))
}

func compactTriggerLine(tr domain.TriggerEffect) string {
	var conds []string
	for _, c := range tr.Conditions {
		if c.Text != "" {
			conds = append(conds, c.Text)
		} else {
			conds = append(conds, c.Raw)
		}
	}
	var acts []string
	for _, br := range tr.Branches {
		for _, a := range br.Actions {
			if a.Text != "" {
				acts = append(acts, a.Text)
			} else {
				acts = append(acts, a.Raw)
			}
		}
	}
	left := strings.Join(conds, " · ")
	right := strings.Join(acts, "，")
	if left == "" {
		return right
	}
	if right == "" {
		return left
	}
	return left + " → " + right
}

func fileFacts(it *presenter.ItemView, ed *cardEditor, compact bool) {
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
	colStyle := []s.Attr{s.Width(260), s.Gap(12), s.Padding(4, 0)}
	if compact {
		colStyle = []s.Attr{s.Width(s.Fill), s.Gap(10), s.Padding(4, 2)}
	}
	ui.Column().Style(colStyle...).Children(func() {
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
			if compact && ed != nil {
				st := ed.d.card
				ui.DynamicOn(st.showAllTags.Get, func(open bool) {
					arrow := "▸ "
					if open {
						arrow = "▾ "
					}
					ui.ButtonBase().Label("展开脚本标签").OnClick(func() { st.showAllTags.Set(!open) }).
						Style(s.Padding(2, 0), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Text(fmt.Sprintf("%s脚本标签（%d）", arrow, len(it.Sections))).Style(stSmall)
					})
					if open {
						ui.Text(strings.Join(it.Sections, " ")).Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.5), stMuted).Selectable()
					}
				})
			} else {
				row(fmt.Sprintf("脚本标签（%d）", len(it.Sections)), strings.Join(it.Sections, " "))
			}
		}
	})
}
