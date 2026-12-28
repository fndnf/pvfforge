package domain

import (
	"os"
	"sort"
	"strings"
	"testing"

	"pvfforge/internal/pvf"
)

func compileScriptForTest(t *testing.T, script string) ([]byte, *pvf.StringTable, *pvf.StringView) {
	t.Helper()
	st := pvf.NewStringTable(pvf.EncodingUTF8)
	raw, errs := pvf.Compile(script, st, false)
	if len(errs) > 0 {
		t.Fatalf("compile error: %v", errs)
	}
	return raw, st, &pvf.StringView{}
}

func TestDecompileTokensWithLinesMatchesText(t *testing.T) {
	script := "#PVF_File\r\n" +
		"[name]\r\n`测试装备`\r\n" +
		"[explain]\r\n`第一行\r\n第二行\r\n第三行`\r\n" +
		"[if]\r\n[cooltime]\r\n40000\r\n[attack success]\r\n1\r\n[/if]\r\n" +
		"[then]\r\n[target]\r\n`myself`\r\n-1\r\n[stat]\r\n`attack speed`\r\n`+`\r\n50\r\n[/then]\r\n"
	raw, st, sv := compileScriptForTest(t, script)
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		t.Fatal(err)
	}
	text, tokenLines := pvf.DecompileTokensWithLines(tokens, st, sv)
	textLines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	for i, tok := range tokens {
		ln := tokenLines[i]
		if ln < 1 || ln > len(textLines) {
			t.Fatalf("token %d line %d out of range [1..%d]", i, ln, len(textLines))
		}
		if tok.Type == pvf.TokenSection {
			sec, _ := st.Get(int(tok.Value))
			if got := strings.TrimSpace(textLines[ln-1]); got != sec {
				t.Errorf("token %d (%s): line %d has %q, want %q", i, sec, ln, got, sec)
			}
		}
	}
}

func TestParseEffectsApostleTitleAndLineSpans(t *testing.T) {
	script := "#PVF_File\r\n" +
		"[name]\r\n`使徒的后裔(狄瑞吉)白金`\r\n" +
		"[explain]\r\n`第一行\r\n第二行`\r\n" +
		"[if]\r\n[cooltime]\r\n40000\r\n[attack success]\r\n1\r\n[/if]\r\n" +
		"[then]\r\n[target]\r\n`myself`\r\n-1\r\n[duration]\r\n30000\r\n[probability]\r\n5\r\n" +
		"[stat]\r\n`attack speed`\r\n`+`\r\n50\r\n" +
		"[stat]\r\n`attack speed`\r\n`%`\r\n50\r\n" +
		"[/then]\r\n" +
		"[if]\r\n[target type]\r\n`devil`\r\n[module]\r\n`[dungeon]`\r\n`[dead tower]`\r\n[/module]\r\n[attack success]\r\n1\r\n[/if]\r\n" +
		"[then]\r\n[target]\r\n`enemy`\r\n-1\r\n[add absolute damage]\r\n`all`\r\n`%`\r\n7\r\n[/then]\r\n"

	raw, st, sv := compileScriptForTest(t, script)
	detail := ParseItemDetail(ItemSummary{Path: "equipment/title.equ", Category: CategoryEquipment}, raw, st, sv)
	eff := detail.Effects
	if eff == nil || len(eff.Triggers) != 2 {
		t.Fatalf("expected 2 triggers, got %+v", eff)
	}

	t1 := eff.Triggers[0]
	if t1.Cooltime != "40秒" || len(t1.Branches) != 1 {
		t.Fatalf("trigger 1 header = %+v", t1)
	}
	br1 := t1.Branches[0]
	if br1.Target != "自身" || br1.Duration != "30秒" || br1.Probability == nil || *br1.Probability != 5 {
		t.Fatalf("trigger 1 branch = %+v", br1)
	}
	if len(br1.Actions) != 2 || br1.Actions[0].Text != "攻击速度 +5.0%" || br1.Actions[1].Text != "攻击速度 +50%" {
		t.Errorf("trigger 1 actions = %+v", br1.Actions)
	}

	t2 := eff.Triggers[1]
	if len(t2.Modules) != 2 || t2.Modules[0] != "地下城" || t2.Modules[1] != "死亡之塔" {
		t.Errorf("trigger 2 modules = %+v", t2.Modules)
	}
	if len(t2.Branches) != 1 || len(t2.Branches[0].Actions) != 1 || t2.Branches[0].Actions[0].Text != "附加 7% 伤害（白字）" {
		t.Errorf("trigger 2 actions = %+v", t2.Branches)
	}

	// Verify exact line spans against Decompile output.
	dec, err := pvf.Decompile(raw, st, sv)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.ReplaceAll(dec, "\r\n", "\n"), "\n")
	for idx, tr := range eff.Triggers {
		if got := strings.TrimSpace(lines[tr.Span.StartLine-1]); got != "[if]" {
			t.Errorf("trigger %d StartLine %d = %q, want [if]", idx+1, tr.Span.StartLine, got)
		}
		if got := strings.TrimSpace(lines[tr.Span.EndLine-1]); got != "[/then]" {
			t.Errorf("trigger %d EndLine %d = %q, want [/then]", idx+1, tr.Span.EndLine, got)
		}
	}
}

func TestParseEffectsMultipleThenAndPVPAndSkillDataUp(t *testing.T) {
	script := "#PVF_File\r\n" +
		"[name]\r\n`测试史诗`\r\n" +
		"[elemental property]\r\n`[dark element]`\r\n" +
		"[all skill item]\r\n" +
		"[item growtype]\r\n`[fighter]`\r\n0\r\n" +
		"[skill apply condition]\r\n[skill group]\r\n`[all]`\r\n[lower bound level]\r\n1\r\n[upper bound level]\r\n5\r\n[value]\r\n1\r\n[extra condition]\r\n`[except for ex skill]`\r\n[/extra condition]\r\n[/skill apply condition]\r\n" +
		"[skill phase]\r\n`[all]`\r\n[/all skill item]\r\n" +
		"[skill data up]\r\n`[mage]`\r\n100\r\n`[all]`\r\n`[static]`\r\n0\r\n`+`\r\n-5\r\n`[mage]`\r\n100\r\n`[dungeon type]`\r\n`[cooltime]`\r\n0\r\n`+`\r\n-1500\r\n[/skill data up]\r\n" +
		"[if]\r\n[target check]\r\n`monster`\r\n64020\r\n[/target check]\r\n[attack success]\r\n1\r\n[cooltime]\r\n60000\r\n[/if]\r\n" +
		"[multiple then]\r\n" +
		"[then]\r\n[target]\r\n`myself`\r\n-1\r\n[duration]\r\n20000\r\n[consume item]\r\n3037\t2\r\n[summon apc]\r\n10417\t-1\t1\r\n[then probability]\r\n33.0\r\n[/then]\r\n" +
		"[then]\r\n[target]\r\n`myself`\r\n-1\r\n[duration]\r\n20000\r\n[summon apc]\r\n10418\t-1\t1\r\n[then probability]\r\n67.0\r\n[/then]\r\n" +
		"[/multiple then]\r\n" +
		"[pvp]\r\n[attack speed]\r\n20\r\n" +
		"[if]\r\n[attack success]\r\n1\r\n[/if]\r\n" +
		"[then]\r\n[target]\r\n`myself`\r\n-1\r\n[probability]\r\n1\r\n[passive object]\r\n48112\t0\t0\t0\t0\t0\t``\r\n[/passive object]\r\n[/then]\r\n" +
		"[/pvp]\r\n"

	raw, st, sv := compileScriptForTest(t, script)
	detail := ParseItemDetail(ItemSummary{Path: "equipment/epic.equ", Category: CategoryEquipment}, raw, st, sv)
	eff := detail.Effects
	if eff == nil {
		t.Fatal("expected effects")
	}
	if len(eff.ElementalProps) != 1 || eff.ElementalProps[0] != "暗属性攻击" {
		t.Errorf("elemental props = %v", eff.ElementalProps)
	}
	if len(eff.AllSkillItems) != 1 || !strings.Contains(eff.AllSkillItems[0].Text, "格斗家（女） Lv.1~5 全部技能 +1（EX 技能除外）") {
		t.Errorf("all skill items = %+v", eff.AllSkillItems)
	}
	if len(eff.SkillDataMods) != 2 || eff.SkillDataMods[0].Text != "static 第 0 列 -5" || eff.SkillDataMods[1].Text != "仅地下城 · 冷却时间 -1.5秒" {
		t.Errorf("skill data mods = %+v", eff.SkillDataMods)
	}
	if len(eff.Triggers) != 1 || !eff.Triggers[0].IsMultiple || len(eff.Triggers[0].Branches) != 2 {
		t.Fatalf("multiple then triggers = %+v", eff.Triggers)
	}
	br0 := eff.Triggers[0].Branches[0]
	if br0.Weight == nil || *br0.Weight != 33 || br0.Probability != nil {
		t.Errorf("branch weight/prob = %+v", br0)
	}
	if len(br0.Actions) != 2 || br0.Actions[0].Text != "消耗无色小晶块 × 2" || br0.Actions[1].RefKind != "apc" {
		t.Errorf("branch 0 actions = %+v", br0.Actions)
	}
	if !eff.HasPVP() || len(eff.PvpStats) != 1 || eff.PvpStats[0].Value != "+2.0%" || len(eff.PvpTriggers) != 1 {
		t.Errorf("pvp = stats:%+v triggers:%+v", eff.PvpStats, eff.PvpTriggers)
	}
	if eff.PvpTriggers[0].Branches[0].Actions[0].RefKind != "passive_object" || eff.PvpTriggers[0].Branches[0].Actions[0].RefID != 48112 {
		t.Errorf("pvp trigger action = %+v", eff.PvpTriggers[0].Branches[0].Actions)
	}
}

func TestParseEffectsSetAbilityAndMalformedGracefulFallback(t *testing.T) {
	script := "#PVF_File\r\n" +
		"[name]\r\n`套装与畸形测试`\r\n" +
		"[if]\r\n[attack success]\r\n1\r\n" + // unclosed [if]!
		"[if]\r\n[custom mod cond]\r\n`foo`\r\n3\t7\r\n[/if]\r\n" +
		"[then]\r\n[target]\r\n`myself`\r\n-1\r\n[stat by condition]\r\n`move speed`\r\n`+`\r\n50\r\n[unknown mod action]\r\n99\r\n[/then]\r\n" +
		"[set name]\r\n`测试套装`\r\n" +
		"[set item]\r\n100\t101\r\n[/set item]\r\n" +
		"[set ability]\r\n" +
		"[if]\r\n[change status]\r\n`hp`\r\n`>`\r\n`%`\r\n0\r\n`end`\r\n[/if]\r\n" +
		"[then]\r\n[target]\r\n`myself`\r\n-1\r\n[stat by condition]\r\n`move speed`\r\n`+`\r\n50\r\n[/then]\r\n" +
		"[/set ability]\r\n"

	raw, st, sv := compileScriptForTest(t, script)
	detail := ParseItemDetail(ItemSummary{Path: "equipment/malformed.equ", Category: CategoryEquipment}, raw, st, sv)
	eff := detail.Effects
	if eff == nil || len(eff.Triggers) < 2 {
		t.Fatalf("expected graceful parsing of unclosed + valid [if], got %+v", eff)
	}
	if len(eff.Triggers[0].Issues) == 0 {
		t.Errorf("expected unclosed [if] to record issue, got %+v", eff.Triggers[0])
	}
	valid := eff.Triggers[len(eff.Triggers)-1]
	if len(valid.Conditions) != 1 || valid.Conditions[0].Text != "" || !strings.Contains(valid.Conditions[0].Raw, "[custom mod cond]") {
		t.Errorf("unknown cond fallback = %+v", valid.Conditions)
	}
	if len(valid.Branches) != 1 || len(valid.Branches[0].Actions) != 2 {
		t.Fatalf("valid branch actions = %+v", valid.Branches)
	}
	if valid.Branches[0].Actions[0].Text != "移动速度 +5.0%（条件常驻，不叠加）" {
		t.Errorf("stat by condition = %q", valid.Branches[0].Actions[0].Text)
	}
	if valid.Branches[0].Actions[1].Text != "" || !strings.Contains(valid.Branches[0].Actions[1].Raw, "[unknown mod action] 99") {
		t.Errorf("unknown action fallback = %+v", valid.Branches[0].Actions[1])
	}

	// Set ability with only [if]/[then] must NOT be silently dropped!
	if detail.SetInfo == nil || len(detail.SetInfo.Bonuses) != 1 {
		t.Fatalf("expected set bonus tier with trigger effects, got %+v", detail.SetInfo)
	}
	tierEff := detail.SetInfo.Bonuses[0].Effects
	if tierEff == nil || len(tierEff.Triggers) != 1 || tierEff.Triggers[0].Conditions[0].Text != "穿戴常驻（HP > 0%）" {
		t.Errorf("set tier effects = %+v", tierEff)
	}
}

func TestParseSkillColumnHintsAndAssetHelpers(t *testing.T) {
	skl := "#PVF_File\r\n" +
		"[name]\r\n`改良魔法星彈`\r\n" +
		"[level property]\r\n1\t99\t`成功時魔法攻擊力 : <int>%% + <int>\r\n" +
		"感電持續時間 : <float1>秒\r\n" +
		"失敗率 : <float1>%%\r\n" +
		"成功率 : <float1>%%\r\n" +
		"大成功率 : <float1>%%`\r\n" +
		"-1\t0\t1.0\t-2\t1\t1.0\t-1\t6\t0.001\t0\t0\t0.1\t1\t1\t0.1\t2\t2\t0.1\r\n" +
		"[/level property]\r\n"
	raw, st, sv := compileScriptForTest(t, skl)
	hints := ParseSkillColumnHints(raw, st, sv)
	if hints.Level[0] != "成功時魔法攻擊力" || hints.Level[1] != "成功時魔法攻擊力" || hints.Level[6] != "感電持續時間" {
		t.Errorf("level hints = %+v", hints.Level)
	}
	if hints.Static[0] != "失敗率" || hints.Static[1] != "成功率" || hints.Static[2] != "大成功率" {
		t.Errorf("static hints = %+v", hints.Static)
	}
	if _, exists := hints.Static[99]; exists {
		t.Errorf("unexpected hint for unmapped column 99")
	}

	aicRaw, aicSt, aicSv := compileScriptForTest(t, "#PVF_File\r\n[minimum info]\r\n`阿甘左`\r\n0\t2\r\n")
	if got := ExtractAPCName(aicRaw, aicSt, aicSv); got != "阿甘左" {
		t.Errorf("APC name = %q", got)
	}

	apdRaw, apdSt, apdSv := compileScriptForTest(t, "#PVF_File\r\n[type]\r\n`change status`\r\n[duration]\r\n3000\r\n")
	if got := ExtractAppendageNote(apdRaw, apdSt, apdSv); got != "change status · 3秒" {
		t.Errorf("APD note = %q", got)
	}
}

func TestRealPVFCorpusEffects(t *testing.T) {
	pvfPath := os.Getenv("PVFFORGE_REAL_PVF")
	if pvfPath == "" {
		t.Skip("set PVFFORGE_REAL_PVF to run real PVF corpus check")
	}
	arc, err := pvf.Open(pvfPath, pvf.OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()

	st := arc.StringTable()
	sv := arc.StringView()

	var totalEqu, withEffects, totalTriggers, cleanTriggers, totalAtoms, knownAtoms, skillMods, allSkills, pvpCount, setTriggerTiers int
	unknownTags := map[string]int{}

	for _, e := range arc.Entries() {
		f := e.Path
		if !strings.HasSuffix(f, ".equ") {
			continue
		}
		raw, err := arc.ReadEntry(e)
		if err != nil || !pvf.IsBinaryScript(raw) {
			continue
		}
		totalEqu++
		detail := ParseItemDetail(ItemSummary{Path: f, Category: CategoryEquipment}, raw, st, sv)
		if detail.SetInfo != nil {
			for _, b := range detail.SetInfo.Bonuses {
				if b.Effects != nil && len(b.Effects.Triggers) > 0 {
					setTriggerTiers++
				}
			}
		}
		eff := detail.Effects
		if eff == nil || eff.Empty() {
			continue
		}
		withEffects++
		skillMods += len(eff.SkillDataMods)
		allSkills += len(eff.AllSkillItems)
		if eff.HasPVP() {
			pvpCount++
		}
		checkTriggers := func(trs []TriggerEffect) {
			for _, tr := range trs {
				totalTriggers++
				ok := len(tr.Issues) == 0
				for _, c := range tr.Conditions {
					totalAtoms++
					if c.Text != "" {
						knownAtoms++
					} else {
						ok = false
						unknownTags["cond:"+strings.ToLower(c.Tag)]++
					}
				}
				for _, br := range tr.Branches {
					for _, a := range br.Actions {
						totalAtoms++
						if a.Text != "" {
							knownAtoms++
						} else {
							ok = false
							unknownTags["act:"+strings.ToLower(a.Tag)]++
						}
					}
				}
				if ok {
					cleanTriggers++
				}
			}
		}
		checkTriggers(eff.Triggers)
		checkTriggers(eff.PvpTriggers)

		if strings.HasSuffix(f, "descendant_of_apostlepl_1.equ") || strings.HasSuffix(f, "claw_thornuyo.equ") || strings.HasSuffix(f, "claw_29748.equ") || strings.HasSuffix(f, "85lv_3_savingalife.equ") {
			dec, _ := pvf.Decompile(raw, st, sv)
			lines := strings.Split(strings.ReplaceAll(dec, "\r\n", "\n"), "\n")
			for _, tr := range eff.Triggers {
				if tr.Span.StartLine < 1 || tr.Span.StartLine > len(lines) || strings.TrimSpace(lines[tr.Span.StartLine-1]) != "[if]" {
					t.Errorf("line mismatch in %s: start=%d got=%q", f, tr.Span.StartLine, lines[tr.Span.StartLine-1])
				}
			}
		}
	}

	t.Logf("Parsed %d .equ (0 panics) | withEffects=%d skillMods=%d allSkills=%d pvp=%d setTriggerTiers=%d",
		totalEqu, withEffects, skillMods, allSkills, pvpCount, setTriggerTiers)
	t.Logf("Triggers=%d clean=%d (%.1f%%) | Atoms=%d known=%d (%.1f%%)",
		totalTriggers, cleanTriggers, float64(cleanTriggers)*100/float64(max(totalTriggers, 1)),
		totalAtoms, knownAtoms, float64(knownAtoms)*100/float64(max(totalAtoms, 1)))

	type kv struct {
		k string
		v int
	}
	var top []kv
	for k, v := range unknownTags {
		top = append(top, kv{k, v})
	}
	sort.Slice(top, func(i, j int) bool { return top[i].v > top[j].v })
	for i := 0; i < min(15, len(top)); i++ {
		t.Logf("  unrecognized %-40s %d", top[i].k, top[i].v)
	}
}
