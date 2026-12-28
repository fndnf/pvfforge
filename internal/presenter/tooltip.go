package presenter

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

const (
	KindString    = "string"
	KindInt       = "int"
	KindFloat     = "float"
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

	Unit     string `json:"unit,omitempty"`
	Scale    int    `json:"scale,omitempty"`
	RatioPct bool   `json:"ratio_pct,omitempty"`
	Negate   bool   `json:"negate,omitempty"`
	Hint     string `json:"hint,omitempty"`
	Present  bool   `json:"present"`

	Occurrence  int       `json:"occurrence,omitempty"`
	Extra       []int32   `json:"extra,omitempty"`
	ExtraFloats []float32 `json:"extra_floats,omitempty"`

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
	ArmorTypeLabel  string          `json:"armor_type_label,omitempty"`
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

	EditableFields []EditableField      `json:"editable_fields"`
	SkillBonuses   []SkillBonusView     `json:"skill_bonuses,omitempty"`
	PackageItems   []domain.PackageRow  `json:"package_items,omitempty"`
	SetName             string               `json:"set_name,omitempty"`
	Set                 *domain.SetInfo      `json:"set,omitempty"`
	Effects             *domain.EffectBundle `json:"effects,omitempty"`
	Creature            *domain.CreatureInfo `json:"creature,omitempty"`
	CreatureSpecies     int32                `json:"creature_species,omitempty"`
	CreatureSpeciesName string               `json:"creature_species_name,omitempty"`
	CreatureSpeciesPath string               `json:"creature_species_path,omitempty"`
	BasicExplain        string               `json:"basic_explain,omitempty"`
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

const (
	hintPair     = "第 1 个数为上限，第 2 个数为下限（均为 PVF 原始值）"
	hintTenth    = "PVF 以 0.1% 为单位存储：30 即 +3.0%；也可以直接输入 3.0%"
	hintNegate   = "PVF 中负值表示增加命中率：-2 即 +2%；也可以直接输入 +2%"
	hintRatioPct = "PVF 以小数倍率存储：0.15 即 +15%；也可以直接输入 15%"
)

func statSpecOf(section string) (domain.StatSpec, bool) {
	return domain.LookupStatSpec(section)
}

func editableStatField(sp domain.StatSpec) EditableField {
	group := GroupExtra
	if sp.Base {
		group = GroupBase
	}
	scale := 0
	if sp.Div10 {
		scale = 10
	}
	f := EditableField{
		Key: sp.Section, Section: sp.Section, Label: sp.Label, Kind: KindInt,
		Color: sp.Color, Group: group, Unit: sp.Unit, Scale: scale,
		RatioPct: sp.Mul100, Negate: sp.Negate,
	}
	switch {
	case sp.Range2:
		f.Kind, f.Hint = KindIntPair, hintPair
	case sp.FloatVal:
		f.Kind = KindFloat
	}
	switch {
	case sp.Mul100:
		f.Hint = hintRatioPct
	case sp.Negate:
		f.Hint = hintNegate
	case sp.Div10:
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
		Effects: detail.Effects, Creature: detail.Creature,
		CreatureSpecies: detail.CreatureSpecies, CreatureSpeciesName: detail.CreatureSpeciesName, CreatureSpeciesPath: detail.CreatureSpeciesPath,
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
	v.ArmorTypeLabel = detail.ArmorType
	if v.ArmorTypeLabel == "" && present["[sub type]"] && domain.IsArmorEquipType(v.EquipType) {
		v.ArmorTypeLabel = domain.TranslateArmorType(detail.SubType)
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
	hasBasicExplain := present["[basic explain]"]
	hasExplain := present["[explain]"]
	if hasBasicExplain || !hasExplain {
		add(EditableField{Section: "[basic explain]", Label: "基本说明", Kind: KindMultiline, Group: GroupExplain,
			DisplayValue: shownText(detail.BasicExplain), Value: detail.BasicExplain, Color: "#8FD3FF"})
	}
	if hasExplain {
		add(EditableField{Section: "[explain]", Label: "说明", Kind: KindMultiline, Group: GroupExplain,
			DisplayValue: shownText(detail.Explain), Value: detail.Explain, Color: "#8FD3FF"})
	}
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
		sp = domain.StatSpec{Section: st.Section, Label: st.Label, Color: st.Color}
	}
	f := editableStatField(sp)
	f.Present, f.DisplayValue = true, st.Value
	if total > 1 {
		f.Occurrence = nth
		if nth > 1 {
			f.Key = fmt.Sprintf("%s#%d", st.Section, nth)
		}
	}
	if len(st.RawFloats) > 0 {
		f.Kind = KindFloat
		f.Value = pvf.FormatFloat(st.RawFloats[0])
		if len(st.RawFloats) > 1 {
			f.ExtraFloats = slices.Clone(st.RawFloats[1:])
		}
	} else if len(st.RawNums) > 0 {
		f.Value = strconv.Itoa(st.RawNums[0])
		rest := st.RawNums[1:]
		if f.Kind == KindIntPair && len(rest) > 0 {
			f.Value2 = strconv.Itoa(rest[0])
			rest = rest[1:]
		}
		if f.Kind == KindFloat {
			for _, n := range rest {
				f.ExtraFloats = append(f.ExtraFloats, float32(n))
			}
		} else {
			for _, n := range rest {
				f.Extra = append(f.Extra, int32(n))
			}
		}
	}
	return f
}

func AddableEquipmentStats() []EditableField {
	specs := domain.KnownStatSpecs()
	out := make([]EditableField, 0, len(specs))
	for _, sp := range specs {
		if sp.Equipment {
			out = append(out, editableStatField(sp))
		}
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
	p := workspace.FieldPatch{Section: field.Section, TopLevelOnly: true}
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
	case KindFloat:
		v1, err := field.parseFloat(newVal1)
		if err != nil {
			return p, err
		}
		p.Floats = append([]float32{v1}, field.ExtraFloats...)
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
		hasUnit := strings.HasSuffix(t, f.Unit)
		if !f.Negate || hasUnit {
			shown := strings.TrimSpace(strings.TrimSuffix(t, f.Unit))
			scale := float64(max(f.Scale, 1))
			if x, err := strconv.ParseFloat(shown, 64); err == nil {
				raw := x * scale
				if f.Negate {
					raw = -raw
				}
				if r := math.Round(raw); math.Abs(raw-r) < 1e-6 && r >= math.MinInt32 && r <= math.MaxInt32 {
					return int32(r), nil
				}
			}
		}
	}
	return 0, fmt.Errorf("%s需要填写整数，%q 无效", f.Label, s)
}

func (f EditableField) parseFloat(s string) (float32, error) {
	t := strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(s), ",", ""), "+")
	if t == "" {
		return 0, fmt.Errorf("请填写%s的数值", f.Label)
	}
	hasUnit := f.Unit != "" && strings.HasSuffix(t, f.Unit)
	if hasUnit {
		t = strings.TrimSpace(strings.TrimSuffix(t, f.Unit))
	}
	x, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
		return 0, fmt.Errorf("%s需要填写数值，%q 无效", f.Label, s)
	}
	if hasUnit {
		if f.RatioPct {
			x /= 100.0
		} else if f.Scale > 0 {
			x *= float64(f.Scale)
		}
		if f.Negate {
			x = -x
		}
	}
	if math.Abs(x) > math.MaxFloat32 {
		return 0, fmt.Errorf("%s数值超出范围：%q", f.Label, s)
	}
	if x == 0 {
		x = 0
	}
	return float32(x), nil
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

type SkillDataGroup struct {
	Job       string
	JobLabel  string
	SkillID   int
	SkillName string
	SkillPath string
	Rows      []domain.SkillDataMod
}

func GroupSkillDataMods(mods []domain.SkillDataMod) []SkillDataGroup {
	if len(mods) == 0 {
		return nil
	}
	type key struct {
		job string
		id  int
	}
	idxByKey := make(map[key]int, len(mods))
	var groups []SkillDataGroup
	for _, m := range mods {
		k := key{job: strings.ToLower(strings.TrimSpace(m.Job)), id: m.SkillID}
		if idx, ok := idxByKey[k]; ok {
			groups[idx].Rows = append(groups[idx].Rows, m)
			if groups[idx].SkillName == "" && m.SkillName != "" {
				groups[idx].SkillName = m.SkillName
			}
			if groups[idx].SkillPath == "" && m.SkillPath != "" {
				groups[idx].SkillPath = m.SkillPath
			}
			continue
		}
		idxByKey[k] = len(groups)
		groups = append(groups, SkillDataGroup{
			Job:       m.Job,
			JobLabel:  JobLabel(m.Job),
			SkillID:   m.SkillID,
			SkillName: m.SkillName,
			SkillPath: m.SkillPath,
			Rows:      []domain.SkillDataMod{m},
		})
	}
	return groups
}

func EffectsSummary(eff *domain.EffectBundle) string {
	if eff == nil || eff.Empty() {
		return ""
	}
	var parts []string
	if n := len(eff.Triggers); n > 0 {
		parts = append(parts, fmt.Sprintf("%d 条触发", n))
	}
	if n := len(eff.SkillDataMods); n > 0 {
		parts = append(parts, fmt.Sprintf("%d 项技能修正", n))
	}
	if n := len(eff.AllSkillItems); n > 0 {
		parts = append(parts, fmt.Sprintf("%d 项全技能", n))
	}
	if eff.HasPVP() {
		parts = append(parts, "决斗场另有定义")
	}
	if len(parts) == 0 && len(eff.RawEffects) > 0 {
		parts = append(parts, fmt.Sprintf("%d 项扩展特效", len(eff.RawEffects)))
	}
	if len(parts) == 0 {
		return ""
	}
	return "脚本特效：" + strings.Join(parts, " · ")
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
