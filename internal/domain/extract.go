package domain

import (
	"fmt"
	"path"
	"strings"

	"pvfforge/internal/pvf"
)

func CategoryFromPath(virtualPath, registry string) Category {
	reg := strings.ToLower(registry)
	switch {
	case reg == "equipment":
		return CategoryEquipment
	case reg == "stackable":
		return CategoryStackable
	case reg == "skill" || strings.HasPrefix(reg, "skill/"):
		return CategorySkill
	case reg == "monster":
		return CategoryMonster
	case reg == "npc":
		return CategoryNPC
	case reg == "quest" || reg == "n_quest":
		return CategoryQuest
	case reg == "dungeon":
		return CategoryDungeon
	case reg == "map":
		return CategoryMap
	case reg == "creature":
		return CategoryCreature
	case reg == "passiveobject":
		return CategoryPassiveObject
	case reg == "itemshop" || reg == "shop":
		return CategoryShop
	}

	p := pvf.NormalizePath(virtualPath)
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".equ":
		return CategoryEquipment
	case ".stk":
		return CategoryStackable
	case ".skl":
		return CategorySkill
	case ".mob":
		return CategoryMonster
	case ".npc":
		return CategoryNPC
	case ".qst":
		return CategoryQuest
	case ".dgn":
		return CategoryDungeon
	case ".shp":
		return CategoryShop
	case ".map":
		return CategoryMap
	case ".cre":
		return CategoryCreature
	case ".obj":
		return CategoryPassiveObject
	case ".nut":
		return CategoryScript
	}
	if strings.HasPrefix(p, "equipment/") {
		return CategoryEquipment
	}
	if strings.HasPrefix(p, "stackable/") {
		return CategoryStackable
	}
	if strings.HasPrefix(p, "skill/") {
		return CategorySkill
	}
	if strings.HasPrefix(p, "monster/") {
		return CategoryMonster
	}
	if strings.HasPrefix(p, "npc/") {
		return CategoryNPC
	}
	if strings.HasPrefix(p, "n_quest/") || strings.HasPrefix(p, "quest/") {
		return CategoryQuest
	}
	if strings.HasPrefix(p, "dungeon/") {
		return CategoryDungeon
	}
	if strings.HasPrefix(p, "etc/") && strings.Contains(p, "shop") {
		return CategoryShop
	}
	return CategoryOther
}

func ExtractSummary(base ItemSummary, raw []byte, st *pvf.StringTable, sv *pvf.StringView) ItemSummary {
	if !pvf.IsBinaryScript(raw) {
		return base
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return base
	}

	resolveStr := func(idx int) (string, int) {
		if idx >= len(tokens) {
			return "", idx
		}
		tok := tokens[idx]
		switch tok.Type {
		case pvf.TokenString:
			s, _ := st.Get(int(tok.Value))
			return s, idx + 1
		case pvf.TokenStringLinkIndex:
			if idx+1 < len(tokens) && tokens[idx+1].Type == pvf.TokenStringLink {
				key, _ := st.Get(int(tokens[idx+1].Value))
				if v, ok := sv.Lookup(int(tok.Int32()), key); ok {
					return v, idx + 2
				}
				return key, idx + 2
			}
		}
		return "", idx
	}

	bestIconPrio := 0
	for i := 0; i < len(tokens); i++ {
		if tokens[i].Type != pvf.TokenSection {
			continue
		}
		secName, ok := st.Get(int(tokens[i].Value))
		if !ok {
			continue
		}
		switch secName {
		case "[name]", "[set name]", "[map name]", "[title]", "[name_text]", "[growtype name]":
			if base.Name == "" || secName == "[name]" {
				if s, next := resolveStr(i + 1); s != "" {
					base.Name = cleanInlineNewlines(s)
					i = next - 1
				}
			}
		case "[name2]":
			if s, next := resolveStr(i + 1); s != "" {
				base.Name2 = cleanInlineNewlines(s)
				i = next - 1
			}
		case "[rarity]":
			if i+1 < len(tokens) && tokens[i+1].Type == pvf.TokenInt {
				base.Rarity = int(tokens[i+1].Int32())
				i++
			}
		case "[minimum level]", "[level]":
			if i+1 < len(tokens) && tokens[i+1].Type == pvf.TokenInt && base.MinLevel == 0 {
				base.MinLevel = int(tokens[i+1].Int32())
				i++
			}
		case "[grade]":
			if i+1 < len(tokens) && tokens[i+1].Type == pvf.TokenInt {
				base.Grade = int(tokens[i+1].Int32())
				i++
			}
		case "[equipment type]":
			if s, next := resolveStr(i + 1); s != "" {
				base.EquipType = s
				i = next - 1
			}
		case "[stackable type]":
			if s, next := resolveStr(i + 1); s != "" {
				base.StackableType = s
				i = next - 1
			}
		case "[icon]", "[big face]", "[popup face]", "[small face]", "[face image]":

			if s, next := resolveStr(i + 1); s != "" {
				prio := iconTagPriority(secName)
				if prio > bestIconPrio {
					bestIconPrio = prio
					base.IconPath = s
					base.IconIndex = 0
					if next < len(tokens) && tokens[next].Type == pvf.TokenInt {
						base.IconIndex = int(tokens[next].Int32())
						i = next
					} else {
						i = next - 1
					}
				}
			}
		}
	}
	return base
}

type statSpec struct {
	section string
	label   string
	base    bool
	unit    string
	div10   bool
	range2  bool
	color   string
}

var knownStatSpecs = []statSpec{

	{section: "[equipment physical attack]", label: "物理攻击力", base: true, range2: true},
	{section: "[equipment magical attack]", label: "魔法攻击力", base: true, range2: true},
	{section: "[separate attack]", label: "独立攻击力", base: true, range2: true},
	{section: "[equipment physical defense]", label: "物理防御力", base: true, range2: true},
	{section: "[equipment magical defense]", label: "魔法防御力", base: true, range2: true},
	{section: "[physical attack]", label: "力量", base: true},
	{section: "[magical attack]", label: "智力", base: true},
	{section: "[physical defense]", label: "体力", base: true},
	{section: "[magical defense]", label: "精神", base: true},
	{section: "[anti evil]", label: "抗魔值", base: true, color: "#FF6666"},
	{section: "[creature physical attack]", label: "宠物物理攻击力", base: true},
	{section: "[creature magical attack]", label: "宠物魔法攻击力", base: true},

	{section: "[HP MAX]", label: "HP 最大值"},
	{section: "[MP MAX]", label: "MP 最大值"},
	{section: "[HP regen speed]", label: "每分钟恢复 HP"},
	{section: "[MP regen speed]", label: "每分钟恢复 MP"},
	{section: "[attack speed]", label: "攻击速度", unit: "%", div10: true},
	{section: "[cast speed]", label: "施放速度", unit: "%", div10: true},
	{section: "[move speed]", label: "移动速度", unit: "%", div10: true},
	{section: "[physical critical hit]", label: "物理暴击率", unit: "%"},
	{section: "[magical critical hit]", label: "魔法暴击率", unit: "%"},
	{section: "[stuck]", label: "命中率", unit: "%", div10: true},
	{section: "[stuck resistance]", label: "回避率", unit: "%", div10: true},
	{section: "[hit recovery]", label: "硬直"},
	{section: "[jump power]", label: "跳跃力"},
	{section: "[inventory limit]", label: "负重上限", unit: "g"},
	{section: "[fire attack]", label: "火属性强化", color: "#FF7755"},
	{section: "[water attack]", label: "冰属性强化", color: "#66CCFF"},
	{section: "[light attack]", label: "光属性强化", color: "#FFEE66"},
	{section: "[dark attack]", label: "暗属性强化", color: "#CC88FF"},
	{section: "[all elemental attack]", label: "所有属性强化", color: "#FFCC66"},
	{section: "[fire resistance]", label: "火属性抗性"},
	{section: "[water resistance]", label: "冰属性抗性"},
	{section: "[light resistance]", label: "光属性抗性"},
	{section: "[dark resistance]", label: "暗属性抗性"},
	{section: "[all elemental resistance]", label: "所有属性抗性"},
	{section: "[all activestatus resistance]", label: "所有异常状态抗性"},
	{section: "[room list move speed rate]", label: "城镇移动速度", unit: "%", div10: true},
}

func ParseItemDetail(summary ItemSummary, raw []byte, st *pvf.StringTable, sv *pvf.StringView) ItemDetail {
	detail := ItemDetail{
		Summary: ExtractSummary(summary, raw, st, sv),
	}
	if !pvf.IsBinaryScript(raw) {
		return detail
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return detail
	}
	secs := pvf.ParseSections(tokens, st)

	specBySection := make(map[string]statSpec, len(knownStatSpecs))
	for _, sp := range knownStatSpecs {
		specBySection[sp.section] = sp
	}

	seenSec := make(map[string]struct{}, len(secs))
	for _, sec := range secs {
		if _, ok := seenSec[sec.Name]; !ok {
			seenSec[sec.Name] = struct{}{}
			detail.SectionNames = append(detail.SectionNames, sec.Name)
		}

		switch sec.Name {
		case "[usable job]":
			detail.UsableJobs = pvf.SectionStrings(sec, st, sv)
		case "[attach type]":
			detail.AttachType = pvf.SectionString(sec, st, sv)
		case "[price]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.Price = int(ints[0])
			}
		case "[repair price]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.RepairPrice = int(ints[0])
			}
		case "[value]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.Value = int(ints[0])
			}
		case "[weight]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.Weight = int(ints[0])
			}
		case "[durability]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.Durability = int(ints[0])
			}
		case "[cool time]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.CoolTime = int(ints[0])
			}
		case "[sub type]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.SubType = int(ints[0])
			}
		case "[basic explain]":
			detail.BasicExplain = strings.ReplaceAll(pvf.SectionString(sec, st, sv), "\\n", "\n")
		case "[detail explain]":
			detail.DetailExplain = strings.ReplaceAll(pvf.SectionString(sec, st, sv), "\\n", "\n")
		case "[flavor text]":
			detail.FlavorText = strings.ReplaceAll(pvf.SectionString(sec, st, sv), "\\n", "\n")
		case "[set name]":
			detail.SetName = pvf.SectionString(sec, st, sv)
		case "[part set index]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.SetPartIndex = int(ints[0])
			}
		case "[set item master]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 && ints[0] > 0 {
				detail.SetItemMaster = ints[0]
			}
		case "[skill levelup]":

			vals := sec.Values
			for i := 0; i+2 < len(vals); {
				if vals[i].Type == pvf.TokenString && vals[i+1].Type == pvf.TokenInt && vals[i+2].Type == pvf.TokenInt {
					job, _ := st.Get(int(vals[i].Value))
					detail.SkillBonuses = append(detail.SkillBonuses, SkillBonus{
						Job:     job,
						SkillID: int(vals[i+1].Int32()),
						Delta:   int(vals[i+2].Int32()),
					})
					i += 3
				} else {
					i++
				}
			}
		case "[package data]":
			ints := pvf.SectionInts(sec)
			for i := 0; i+1 < len(ints); i += 2 {
				detail.PackageItems = append(detail.PackageItems, PackageRow{
					ItemCode: ints[i],
					Count:    ints[i+1],
				})
			}
		case "[sell item]":
			for _, code := range pvf.SectionInts(sec) {
				if code > 0 {
					detail.PackageItems = append(detail.PackageItems, PackageRow{ItemCode: code, Count: 1})
				}
			}
		case "[field name]":
			detail.FieldName = cleanInlineNewlines(pvf.SectionString(sec, st, sv))
		case "[quest speech]":
			detail.QuestSpeech = strings.ReplaceAll(pvf.SectionString(sec, st, sv), "\\n", "\n")
		case "[role]":
			if roles := pvf.SectionStrings(sec, st, sv); len(roles) > 0 {
				labels := make([]string, 0, len(roles))
				for _, r := range roles {
					labels = append(labels, TranslateNPCRole(r))
				}
				detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "NPC 职能", Value: strings.Join(labels, "、")})
			}
		case "[field animation]":
			if anim := pvf.SectionString(sec, st, sv); anim != "" {
				detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "站街动画", Value: anim})
			}
		case "[balloon message]":
			if msg := pvf.SectionString(sec, st, sv); msg != "" {
				detail.Dialogs = append(detail.Dialogs, "【头顶气泡】"+strings.ReplaceAll(msg, "\\n", "\n"))
			}
		case "[dialog]":
			if len(detail.Dialogs) < 6 {
				if msg := cleanDialogPrefix(pvf.SectionString(sec, st, sv)); msg != "" {
					detail.Dialogs = append(detail.Dialogs, msg)
				}
			}
		case "[type]":
			if t := pvf.SectionString(sec, st, sv); t != "" {
				detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "技能类型", Value: strings.Trim(t, "[]")})
			}
		case "[required level]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "学习等级", Value: fmt.Sprintf("Lv.%d", ints[0])})
			}
		case "[maximum level]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "最高等级", Value: fmt.Sprintf("Lv.%d", ints[0])})
			}
		case "[purchase cost]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "消耗 SP", Value: fmt.Sprintf("%d", ints[0])})
			}
		case "[explain]":
			if detail.BasicExplain == "" {
				detail.BasicExplain = strings.ReplaceAll(pvf.SectionString(sec, st, sv), "\\n", "\n")
			}
		case "[category]":
			if cats := pvf.SectionStrings(sec, st, sv); len(cats) > 0 {
				trimmed := make([]string, 0, len(cats))
				for _, c := range cats {
					trimmed = append(trimmed, strings.Trim(c, "[]"))
				}
				detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "怪物标签", Value: strings.Join(trimmed, " / ")})
			}
		case "[level]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				if len(ints) >= 2 && ints[0] != ints[1] {
					detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "等级范围", Value: fmt.Sprintf("Lv.%d ~ Lv.%d", ints[0], ints[1])})
				} else {
					detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "等级", Value: fmt.Sprintf("Lv.%d", ints[0])})
				}
			}
		case "[sight]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				detail.InfoRows = append(detail.InfoRows, InfoRow{Label: "视野范围", Value: fmt.Sprintf("%d", ints[0])})
			}
		case "[solve message]":
			if msg := strings.ReplaceAll(pvf.SectionString(sec, st, sv), "\\n", "\n"); msg != "" {
				detail.Dialogs = append(detail.Dialogs, msg)
			}
		default:
			if sp, ok := specBySection[sec.Name]; ok {
				if sf, ok := buildStatField(sp, sec); ok {
					if sp.base {
						detail.BaseStats = append(detail.BaseStats, sf)
					} else {
						detail.ExtraStats = append(detail.ExtraStats, sf)
					}
				}
			}
		}
	}

	setName, setCodes, setBonuses := parseSetTokens(tokens, st, sv)
	if len(setCodes) > 0 || len(setBonuses) > 0 {
		if setName == "" {
			setName = detail.SetName
		}
		pieces := make([]SetPiece, 0, len(setCodes))
		for _, c := range setCodes {
			pieces = append(pieces, SetPiece{Code: c, Current: c == detail.Summary.Code})
		}
		detail.SetInfo = &SetInfo{
			Name:       setName,
			Source:     "inline",
			SourcePath: detail.Summary.Path,
			Pieces:     pieces,
			Bonuses:    setBonuses,
		}
	}
	return detail
}

func buildStatField(sp statSpec, sec pvf.Section) (StatField, bool) {
	ints := pvf.SectionInts(sec)
	if len(ints) > 0 {
		rawNums := make([]int, len(ints))
		for idx, v := range ints {
			rawNums[idx] = int(v)
		}
		return StatField{
			Section: sp.section,
			Label:   sp.label,
			Value:   formatStatValue(sp, rawNums),
			RawNums: rawNums,
			Color:   sp.color,
		}, true
	}

	for _, tok := range sec.Values {
		if tok.Type == pvf.TokenFloat {
			fv := tok.Float32()
			val := fmt.Sprintf("+%s%s", pvf.FormatFloat(fv), sp.unit)
			if fv < 0 {
				val = fmt.Sprintf("%s%s", pvf.FormatFloat(fv), sp.unit)
			}
			return StatField{
				Section: sp.section,
				Label:   sp.label,
				Value:   val,
				Color:   sp.color,
			}, true
		}
	}
	return StatField{}, false
}

func formatStatValue(sp statSpec, nums []int) string {
	if sp.range2 && len(nums) >= 2 && nums[0] != nums[1] {
		return fmt.Sprintf("+%d ~ +%d%s", nums[1], nums[0], sp.unit)
	}
	v := nums[0]
	if sp.div10 {
		fv := float64(v) / 10.0
		if v >= 0 {
			return fmt.Sprintf("+%.1f%s", fv, sp.unit)
		}
		return fmt.Sprintf("%.1f%s", fv, sp.unit)
	}
	if v >= 0 {
		return fmt.Sprintf("+%d%s", v, sp.unit)
	}
	return fmt.Sprintf("%d%s", v, sp.unit)
}

func TranslateEquipType(tag string) string {
	switch strings.ToLower(strings.TrimSpace(tag)) {
	case "[weapon]":
		return "武器"
	case "[coat]":
		return "上衣"
	case "[pants]":
		return "下装"
	case "[shoulder]":
		return "头肩"
	case "[waist]":
		return "腰带"
	case "[shoes]":
		return "鞋"
	case "[wrist]":
		return "手镯"
	case "[amulet]":
		return "项链"
	case "[ring]":
		return "戒指"
	case "[title name]":
		return "称号"
	case "[support]":
		return "辅助装备"
	case "[magic stone]":
		return "魔法石"
	case "[artifact red]":
		return "宠物装备（红）"
	case "[artifact blue]":
		return "宠物装备（蓝）"
	case "[artifact green]":
		return "宠物装备（绿）"
	case "[creature]":
		return "宠物"
	case "[aurora avatar]":
		return "光环装扮"
	case "[skin avatar]":
		return "皮肤装扮"
	case "[hat avatar]":
		return "帽子装扮"
	case "[hair avatar]":
		return "头发装扮"
	case "[face avatar]":
		return "脸部装扮"
	case "[breast avatar]":
		return "胸部装扮"
	case "[coat avatar]":
		return "上衣装扮"
	case "[pants avatar]":
		return "下装装扮"
	case "[waist avatar]":
		return "腰部装扮"
	case "[shoes avatar]":
		return "鞋子装扮"
	default:
		return strings.Trim(tag, "[]")
	}
}

func TranslateAttachType(tag string) string {
	switch strings.ToLower(strings.TrimSpace(tag)) {
	case "[free]":
		return "可交易"
	case "[trade]":
		return "封装后可交易"
	case "[sealing]":
		return "封装"
	case "[account]":
		return "账号绑定"
	case "[trade delete]":
		return "无法交易"
	default:
		return strings.Trim(tag, "[]")
	}
}

func iconTagPriority(sec string) int {
	switch sec {
	case "[icon]":
		return 5
	case "[big face]":
		return 4
	case "[popup face]":
		return 3
	case "[small face]":
		return 2
	case "[face image]":
		return 1
	default:
		return 0
	}
}

func TranslateNPCRole(tag string) string {
	switch strings.ToLower(strings.TrimSpace(tag)) {
	case "[item shop]":
		return "物品商店"
	case "[upgrade]":
		return "装备强化"
	case "[amplify]":
		return "装备增幅"
	case "[disjoint]":
		return "装备分解"
	case "[enchant]":
		return "附魔"
	case "[repair]":
		return "装备修理"
	case "[random option operate]":
		return "魔法封印"
	case "[mouse register]":
		return "快捷菜单"
	case "[guild]":
		return "公会"
	case "[post]":
		return "邮箱"
	case "[auction]":
		return "拍卖行"
	case "[storage]":
		return "仓库"
	case "[profession]":
		return "副职业"
	default:
		return strings.Trim(tag, "[]")
	}
}

func cleanDialogPrefix(s string) string {
	s = strings.ReplaceAll(s, "\\n", "\n")
	if strings.HasPrefix(s, "<") {
		if end := strings.IndexByte(s, '>'); end > 0 && end < 24 {
			s = s[end+1:]
		}
	}
	return strings.TrimSpace(s)
}

func cleanInlineNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}
