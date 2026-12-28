package presenter

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/workspace"
)

const (
	KindString    = "string"
	KindInt       = "int"
	KindIntPair   = "int_pair"
	KindRarity    = "rarity"
	KindMultiline = "multiline"
)

const (
	GroupHeader  = "header"
	GroupBase    = "base"
	GroupExtra   = "extra"
	GroupExplain = "explain"
)

type EditableField struct {
	Key          string `json:"key"`
	Section      string `json:"section"`
	Label        string `json:"label"`
	Kind         string `json:"kind"`
	DisplayValue string `json:"display_value"`
	Value        string `json:"value"`
	Value2       string `json:"value2,omitempty"`
	Color        string `json:"color,omitempty"`
	Group        string `json:"group"`

	Unit    string `json:"unit,omitempty"`
	Scale   int    `json:"scale,omitempty"`
	Hint    string `json:"hint,omitempty"`
	Present bool   `json:"present"`

	Occurrence int     `json:"occurrence,omitempty"`
	Extra      []int32 `json:"extra,omitempty"`

	Newline string `json:"-"`
}

type SkillBonusView struct {
	Job      string `json:"job"`
	JobLabel string `json:"job_label"`
	SkillID  int    `json:"skill_id"`
	Delta    int    `json:"delta"`
	Name     string `json:"name,omitempty"`
}

func (b SkillBonusView) Text() string {
	name := b.Name
	if name == "" {
		name = fmt.Sprintf("技能 #%d", b.SkillID)
	}
	return fmt.Sprintf("%s [%s] 技能等级 %+d", b.JobLabel, name, b.Delta)
}

type TooltipView struct {
	Code            int32           `json:"code"`
	Path            string          `json:"path"`
	Category        domain.Category `json:"category"`
	Name            string          `json:"name"`
	Name2           string          `json:"name2,omitempty"`
	Rarity          int             `json:"rarity"`
	RarityName      string          `json:"rarity_name"`
	RarityColor     string          `json:"rarity_color"`
	EquipType       string          `json:"equip_type,omitempty"`
	EquipTypeLabel  string          `json:"equip_type_label,omitempty"`
	AttachType      string          `json:"attach_type,omitempty"`
	AttachTypeLabel string          `json:"attach_type_label,omitempty"`
	MinLevel        int             `json:"min_level"`
	Grade           int             `json:"grade"`
	UsableJobs      []string        `json:"usable_jobs,omitempty"`
	Price           int             `json:"price"`
	RepairPrice     int             `json:"repair_price"`
	Weight          int             `json:"weight"`
	Durability      int             `json:"durability"`
	CoolTime        int             `json:"cool_time,omitempty"`
	IconPath        string          `json:"icon_path,omitempty"`
	IconIndex       int             `json:"icon_index"`

	EditableFields []EditableField     `json:"editable_fields"`
	SkillBonuses   []SkillBonusView    `json:"skill_bonuses,omitempty"`
	PackageItems   []domain.PackageRow `json:"package_items,omitempty"`
	SetName        string              `json:"set_name,omitempty"`
	Set            *domain.SetInfo     `json:"set,omitempty"`
	BasicExplain   string              `json:"basic_explain,omitempty"`
	DetailExplain  string              `json:"detail_explain,omitempty"`
	FlavorText     string              `json:"flavor_text,omitempty"`
	InfoRows       []domain.InfoRow    `json:"info_rows,omitempty"`
	Dialogs        []string            `json:"dialogs,omitempty"`
}

func (v TooltipView) Field(key string) (EditableField, bool) {
	for _, f := range v.EditableFields {
		if f.Key == key {
			return f, true
		}
	}
	return EditableField{}, false
}

func (v TooltipView) Fields(group string) []EditableField {
	var out []EditableField
	for _, f := range v.EditableFields {
		if f.Group == group {
			out = append(out, f)
		}
	}
	return out
}

type statSpec struct {
	section string
	label   string
	group   string
	pair    bool
	scale   int
	unit    string
	color   string
}

const (
	hintPair  = "第 1 个数为上限，第 2 个数为下限（均为 PVF 原始值）"
	hintTenth = "PVF 以 0.1% 为单位存储：30 即 +3.0%；也可以直接输入 3.0%"
)

var statSpecs = []statSpec{
	{section: "[equipment physical attack]", label: "物理攻击力", group: GroupBase, pair: true},
	{section: "[equipment magical attack]", label: "魔法攻击力", group: GroupBase, pair: true},
	{section: "[separate attack]", label: "独立攻击力", group: GroupBase, pair: true},
	{section: "[equipment physical defense]", label: "物理防御力", group: GroupBase, pair: true},
	{section: "[equipment magical defense]", label: "魔法防御力", group: GroupBase, pair: true},
	{section: "[physical attack]", label: "力量", group: GroupBase},
	{section: "[magical attack]", label: "智力", group: GroupBase},
	{section: "[physical defense]", label: "体力", group: GroupBase},
	{section: "[magical defense]", label: "精神", group: GroupBase},
	{section: "[anti evil]", label: "抗魔值", group: GroupBase, color: "#FF6666"},

	{section: "[HP MAX]", label: "HP 最大值", group: GroupExtra},
	{section: "[MP MAX]", label: "MP 最大值", group: GroupExtra},
	{section: "[attack speed]", label: "攻击速度", group: GroupExtra, scale: 10, unit: "%"},
	{section: "[cast speed]", label: "施放速度", group: GroupExtra, scale: 10, unit: "%"},
	{section: "[move speed]", label: "移动速度", group: GroupExtra, scale: 10, unit: "%"},
	{section: "[physical critical hit]", label: "物理暴击率", group: GroupExtra, unit: "%"},
	{section: "[magical critical hit]", label: "魔法暴击率", group: GroupExtra, unit: "%"},
	{section: "[all elemental attack]", label: "所有属性强化", group: GroupExtra, color: "#FFCC66"},
	{section: "[fire attack]", label: "火属性强化", group: GroupExtra, color: "#FF7755"},
	{section: "[water attack]", label: "冰属性强化", group: GroupExtra, color: "#66CCFF"},
	{section: "[light attack]", label: "光属性强化", group: GroupExtra, color: "#FFEE66"},
	{section: "[dark attack]", label: "暗属性强化", group: GroupExtra, color: "#CC88FF"},
	{section: "[all elemental resistance]", label: "所有属性抗性", group: GroupExtra},
	{section: "[fire resistance]", label: "火属性抗性", group: GroupExtra},
	{section: "[water resistance]", label: "冰属性抗性", group: GroupExtra},
	{section: "[light resistance]", label: "光属性抗性", group: GroupExtra},
	{section: "[dark resistance]", label: "暗属性抗性", group: GroupExtra},
	{section: "[all activestatus resistance]", label: "所有异常状态抗性", group: GroupExtra},
	{section: "[stuck]", label: "命中率", group: GroupExtra, scale: 10, unit: "%"},
	{section: "[stuck resistance]", label: "回避率", group: GroupExtra, scale: 10, unit: "%"},
	{section: "[hit recovery]", label: "硬直", group: GroupExtra},
	{section: "[jump power]", label: "跳跃力", group: GroupExtra},
	{section: "[HP regen speed]", label: "每分钟恢复 HP", group: GroupExtra},
	{section: "[MP regen speed]", label: "每分钟恢复 MP", group: GroupExtra},
	{section: "[inventory limit]", label: "负重上限", group: GroupExtra, unit: "g"},
	{section: "[room list move speed rate]", label: "城镇移动速度", group: GroupExtra, scale: 10, unit: "%"},
}

func statSpecOf(section string) (statSpec, bool) {
	for _, sp := range statSpecs {
		if sp.section == section {
			return sp, true
		}
	}
	return statSpec{}, false
}

func (sp statSpec) field() EditableField {
	f := EditableField{
		Key: sp.section, Section: sp.section, Label: sp.label, Kind: KindInt,
		Color: sp.color, Group: sp.group, Unit: sp.unit, Scale: sp.scale,
	}
	if sp.pair {
		f.Kind, f.Hint = KindIntPair, hintPair
	}
	if sp.scale == 10 {
		f.Hint = hintTenth
	}
	return f
}

func BuildTooltipView(detail domain.ItemDetail) TooltipView {
	sum := detail.Summary
	rar := domain.RarityMeta(sum.Rarity)
	v := TooltipView{
		Code: sum.Code, Path: sum.Path, Category: sum.Category, Name: sum.Name, Name2: sum.Name2,
		Rarity: sum.Rarity, RarityName: rar.Name, RarityColor: rar.Color,
		AttachType: detail.AttachType, MinLevel: sum.MinLevel, Grade: sum.Grade,
		Price: detail.Price, RepairPrice: detail.RepairPrice, Weight: detail.Weight,
		Durability: detail.Durability, CoolTime: detail.CoolTime,
		IconPath: sum.IconPath, IconIndex: sum.IconIndex,
		PackageItems: slices.Clone(detail.PackageItems), SetName: detail.SetName, Set: detail.SetInfo,
		BasicExplain: detail.BasicExplain, DetailExplain: detail.DetailExplain, FlavorText: detail.FlavorText,
		InfoRows: slices.Clone(detail.InfoRows), Dialogs: slices.Clone(detail.Dialogs),
	}
	v.EquipType = sum.EquipType
	if v.EquipType == "" {
		v.EquipType = sum.StackableType
	}
	if v.EquipType != "" {
		v.EquipTypeLabel = equipTypeLabel(v.EquipType)
	}
	if v.AttachType != "" {
		v.AttachTypeLabel = domain.TranslateAttachType(v.AttachType)
	}
	for _, j := range detail.UsableJobs {
		v.UsableJobs = append(v.UsableJobs, JobLabel(j))
	}
	for _, b := range detail.SkillBonuses {
		v.SkillBonuses = append(v.SkillBonuses, SkillBonusView{
			Job: b.Job, JobLabel: JobLabel(b.Job), SkillID: b.SkillID, Delta: b.Delta, Name: b.Label,
		})
	}

	present := make(map[string]bool, len(detail.SectionNames))
	for _, n := range detail.SectionNames {
		present[n] = true
	}
	isItem := sum.Category == domain.CategoryEquipment || sum.Category == domain.CategoryStackable

	add := func(f EditableField) {
		f.Key, f.Present = f.Section, present[f.Section]
		if f.Present || isItem {
			v.EditableFields = append(v.EditableFields, f)
		}
	}
	number := func(section, label, group string, n int, display string) {
		f := EditableField{Section: section, Label: label, Kind: KindInt, Group: group, DisplayValue: display}
		if present[section] {
			f.Value = strconv.Itoa(n)
		}
		add(f)
	}

	name := EditableField{Section: "[name]", Label: "名称", Kind: KindString, Group: GroupHeader, Color: rar.Color}
	if present["[name]"] {
		name.DisplayValue, name.Value = sum.Name, sum.Name
	}
	add(name)
	add(EditableField{
		Section: "[rarity]", Label: "品级", Kind: KindRarity, Group: GroupHeader,
		DisplayValue: rar.Name, Value: strconv.Itoa(sum.Rarity), Color: rar.Color,
	})
	number("[minimum level]", "使用等级", GroupHeader, sum.MinLevel, fmt.Sprintf("Lv.%d 以上可以使用", sum.MinLevel))
	number("[grade]", "物品等级", GroupHeader, sum.Grade, strconv.Itoa(sum.Grade))
	number("[price]", "价格", GroupHeader, detail.Price, groupDigits(detail.Price)+" 金币")

	seen := make(map[string]int)
	total := make(map[string]int)
	stats := slices.Concat(detail.BaseStats, detail.ExtraStats)
	for _, st := range stats {
		total[st.Section]++
	}
	for _, st := range stats {
		seen[st.Section]++
		v.EditableFields = append(v.EditableFields, statField(st, seen[st.Section], total[st.Section]))
	}

	if present["[field name]"] || sum.Category == domain.CategoryNPC {
		v.EditableFields = append(v.EditableFields, EditableField{
			Key: "[field name]", Section: "[field name]", Label: "地图显示名", Kind: KindString, Group: GroupHeader,
			DisplayValue: detail.FieldName, Value: detail.FieldName, Present: present["[field name]"],
		})
	}
	if present["[quest speech]"] || sum.Category == domain.CategoryNPC {
		v.EditableFields = append(v.EditableFields, EditableField{
			Key: "[quest speech]", Section: "[quest speech]", Label: "任务台词", Kind: KindMultiline, Group: GroupExplain,
			DisplayValue: shownText(detail.QuestSpeech), Value: detail.QuestSpeech, Color: "#F2D388", Present: present["[quest speech]"],
		})
	}
	add(EditableField{Section: "[basic explain]", Label: "基本说明", Kind: KindMultiline, Group: GroupExplain,
		DisplayValue: shownText(detail.BasicExplain), Value: detail.BasicExplain, Color: "#8FD3FF"})
	add(EditableField{Section: "[flavor text]", Label: "背景描述", Kind: KindMultiline, Group: GroupExplain,
		DisplayValue: shownText(detail.FlavorText), Value: detail.FlavorText, Color: "#9A9385"})
	return v
}

func shownText(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "%%", "%")
}

func statField(st domain.StatField, nth, total int) EditableField {
	sp, known := statSpecOf(st.Section)
	if !known {
		sp = statSpec{section: st.Section, label: st.Label, group: GroupExtra, color: st.Color}
	}
	f := sp.field()
	f.Present, f.DisplayValue = true, st.Value
	if total > 1 {
		f.Occurrence = nth
		if nth > 1 {
			f.Key = fmt.Sprintf("%s#%d", st.Section, nth)
		}
	}
	if len(st.RawNums) > 0 {
		f.Value = strconv.Itoa(st.RawNums[0])
		rest := st.RawNums[1:]
		if f.Kind == KindIntPair && len(rest) > 0 {
			f.Value2 = strconv.Itoa(rest[0])
			rest = rest[1:]
		}
		for _, n := range rest {
			f.Extra = append(f.Extra, int32(n))
		}
	}
	return f
}

func AddableEquipmentStats() []EditableField {
	out := make([]EditableField, 0, len(statSpecs))
	for _, sp := range statSpecs {
		out = append(out, sp.field())
	}
	return out
}

func MissingStats(v TooltipView) []EditableField {
	has := make(map[string]bool, len(v.EditableFields))
	for _, f := range v.EditableFields {
		has[f.Section] = true
	}
	return slices.DeleteFunc(AddableEquipmentStats(), func(f EditableField) bool { return has[f.Section] })
}

func RarityOptions() []domain.RarityInfo {
	out := make([]domain.RarityInfo, 8)
	for i := range out {
		out[i] = domain.RarityMeta(i)
	}
	return out
}

func BuildFieldPatch(field EditableField, newVal1, newVal2 string) (workspace.FieldPatch, error) {
	p := workspace.FieldPatch{Section: field.Section}
	if field.Section == "" {
		return p, errors.New("该字段没有对应的 PVF 标签")
	}
	if field.Occurrence > 1 {
		p.Occurrence = field.Occurrence
	}
	switch field.Kind {
	case KindString, KindMultiline:
		if strings.Contains(newVal1, "`") {
			return p, fmt.Errorf("%s不能包含反引号 `", field.Label)
		}
		text := strings.ReplaceAll(strings.ReplaceAll(newVal1, "\r\n", "\n"), "\r", "\n")
		if field.Kind == KindMultiline {
			nl := field.Newline
			if nl == "" {
				nl = "\r\n"
			}
			p.Strings = []string{strings.ReplaceAll(text, "\n", nl)}
			return p, nil
		}
		text = strings.TrimSpace(text)
		if text == "" {
			return p, fmt.Errorf("%s不能为空", field.Label)
		}
		if strings.Contains(text, "\n") {
			return p, fmt.Errorf("%s不能换行", field.Label)
		}
		p.Strings = []string{text}
		return p, nil
	case KindInt, KindRarity, KindIntPair:
		v1, err := field.parseInt(newVal1)
		if err != nil {
			return p, err
		}
		if field.Kind == KindRarity && v1 < 0 {
			return p, errors.New("品级不能为负数")
		}
		p.Ints = []int32{v1}
		if field.Kind == KindIntPair {
			if strings.TrimSpace(newVal2) != "" {
				v2, err := field.parseInt(newVal2)
				if err != nil {
					return p, err
				}
				p.Ints = append(p.Ints, v2)
			} else if field.Value2 != "" {
				return p, fmt.Errorf("%s需要填写两个数值", field.Label)
			}
		}
		p.Ints = append(p.Ints, field.Extra...)
		return p, nil
	}
	return p, fmt.Errorf("不支持的字段类型 %q", field.Kind)
}

func (f EditableField) parseInt(s string) (int32, error) {
	t := strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(s), ",", ""), "+")
	if t == "" {
		return 0, fmt.Errorf("请填写%s的数值", f.Label)
	}
	if n, err := strconv.ParseInt(t, 10, 32); err == nil {
		return int32(n), nil
	}
	if f.Unit != "" {
		shown := strings.TrimSpace(strings.TrimSuffix(t, f.Unit))
		scale := float64(max(f.Scale, 1))
		if x, err := strconv.ParseFloat(shown, 64); err == nil {
			raw := x * scale
			if r := math.Round(raw); math.Abs(raw-r) < 1e-6 && r >= math.MinInt32 && r <= math.MaxInt32 {
				return int32(r), nil
			}
		}
	}
	return 0, fmt.Errorf("%s需要填写整数，%q 无效", f.Label, s)
}

func equipTypeLabel(tag string) string {
	switch strings.ToLower(strings.TrimSpace(tag)) {
	case "[waste]":
		return "消耗品"
	case "[material]":
		return "材料"
	case "[quest]":
		return "任务物品"
	case "[recipe]":
		return "设计图"
	case "[booster]", "[package]", "[booster selection]", "[only effect booster]":
		return "礼盒"
	case "[etc]":
		return "其他"
	}
	return domain.TranslateEquipType(tag)
}

var jobLabels = map[string]string{
	"[all]": "所有职业", "[common]": "通用", "[swordman]": "鬼剑士", "[fighter]": "格斗家（女）", "[at fighter]": "格斗家（男）",
	"[gunner]": "神枪手（男）", "[at gunner]": "神枪手（女）", "[mage]": "魔法师（女）", "[at mage]": "魔法师（男）",
	"[priest]": "圣职者", "[thief]": "暗夜使者", "[demonic swordman]": "黑暗武士", "[creator mage]": "缔造者",
}

func JobLabel(tag string) string {
	if l, ok := jobLabels[strings.ToLower(strings.TrimSpace(tag))]; ok {
		return l
	}
	return strings.Trim(tag, "[]")
}

func groupDigits(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		return "-" + s
	}
	return s
}
