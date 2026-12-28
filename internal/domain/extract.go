package domain

import (
	"fmt"
	"math"
	"path"
	"strconv"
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

// StatSpec describes a known equipment/item stat tag and how its raw PVF value
// is scaled and presented. Shared across domain extraction, effect parsing, and
// presenter tooltip editing so display and round-trip rules never drift.
type StatSpec struct {
	Section   string
	Label     string
	Base      bool
	Equipment bool // selectable in equipment "+ 新增属性" menu
	Unit      string
	Div10     bool
	Mul100    bool
	Negate    bool
	FloatVal  bool
	Range2    bool
	Color     string
}

var knownStatSpecs = []StatSpec{
	{Section: "[equipment physical attack]", Label: "物理攻击力", Base: true, Equipment: true, Range2: true},
	{Section: "[equipment magical attack]", Label: "魔法攻击力", Base: true, Equipment: true, Range2: true},
	{Section: "[separate attack]", Label: "独立攻击力", Base: true, Equipment: true, Range2: true},
	{Section: "[equipment physical defense]", Label: "物理防御力", Base: true, Equipment: true, Range2: true},
	{Section: "[equipment magical defense]", Label: "魔法防御力", Base: true, Equipment: true, Range2: true},
	{Section: "[physical attack]", Label: "力量", Base: true, Equipment: true},
	{Section: "[magical attack]", Label: "智力", Base: true, Equipment: true},
	{Section: "[physical defense]", Label: "体力", Base: true, Equipment: true},
	{Section: "[magical defense]", Label: "精神", Base: true, Equipment: true},
	{Section: "[anti evil]", Label: "抗魔值", Base: true, Equipment: true, Color: "#FF6666"},
	{Section: "[creature physical attack]", Label: "宠物物理攻击力", Base: true},
	{Section: "[creature magical attack]", Label: "宠物魔法攻击力", Base: true},

	{Section: "[HP MAX]", Label: "HP 最大值", Equipment: true},
	{Section: "[MP MAX]", Label: "MP 最大值", Equipment: true},
	{Section: "[attack speed]", Label: "攻击速度", Equipment: true, Unit: "%", Div10: true},
	{Section: "[cast speed]", Label: "施放速度", Equipment: true, Unit: "%", Div10: true},
	{Section: "[move speed]", Label: "移动速度", Equipment: true, Unit: "%", Div10: true},
	{Section: "[physical critical hit]", Label: "物理暴击率", Equipment: true, Unit: "%"},
	{Section: "[magical critical hit]", Label: "魔法暴击率", Equipment: true, Unit: "%"},
	{Section: "[all elemental attack]", Label: "所有属性强化", Equipment: true, Color: "#FFCC66"},
	{Section: "[fire attack]", Label: "火属性强化", Equipment: true, Color: "#FF7755"},
	{Section: "[water attack]", Label: "冰属性强化", Equipment: true, Color: "#66CCFF"},
	{Section: "[light attack]", Label: "光属性强化", Equipment: true, Color: "#FFEE66"},
	{Section: "[dark attack]", Label: "暗属性强化", Equipment: true, Color: "#CC88FF"},
	{Section: "[all elemental resistance]", Label: "所有属性抗性", Equipment: true},
	{Section: "[fire resistance]", Label: "火属性抗性", Equipment: true},
	{Section: "[water resistance]", Label: "冰属性抗性", Equipment: true},
	{Section: "[light resistance]", Label: "光属性抗性", Equipment: true},
	{Section: "[dark resistance]", Label: "暗属性抗性", Equipment: true},
	{Section: "[all activestatus resistance]", Label: "所有异常状态抗性", Equipment: true},
	{Section: "[stuck]", Label: "命中率", Equipment: true, Unit: "%", Negate: true},
	{Section: "[stuck resistance]", Label: "回避率", Equipment: true, Unit: "%", Div10: true},
	{Section: "[hit recovery]", Label: "硬直", Equipment: true},
	{Section: "[jump power]", Label: "跳跃力", Equipment: true},
	{Section: "[HP regen speed]", Label: "每分钟恢复 HP", Equipment: true},
	{Section: "[MP regen speed]", Label: "每分钟恢复 MP", Equipment: true},
	{Section: "[inventory limit]", Label: "负重上限", Equipment: true, Unit: "g"},
	{Section: "[room list move speed rate]", Label: "城镇移动速度", Equipment: true, Unit: "%", Mul100: true, FloatVal: true},
}

var (
	statSpecBySection map[string]StatSpec
	statSpecByLower   map[string]StatSpec
)

func init() {
	statSpecBySection = make(map[string]StatSpec, len(knownStatSpecs))
	statSpecByLower = make(map[string]StatSpec, len(knownStatSpecs))
	for _, sp := range knownStatSpecs {
		statSpecBySection[sp.Section] = sp
		name := strings.ToLower(strings.Trim(sp.Section, "[]"))
		statSpecByLower[name] = sp
	}
}

func KnownStatSpecs() []StatSpec { return knownStatSpecs }

func LookupStatSpec(section string) (StatSpec, bool) {
	if sp, ok := statSpecBySection[section]; ok {
		return sp, true
	}
	name := strings.ToLower(strings.TrimSpace(strings.Trim(section, "[]")))
	sp, ok := statSpecByLower[name]
	return sp, ok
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

	seenSec := make(map[string]struct{}, len(secs))
	var hasSubType bool
	var itemGroupName string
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
				hasSubType = true
			}
		case "[item group name]":
			itemGroupName = pvf.SectionString(sec, st, sv)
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
		case "[creature species]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 && ints[0] > 0 {
				detail.CreatureSpecies = ints[0]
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
			detail.Explain = strings.ReplaceAll(pvf.SectionString(sec, st, sv), "\\n", "\n")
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
			if detail.Summary.Category != CategoryCreature {
				if sp, ok := LookupStatSpec(sec.Name); ok {
					if sf, ok := buildStatField(sp, sec); ok {
						if sp.Base {
							detail.BaseStats = append(detail.BaseStats, sf)
						} else {
							detail.ExtraStats = append(detail.ExtraStats, sf)
						}
					}
				}
			}
		}
	}

	if detail.Summary.Category == CategoryCreature {
		detail.Creature = parseCreatureInfo(detail.Summary.Path, secs, st, sv)
	}

	if IsArmorEquipType(detail.Summary.EquipType) {
		if hasSubType {
			detail.ArmorType = TranslateArmorType(detail.SubType)
		}
		if detail.ArmorType == "" && itemGroupName != "" {
			detail.ArmorType = ArmorTypeFromItemGroup(itemGroupName)
		}
	}

	if detail.BasicExplain == "" && detail.Explain != "" {
		detail.BasicExplain = detail.Explain
	}
	detail.Effects = parseEffectBundleFromTokens(tokens, st, sv)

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

func buildStatField(sp StatSpec, sec pvf.Section) (StatField, bool) {
	ints := pvf.SectionInts(sec)
	if len(ints) > 0 {
		rawNums := make([]int, len(ints))
		for idx, v := range ints {
			rawNums[idx] = int(v)
		}
		return StatField{
			Section: sp.Section,
			Label:   sp.Label,
			Value:   formatStatValue(sp, rawNums),
			RawNums: rawNums,
			Color:   sp.Color,
		}, true
	}

	var rawFloats []float32
	for _, tok := range sec.Values {
		if tok.Type == pvf.TokenFloat {
			rawFloats = append(rawFloats, tok.Float32())
		}
	}
	if len(rawFloats) > 0 {
		return StatField{
			Section:   sp.Section,
			Label:     sp.Label,
			Value:     formatFloatStatValue(sp, rawFloats[0]),
			RawFloats: rawFloats,
			Color:     sp.Color,
		}, true
	}
	return StatField{}, false
}

func formatFloatStatValue(sp StatSpec, raw float32) string {
	fv := float64(raw)
	if sp.Negate {
		fv = -fv
	}
	var num string
	switch {
	case sp.Mul100:
		fv = math.Round(fv*10000) / 100
		if fv == 0 {
			fv = 0
		}
		num = strconv.FormatFloat(fv, 'f', -1, 64)
	case sp.Div10:
		fv = math.Round(fv*100) / 1000
		if fv == 0 {
			fv = 0
		}
		num = strconv.FormatFloat(fv, 'f', -1, 64)
	default:
		if fv == 0 {
			fv = 0
		}
		num = pvf.FormatFloat(float32(fv))
	}
	if fv >= 0 {
		return fmt.Sprintf("+%s%s", num, sp.Unit)
	}
	return fmt.Sprintf("%s%s", num, sp.Unit)
}

func formatStatValue(sp StatSpec, nums []int) string {
	if sp.Range2 && len(nums) >= 2 && nums[0] != nums[1] {
		return fmt.Sprintf("+%d ~ +%d%s", nums[1], nums[0], sp.Unit)
	}
	v := nums[0]
	if sp.Negate {
		v = -v
	}
	if sp.Mul100 {
		v *= 100
	}
	if sp.Div10 {
		fv := float64(v) / 10.0
		if v >= 0 {
			return fmt.Sprintf("+%.1f%s", fv, sp.Unit)
		}
		return fmt.Sprintf("%.1f%s", fv, sp.Unit)
	}
	if v >= 0 {
		return fmt.Sprintf("+%d%s", v, sp.Unit)
	}
	return fmt.Sprintf("%d%s", v, sp.Unit)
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

func IsArmorEquipType(tag string) bool {
	switch strings.ToLower(strings.TrimSpace(tag)) {
	case "[coat]", "[pants]", "[shoulder]", "[waist]", "[shoes]":
		return true
	default:
		return false
	}
}

func TranslateArmorType(subType int) string {
	switch subType {
	case 0:
		return "布甲"
	case 1:
		return "皮甲"
	case 2:
		return "轻甲"
	case 3:
		return "重甲"
	case 4:
		return "板甲"
	default:
		return ""
	}
}

func ArmorTypeFromItemGroup(group string) string {
	g := strings.ToLower(strings.TrimSpace(group))
	switch {
	case g == "cloth" || strings.HasPrefix(g, "cl "):
		return "布甲"
	case g == "leather" || strings.HasPrefix(g, "lt "):
		return "皮甲"
	case g == "larmor" || strings.HasPrefix(g, "la "):
		return "轻甲"
	case g == "harmor" || strings.HasPrefix(g, "ha "):
		return "重甲"
	case g == "plate" || strings.HasPrefix(g, "mt "):
		return "板甲"
	default:
		return ""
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
