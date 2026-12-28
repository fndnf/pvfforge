package domain

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"pvfforge/internal/pvf"
)

// LineSpan locates a parsed effect or atom in the decompiled script text (1-based lines).
type LineSpan struct {
	StartLine int `json:"start_line,omitempty"`
	EndLine   int `json:"end_line,omitempty"`
}

// EffectAtom represents one condition, action, or fallback tag inside an effect block.
// Text is empty when the tag or its argument signature is unrecognized; Raw always
// preserves the original tag and arguments so zero tokens are lost.
type EffectAtom struct {
	Tag      string   `json:"tag"`
	Kind     string   `json:"kind,omitempty"`
	Text     string   `json:"text,omitempty"`
	Raw      string   `json:"raw,omitempty"`
	Span     LineSpan `json:"span,omitempty"`
	RefKind  string   `json:"ref_kind,omitempty"`
	RefJob   string   `json:"ref_job,omitempty"`
	RefID    int32    `json:"ref_id,omitempty"`
	RefName  string   `json:"ref_name,omitempty"`
	RefPath  string   `json:"ref_path,omitempty"`
	RefCount int      `json:"ref_count,omitempty"`
	RefNote  string   `json:"ref_note,omitempty"`
}

// TriggerBranch represents one [then] branch (a single branch for [if]+[then],
// or multiple weighted branches for [if]+[multiple then]).
type TriggerBranch struct {
	Weight      *float32     `json:"weight,omitempty"`
	Target      string       `json:"target,omitempty"`
	Probability *int         `json:"probability,omitempty"`
	Duration    string       `json:"duration,omitempty"`
	PvpNotes    []string     `json:"pvp_notes,omitempty"`
	Actions     []EffectAtom `json:"actions,omitempty"`
	Span        LineSpan     `json:"span,omitempty"`
}

// TriggerEffect represents a paired [if] + [then]/[multiple then] rule,
// or an orphan/unclosed block with Issues recorded.
type TriggerEffect struct {
	Index      int             `json:"index"`
	Scope      string          `json:"scope,omitempty"`
	Cooltime   string          `json:"cooltime,omitempty"`
	Modules    []string        `json:"modules,omitempty"`
	Conditions []EffectAtom    `json:"conditions,omitempty"`
	Branches   []TriggerBranch `json:"branches,omitempty"`
	IsMultiple bool            `json:"is_multiple,omitempty"`
	Issues     []string        `json:"issues,omitempty"`
	Span       LineSpan        `json:"span,omitempty"`
}

// SkillDataMod represents one 7-column row from [skill data up].
type SkillDataMod struct {
	Job       string   `json:"job"`
	SkillID   int      `json:"skill_id"`
	SkillName string   `json:"skill_name,omitempty"`
	SkillPath string   `json:"skill_path,omitempty"`
	Scope     string   `json:"scope"`
	Zone      string   `json:"zone"`
	ColIndex  int      `json:"col_index"`
	ColHint   string   `json:"col_hint,omitempty"`
	Op        string   `json:"op"`
	Value     int      `json:"value"`
	Text      string   `json:"text"`
	Span      LineSpan `json:"span,omitempty"`
}

// AllSkillBonus represents one [all skill item] range bonus (nested or flat).
type AllSkillBonus struct {
	Job        string   `json:"job"`
	GrowType   int      `json:"grow_type,omitempty"`
	MinLevel   int      `json:"min_level"`
	MaxLevel   int      `json:"max_level"`
	Delta      int      `json:"delta"`
	ExtraConds []string `json:"extra_conds,omitempty"`
	Text       string   `json:"text"`
	Span       LineSpan `json:"span,omitempty"`
}

// EffectBundle holds structured complex effects for an equipment/item or set bonus tier.
type EffectBundle struct {
	ElementalProps []string        `json:"elemental_props,omitempty"`
	AllSkillItems  []AllSkillBonus `json:"all_skill_items,omitempty"`
	SkillDataMods  []SkillDataMod  `json:"skill_data_mods,omitempty"`
	SkillDataSpan  LineSpan        `json:"skill_data_span,omitempty"`
	Triggers       []TriggerEffect `json:"triggers,omitempty"`
	PvpStats       []StatField     `json:"pvp_stats,omitempty"`
	PvpTriggers    []TriggerEffect `json:"pvp_triggers,omitempty"`
	PvpSkillMods   []SkillDataMod  `json:"pvp_skill_mods,omitempty"`
	PvpSpan        LineSpan        `json:"pvp_span,omitempty"`
	RawEffects     []EffectAtom    `json:"raw_effects,omitempty"`
}

func (b *EffectBundle) Empty() bool {
	if b == nil {
		return true
	}
	return len(b.ElementalProps) == 0 &&
		len(b.AllSkillItems) == 0 &&
		len(b.SkillDataMods) == 0 &&
		len(b.Triggers) == 0 &&
		len(b.PvpStats) == 0 &&
		len(b.PvpTriggers) == 0 &&
		len(b.PvpSkillMods) == 0 &&
		len(b.RawEffects) == 0
}

func (b *EffectBundle) HasPVP() bool {
	if b == nil {
		return false
	}
	return len(b.PvpStats) > 0 || len(b.PvpTriggers) > 0 || len(b.PvpSkillMods) > 0
}

func parseEffectBundleFromTokens(tokens []pvf.Token, st *pvf.StringTable, sv *pvf.StringView) *EffectBundle {
	doc, lines := newEffectDoc(tokens, st, sv)
	if doc == nil {
		return nil
	}
	ep := &effectParser{doc: doc, lines: lines}
	bundle := ep.parseScope(-1, true)
	if bundle.Empty() {
		return nil
	}
	return bundle
}

func newEffectDoc(tokens []pvf.Token, st *pvf.StringTable, sv *pvf.StringView) (*scriptDoc, []int) {
	if len(tokens) == 0 || st == nil {
		return nil, nil
	}
	_, lines := pvf.DecompileTokensWithLines(tokens, st, sv)
	d := &scriptDoc{
		tokens: make([]pvf.Token, len(tokens)),
		st:     pvf.NewStringTable(pvf.EncodingUTF8),
		sv:     sv,
	}
	for i, t := range tokens {
		d.tokens[i] = t
		switch t.Type {
		case pvf.TokenSection, pvf.TokenString, pvf.TokenCommand, pvf.TokenCommandSeparator, pvf.TokenStringLink:
			s, ok := st.Get(int(t.Value))
			if !ok && t.Type == pvf.TokenSection {
				s = fmt.Sprintf("[<missing:%d>]", t.Value)
			}
			d.tokens[i].Value = d.intern(s)
		}
	}
	d.index()
	return d, lines
}

type effectParser struct {
	doc   *scriptDoc
	lines []int
}

func (p *effectParser) lineOf(tokIdx int) int {
	if tokIdx < 0 || tokIdx >= len(p.lines) {
		return 0
	}
	return p.lines[tokIdx]
}

func (p *effectParser) nodeSpan(nodeIdx int) LineSpan {
	n := p.doc.nodes[nodeIdx]
	endTok := n.after - 1
	if endTok < n.tag {
		endTok = n.tag
	}
	return LineSpan{
		StartLine: p.lineOf(n.tag),
		EndLine:   p.lineOf(endTok),
	}
}

func (p *effectParser) children(parent int) []int {
	var out []int
	for i := range p.doc.nodes {
		if p.doc.nodes[i].parent == parent {
			out = append(out, i)
		}
	}
	return out
}

func (p *effectParser) origTag(nodeIdx int) string {
	return p.doc.text(p.doc.tokens[p.doc.nodes[nodeIdx].tag])
}

func (p *effectParser) parseScope(parent int, allowPVP bool) *EffectBundle {
	b := &EffectBundle{}
	kids := p.children(parent)
	trigIdx := 0

	for i := 0; i < len(kids); i++ {
		ni := kids[i]
		n := p.doc.nodes[ni]
		switch n.name {
		case "[elemental property]":
			for _, v := range p.doc.values(ni) {
				if v.isStr() {
					if label := translateElementalProp(v.Str); label != "" {
						b.ElementalProps = append(b.ElementalProps, label)
					}
				}
			}

		case "[all skill item container]":
			for _, child := range p.children(ni) {
				if p.doc.nodes[child].name == "[all skill item]" {
					p.parseAllSkillItem(child, b)
				}
			}

		case "[all skill item]":
			p.parseAllSkillItem(ni, b)

		case "[skill data up]":
			mods, raw := p.parseSkillDataUp(ni)
			if len(mods) > 0 {
				if b.SkillDataSpan.StartLine == 0 {
					b.SkillDataSpan = p.nodeSpan(ni)
				}
				b.SkillDataMods = append(b.SkillDataMods, mods...)
			}
			b.RawEffects = append(b.RawEffects, raw...)

		case "[item aura]", "[aura ability]", "[active status control info]":
			b.RawEffects = append(b.RawEffects, p.parseStandaloneEffect(ni))

		case "[pvp]":
			if allowPVP && n.closed {
				if b.PvpSpan.StartLine == 0 {
					b.PvpSpan = p.nodeSpan(ni)
				}
				p.parsePVPBlock(ni, b)
			}

		case "[if]":
			trigIdx++
			tr := TriggerEffect{Index: trigIdx, Span: p.nodeSpan(ni)}
			if !n.closed {
				tr.Issues = append(tr.Issues, "[if] 缺少闭合标签 [/if]")
			}
			p.parseIfNode(ni, &tr)
			if i+1 < len(kids) {
				nextNode := p.doc.nodes[kids[i+1]]
				if nextNode.name == "[then]" {
					thenIdx := kids[i+1]
					i++
					thenSpan := p.nodeSpan(thenIdx)
					if thenSpan.EndLine > tr.Span.EndLine {
						tr.Span.EndLine = thenSpan.EndLine
					}
					if !nextNode.closed {
						tr.Issues = append(tr.Issues, "[then] 缺少闭合标签 [/then]")
					}
					tr.Branches = append(tr.Branches, p.parseThenNode(thenIdx))
				} else if nextNode.name == "[multiple then]" {
					mtIdx := kids[i+1]
					i++
					tr.IsMultiple = true
					mtSpan := p.nodeSpan(mtIdx)
					if mtSpan.EndLine > tr.Span.EndLine {
						tr.Span.EndLine = mtSpan.EndLine
					}
					if !nextNode.closed {
						tr.Issues = append(tr.Issues, "[multiple then] 缺少闭合标签 [/multiple then]")
					}
					p.parseMultipleThen(mtIdx, &tr)
				} else {
					tr.Issues = append(tr.Issues, "[if] 后未紧跟 [then]")
				}
			} else {
				tr.Issues = append(tr.Issues, "[if] 后缺少 [then]")
			}
			b.Triggers = append(b.Triggers, tr)

		case "[then]":
			trigIdx++
			tr := TriggerEffect{
				Index:  trigIdx,
				Span:   p.nodeSpan(ni),
				Issues: []string{"独立的 [then]（前面没有 [if]）"},
			}
			if !n.closed {
				tr.Issues = append(tr.Issues, "[then] 缺少闭合标签 [/then]")
			}
			tr.Branches = append(tr.Branches, p.parseThenNode(ni))
			b.Triggers = append(b.Triggers, tr)

		case "[multiple then]":
			trigIdx++
			tr := TriggerEffect{
				Index:      trigIdx,
				IsMultiple: true,
				Span:       p.nodeSpan(ni),
				Issues:     []string{"独立的 [multiple then]（前面没有 [if]）"},
			}
			if !n.closed {
				tr.Issues = append(tr.Issues, "[multiple then] 缺少闭合标签 [/multiple then]")
			}
			p.parseMultipleThen(ni, &tr)
			b.Triggers = append(b.Triggers, tr)
		}
	}
	return b
}

func (p *effectParser) parsePVPBlock(pvpNode int, b *EffectBundle) {
	sub := p.parseScope(pvpNode, false)
	for i := range sub.Triggers {
		sub.Triggers[i].Scope = "pvp"
	}
	b.PvpTriggers = append(b.PvpTriggers, sub.Triggers...)
	b.PvpSkillMods = append(b.PvpSkillMods, sub.SkillDataMods...)

	for _, child := range p.children(pvpNode) {
		cn := p.doc.nodes[child]
		sp, ok := LookupStatSpec(cn.name)
		if !ok {
			continue
		}
		sec := pvf.Section{
			Name:   sp.Section,
			Values: p.doc.tokens[cn.start:cn.end],
		}
		if sf, ok := buildStatField(sp, sec); ok {
			b.PvpStats = append(b.PvpStats, sf)
		}
	}
}

func (p *effectParser) parseAllSkillItem(nodeIdx int, b *EffectBundle) {
	n := p.doc.nodes[nodeIdx]
	span := p.nodeSpan(nodeIdx)
	kids := p.children(nodeIdx)
	if len(kids) == 0 {
		// Legacy flat 4-tuple: job, minLv, maxLv, delta
		vals := p.doc.values(nodeIdx)
		parsed := 0
		for i := 0; i+3 < len(vals); i += 4 {
			if vals[i].isStr() && vals[i+1].isNum() && vals[i+2].isNum() && vals[i+3].isNum() {
				bonus := AllSkillBonus{
					Job:      vals[i].Str,
					MinLevel: int(vals[i+1].Num),
					MaxLevel: int(vals[i+2].Num),
					Delta:    int(vals[i+3].Num),
					Span:     span,
				}
				bonus.Text = formatAllSkillBonus(bonus)
				b.AllSkillItems = append(b.AllSkillItems, bonus)
				parsed += 4
			}
		}
		if parsed != len(vals) && len(vals) > 0 {
			b.RawEffects = append(b.RawEffects, p.rawAtom(nodeIdx, "raw"))
		}
		return
	}

	// Nested modern format:
	// [item growtype] job growType
	// [skill apply condition]
	//   [skill group] ...
	//   [lower bound level] min
	//   [upper bound level] max
	//   [value] delta
	//   [extra condition] ... [/extra condition]
	// [/skill apply condition]
	var bonus AllSkillBonus
	bonus.Span = span
	hasDelta := false
	for _, c := range kids {
		cn := p.doc.nodes[c]
		switch cn.name {
		case "[item growtype]":
			vals := p.doc.values(c)
			if len(vals) >= 1 && vals[0].isStr() {
				bonus.Job = vals[0].Str
			}
			if len(vals) >= 2 && vals[1].isNum() {
				bonus.GrowType = int(vals[1].Num)
			}
		case "[skill apply condition]":
			for _, sc := range p.children(c) {
				scn := p.doc.nodes[sc]
				vals := p.doc.values(sc)
				switch scn.name {
				case "[lower bound level]":
					if len(vals) >= 1 && vals[0].isNum() {
						bonus.MinLevel = int(vals[0].Num)
					}
				case "[upper bound level]":
					if len(vals) >= 1 && vals[0].isNum() {
						bonus.MaxLevel = int(vals[0].Num)
					}
				case "[value]":
					if len(vals) >= 1 && vals[0].isNum() {
						bonus.Delta = int(vals[0].Num)
						hasDelta = true
					}
				case "[extra condition]":
					for _, v := range vals {
						if v.isStr() && v.Str != "" {
							bonus.ExtraConds = append(bonus.ExtraConds, v.Str)
						}
					}
				}
			}
		}
	}
	if bonus.Job != "" || hasDelta || bonus.MaxLevel > 0 {
		bonus.Text = formatAllSkillBonus(bonus)
		b.AllSkillItems = append(b.AllSkillItems, bonus)
	} else if n.start < n.end {
		b.RawEffects = append(b.RawEffects, p.rawAtom(nodeIdx, "raw"))
	}
}

func formatAllSkillBonus(a AllSkillBonus) string {
	job := translateJobName(a.Job)
	if job == "" {
		job = "全部职业"
	}
	lv := fmt.Sprintf("Lv.%d~%d", a.MinLevel, a.MaxLevel)
	if a.MinLevel == a.MaxLevel && a.MinLevel > 0 {
		lv = fmt.Sprintf("Lv.%d", a.MinLevel)
	}
	s := fmt.Sprintf("%s %s 全部技能 %+d", job, lv, a.Delta)
	if len(a.ExtraConds) > 0 {
		var notes []string
		for _, c := range a.ExtraConds {
			switch strings.ToLower(strings.TrimSpace(c)) {
			case "[except for ex skill]":
				notes = append(notes, "EX 技能除外")
			case "[except for quest skill]":
				notes = append(notes, "任务技能除外")
			case "[except for common skill]":
				notes = append(notes, "通用技能除外")
			default:
				notes = append(notes, strings.Trim(c, "[]"))
			}
		}
		s += "（" + strings.Join(notes, "、") + "）"
	}
	return s
}

func (p *effectParser) parseSkillDataUp(nodeIdx int) ([]SkillDataMod, []EffectAtom) {
	span := p.nodeSpan(nodeIdx)
	slots := p.doc.slots(p.doc.nodes[nodeIdx].start, p.doc.nodes[nodeIdx].end)
	var mods []SkillDataMod
	var raw []EffectAtom

	i := 0
	for i+6 < len(slots) {
		v0, v1, v2, v3, v4, v5, v6 := slots[i].Value, slots[i+1].Value, slots[i+2].Value, slots[i+3].Value, slots[i+4].Value, slots[i+5].Value, slots[i+6].Value
		if v0.isStr() && v1.isNum() && v2.isStr() && v3.isStr() && v4.isNum() && v5.isStr() && v6.isNum() {
			mod := SkillDataMod{
				Job:      v0.Str,
				SkillID:  int(v1.Num),
				Scope:    v2.Str,
				Zone:     v3.Str,
				ColIndex: int(v4.Num),
				Op:       v5.Str,
				Value:    int(math.Round(v6.Num)),
				Span:     span,
			}
			mod.Text = formatSkillDataMod(mod)
			mods = append(mods, mod)
			i += 7
			continue
		}
		break
	}
	if i < len(slots) {
		var parts []string
		for _, sl := range slots[i:] {
			parts = append(parts, formatValueToken(sl.Value))
		}
		raw = append(raw, EffectAtom{
			Tag:  p.origTag(nodeIdx),
			Kind: "raw",
			Raw:  fmt.Sprintf("%s %s", p.origTag(nodeIdx), strings.Join(parts, " ")),
			Span: span,
		})
	}
	return mods, raw
}

func FormatSkillDataModText(m SkillDataMod) string {
	return formatSkillDataMod(m)
}

func formatSkillDataMod(m SkillDataMod) string {
	scope := translateSkillScope(m.Scope)
	zone := strings.ToLower(strings.Trim(m.Zone, "[]"))
	valStr := formatSkillModValue(zone, m.Op, m.Value)
	var zoneDesc string
	switch zone {
	case "cooltime":
		zoneDesc = "冷却时间"
	case "mp":
		zoneDesc = "MP 消耗"
	case "static", "level":
		zoneDesc = fmt.Sprintf("%s 第 %d 列", zone, m.ColIndex)
		if m.ColHint != "" {
			zoneDesc += "（" + m.ColHint + "）"
		}
	default:
		zoneDesc = fmt.Sprintf("%s[%d]", zone, m.ColIndex)
	}
	if scope != "" {
		return fmt.Sprintf("%s · %s %s", scope, zoneDesc, valStr)
	}
	return fmt.Sprintf("%s %s", zoneDesc, valStr)
}

func formatSkillModValue(zone, op string, val int) string {
	switch op {
	case "%":
		return fmt.Sprintf("%+d%%", val)
	case "+":
		if zone == "cooltime" {
			return formatSignedMs(val)
		}
		return fmt.Sprintf("%+d", val)
	case "-":
		if zone == "cooltime" {
			return formatSignedMs(-val)
		}
		return fmt.Sprintf("-%d", val)
	default:
		return fmt.Sprintf("%s %d", op, val)
	}
}

func (p *effectParser) parseStandaloneEffect(nodeIdx int) EffectAtom {
	n := p.doc.nodes[nodeIdx]
	vals := p.doc.values(nodeIdx)
	span := p.nodeSpan(nodeIdx)
	raw := p.formatNodeRaw(nodeIdx)

	switch n.name {
	case "[item aura]":
		if len(vals) == 4 && vals[0].isStr() && vals[1].isStr() && vals[2].isNum() && vals[3].isNum() {
			statTxt := formatDynamicStat(vals[0].Str, vals[1].Str, vals[2])
			return EffectAtom{
				Tag:  p.origTag(nodeIdx),
				Kind: "aura",
				Text: fmt.Sprintf("光环（%dpx 范围内）：%s", int(vals[3].Num), statTxt),
				Raw:  raw,
				Span: span,
			}
		}
	case "[active status control info]":
		if len(vals) >= 5 && vals[0].isStr() && vals[1].isNum() && vals[2].isNum() && vals[3].isNum() && vals[4].isNum() {
			st := translateActiveStatus(vals[0].Str)
			var parts []string
			if v := int(vals[1].Num); v != 0 {
				parts = append(parts, fmt.Sprintf("几率 %+d%%", v))
			}
			if v := int(vals[2].Num); v != 0 {
				parts = append(parts, fmt.Sprintf("等级 %+d", v))
			}
			if v := int(vals[3].Num); v != 0 {
				parts = append(parts, fmt.Sprintf("持续 %s", formatSignedMs(v)))
			}
			if v := int(vals[4].Num); v != 0 {
				parts = append(parts, fmt.Sprintf("伤害 %+d%%", v))
			}
			if len(parts) > 0 {
				return EffectAtom{
					Tag:  p.origTag(nodeIdx),
					Kind: "status_control",
					Text: fmt.Sprintf("%s状态强化：%s", st, strings.Join(parts, "、")),
					Raw:  raw,
					Span: span,
				}
			}
		}
	}
	return EffectAtom{Tag: p.origTag(nodeIdx), Kind: "raw", Raw: raw, Span: span}
}

func (p *effectParser) parseIfNode(ifNode int, tr *TriggerEffect) {
	kids := p.children(ifNode)
	for _, c := range kids {
		cn := p.doc.nodes[c]
		vals := p.doc.values(c)
		span := p.nodeSpan(c)
		raw := p.formatNodeRaw(c)

		switch cn.name {
		case "[cooltime]", "[cool time]":
			if len(vals) == 1 && vals[0].isNum() {
				tr.Cooltime = formatDurationMs(vals[0].Num)
				continue
			}
		case "[module]":
			if len(vals) > 0 && allStrings(vals) {
				for _, v := range vals {
					tr.Modules = append(tr.Modules, translateModule(v.Str))
				}
				continue
			}
		}
		tr.Conditions = append(tr.Conditions, p.translateCondition(c, vals, raw, span))
	}
	p.collectLooseTokens(ifNode, kids, &tr.Conditions)
}

func (p *effectParser) translateCondition(nodeIdx int, vals []Value, raw string, span LineSpan) EffectAtom {
	n := p.doc.nodes[nodeIdx]
	tag := p.origTag(nodeIdx)
	atom := EffectAtom{Tag: tag, Kind: "cond", Raw: raw, Span: span}

	switch n.name {
	case "[attack success]":
		if len(vals) == 0 || (len(vals) == 1 && vals[0].isNum()) {
			if len(vals) == 1 && int(vals[0].Num) == 2 {
				atom.Text = "攻击未命中（Miss）时"
			} else {
				atom.Text = "攻击命中时"
			}
			return atom
		}
	case "[event attack success]":
		if len(vals) == 0 || (len(vals) == 1 && vals[0].isNum()) {
			atom.Text = "攻击命中时"
			return atom
		}
	case "[hit]", "[event hit]":
		if len(vals) == 0 || (len(vals) == 1 && vals[0].isNum()) {
			atom.Text = "被攻击时"
			return atom
		}
	case "[casting]":
		if len(vals) == 0 || (len(vals) == 1 && vals[0].isNum()) {
			atom.Text = "施放技能时"
			return atom
		}
	case "[after attack]":
		if len(vals) == 0 || (len(vals) == 1 && vals[0].isNum()) {
			atom.Text = "攻击后"
			return atom
		}
	case "[start cooltime]":
		if len(vals) == 1 && vals[0].isNum() {
			atom.Text = "穿戴初始冷却 " + formatDurationMs(vals[0].Num)
			return atom
		}
	case "[use command]":
		if len(vals) == 0 || (len(vals) == 1 && vals[0].isNum()) {
			atom.Text = "输入装备指令键时"
			return atom
		}
	case "[combo]":
		if len(vals) == 1 && vals[0].isNum() {
			atom.Text = fmt.Sprintf("连击达到 %d 次", int(vals[0].Num))
			return atom
		}
	case "[time]":
		if len(vals) >= 1 && len(vals) <= 3 && allNums(vals) {
			txt := "每隔 " + formatDurationMs(vals[0].Num)
			if len(vals) >= 2 && int(vals[1].Num) == 0 {
				txt = "经过 " + formatDurationMs(vals[0].Num) + " 后（仅一次）"
			}
			if len(vals) >= 3 && vals[2].Num > 0 {
				txt += "（初始延迟 " + formatDurationMs(vals[2].Num) + "）"
			}
			atom.Text = txt
			return atom
		}
	case "[change status]", "[stat change]":
		if len(vals) >= 4 && vals[0].isStr() && vals[1].isStr() && vals[2].isStr() && vals[3].isNum() {
			st := strings.ToLower(strings.TrimSpace(vals[0].Str))
			op := strings.TrimSpace(vals[1].Str)
			unit := strings.TrimSpace(vals[2].Str)
			num := formatCleanNum(vals[3].Num)
			if st == "hp" && op == ">" && unit == "%" && vals[3].Num == 0 {
				atom.Text = "穿戴常驻（HP > 0%）"
			} else {
				unitStr := ""
				if unit == "%" {
					unitStr = "%"
				}
				atom.Text = fmt.Sprintf("%s %s %s%s", strings.ToUpper(st), op, num, unitStr)
			}
			return atom
		}
	case "[use skill]", "[event use skill]":
		if len(vals) >= 2 && vals[0].isStr() && vals[1].isNum() {
			job := vals[0].Str
			skillID := int32(vals[1].Num)
			atom.RefKind = "skill"
			atom.RefJob = job
			atom.RefID = skillID
			atom.Text = fmt.Sprintf("施放 %s [技能 #%d] 时", translateJobName(job), skillID)
			return atom
		}
	case "[target type]":
		if len(vals) > 0 && allStrings(vals) {
			var names []string
			for _, v := range vals {
				names = append(names, translateTargetType(v.Str))
			}
			atom.Text = "目标种族：" + strings.Join(names, " / ")
			return atom
		}
	case "[target grade]":
		if len(vals) > 0 && allStrings(vals) {
			var names []string
			for _, v := range vals {
				names = append(names, translateTargetGrade(v.Str))
			}
			atom.Text = "目标阶级：" + strings.Join(names, " / ")
			return atom
		}
	case "[attack condition]":
		if len(vals) > 0 && allStrings(vals) {
			var names []string
			for _, v := range vals {
				names = append(names, translateAttackCondition(v.Str))
			}
			atom.Text = "攻击条件：" + strings.Join(names, " / ")
			return atom
		}
	case "[target active status]":
		if len(vals) > 0 && allStrings(vals) {
			var names []string
			for _, v := range vals {
				names = append(names, translateActiveStatus(v.Str))
			}
			atom.Text = "目标处于" + strings.Join(names, "/") + "状态"
			return atom
		}
	case "[my active status]":
		if len(vals) > 0 && allStrings(vals) {
			var names []string
			for _, v := range vals {
				names = append(names, translateActiveStatus(v.Str))
			}
			atom.Text = "自身处于" + strings.Join(names, "/") + "状态"
			return atom
		}
	case "[character]":
		if len(vals) >= 1 && vals[0].isStr() {
			atom.Text = "职业限定：" + translateJobName(vals[0].Str)
			return atom
		}
	case "[my state]":
		if len(vals) > 0 && allStrings(vals) {
			var names []string
			for _, v := range vals {
				names = append(names, translateMyState(v.Str))
			}
			atom.Text = "自身状态：" + strings.Join(names, " / ")
			return atom
		}
	case "[set my state]":
		if len(vals) == 1 && vals[0].isNum() {
			atom.Text = "自身动作切换时"
			return atom
		}
	case "[my appendage]":
		if len(vals) == 1 && vals[0].isNum() {
			id := int32(vals[0].Num)
			atom.RefKind = "appendage"
			atom.RefID = id
			atom.Text = fmt.Sprintf("自身携带附加效果 AP #%d", id)
			return atom
		}
	case "[target check]":
		if len(vals) == 2 && vals[0].isStr() && vals[1].isNum() && strings.EqualFold(vals[0].Str, "monster") {
			id := int32(vals[1].Num)
			atom.RefKind = "monster"
			atom.RefID = id
			atom.Text = fmt.Sprintf("指定怪物 #%d", id)
			return atom
		}
	case "[dungeon check]":
		if len(vals) > 0 && allNums(vals) {
			var ids []string
			for _, v := range vals {
				ids = append(ids, fmt.Sprintf("#%d", int(v.Num)))
			}
			atom.Text = "指定地下城：" + strings.Join(ids, "、")
			return atom
		}
	case "[equipment upgrade]":
		if len(vals) >= 3 {
			var parts []string
			i := 0
			for i+2 < len(vals) && vals[i].isStr() && vals[i+1].isStr() && vals[i+2].isNum() {
				kind := strings.ToLower(vals[i].Str)
				kindLabel := kind
				switch kind {
				case "upgrade":
					kindLabel = "强化"
				case "amplify":
					kindLabel = "增幅"
				}
				parts = append(parts, fmt.Sprintf("%s %s +%d", kindLabel, vals[i+1].Str, int(vals[i+2].Num)))
				i += 3
				if i < len(vals) && vals[i].isNum() {
					i++ // optional trailing flag (e.g. 0)
				}
			}
			if len(parts) > 0 && i == len(vals) {
				atom.Text = strings.Join(parts, " / ")
				return atom
			}
		}
	case "[target death]":
		if len(vals) == 0 || (len(vals) == 1 && vals[0].isNum()) {
			atom.Text = "击杀敌人时"
			return atom
		}
	case "[overkill]":
		if len(vals) == 0 || (len(vals) == 1 && vals[0].isNum()) {
			atom.Text = "过量击杀（Overkill）时"
			return atom
		}
	case "[party count]":
		if len(vals) == 2 && vals[0].isStr() && vals[1].isNum() {
			atom.Text = fmt.Sprintf("队伍人数 %s %s", strings.TrimSpace(vals[0].Str), formatCleanNum(vals[1].Num))
			return atom
		}
	case "[element]":
		if len(vals) > 0 && allStrings(vals) {
			var names []string
			for _, v := range vals {
				names = append(names, translateElementWord(v.Str))
			}
			atom.Text = "攻击属性：" + strings.Join(names, "/")
			return atom
		}
	}

	atom.Kind = "raw"
	return atom
}

func (p *effectParser) parseMultipleThen(mtNode int, tr *TriggerEffect) {
	kids := p.children(mtNode)
	for _, c := range kids {
		cn := p.doc.nodes[c]
		if cn.name == "[then]" {
			if !cn.closed {
				tr.Issues = append(tr.Issues, "[then] 缺少闭合标签 [/then]")
			}
			tr.Branches = append(tr.Branches, p.parseThenNode(c))
		} else {
			tr.Issues = append(tr.Issues, fmt.Sprintf("[multiple then] 内含非 [then] 标签 %s", p.origTag(c)))
		}
	}
	if len(tr.Branches) == 0 {
		tr.Issues = append(tr.Issues, "[multiple then] 内没有 [then] 分支")
	}
}

func (p *effectParser) parseThenNode(thenNode int) TriggerBranch {
	br := TriggerBranch{Span: p.nodeSpan(thenNode)}
	kids := p.children(thenNode)
	for _, c := range kids {
		cn := p.doc.nodes[c]
		vals := p.doc.values(c)
		span := p.nodeSpan(c)
		raw := p.formatNodeRaw(c)

		switch cn.name {
		case "[target]":
			if len(vals) >= 1 && vals[0].isStr() && (len(vals) == 1 || (len(vals) == 2 && vals[1].isNum())) {
				rng := -1
				if len(vals) == 2 {
					rng = int(vals[1].Num)
				}
				br.Target = translateTarget(vals[0].Str, rng)
				continue
			}
		case "[probability]":
			if len(vals) == 1 && vals[0].isNum() {
				pct := int(math.Round(vals[0].Num))
				br.Probability = &pct
				continue
			}
		case "[then probability]":
			if len(vals) == 1 && vals[0].isNum() {
				w := float32(vals[0].Num)
				br.Weight = &w
				continue
			}
		case "[duration]", "[equipment duration]":
			if len(vals) == 1 && vals[0].isNum() {
				br.Duration = formatDurationMs(vals[0].Num)
				continue
			}
			if len(vals) >= 1 && vals[0].isStr() && strings.EqualFold(vals[0].Str, "skill level info") {
				br.Duration = "跟随技能等级"
				continue
			}
		case "[reduce probability to human armor at pvp module]", "[reduce probability at pvp module]":
			if len(vals) == 1 && vals[0].isNum() {
				br.PvpNotes = append(br.PvpNotes, fmt.Sprintf("决斗场几率削减 %s%%", formatCleanNum(vals[0].Num)))
				continue
			}
		case "[reduce duration to human armor at pvp module]", "[reduce duration at pvp module]":
			if len(vals) == 1 && vals[0].isNum() {
				br.PvpNotes = append(br.PvpNotes, fmt.Sprintf("决斗场持续时间削减 %s%%", formatCleanNum(vals[0].Num)))
				continue
			}
		}
		br.Actions = append(br.Actions, p.translateAction(c, vals, raw, span))
	}
	p.collectLooseTokens(thenNode, kids, &br.Actions)
	return br
}

func (p *effectParser) translateAction(nodeIdx int, vals []Value, raw string, span LineSpan) EffectAtom {
	n := p.doc.nodes[nodeIdx]
	tag := p.origTag(nodeIdx)
	atom := EffectAtom{Tag: tag, Kind: "action", Raw: raw, Span: span}

	switch n.name {
	case "[stat]", "[stat by condition]":
		if len(vals) == 3 && vals[0].isStr() && vals[1].isStr() && vals[2].isNum() {
			txt := formatDynamicStat(vals[0].Str, vals[1].Str, vals[2])
			if n.name == "[stat by condition]" {
				txt += "（条件常驻，不叠加）"
			}
			atom.Kind = "stat"
			atom.Text = txt
			return atom
		}
	case "[add absolute damage]":
		if len(vals) == 3 && vals[0].isStr() && vals[1].isStr() && vals[2].isNum() {
			elem := translateElementWord(vals[0].Str)
			if strings.EqualFold(vals[0].Str, "all") {
				elem = ""
			}
			num := formatCleanNum(vals[2].Num)
			switch vals[1].Str {
			case "%":
				atom.Kind = "damage"
				atom.Text = fmt.Sprintf("附加 %s%% %s伤害（白字）", num, elem)
				return atom
			case "+":
				atom.Kind = "damage"
				atom.Text = fmt.Sprintf("附加 %s 点%s固定伤害", num, elem)
				return atom
			}
		}
	case "[increase damage]":
		if len(vals) == 2 && vals[0].isStr() && vals[1].isNum() {
			num := formatCleanNum(vals[1].Num)
			if vals[0].Str == "%" {
				atom.Kind = "damage"
				atom.Text = fmt.Sprintf("伤害增加 +%s%%（黄字）", num)
				return atom
			}
			if vals[0].Str == "+" {
				atom.Kind = "damage"
				atom.Text = fmt.Sprintf("伤害增加 +%s", num)
				return atom
			}
		}
	case "[increase critical damage]":
		if len(vals) == 2 && vals[0].isStr() && vals[1].isNum() && vals[0].Str == "%" {
			atom.Kind = "damage"
			atom.Text = fmt.Sprintf("暴击伤害增加 +%s%%（爆伤）", formatCleanNum(vals[1].Num))
			return atom
		}
	case "[active status]":
		if len(vals) >= 2 && vals[0].isStr() && vals[1].isNum() {
			st := translateActiveStatus(vals[0].Str)
			lv := int(vals[1].Num)
			extra := ""
			if len(vals) > 2 {
				var rest []string
				for _, v := range vals[2:] {
					rest = append(rest, formatValueToken(v))
				}
				extra = "（参数 " + strings.Join(rest, ", ") + "）"
			}
			atom.Kind = "status"
			atom.Text = fmt.Sprintf("附加 Lv.%d %s状态%s", lv, st, extra)
			return atom
		}
	case "[buff]":
		if len(vals) == 1 && vals[0].isStr() {
			atom.Kind = "buff"
			atom.Text = "获得" + translateBuff(vals[0].Str) + "状态"
			return atom
		}
	case "[restore]":
		if len(vals) >= 3 && vals[0].isStr() && vals[1].isStr() && vals[2].isNum() {
			res := strings.ToUpper(strings.TrimSpace(vals[0].Str))
			op := vals[1].Str
			v := vals[2].Num
			sign := "+"
			if v < 0 {
				sign = ""
			}
			unit := ""
			if op == "%" {
				unit = "%"
			}
			verb := "恢复"
			if v < 0 {
				verb = "扣除"
				sign = ""
				v = -v
			}
			txt := fmt.Sprintf("%s %s %s%s%s", verb, res, sign, formatCleanNum(v), unit)
			if len(vals) >= 4 && vals[3].isNum() && vals[3].Num > 0 {
				txt += "（" + formatDurationMs(vals[3].Num) + "内）"
			}
			atom.Text = txt
			return atom
		}
	case "[weakness]":
		if len(vals) == 1 && vals[0].isNum() {
			atom.Kind = "damage"
			atom.Text = fmt.Sprintf("削减敌人 %s%% 当前 HP", formatCleanNum(vals[0].Num))
			return atom
		}
	case "[elemental weapon]":
		if len(vals) == 1 && vals[0].isStr() {
			atom.Text = "武器赋予" + translateElementWord(vals[0].Str) + "攻击"
			return atom
		}
	case "[consume item]":
		if len(vals) == 2 && vals[0].isNum() && vals[1].isNum() {
			id := int32(vals[0].Num)
			cnt := int(vals[1].Num)
			atom.RefKind = "item"
			atom.RefID = id
			if id == 3037 {
				atom.Text = fmt.Sprintf("消耗无色小晶块 × %d", cnt)
			} else {
				atom.Text = fmt.Sprintf("消耗物品 #%d × %d", id, cnt)
			}
			return atom
		}
	case "[passive object]":
		if len(vals) >= 1 && vals[0].isNum() {
			id := int32(vals[0].Num)
			atom.Kind = "ref"
			atom.RefKind = "passive_object"
			atom.RefID = id
			atom.Text = fmt.Sprintf("释放特效对象 OBJ #%d", id)
			return atom
		}
	case "[appendage]":
		if len(vals) == 1 && vals[0].isNum() {
			id := int32(vals[0].Num)
			atom.Kind = "ref"
			atom.RefKind = "appendage"
			atom.RefID = id
			atom.Text = fmt.Sprintf("挂载附加效果 AP #%d", id)
			return atom
		}
	case "[summon monster]":
		if len(vals) >= 1 && vals[0].isNum() {
			id := int32(vals[0].Num)
			atom.Kind = "ref"
			atom.RefKind = "monster"
			atom.RefID = id
			atom.Text = fmt.Sprintf("召唤怪物 #%d", id)
			return atom
		}
	case "[summon apc]":
		if len(vals) >= 1 && vals[0].isNum() {
			id := int32(vals[0].Num)
			atom.Kind = "ref"
			atom.RefKind = "apc"
			atom.RefID = id
			atom.Text = fmt.Sprintf("召唤人偶 APC #%d", id)
			return atom
		}
	case "[aura active]":
		if len(vals) == 4 && vals[0].isStr() && vals[1].isStr() && vals[2].isNum() && vals[3].isNum() {
			statTxt := formatDynamicStat(vals[0].Str, vals[1].Str, vals[2])
			atom.Kind = "aura"
			atom.Text = fmt.Sprintf("光环（%dpx 内）：%s", int(vals[3].Num), statTxt)
			return atom
		}
	case "[skill cooltime reset]":
		if len(vals) >= 1 {
			atom.Text = "重置技能冷却时间"
			return atom
		}
	case "[add absolute defence percent]", "[add absolute defense percent]":
		if len(vals) == 1 && vals[0].isNum() {
			atom.Text = fmt.Sprintf("所受伤害减少 %s%%", formatCleanNum(vals[0].Num))
			return atom
		}
	case "[skill levelup]":
		if len(vals) >= 3 && vals[0].isStr() && vals[1].isNum() && vals[2].isNum() {
			var items []string
			for i := 0; i+2 < len(vals); i += 3 {
				if vals[i].isStr() && vals[i+1].isNum() && vals[i+2].isNum() {
					items = append(items, fmt.Sprintf("%s 技能 #%d %+d", translateJobName(vals[i].Str), int(vals[i+1].Num), int(vals[i+2].Num)))
				}
			}
			if len(items) > 0 {
				atom.Text = "临时提升 " + strings.Join(items, "、")
				return atom
			}
		}
	case "[skill data up]":
		mods, _ := p.parseSkillDataUp(nodeIdx)
		if len(mods) > 0 {
			var parts []string
			for _, m := range mods {
				parts = append(parts, fmt.Sprintf("%s #%d %s", translateJobName(m.Job), m.SkillID, m.Text))
			}
			atom.Text = "临时技能修正：" + strings.Join(parts, "；")
			return atom
		}
	}

	atom.Kind = "raw"
	return atom
}

// collectLooseTokens preserves any tokens inside a container node that sit outside
// all direct child sections, maintaining the zero-token-loss guarantee.
func (p *effectParser) collectLooseTokens(parentIdx int, kids []int, dst *[]EffectAtom) {
	pn := p.doc.nodes[parentIdx]
	cursor := pn.start
	emitRange := func(from, to int) {
		if from >= to {
			return
		}
		slots := p.doc.slots(from, to)
		if len(slots) == 0 {
			return
		}
		var parts []string
		for _, sl := range slots {
			parts = append(parts, formatValueToken(sl.Value))
		}
		*dst = append(*dst, EffectAtom{
			Tag:  p.origTag(parentIdx),
			Kind: "raw",
			Raw:  strings.Join(parts, " "),
			Span: LineSpan{StartLine: p.lineOf(from), EndLine: p.lineOf(to - 1)},
		})
	}
	for _, c := range kids {
		cn := p.doc.nodes[c]
		emitRange(cursor, cn.tag)
		cursor = cn.after
	}
	emitRange(cursor, pn.end)
}

func (p *effectParser) rawAtom(nodeIdx int, kind string) EffectAtom {
	return EffectAtom{
		Tag:  p.origTag(nodeIdx),
		Kind: kind,
		Raw:  p.formatNodeRaw(nodeIdx),
		Span: p.nodeSpan(nodeIdx),
	}
}

func (p *effectParser) formatNodeRaw(nodeIdx int) string {
	n := p.doc.nodes[nodeIdx]
	tag := p.origTag(nodeIdx)
	slots := p.doc.slots(n.start, n.end)
	if len(slots) == 0 {
		return tag
	}
	parts := make([]string, 0, min(len(slots), 10))
	for i, sl := range slots {
		if i == 8 {
			parts = append(parts, fmt.Sprintf("…(+%d)", len(slots)-8))
			break
		}
		parts = append(parts, formatValueToken(sl.Value))
	}
	return tag + " " + strings.Join(parts, " ")
}

func formatValueToken(v Value) string {
	switch {
	case v.isStr():
		return "`" + v.Str + "`"
	case v.isTag():
		return v.Str
	case v.Type == pvf.TokenFloat:
		return pvf.FormatFloat(float32(v.Num))
	default:
		return formatCleanNum(v.Num)
	}
}

func formatDynamicStat(rawName, op string, val Value) string {
	sp, known := LookupStatSpec(rawName)
	label := strings.TrimSpace(rawName)
	if known {
		label = sp.Label
	}
	if op == "%" {
		// Important: when op is "%", never divide by 10 even for speed stats.
		v := val.Num
		if v >= 0 {
			return fmt.Sprintf("%s +%s%%", label, formatCleanNum(v))
		}
		return fmt.Sprintf("%s %s%%", label, formatCleanNum(v))
	}
	if known && op == "+" {
		if val.Type == pvf.TokenFloat {
			return label + " " + formatFloatStatValue(sp, float32(val.Num))
		}
		return label + " " + formatStatValue(sp, []int{int(math.Round(val.Num))})
	}
	if op == "+" && val.Num >= 0 {
		return fmt.Sprintf("%s +%s", label, formatCleanNum(val.Num))
	}
	return fmt.Sprintf("%s %s %s", label, op, formatCleanNum(val.Num))
}

func formatDurationMs(ms float64) string {
	if ms <= 0 {
		return "0秒"
	}
	sec := ms / 1000.0
	if math.Abs(sec-math.Round(sec)) < 1e-6 {
		return fmt.Sprintf("%d秒", int(math.Round(sec)))
	}
	return strconv.FormatFloat(math.Round(sec*100)/100, 'f', -1, 64) + "秒"
}

func formatSignedMs(ms int) string {
	sign := "+"
	abs := ms
	if ms < 0 {
		sign = "-"
		abs = -ms
	}
	return sign + formatDurationMs(float64(abs))
}

func formatCleanNum(v float64) string {
	if math.Abs(v-math.Round(v)) < 1e-6 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64)
}

func allStrings(vals []Value) bool {
	for _, v := range vals {
		if !v.isStr() {
			return false
		}
	}
	return true
}

func allNums(vals []Value) bool {
	for _, v := range vals {
		if !v.isNum() {
			return false
		}
	}
	return true
}

func translateElementalProp(tag string) string {
	switch strings.ToLower(strings.TrimSpace(tag)) {
	case "[fire element]", "fire":
		return "火属性攻击"
	case "[water element]", "water":
		return "冰属性攻击"
	case "[light element]", "light":
		return "光属性攻击"
	case "[dark element]", "dark":
		return "暗属性攻击"
	default:
		return ""
	}
}

func translateElementWord(s string) string {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(s), "[]")) {
	case "fire", "fire element":
		return "火属性"
	case "water", "water element":
		return "冰属性"
	case "light", "light element":
		return "光属性"
	case "dark", "dark element":
		return "暗属性"
	case "all":
		return "全属性"
	default:
		return s
	}
}

func translateModule(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "[dungeon]", "[dungeon type]":
		return "地下城"
	case "[dead tower]":
		return "死亡之塔"
	case "[tournament dungeon]":
		return "武斗大会"
	case "[war room]":
		return "领主之塔/战场"
	case "[blood system]":
		return "极限祭坛"
	case "[pvp]":
		return "决斗场"
	case "[assault]":
		return "街头争霸"
	case "[guild]":
		return "公会战"
	default:
		return strings.Trim(s, "[]")
	}
}

func translateSkillScope(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "[all]":
		return ""
	case "[dungeon type]", "[dungeon]":
		return "仅地下城"
	case "[pvp]":
		return "仅决斗场"
	default:
		return strings.Trim(s, "[]")
	}
}

func translateTarget(s string, rng int) string {
	var base string
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "myself", "me":
		base = "自身"
	case "enemy":
		base = "敌人"
	case "all enemy":
		base = "所有敌人"
	case "enemy near":
		base = "附近敌人"
	case "party", "all party":
		base = "全体队友"
	case "ally", "all ally":
		base = "友军"
	default:
		base = s
	}
	if rng > 0 {
		return fmt.Sprintf("%dpx 内%s", rng, base)
	}
	return base
}

func translateTargetType(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "human":
		return "人型"
	case "undead":
		return "不死族"
	case "devil":
		return "恶魔族"
	case "beast":
		return "野兽"
	case "plant":
		return "植物"
	case "insect":
		return "昆虫"
	case "machine":
		return "机械"
	case "spirit":
		return "精灵"
	case "dragon":
		return "龙族"
	case "angel":
		return "天使"
	case "hybrid":
		return "复合型"
	case "building":
		return "建筑"
	default:
		return s
	}
}

func translateTargetGrade(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "common":
		return "普通"
	case "champion":
		return "精英"
	case "named":
		return "绿名"
	case "boss":
		return "领主"
	case "hell":
		return "深渊"
	default:
		return s
	}
}

func translateAttackCondition(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "counter":
		return "破招"
	case "back attack":
		return "背击"
	case "critical":
		return "暴击"
	case "aerial":
		return "空中"
	default:
		return s
	}
}

func translateActiveStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "poison":
		return "中毒"
	case "bleeding":
		return "出血"
	case "burn":
		return "灼伤"
	case "stun":
		return "眩晕"
	case "freeze":
		return "冰冻"
	case "slow":
		return "减速"
	case "blind":
		return "失明"
	case "curse":
		return "诅咒"
	case "stone":
		return "石化"
	case "sleep":
		return "睡眠"
	case "confuse":
		return "混乱"
	case "hold":
		return "束缚"
	case "lightning":
		return "感电"
	case "bless":
		return "祝福"
	case "haste":
		return "加速"
	case "weapon break":
		return "武器破损"
	case "armor break":
		return "防具破损"
	default:
		return s
	}
}

func translateBuff(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "superarmor", "super armor":
		return "霸体"
	case "unbreakable":
		return "无敌"
	case "camoflage", "camouflage":
		return "伪装"
	default:
		return s
	}
}

func translateMyState(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "attack":
		return "普通攻击"
	case "jump":
		return "跳跃"
	case "dash":
		return "前冲"
	case "stand":
		return "站立"
	case "sit":
		return "蹲伏"
	case "move":
		return "移动"
	default:
		return s
	}
}

func translateJobName(tag string) string {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(tag), "[]")) {
	case "all":
		return "所有职业"
	case "common":
		return "通用"
	case "swordman":
		return "鬼剑士"
	case "fighter":
		return "格斗家（女）"
	case "at fighter":
		return "格斗家（男）"
	case "gunner":
		return "神枪手（男）"
	case "at gunner":
		return "神枪手（女）"
	case "mage":
		return "魔法师（女）"
	case "at mage":
		return "魔法师（男）"
	case "priest":
		return "圣职者"
	case "thief":
		return "暗夜使者"
	case "demonic swordman":
		return "黑暗武士"
	case "creator mage":
		return "缔造者"
	default:
		return strings.Trim(tag, "[]")
	}
}
