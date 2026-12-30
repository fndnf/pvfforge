package presenter

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"pvfforge/internal/app"
	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/kb"
	"pvfforge/internal/presenter/presentertest"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

const sword = presentertest.Sword

func open(t *testing.T, all bool) *Presenter {
	t.Helper()
	cfg, cfgPath := presentertest.Config(t, all)
	p := New(app.New(cfg, cfgPath))
	t.Cleanup(func() { _ = p.Close() })
	must(t, p.OpenPVF(cfg.PVFPath))
	if all {
		must(t, p.OpenClientDir(cfg.ClientDir))
		must(t, p.OpenKB(cfg.KBDir))
	}
	return p
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, p *Presenter, path string) *ItemView {
	t.Helper()
	v, err := p.LoadItem(path)
	must(t, err)
	return v
}

func field(t *testing.T, v *ItemView, key string) EditableField {
	t.Helper()
	f, ok := v.Tooltip.Field(key)
	if !ok {
		t.Fatalf("no field %s in %s", key, v.Path)
	}
	return f
}

func TestTooltipView(t *testing.T) {
	p := open(t, true)
	must(t, p.RefreshIndex())
	v := load(t, p, sword)
	tip := v.Tooltip
	if tip.Code != 20001 || tip.Name != "无影剑-艾雷诺" || tip.RarityName != "史诗" || tip.RarityColor != "#FFB400" ||
		tip.EquipTypeLabel != "武器" || tip.AttachTypeLabel != "封装后可交易" || tip.MinLevel != 50 || tip.Grade != 55 ||
		!reflect.DeepEqual(tip.UsableJobs, []string{"鬼剑士"}) || tip.Price != 128000 || tip.Durability != 35 {
		t.Errorf("header: %+v", tip)
	}
	if v.Icon == nil || v.Icon.Rect.Dx() != 28 || v.IconNote != "" {
		t.Errorf("icon: %v %q", v.Icon, v.IconNote)
	}
	if got := tip.SkillBonuses; len(got) != 1 || got[0].Text() != "鬼剑士 [里·鬼剑术] 技能等级 +2" {
		t.Errorf("skill bonuses: %+v", got)
	}
	if v.Staged || v.Text != v.Base || !strings.Contains(v.Text, "`无影剑-艾雷诺`") {
		t.Errorf("text view: staged=%v\n%s", v.Staged, v.Text)
	}

	var base, extra []string
	for _, f := range tip.Fields(GroupBase) {
		base = append(base, f.Label+f.DisplayValue)
	}
	for _, f := range tip.Fields(GroupExtra) {
		extra = append(extra, f.Label+f.DisplayValue)
	}
	if want := []string{"物理攻击力+500 ~ +520", "魔法攻击力+390 ~ +410", "力量+45"}; !slices.Equal(base, want) {
		t.Errorf("base stats = %q", base)
	}
	if want := []string{"攻击速度+3.0%", "物理暴击率+3%", "光属性强化+12"}; !slices.Equal(extra, want) {
		t.Errorf("extra stats = %q", extra)
	}
	atk := field(t, v, "[equipment physical attack]")
	if atk.Kind != KindIntPair || atk.Value != "520" || atk.Value2 != "500" || !atk.Present {
		t.Errorf("pair field: %+v", atk)
	}

	gift := load(t, p, presentertest.Gift).Tooltip
	if len(gift.PackageItems) != 2 || gift.PackageItems[0].Name != "无影剑-艾雷诺" || gift.EquipTypeLabel != "礼盒" {
		t.Errorf("gift: %+v", gift)
	}

	shop := load(t, p, presentertest.Shop)
	if len(shop.Tooltip.EditableFields) != 0 {
		t.Errorf("shop fields: %+v", shop.Tooltip.EditableFields)
	}
	if nut := load(t, p, presentertest.Nut); nut.Tooltip != nil || !strings.Contains(nut.Text, "发放道具") {
		t.Errorf("nut: %+v", nut)
	}
	if bin := load(t, p, presentertest.Image); bin.TextErr == "" || bin.Tooltip != nil {
		t.Errorf("binary asset: %+v", bin)
	}
	if _, err := p.LoadItem("no/such.equ"); err == nil || !strings.Contains(err.Error(), "文件不存在") {
		t.Errorf("missing file: %v", err)
	}
}

func TestRepeatedStatFields(t *testing.T) {
	stat := func(n int) domain.StatField {
		return domain.StatField{Section: "[physical attack]", Label: "力量", Value: "+1", RawNums: []int{n, 9}}
	}
	v := BuildTooltipView(domain.ItemDetail{BaseStats: []domain.StatField{stat(1), stat(2)}})
	fs := v.Fields(GroupBase)
	if len(fs) != 2 || fs[0].Key == fs[1].Key || fs[1].Occurrence != 2 {
		t.Fatalf("fields: %+v", fs)
	}
	patch, err := BuildFieldPatch(fs[1], "7", "")
	must(t, err)
	if want := (workspace.FieldPatch{Section: "[physical attack]", Ints: []int32{7, 9}, Occurrence: 2, TopLevelOnly: true}); !reflect.DeepEqual(patch, want) {
		t.Errorf("patch = %+v, want %+v", patch, want)
	}
}

func TestBuildFieldPatch(t *testing.T) {
	stats := map[string]EditableField{}
	for _, f := range AddableEquipmentStats() {
		if f.Present || f.Label == "" || f.Section == "" {
			t.Errorf("catalog entry %+v", f)
		}
		stats[f.Section] = f
	}
	str := EditableField{Section: "[name]", Label: "名称", Kind: KindString}
	multi := EditableField{Section: "[basic explain]", Label: "说明", Kind: KindMultiline}
	rarity := EditableField{Section: "[rarity]", Label: "品级", Kind: KindRarity}
	pair := stats["[separate attack]"]
	full := pair
	full.Value, full.Value2 = "1", "1"

	escaped := multi
	escaped.Newline = `\n`
	for _, c := range []struct {
		f    EditableField
		a, b string
		want workspace.FieldPatch
		err  string
	}{
		{f: str, a: " 新名字 ", want: workspace.FieldPatch{Strings: []string{"新名字"}}},
		{f: str, a: " ", err: "不能为空"},
		{f: str, a: "a`b", err: "反引号"},
		{f: str, a: "a\nb", err: "换行"},
		{f: multi, a: "一\n二", want: workspace.FieldPatch{Strings: []string{"一\r\n二"}}},
		{f: escaped, a: "一\n二", want: workspace.FieldPatch{Strings: []string{`一\n二`}}},
		{f: multi, a: "", want: workspace.FieldPatch{Strings: []string{""}}},
		{f: rarity, a: "3", want: workspace.FieldPatch{Ints: []int32{3}}},
		{f: rarity, a: "-1", err: "负数"},
		{f: pair, a: "700", b: "650", want: workspace.FieldPatch{Ints: []int32{700, 650}}},
		{f: pair, a: "700", want: workspace.FieldPatch{Ints: []int32{700}}},
		{f: full, a: "700", err: "两个数值"},
		{f: stats["[attack speed]"], a: "35", want: workspace.FieldPatch{Ints: []int32{35}}},
		{f: stats["[attack speed]"], a: "+3.5%", want: workspace.FieldPatch{Ints: []int32{35}}},
		{f: stats["[attack speed]"], a: "3.55%", err: "整数"},
		{f: stats["[physical critical hit]"], a: "3%", want: workspace.FieldPatch{Ints: []int32{3}}},
		{f: stats["[stuck]"], a: "-2", want: workspace.FieldPatch{Ints: []int32{-2}}},
		{f: stats["[stuck]"], a: "+2%", want: workspace.FieldPatch{Ints: []int32{-2}}},
		{f: stats["[stuck]"], a: "3%", want: workspace.FieldPatch{Ints: []int32{-3}}},
		{f: stats["[stuck]"], a: "-1%", want: workspace.FieldPatch{Ints: []int32{1}}},
		{f: stats["[stuck]"], a: "2.0", err: "整数"},
		{f: stats["[room list move speed rate]"], a: "0.15", want: workspace.FieldPatch{Floats: []float32{0.15}}},
		{f: stats["[room list move speed rate]"], a: "+15%", want: workspace.FieldPatch{Floats: []float32{0.15}}},
		{f: stats["[room list move speed rate]"], a: "-7.5%", want: workspace.FieldPatch{Floats: []float32{-0.075}}},
		{f: stats["[room list move speed rate]"], a: "abc", err: "数值"},
		{f: stats["[HP MAX]"], a: "1,200", want: workspace.FieldPatch{Ints: []int32{1200}}},
		{f: stats["[HP MAX]"], a: "-50", want: workspace.FieldPatch{Ints: []int32{-50}}},
		{f: stats["[HP MAX]"], a: "", err: "请填写"},
		{f: stats["[HP MAX]"], a: "99999999999", err: "无效"},
		{f: stats["[HP MAX]"], a: "1.5", err: "无效"},
		{f: EditableField{Section: "[x]", Kind: "?"}, a: "1", err: "不支持"},
	} {
		got, err := BuildFieldPatch(c.f, c.a, c.b)
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%s %q: error = %v, want %q", c.f.Section, c.a, err, c.err)
			}
			continue
		}
		c.want.Section = c.f.Section
		c.want.TopLevelOnly = true
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q/%q = %+v, %v; want %+v", c.f.Section, c.a, c.b, got, err, c.want)
		}
	}
}

func TestEditRoundTrip(t *testing.T) {
	p := open(t, true)
	must(t, p.RefreshIndex())
	v := load(t, p, sword)

	edit := func(key, a, b string) {
		t.Helper()
		var err error
		if v, err = p.ApplyTooltipFieldEdit(sword, field(t, v, key), a, b); err != nil {
			t.Fatal(err)
		}
	}
	edit("[equipment physical attack]", "999", "900")
	if got := field(t, v, "[equipment physical attack]").DisplayValue; got != "+900 ~ +999" {
		t.Errorf("tooltip shows %q", got)
	}
	if !v.Staged || v.Status != "modified" || !strings.Contains(v.Text, "999\t900") || !strings.Contains(v.Base, "520\t500") {
		t.Errorf("staged=%v status=%q\n%s", v.Staged, v.Status, v.Text)
	}
	edit("[name]", "无影剑·改", "")
	edit("[rarity]", "6", "")
	edit("[minimum level]", "60", "")
	edit("[basic explain]", "第一行\n第二行", "")
	edit("[attack speed]", "5.0%", "")
	tip := v.Tooltip
	if tip.Name != "无影剑·改" || tip.RarityName != "传说" || tip.MinLevel != 60 || tip.BasicExplain != "第一行\r\n第二行" ||
		field(t, v, "[attack speed]").DisplayValue != "+5.0%" {
		t.Errorf("tooltip after edits: %+v", tip)
	}

	for _, want := range []string{"[skill levelup]", "410\t390", "`Item/Weapon/sword.img`", "[/usable job]"} {
		if !strings.Contains(v.Text, want) {
			t.Errorf("text lost %q", want)
		}
	}

	res, err := p.SearchItems(index.SearchQuery{Query: "20001", Category: domain.CategoryEquipment})
	must(t, err)
	if len(res.Items) != 1 || res.Items[0].Name != "无影剑·改" || res.Items[0].Code != 20001 {
		t.Errorf("search before reindexing: %+v", res)
	}
	must(t, p.RefreshIndex())
	if res, _ = p.SearchItems(index.SearchQuery{Query: "无影剑·改"}); res.Total != 1 {
		t.Errorf("search after reindexing: %+v", res)
	}

	i := slices.IndexFunc(MissingStats(*v.Tooltip), func(f EditableField) bool { return f.Section == "[separate attack]" })
	if i < 0 {
		t.Fatal("independent attack should be addable")
	}
	add := MissingStats(*v.Tooltip)[i]
	v, err = p.ApplyTooltipFieldEdit(sword, add, "80", "70")
	must(t, err)
	if f := field(t, v, "[separate attack]"); f.DisplayValue != "+70 ~ +80" {
		t.Errorf("added field: %+v", f)
	}
	if _, err := p.ApplyTooltipFieldEdit(sword, add, "1", "1"); err == nil {
		t.Error("adding an attribute twice should fail")
	}
	v, err = p.RemoveTooltipField(sword, field(t, v, "[separate attack]"))
	must(t, err)
	if strings.Contains(v.Text, "[separate attack]") {
		t.Error("attribute was not removed")
	}
	if _, err := p.RemoveTooltipField(sword, field(t, v, "[name]")); err == nil {
		t.Error("the name must not be removable")
	}

	v, err = p.SaveScriptText(sword, strings.Replace(v.Text, "`无影剑·改`", "`代码改名`", 1))
	must(t, err)
	if v.Tooltip.Name != "代码改名" || field(t, v, "[name]").Value != "代码改名" {
		t.Errorf("tooltip after code edit: %q", v.Tooltip.Name)
	}
	_, err = p.SaveScriptText(sword, "#PVF_File\r\n[name]\r\nnot quoted\r\n")
	if errs := CompileErrors(err); len(errs) == 0 || errs[0].Line == 0 {
		t.Errorf("syntax error = %v, positions %v", err, errs)
	}
	if load(t, p, sword).Tooltip.Name != "代码改名" {
		t.Error("a failed save changed the staged file")
	}

	v, err = p.SaveScriptText(sword, v.Base)
	must(t, err)
	if v.Staged || !p.Status().Clean {
		t.Errorf("still staged: %+v", p.Status())
	}
}

func TestEditRefusals(t *testing.T) {
	cfg, cfgPath := presentertest.Config(t, false)
	dir := filepath.Dir(cfg.PVFPath)
	path := presentertest.WritePVF(t, dir, "odd.pvf", func(s map[string]string) {
		s[presentertest.Coat] = "#PVF_File\r\n[name]\r\n`甲`\r\n`乙`\r\n[rarity]\r\n1\r\n[HP MAX]\r\n10\t1.5\r\n[price]\r\n1\r\n[price]\r\n2\r\n" +
			"[flavor text]\r\n`a\\nb`\r\n"
	})
	p := New(app.New(app.Config{PVFPath: cfg.PVFPath, SessionDir: cfg.SessionDir}, cfgPath))
	t.Cleanup(func() { _ = p.Close() })
	must(t, p.OpenPVF(path))
	if got := p.Config().SessionDir; got == cfg.SessionDir {
		t.Errorf("session directory %q of another PVF was reused", got)
	}
	t.Cleanup(func() { _ = os.RemoveAll(p.Config().SessionDir) })
	v := load(t, p, presentertest.Coat)
	for _, key := range []string{"[name]", "[HP MAX]"} {
		if _, err := p.ApplyTooltipFieldEdit(v.Path, field(t, v, key), "5", ""); !errors.Is(err, ErrNotEditable) {
			t.Errorf("%s: %v, want ErrNotEditable", key, err)
		}
	}
	if !p.Status().Clean {
		t.Error("refused edits were staged")
	}

	v, err := p.ApplyTooltipFieldEdit(v.Path, field(t, v, "[price]"), "3", "")
	must(t, err)
	if v.Tooltip.Price != 3 || !strings.Contains(v.Text, "[price]\r\n1\t") {
		t.Errorf("price = %d\n%s", v.Tooltip.Price, v.Text)
	}

	v, err = p.ApplyTooltipFieldEdit(v.Path, field(t, v, "[flavor text]"), "a\nb\nc", "")
	must(t, err)
	if !strings.Contains(v.Text, "`a\\nb\\nc`") {
		t.Errorf("text:\n%s", v.Text)
	}
	stale := field(t, v, "[price]")
	_, err = p.RemoveTooltipField(v.Path, stale)
	must(t, err)
	if _, err := p.ApplyTooltipFieldEdit(presentertest.Nut, stale, "1", ""); !errors.Is(err, ErrNotEditable) {
		t.Errorf("editing a .nut file: %v", err)
	}
}

func TestReviewAndRepack(t *testing.T) {
	p := open(t, true)
	src := p.Config().PVFPath
	orig, err := os.ReadFile(src)
	must(t, err)
	v := load(t, p, sword)
	_, err = p.ApplyTooltipFieldEdit(sword, field(t, v, "[physical attack]"), "77", "")
	must(t, err)
	_, err = p.SaveScriptText("etc/new.etc", "#PVF_File\r\n[x]\r\n1\r\n")
	must(t, err)

	if st := p.Status(); st.Added != 1 || st.Modified != 1 {
		t.Errorf("status: %+v", st)
	}
	if diffs, err := p.ListDiffs(); err != nil || len(diffs) != 2 {
		t.Errorf("diffs: %+v, %v", diffs, err)
	}
	c, err := p.FileBeforeAfter(sword)
	must(t, err)
	before, _ := c.BeforeTip.Field("[physical attack]")
	after, _ := c.AfterTip.Field("[physical attack]")
	if !c.HasTooltips || before.Value != "45" || after.Value != "77" || c.Before == c.After || c.AfterIcon == nil {
		t.Errorf("comparison: before %+v after %+v", before, after)
	}
	added, err := p.FileBeforeAfter("etc/new.etc")
	must(t, err)
	if added.Status != "added" || added.Before != "" || added.HasTooltips {
		t.Errorf("added file: %+v", added)
	}
	if r, err := p.Validate(); err != nil || !r.OK || r.Checked != 2 {
		t.Errorf("validation: %+v, %v", r, err)
	}

	if _, err := p.Repack(src, false); err == nil || !strings.Contains(err.Error(), "不能覆盖") {
		t.Errorf("repacking over the source: %v", err)
	}
	dest := strings.TrimSuffix(p.SuggestedOutput(time.Now()), ".pvf")
	res, err := p.Repack(dest, false)
	must(t, err)
	if res.Applied != 2 || res.OutputPath != dest+".pvf" {
		t.Errorf("result: %+v", res)
	}
	if now, _ := os.ReadFile(src); !slices.Equal(now, orig) {
		t.Error("the source PVF changed")
	}
	out, err := pvf.Open(res.OutputPath, pvf.OpenOptions{Encoding: pvf.EncodingUTF8})
	must(t, err)
	defer out.Close()
	if !out.Has("etc/new.etc") {
		t.Error("the exported PVF lacks the new file")
	}

	must(t, p.RollbackFile(sword))
	if st := p.Status(); len(st.Files) != 1 {
		t.Errorf("after rolling back one file: %+v", st.Files)
	}
	must(t, p.RollbackAll())
	if !p.Status().Clean || field(t, load(t, p, sword), "[physical attack]").Value != "45" {
		t.Error("rollback did not restore the file")
	}
}

func TestReferencesAndReferencePVF(t *testing.T) {
	p := open(t, false)
	for _, target := range []string{"20001", sword} {
		hits, err := p.FindReferences(target, 100)
		must(t, err)
		var paths []string
		for _, h := range hits {
			paths = append(paths, h.SourcePath)
		}
		for _, want := range []string{presentertest.Shop, presentertest.Gift} {
			if !slices.Contains(paths, want) {
				t.Errorf("references of %s = %v, want %s", target, paths, want)
			}
		}
	}
	if _, err := p.FindReferences(" ", 1); err == nil {
		t.Error("empty target should fail")
	}

	if _, ok := p.RefText(sword); ok || p.HasRef() {
		t.Error("no reference is mounted yet")
	}
	v := load(t, p, sword)
	_, err := p.ApplyTooltipFieldEdit(sword, field(t, v, "[physical attack]"), "77", "")
	must(t, err)
	if err := p.MountRefPVF(filepath.Join(t.TempDir(), "none.pvf")); err == nil || !p.HasPVF() {
		t.Errorf("mounting a missing file: %v; open: %v", err, p.HasPVF())
	}
	ref := presentertest.WritePVF(t, t.TempDir(), "ref.pvf", func(s map[string]string) {
		s[sword] = strings.Replace(s[sword], "128000", "999", 1)
	})
	must(t, p.MountRefPVF(ref))
	if text, ok := p.RefText(sword); !ok || !strings.Contains(text, "999") {
		t.Errorf("reference text: %v\n%s", ok, text)
	}
	if st := p.Status(); len(st.Files) != 1 {
		t.Errorf("mounting a reference lost staged edits: %+v", st)
	}
	var re *RefError
	cfg := p.Config()
	if err := p.OpenPVFWith(cfg.PVFPath, ref+"x", cfg.SessionDir, cfg.Encoding); !errors.As(err, &re) || !p.HasPVF() || p.HasRef() {
		t.Errorf("opening with a broken reference: %v", err)
	}
}

func TestKnowledgeBase(t *testing.T) {
	p := open(t, true)
	hits, err := p.SearchKB(kb.SearchQuery{Query: "暴击率"})
	if err != nil || len(hits) == 0 || hits[0].KBID != "doc_1" {
		t.Fatalf("search: %+v, %v", hits, err)
	}
	if rec, err := p.ShowKB("doc_1"); err != nil || !strings.Contains(rec.Body, "公式") {
		t.Errorf("show: %+v, %v", rec, err)
	}
	if hits, err := p.LookupFieldHelp("[minimum level]", 5); err != nil || len(hits) == 0 {
		t.Errorf("field help: %+v, %v", hits, err)
	}
	if fns, err := p.SearchNutAPI("passive", 5); err != nil || len(fns) != 1 {
		t.Errorf("nut api: %+v, %v", fns, err)
	}
	if _, err := open(t, false).SearchKB(kb.SearchQuery{Query: "x"}); !errors.Is(err, app.ErrNoKB) {
		t.Errorf("without a KB: %v", err)
	}
}

func TestWithoutPVF(t *testing.T) {
	p := New(app.New(app.Config{}, filepath.Join(t.TempDir(), "c.json")))
	if p.HasPVF() || !p.Status().Clean || p.Info().FileCount != 0 || len(p.Categories()) != len(domain.AllBusinessCategories) {
		t.Error("unexpected state")
	}
	_, err1 := p.LoadItem("a")
	_, _, err2 := p.FilteredTree("")
	_, err3 := p.SearchItems(index.SearchQuery{})
	_, err4 := p.Validate()
	for i, err := range []error{err1, err2, err3, err4, p.RollbackAll(), p.RefreshIndex()} {
		if !errors.Is(err, app.ErrNoWorkspace) {
			t.Errorf("%d: %v", i, err)
		}
	}
	must(t, p.Close())
}

func TestDirTree(t *testing.T) {
	paths := []string{"b/x.equ", "a-b/1.stk", "a/z.lst", "a/b/c.equ", "a/b/d.equ", "root.lst", "a/b/c.equ"}
	var dump func(ns []*TreeNode, indent string) string
	dump = func(ns []*TreeNode, indent string) string {
		var sb strings.Builder
		for _, n := range ns {
			sb.WriteString(indent + n.Name)
			if n.IsDir {
				sb.WriteString("/")
			}
			sb.WriteString(" " + string(rune('0'+n.Count)) + "\n" + dump(n.Children, indent+" "))
		}
		return sb.String()
	}
	want := "a/ 3\n b/ 2\n  c.equ 1\n  d.equ 1\n z.lst 1\na-b/ 1\n 1.stk 1\nb/ 1\n x.equ 1\nroot.lst 1\n"
	if got := dump(BuildDirTree(paths), ""); got != want {
		t.Errorf("tree:\n%s\nwant:\n%s", got, want)
	}
	if got := FilterPaths(paths, `A\B equ`); !slices.Equal(got, []string{"a/b/c.equ", "a/b/d.equ", "a/b/c.equ"}) {
		t.Errorf("filtered: %v", got)
	}
	if BuildDirTree(nil) != nil {
		t.Error("empty tree")
	}

	p := open(t, false)
	tree, n, err := p.FilteredTree("weapon")
	if err != nil || n != 1 || len(tree) != 1 || tree[0].Name != "equipment" {
		t.Errorf("filtered tree: %+v %d %v", tree, n, err)
	}
}

func TestConcurrentUse(t *testing.T) {
	p := open(t, true)
	cfg := p.Config()
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 10 {
				v, err := p.LoadItem(sword)
				if err != nil {
					t.Error(err)
					return
				}
				if f, ok := v.Tooltip.Field("[grade]"); ok {
					if _, err := p.ApplyTooltipFieldEdit(sword, f, "60", ""); err != nil {
						t.Error(err)
					}
				}
				if _, err := p.SearchItems(index.SearchQuery{Query: "剑"}); err != nil {
					t.Error(err)
				}
				_, _ = p.SearchKB(kb.SearchQuery{Query: "暴击率"})
			}
		})
	}
	wg.Go(func() {
		for range 3 {
			if err := p.OpenPVF(cfg.PVFPath); err != nil {
				t.Error(err)
			}
			if err := p.OpenKB(cfg.KBDir); err != nil {
				t.Error(err)
			}
		}
	})
	wg.Wait()
}

func TestExplainAndStatFormattingRoundTrip(t *testing.T) {
	p := open(t, false)
	titlePath := "equipment/character/common/title/apostle.equ"
	script := "#PVF_File\r\n" +
		"[name]\r\n`使徒的后裔`\r\n" +
		"[explain]\r\n`攻擊時，有1%%的機率增加力量。\r\n附加7%%的傷害`\r\n" +
		"[rarity]\r\n2\r\n" +
		"[equipment type]\r\n`[title name]`\r\n" +
		"[stuck]\r\n-2\r\n" +
		"[stuck resistance]\r\n15\r\n" +
		"[room list move speed rate]\r\n0.15\r\n"
	v, err := p.SaveScriptText(titlePath, script)
	must(t, err)
	tip := v.Tooltip

	ex := field(t, v, "[explain]")
	if !ex.Present || ex.DisplayValue != "攻擊時，有1%的機率增加力量。\n附加7%的傷害" {
		t.Fatalf("[explain] field = %+v", ex)
	}
	if _, hasBasic := tip.Field("[basic explain]"); hasBasic {
		t.Errorf("should not show missing [basic explain] when [explain] is present")
	}

	stuck := field(t, v, "[stuck]")
	if stuck.DisplayValue != "+2%" || stuck.Value != "-2" || !stuck.Negate {
		t.Errorf("[stuck] field = %+v", stuck)
	}
	evade := field(t, v, "[stuck resistance]")
	if evade.DisplayValue != "+1.5%" || evade.Value != "15" {
		t.Errorf("[stuck resistance] field = %+v", evade)
	}
	town := field(t, v, "[room list move speed rate]")
	if town.Kind != KindFloat || town.DisplayValue != "+15%" || town.Value != "0.15" || !town.RatioPct {
		t.Errorf("[room list move speed rate] field = %+v", town)
	}

	v, err = p.ApplyTooltipFieldEdit(titlePath, ex, "新说明 5%%", "")
	must(t, err)
	if got := field(t, v, "[explain]"); got.DisplayValue != "新说明 5%" || strings.Contains(v.Text, "[basic explain]") {
		t.Errorf("edited [explain] = %+v\n%s", got, v.Text)
	}

	v, err = p.ApplyTooltipFieldEdit(titlePath, field(t, v, "[stuck]"), "+3%", "")
	must(t, err)
	if got := field(t, v, "[stuck]"); got.DisplayValue != "+3%" || got.Value != "-3" {
		t.Errorf("edited [stuck] = %+v", got)
	}

	v, err = p.ApplyTooltipFieldEdit(titlePath, field(t, v, "[room list move speed rate]"), "20%", "")
	must(t, err)
	if got := field(t, v, "[room list move speed rate]"); got.DisplayValue != "+20%" || got.Value != "0.2" {
		t.Errorf("edited town move speed = %+v", got)
	}
}

func TestTooltipAddStatDoesNotCorruptPVPAndHydratesEffects(t *testing.T) {
	p := open(t, true)
	must(t, p.RefreshIndex())
	equPath := "equipment/weapon/pvp_effects.equ"
	script := "#PVF_File\r\n" +
		"[name]\r\n`决斗场测试剑`\r\n" +
		"[rarity]\r\n4\r\n" +
		"[equipment type]\r\n`[weapon]`\r\n" +
		"[skill data up]\r\n`[swordman]`\r\n47\t`[dungeon type]`\r\n`[static]`\r\n1\t`+`\r\n20\t[/skill data up]\r\n" +
		"[pvp]\r\n[attack speed]\r\n20\r\n[/pvp]\r\n"
	v, err := p.SaveScriptText(equPath, script)
	must(t, err)

	// Verify skill name hydration & summary.
	if v.Tooltip.Effects == nil || len(v.Tooltip.Effects.SkillDataMods) != 1 {
		t.Fatalf("effects = %+v", v.Tooltip.Effects)
	}
	groups := GroupSkillDataMods(v.Tooltip.Effects.SkillDataMods)
	if len(groups) != 1 || groups[0].SkillName != "里·鬼剑术" {
		t.Errorf("hydrated skill group = %+v", groups)
	}
	if sum := EffectsSummary(v.Tooltip.Effects); !strings.Contains(sum, "1 项技能修正") || !strings.Contains(sum, "决斗场另有定义") {
		t.Errorf("summary = %q", sum)
	}

	// Adding top-level [attack speed] via MissingStats must NOT touch [pvp]'s [attack speed].
	idx := slices.IndexFunc(MissingStats(*v.Tooltip), func(f EditableField) bool { return f.Section == "[attack speed]" })
	if idx < 0 {
		t.Fatal("[attack speed] should be addable when only present inside [pvp]")
	}
	v, err = p.ApplyTooltipFieldEdit(equPath, MissingStats(*v.Tooltip)[idx], "+8.0%", "")
	must(t, err)
	if got := field(t, v, "[attack speed]"); got.DisplayValue != "+8.0%" || got.Value != "80" {
		t.Errorf("top-level [attack speed] = %+v", got)
	}
	if !strings.Contains(v.Text, "[pvp]\r\n\r\n[attack speed]\r\n20\t\r\n[/pvp]") {
		t.Errorf("[pvp] [attack speed] was overwritten!\n%s", v.Text)
	}
}

func TestP2EffectContextHydrationAndSharedRefCount(t *testing.T) {
	p := open(t, true)

	// Stage a skill with [level property], an .apd, an .aic, and two .equ referencing the same .apd.
	_, err := p.SaveScriptText("skill/swordman/w.skl", "#PVF_File\r\n"+
		"[name]\r\n`里·鬼剑术`\r\n"+
		"[level property]\r\n1\t99\t`物理攻击力 : <int>%%\r\n大成功率 : <float1>%%`\r\n-1\t0\t1.0\t2\t2\t0.1\r\n[/level property]\r\n")
	must(t, err)
	_, err = p.SaveScriptText("appendage/appendage.lst", "#PVF_File\r\n803\t`buff/test_buff.apd`\r\n")
	must(t, err)
	_, err = p.SaveScriptText("appendage/buff/test_buff.apd", "#PVF_File\r\n[type]\r\n`change status`\r\n[duration]\r\n5000\r\n")
	must(t, err)
	_, err = p.SaveScriptText("aicharacter/aicharacter.lst", "#PVF_File\r\n410\t`swordman/aganzo.aic`\r\n")
	must(t, err)
	_, err = p.SaveScriptText("aicharacter/swordman/aganzo.aic", "#PVF_File\r\n[minimum info]\r\n`阿甘左`\r\n0\t1\r\n")
	must(t, err)

	equA := "equipment/weapon/context_a.equ"
	equB := "equipment/weapon/context_b.equ"
	_, err = p.SaveScriptText(equB, "#PVF_File\r\n[name]\r\n`引用者B`\r\n[if]\r\n[attack success]\r\n1\r\n[/if]\r\n[then]\r\n[target]\r\n`myself`\r\n-1\r\n[appendage]\r\n803\r\n[/then]\r\n")
	must(t, err)
	_, err = p.SaveScriptText(equA, "#PVF_File\r\n"+
		"[name]\r\n`上下文测试剑`\r\n"+
		"[skill data up]\r\n`[swordman]`\r\n47\t`[all]`\r\n`[static]`\r\n2\t`+`\r\n5\t[/skill data up]\r\n"+
		"[if]\r\n[attack success]\r\n1\r\n[/if]\r\n"+
		"[then]\r\n[target]\r\n`myself`\r\n-1\r\n"+
		"[appendage]\r\n803\r\n"+
		"[summon apc]\r\n410\t-1\t1\r\n"+
		"[/then]\r\n")
	must(t, err)

	must(t, p.RefreshIndex())
	v := load(t, p, equA)
	eff := v.Tooltip.Effects
	if eff == nil || len(eff.SkillDataMods) != 1 {
		t.Fatalf("effects = %+v", eff)
	}
	mod := eff.SkillDataMods[0]
	if mod.SkillName != "里·鬼剑术" || mod.SkillPath != "skill/swordman/w.skl" || mod.ColHint != "大成功率" || !strings.Contains(mod.Text, "大成功率") {
		t.Errorf("hydrated skill mod = %+v", mod)
	}
	if len(eff.Triggers) != 1 || len(eff.Triggers[0].Branches) != 1 || len(eff.Triggers[0].Branches[0].Actions) != 2 {
		t.Fatalf("triggers = %+v", eff.Triggers)
	}
	apdAct := eff.Triggers[0].Branches[0].Actions[0]
	if apdAct.RefPath != "appendage/buff/test_buff.apd" || apdAct.RefNote != "change status · 5秒" || apdAct.RefCount != 2 {
		t.Errorf("hydrated apd action = %+v", apdAct)
	}
	apcAct := eff.Triggers[0].Branches[0].Actions[1]
	if apcAct.RefPath != "aicharacter/swordman/aganzo.aic" || apcAct.RefName != "阿甘左" || apcAct.Text != "召唤人偶 [阿甘左] (#410)" {
		t.Errorf("hydrated apc action = %+v", apcAct)
	}
}

func TestArmorTypeLabel(t *testing.T) {
	p := open(t, false)
	cases := []struct {
		name      string
		script    string
		wantEquip string
		wantArmor string
	}{
		{
			name:      "cloth coat",
			script:    "#PVF_File\r\n[name]\r\n`布甲上衣`\r\n[equipment type]\r\n`[coat]`\r\n16\r\n[sub type]\r\n0\r\n",
			wantEquip: "上衣", wantArmor: "布甲",
		},
		{
			name:      "leather shoes",
			script:    "#PVF_File\r\n[name]\r\n`皮甲鞋`\r\n[equipment type]\r\n`[shoes]`\r\n17\r\n[sub type]\r\n1\r\n",
			wantEquip: "鞋", wantArmor: "皮甲",
		},
		{
			name:      "light pants",
			script:    "#PVF_File\r\n[name]\r\n`轻甲下装`\r\n[equipment type]\r\n`[pants]`\r\n16\r\n[sub type]\r\n2\r\n",
			wantEquip: "下装", wantArmor: "轻甲",
		},
		{
			name:      "heavy shoulder",
			script:    "#PVF_File\r\n[name]\r\n`重甲头肩`\r\n[equipment type]\r\n`[shoulder]`\r\n17\r\n[sub type]\r\n3\r\n",
			wantEquip: "头肩", wantArmor: "重甲",
		},
		{
			name:      "plate waist",
			script:    "#PVF_File\r\n[name]\r\n`板甲腰带`\r\n[equipment type]\r\n`[waist]`\r\n18\r\n[sub type]\r\n4\r\n",
			wantEquip: "腰带", wantArmor: "板甲",
		},
		{
			name:      "item group fallback",
			script:    "#PVF_File\r\n[name]\r\n`缺省子类型皮甲鞋`\r\n[equipment type]\r\n`[shoes]`\r\n[item group name]\r\n`lt shoes`\r\n",
			wantEquip: "鞋", wantArmor: "皮甲",
		},
		{
			name:      "armor without sub type or group",
			script:    "#PVF_File\r\n[name]\r\n`未知材质上衣`\r\n[equipment type]\r\n`[coat]`\r\n",
			wantEquip: "上衣", wantArmor: "",
		},
		{
			name:      "weapon with sub type is not armor",
			script:    "#PVF_File\r\n[name]\r\n`武器`\r\n[equipment type]\r\n`[weapon]`\r\n22\r\n[sub type]\r\n1\r\n",
			wantEquip: "武器", wantArmor: "",
		},
		{
			name:      "avatar coat with sub type is not armor",
			script:    "#PVF_File\r\n[name]\r\n`上衣装扮`\r\n[equipment type]\r\n`[coat avatar]`\r\n0\r\n[sub type]\r\n0\r\n",
			wantEquip: "上衣装扮", wantArmor: "",
		},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := "equipment/test_armor_" + string(rune('a'+i)) + ".equ"
			_, err := p.SaveScriptText(path, tc.script)
			must(t, err)
			v := load(t, p, path)
			if v.Tooltip.EquipTypeLabel != tc.wantEquip || v.Tooltip.ArmorTypeLabel != tc.wantArmor {
				t.Errorf("got equip=%q armor=%q, want equip=%q armor=%q",
					v.Tooltip.EquipTypeLabel, v.Tooltip.ArmorTypeLabel, tc.wantEquip, tc.wantArmor)
			}
		})
	}
}

func TestCreaturePreview(t *testing.T) {
	p := open(t, true)

	_, err := p.SaveScriptText("creature/creature.lst", "#PVF_File\r\n11165\t`sd/mage.cre`\r\n11166\t`legacy/snake.cre`\r\n")
	must(t, err)
	_, err = p.SaveScriptText("creature/sd/animation/stand.ani",
		"#PVF_File\r\n[LOOP]\r\n1\r\n[FRAME MAX]\r\n2\r\n"+
			"[FRAME000]\r\n\t[IMAGE]\r\n\t\t`Item/Weapon/sword.img`\t1\r\n\t[IMAGE POS]\r\n\t\t-10\t-20\r\n\t[DELAY]\r\n\t\t100\r\n"+
			"[FRAME001]\r\n\t[IMAGE]\r\n\t\t`Item/Weapon/sword.img`\t0\r\n\t[IMAGE POS]\r\n\t\t-10\t-20\r\n\t[DELAY]\r\n\t\t100\r\n")
	must(t, err)
	_, err = p.SaveScriptText("creature/sd/animation/walk.ani",
		"#PVF_File\r\n[LOOP]\r\n1\r\n[FRAME MAX]\r\n1\r\n"+
			"[FRAME000]\r\n\t[IMAGE]\r\n\t\t`Item/Weapon/sword.img`\t0\r\n\t[IMAGE POS]\r\n\t\t-10\t-20\r\n\t[DELAY]\r\n\t\t100\r\n")
	must(t, err)
	_, err = p.SaveScriptText("creature/sd/skill/skill.skl", "#PVF_File\r\n[active status recovery]\r\n`any`\r\n")
	must(t, err)
	_, err = p.SaveScriptText("creature/sd/mage.cre", "#PVF_File\r\n"+
		"[name]\r\n`SD 女法師寵物`\r\n"+
		"[width]\r\n10\t10\r\n"+
		"[move speed]\r\n286\t238\t114\t95\t70\r\n"+
		"[gravity]\r\n1500\r\n"+
		"[start level]\r\n1\r\n[permission level]\r\n1\r\n[max level]\r\n50\r\n[parent max level]\r\n50\r\n"+
		"[artifact slot]\r\n`red`\r\n`blue`\r\n`green`\r\n[/artifact slot]\r\n"+
		"[learn overskill level]\r\n100\r\n"+
		"[basic motion]\r\n`Animation/stand.ani`\r\n"+
		"[walk motion]\r\n`Animation/walk.ani`\r\n"+
		"[skill list]\r\n[skill node]\r\n0\r\n[skill type]\r\n`general skill`\r\n[skill name]\r\n`SD 世界的玩具`\r\n"+
		"[skill explain]\r\n`解除所有异常状态。`\r\n[skill recovery time]\r\n60000\r\n[learn skill level]\r\n1\r\n[skill mp]\r\n10\r\n"+
		"[skill info]\r\n`skill/skill.skl`\r\n[/skill node]\r\n[/skill list]\r\n")
	must(t, err)

	_, err = p.SaveScriptText("creature/legacy/snake.cre", "#PVF_File\r\n"+
		"[name]\r\n`蛇靈紅雲`\r\n"+
		"[skill recovery time]\r\n40000\r\n[over skill recovery time]\r\n60000\r\n"+
		"[learn overskill level]\r\n25\r\n"+
		"[skill string]\r\n`風卷殘雲`\r\n`擊退敵人。`\r\n`大地之力`\r\n`吸附周圍敵人。`\r\n[/skill string]\r\n")
	must(t, err)

	_, err = p.SaveScriptText("equipment/creature/sd_mage.equ", "#PVF_File\r\n"+
		"[name]\r\n`SD 女法師寵物`\r\n[rarity]\r\n2\r\n[equipment type]\r\n`[creature]`\r\n0\r\n[sub type]\r\n0\r\n[creature species]\r\n11165\r\n")
	must(t, err)
	_, err = p.SaveScriptText("equipment/creature/egg_sd_mage.equ", "#PVF_File\r\n"+
		"[name]\r\n`SD 女法師寵物的蛋`\r\n[rarity]\r\n2\r\n[equipment type]\r\n`[creature]`\r\n0\r\n[sub type]\r\n1\r\n[creature species]\r\n11165\r\n")
	must(t, err)
	_, err = p.SaveScriptText("equipment/equipment.lst", "#PVF_File\r\n"+
		"20001\t`character/swordman/weapon/sword.equ`\r\n"+
		"20002\t`character/common/jacket/coat.equ`\r\n"+
		"63202\t`creature/sd_mage.equ`\r\n"+
		"63213\t`creature/egg_sd_mage.equ`\r\n")
	must(t, err)

	must(t, p.RefreshIndex())

	v := load(t, p, "creature/sd/mage.cre")
	tip := v.Tooltip
	if tip.Creature == nil {
		t.Fatal("expected Creature info")
	}
	if v.Icon == nil || tip.IconPath != "Item/Weapon/sword.img" || tip.IconIndex != 1 {
		t.Errorf("creature icon = (%v, %q #%d), want sword.img #1", v.Icon != nil, tip.IconPath, tip.IconIndex)
	}
	if _, hasMoveStat := tip.Field("[move speed]"); hasMoveStat {
		t.Error(".cre should not parse [move speed] as equipment percentage stat")
	}
	cre := tip.Creature
	if cre.StartLevel != 1 || cre.MaxLevel != 50 || !slices.Equal(cre.ArtifactSlots, []string{"红", "蓝", "绿"}) ||
		!slices.Equal(cre.MoveSpeed, []int{286, 238, 114, 95, 70}) {
		t.Errorf("creature fields = %+v", cre)
	}
	if len(cre.Motions) != 2 || cre.Motions[0].Kind != "待机" || cre.Motions[0].Path != "creature/sd/animation/stand.ani" {
		t.Errorf("creature motions = %+v", cre.Motions)
	}
	if len(cre.Skills) != 1 || cre.Skills[0].Type != "普通技能" || cre.Skills[0].Name != "SD 世界的玩具" ||
		cre.Skills[0].RecoveryTime != 60000 || cre.Skills[0].SkillInfo != "creature/sd/skill/skill.skl" {
		t.Errorf("creature skills = %+v", cre.Skills)
	}
	if len(cre.LinkedItems) != 2 || cre.LinkedItems[0].Code != 63202 || cre.LinkedItems[0].IsEgg || !cre.LinkedItems[1].IsEgg {
		t.Errorf("creature linked items = %+v", cre.LinkedItems)
	}

	equView := load(t, p, "equipment/creature/sd_mage.equ")
	if equView.Tooltip.CreatureSpecies != 11165 || equView.Tooltip.CreatureSpeciesName != "SD 女法師寵物" ||
		equView.Tooltip.CreatureSpeciesPath != "creature/sd/mage.cre" {
		t.Errorf("creature equ link = (%d, %q, %q)", equView.Tooltip.CreatureSpecies, equView.Tooltip.CreatureSpeciesName, equView.Tooltip.CreatureSpeciesPath)
	}

	legacy := load(t, p, "creature/legacy/snake.cre").Tooltip.Creature
	if legacy == nil || len(legacy.Skills) != 2 ||
		legacy.Skills[0].Type != "普通技能" || legacy.Skills[0].Name != "風卷殘雲" || legacy.Skills[0].RecoveryTime != 40000 ||
		legacy.Skills[1].Type != "终结技能" || legacy.Skills[1].Name != "大地之力" || legacy.Skills[1].RecoveryTime != 60000 || legacy.Skills[1].LearnLevel != 25 {
		t.Errorf("legacy creature skills = %+v", legacy)
	}
}

func TestOpenInNewSessionMovesBackOnFailure(t *testing.T) {
	cfg, cfgPath := presentertest.Config(t, false)
	p := New(app.New(cfg, cfgPath))
	t.Cleanup(func() { _ = p.Close() })
	must(t, os.MkdirAll(cfg.SessionDir, 0o755))
	marker := filepath.Join(cfg.SessionDir, "marker")
	must(t, os.WriteFile(marker, nil, 0o644))

	bad := errors.New("cannot open")
	if kept, err := p.OpenInNewSession(cfg.SessionDir, func() error { return bad }); kept != "" || !errors.Is(err, bad) {
		t.Fatalf("kept %q, err %v", kept, err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("the session was not moved back: %v", err)
	}

	// A PVF without its reference is open, so the old session stays aside.
	kept, err := p.OpenInNewSession(cfg.SessionDir, func() error {
		return p.OpenPVFWith(cfg.PVFPath, cfg.PVFPath+"x", cfg.SessionDir, cfg.Encoding)
	})
	var re *RefError
	if !errors.As(err, &re) || !p.HasPVF() {
		t.Fatalf("err %v", err)
	}
	if _, err := os.Stat(filepath.Join(kept, "marker")); err != nil {
		t.Error(err)
	}
}
