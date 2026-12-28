package presenter

import (
	"bytes"
	"errors"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pvfforge/internal/app"
	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/presenter/presentertest"
	"pvfforge/internal/slimming"
)

const (
	pagesANI      = "character/swordman/animation/slash.ani"
	pagesBlankANI = "etc/blank.ani"
	pagesOrphan   = "stackable/lost.stk"
	pagesReview   = "map/lost/lonely.act"
	pagesImage    = "sprite/item/weapon/sword.img"

	pagesANIText = "#PVF_File\r\n[LOOP]\r\n1\r\n[FRAME MAX]\r\n3\r\n" +
		"[FRAME000]\r\n[IMAGE]\r\n`Item/Weapon/sword.img`\t0\r\n[IMAGE POS]\r\n-10\t-20\r\n[DELAY]\r\n80\r\n" +
		"[FRAME001]\r\n[IMAGE]\r\n`Item/Weapon/sword.img`\t1\r\n[IMAGE POS]\r\n10\t-20\r\n[DELAY]\r\n120\r\n" +
		"[FRAME002]\r\n[IMAGE]\r\n`Item/Weapon/gone.img`\t0\r\n[IMAGE POS]\r\n0\t0\r\n"
)

func pagesPVF(s map[string]string) {
	s[pagesANI] = pagesANIText
	s[pagesBlankANI] = "#PVF_File\r\n[FRAME MAX]\r\n1\r\n[FRAME000]\r\n[IMAGE]\r\n``\t0\r\n[IMAGE POS]\r\n0\t0\r\n"
	s[pagesOrphan] = "#PVF_File\r\n[name]\r\n`遗失的药水`\r\n"
	s[pagesReview] = "#PVF_File\r\n[note]\r\n1\r\n"
	s["monster/monster.lst"] = "#PVF_File\r\n1\t`gone.mob`\r\n"
}

func openPages(t *testing.T, client bool) *Presenter {
	t.Helper()
	dir := t.TempDir()
	p := New(app.New(app.Config{SessionDir: filepath.Join(dir, "session"), Encoding: "utf-8"}, filepath.Join(dir, "config.json")))
	t.Cleanup(func() { _ = p.Close() })
	cfg, _ := presentertest.Config(t, false)
	must(t, p.OpenPVFWith(presentertest.WritePVF(t, dir, "Script.pvf", pagesPVF), "", filepath.Join(dir, "session"), cfg.Encoding))
	if client {
		must(t, p.OpenClientDir(presentertest.WriteClient(t, dir)))
	}
	return p
}

func TestNPKCatalogAndFrames(t *testing.T) {
	p := openPages(t, true)
	cat, err := p.NPKCatalog()
	must(t, err)
	if cat.Len() != 1 || cat.NPKCount != 1 {
		t.Fatalf("%d images in %d archives", cat.Len(), cat.NPKCount)
	}
	for query, want := range map[string]int{
		"": 1, "SWORD weapon": 1, `Item\Weapon`: 1, "sprite_item_weapon.npk sword": 1, "sword axe": 0,
	} {
		if rows, total := cat.Search(query, 10); total != want || len(rows) != want {
			t.Errorf("%q: %d of %d rows, want %d", query, len(rows), total, want)
		}
	}
	if rows, total := cat.Search("sword", 0); len(rows) != 0 || total != 1 {
		t.Errorf("capped: %d of %d", len(rows), total)
	}
	rows, _ := cat.Search("", 10)
	if r := rows[0]; r.Path != pagesImage || r.NPK != "sprite_item_weapon.NPK" || r.Size <= 0 {
		t.Errorf("row %+v", r)
	}

	img, err := p.NPKOpenImage(rows[0].Path)
	must(t, err)
	if img.Version != 2 || len(img.Frames) != 2 || img.Frames[1].Width != 28 || img.Frames[1].CanvasHeight != 28 ||
		img.Frames[0].ColorFormat.String() != "ARGB8888" {
		t.Errorf("image %+v", img)
	}
	first, err := img.Decode(0)
	must(t, err)
	second, err := img.Decode(1)
	must(t, err)
	if first.Rect.Dx() != 28 || bytes.Equal(first.Pix, second.Pix) {
		t.Errorf("frames %v and %v", first.Rect, second.Rect)
	}
	if _, err := img.Decode(2); err == nil {
		t.Error("decoded a frame that does not exist")
	}
	if _, err := p.NPKOpenImage("sprite/none.img"); err == nil {
		t.Error("opened an image that does not exist")
	}

	if name := NPKFrameFileName(img.Path, 1); name != "sword_1.png" {
		t.Errorf("file name %s", name)
	}
	dest := filepath.Join(t.TempDir(), "out")
	file, err := img.ExportPNG(1, dest)
	must(t, err)
	if file != dest+".png" {
		t.Errorf("wrote %s", file)
	}
	data, err := os.ReadFile(file)
	must(t, err)
	got, err := png.Decode(bytes.NewReader(data))
	must(t, err)
	for _, at := range [][2]int{{0, 0}, {14, 14}, {20, 3}} {
		if r1, g1, b1, a1 := got.At(at[0], at[1]).RGBA(); true {
			if r2, g2, b2, a2 := second.At(at[0], at[1]).RGBA(); r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
				t.Errorf("pixel %v differs", at)
			}
		}
	}
	if _, err := img.ExportPNG(0, dest); err == nil {
		t.Error("replaced a file the dialog did not ask about")
	}
	if after, _ := os.ReadFile(file); !bytes.Equal(after, data) {
		t.Error("the refused export changed the file")
	}
}

func TestMediaANI(t *testing.T) {
	p := openPages(t, true)
	rows, total, err := p.MediaListANI("", 1)
	must(t, err)
	if total != 2 || len(rows) != 1 || rows[0].Path != pagesANI || rows[0].Size == 0 {
		t.Errorf("%d animations, first %+v", total, rows)
	}
	if rows, total, _ := p.MediaListANI("ETC blank", 10); total != 1 || rows[0].Path != pagesBlankANI {
		t.Errorf("filtered: %+v", rows)
	}

	ani, err := p.MediaOpenANI(`Character\Swordman\Animation\Slash.ani`)
	must(t, err)
	if ani.Path != pagesANI || !ani.HasClient || !ani.Loop || len(ani.Frames) != 3 || ani.Frames[1].DelayMs != 120 ||
		!strings.Contains(ani.Text, "[FRAME001]") {
		t.Fatalf("animation %+v", ani)
	}

	if ani.Bounds.Dx() != 48 || ani.Bounds.Dy() != 28 {
		t.Errorf("bounds %v", ani.Bounds)
	}
	for i := range 2 {
		f, err := ani.Render(i)
		must(t, err)
		if b := f.Bounds(); b.Dx() != 28 || !b.In(ani.Bounds) {
			t.Errorf("frame %d covers %v of %v", i, b, ani.Bounds)
		}
	}
	if _, err := ani.Render(2); err == nil || !strings.Contains(err.Error(), "客户端缺少贴图") {
		t.Errorf("missing image: %v", err)
	}
	if _, err := p.MediaOpenANI(presentertest.Image); err == nil {
		t.Error("opened a file that is no animation")
	}
	if _, err := p.MediaOpenANI("none.ani"); err == nil {
		t.Error("opened a file that does not exist")
	}

	p = openPages(t, false)
	ani, err = p.MediaOpenANI(pagesANI)
	must(t, err)
	if ani.HasClient || !ani.Bounds.Empty() || len(ani.Frames) != 3 {
		t.Errorf("without a client: %+v", ani)
	}
	if _, err := ani.Render(0); !errors.Is(err, errMediaNoClient) {
		t.Errorf("rendering without a client: %v", err)
	}
	blank, err := p.MediaOpenANI(pagesBlankANI)
	must(t, err)
	if _, err := blank.Render(0); err != nil {
		t.Errorf("a frame without an image needs no client: %v", err)
	}
	if _, err := p.NPKCatalog(); !errors.Is(err, errMediaNoClient) {
		t.Errorf("catalog without a client: %v", err)
	}
}

const (
	pagesAxe   = "equipment/character/swordman/weapon/axe.equ"
	pagesTroll = "monster/troll.mob"
)

func pagesRef(t *testing.T, dir string) string {
	return presentertest.WritePVF(t, dir, "ref.pvf", func(s map[string]string) {
		s["aaa.etc"] = "#PVF_File\r\n[first]\r\n`这些字符串排在最前`\r\n"
		s[presentertest.Coat] = strings.Replace(s[presentertest.Coat], "羊毛背心", "丝绸背心", 1)
		s[pagesTroll] = "#PVF_File\r\n[name]\r\n`巨魔`\r\n[animation]\r\n`troll/walk.ani`\r\n"
		s["monster/troll/walk.ani"] = strings.ReplaceAll(pagesANIText, "gone.img", "sword.img")
		s["monster/monster.lst"] = "#PVF_File\r\n7\t`troll.mob`\r\n"
		delete(s, presentertest.Shop)
	})
}

func TestCompareWithRef(t *testing.T) {
	p := open(t, true)
	if _, err := p.CompareWithRef(); !errors.Is(err, errCompareNoRef) {
		t.Errorf("without a reference: %v", err)
	}
	must(t, p.MountRefPVF(pagesRef(t, t.TempDir())))
	res, err := p.CompareWithRef()
	must(t, err)
	got := map[string]string{}
	for _, e := range res.Entries {
		got[e.Path] = e.Status
	}
	delete(got, "stringtable.bin")
	want := map[string]string{
		"aaa.etc": CompareAddedInRef, pagesTroll: CompareAddedInRef, "monster/troll/walk.ani": CompareAddedInRef,
		"monster/monster.lst": CompareAddedInRef, presentertest.Coat: CompareModified, presentertest.Shop: CompareOnlyInPrimary,
	}
	if !maps.Equal(got, want) {
		t.Errorf("differences %v\nwant %v", got, want)
	}
	if res.AddedInRef != 4 || res.OnlyInPrimary != 1 || res.Unchanged == 0 {
		t.Errorf("counts %+v", res.ArchiveDiffSummary)
	}
	if !slices.IsSortedFunc(res.Entries, func(a, b index.ArchiveDiffEntry) int { return strings.Compare(a.Path, b.Path) }) {
		t.Error("not sorted")
	}
	if rows, total := res.Filter("MONSTER troll", CompareAddedInRef, 1); total != 2 || len(rows) != 1 {
		t.Errorf("filter: %d of %d", len(rows), total)
	}
	if _, total := res.Filter("coat", CompareAddedInRef, 9); total != 0 {
		t.Errorf("%d added coats", total)
	}

	f, err := p.CompareTexts(presentertest.Coat)
	must(t, err)
	if !f.InPrimary || !f.InRef || !f.IsScript || !strings.Contains(f.Primary, "羊毛背心") || !strings.Contains(f.Ref, "丝绸背心") {
		t.Errorf("texts %+v", f)
	}
	if f, err := p.CompareTexts(presentertest.Shop); err != nil || f.InRef || f.Ref != "" {
		t.Errorf("only in the primary PVF: %+v, %v", f, err)
	}
	if f, err := p.CompareTexts(presentertest.Image); err != nil || f.PrimaryErr == "" {
		t.Errorf("binary file: %+v, %v", f, err)
	}
	if _, err := p.CompareTexts("none.equ"); err == nil {
		t.Error("compared a file neither has")
	}

	_, err = p.SaveScriptText(presentertest.Coat, f.Ref)
	must(t, err)
	res, err = p.CompareWithRef()
	must(t, err)
	if _, total := res.Filter("coat", "", 9); total != 0 {
		t.Error("the coats are equal after staging the other's text")
	}
}

func TestComparePort(t *testing.T) {
	dir := t.TempDir()
	p := openPages(t, true)
	must(t, p.RefreshIndex())
	must(t, p.MountRefPVF(presentertest.WritePVF(t, dir, "ref.pvf", func(s map[string]string) {
		s["monster/troll.mob"] = "#PVF_File\r\n[name]\r\n`巨魔`\r\n[animation]\r\n`troll/walk.ani`\r\n"
		s["monster/troll/walk.ani"] = pagesANIText
		s["monster/monster.lst"] = "#PVF_File\r\n7\t`troll.mob`\r\n"
	})))

	for _, q := range []string{"羊毛", "7", "巨魔"} {
		if r, err := p.CompareSearchRef(index.SearchQuery{Query: q}); err != nil || r.Total == 0 {
			t.Errorf("search %q: %+v, %v", q, r, err)
		}
	}
	r, err := p.CompareSearchRef(index.SearchQuery{Category: domain.CategoryMonster})
	if err != nil || r.Total != 1 || r.Items[0].Path != pagesTroll || r.Items[0].Code != 7 {
		t.Fatalf("monsters: %+v, %v", r, err)
	}

	plan, err := p.ComparePlanPort(pagesTroll, nil)
	must(t, err)
	if !plan.DryRun || plan.Code != 7 || plan.CodeRemapped || plan.Replaces || plan.Occupant != "" || plan.Item == nil || plan.Item.Name != "巨魔" {
		t.Errorf("plan %+v", plan)
	}
	if want := []string{pagesTroll, "monster/troll/walk.ani"}; !slices.Equal(plan.Copied, want) {
		t.Errorf("copies %v, want %v", plan.Copied, want)
	}
	if !plan.HasClient || len(plan.ClientImages) != 2 || len(plan.MissingImages) != 1 || !strings.Contains(plan.MissingImages[0], "gone.img") {
		t.Errorf("client images %v, missing %v", plan.ClientImages, plan.MissingImages)
	}
	if st := p.Status(); !st.Clean {
		t.Errorf("planning staged %+v", st)
	}

	code := int32(4242)
	if plan, err := p.ComparePlanPort(pagesTroll, &code); err != nil || plan.Code != code || !plan.CodeRemapped || plan.CodeErr != "" {
		t.Errorf("own code: %+v, %v", plan, err)
	}
	taken := int32(20002)
	if plan, err := p.ComparePlanPort(sword, &taken); err != nil || plan.CodeErr == "" || !plan.Replaces {
		t.Errorf("code in use: %+v, %v", plan, err)
	}

	res, err := p.ComparePort(pagesTroll, &code)
	must(t, err)
	if res.DryRun || res.Code != code || res.OpID == "" {
		t.Errorf("port %+v", res)
	}
	if v := load(t, p, pagesTroll); !strings.Contains(v.Text, "巨魔") {
		t.Errorf("ported text:\n%s", v.Text)
	}
	must(t, p.RefreshIndex())
	if r, err := p.SearchItems(index.SearchQuery{Query: "巨魔"}); err != nil || r.Total != 1 || r.Items[0].Code != code {
		t.Errorf("the ported monster: %+v, %v", r, err)
	}
}

func TestComparePlanOccupiedCode(t *testing.T) {
	dir := t.TempDir()
	mob := func(name string) func(map[string]string) {
		return func(s map[string]string) {
			s["monster/"+name+".mob"] = "#PVF_File\r\n[name]\r\n`" + name + "`\r\n"
			s["monster/monster.lst"] = "#PVF_File\r\n7\t`" + name + ".mob`\r\n"
		}
	}
	cfg, cfgPath := presentertest.Config(t, false)
	p := New(app.New(cfg, cfgPath))
	t.Cleanup(func() { _ = p.Close() })
	must(t, p.OpenPVF(presentertest.WritePVF(t, dir, "a.pvf", mob("goblin"))))
	must(t, p.MountRefPVF(presentertest.WritePVF(t, dir, "b.pvf", mob("troll"))))
	plan, err := p.ComparePlanPort(pagesTroll, nil)
	must(t, err)
	if plan.Occupant != "monster/goblin.mob" || !plan.CodeRemapped || plan.RefCode != 7 || plan.Code == 7 || plan.HasClient {
		t.Errorf("plan %+v", plan)
	}
}

func TestSlimPVF(t *testing.T) {
	if got := SlimParsePrefixes(" Etc/Custom Dir/, map/；\nmap/ ,,"); !slices.Equal(got, []string{"etc/custom dir/", "map/"}) {
		t.Errorf("prefixes %q", got)
	}
	p := openPages(t, false)
	r, err := p.SlimAnalyzePVF(nil)
	must(t, err)
	tiers := map[string]slimming.Tier{}
	for _, o := range r.Orphans {
		tiers[o.Path] = o.Tier
	}
	if tiers[pagesOrphan] != slimming.TierSafe || tiers[pagesReview] != slimming.TierReview || tiers[sword] != "" {
		t.Errorf("orphans %v", tiers)
	}
	if len(r.ZombieLstEntries) != 1 || r.ZombieLstEntries[0].Code != 1 || SlimLockReason(r.ZombieLstEntries[0]) != "" {
		t.Errorf("dead registrations %+v", r.ZombieLstEntries)
	}
	if kept, err := p.SlimAnalyzePVF([]string{"map/"}); err != nil || slices.ContainsFunc(kept.Orphans, func(o slimming.OrphanFile) bool { return o.Path == pagesReview }) {
		t.Errorf("a kept prefix is listed: %v", err)
	}

	req := slimming.PVFSlimRequest{Orphans: []string{pagesOrphan}, Zombies: []slimming.LstRef{{LstPath: "monster/monster.lst", Code: 1}}, DryRun: true}
	res, err := p.SlimApplyPVF(req)
	must(t, err)
	if !res.DryRun || !slices.Equal(res.Deleted, req.Orphans) || len(res.ZombiesRemoved) != 1 || res.ReclaimedBytes <= 0 {
		t.Errorf("dry run %+v", res)
	}
	if st := p.Status(); !st.Clean {
		t.Fatalf("the dry run staged %+v", st)
	}
	before, err := os.ReadFile(p.Config().PVFPath)
	must(t, err)
	req.DryRun = false
	_, err = p.SlimApplyPVF(req)
	must(t, err)
	if st := p.Status(); len(st.Files) != 2 {
		t.Errorf("staged %+v", st)
	}
	r, err = p.SlimAnalyzePVF(nil)
	must(t, err)
	if len(r.ZombieLstEntries) != 0 || slices.ContainsFunc(r.Orphans, func(o slimming.OrphanFile) bool { return o.Path == pagesOrphan }) {
		t.Errorf("still found after the clean-up: %+v", r)
	}
	if after, _ := os.ReadFile(p.Config().PVFPath); !bytes.Equal(before, after) {
		t.Error("the PVF on disk changed")
	}
	must(t, p.RollbackAll())
	if !p.Status().Clean {
		t.Error("not undone")
	}

	if _, err := p.SlimApplyPVF(slimming.PVFSlimRequest{Orphans: []string{presentertest.Nut}}); err == nil || !p.Status().Clean {
		t.Errorf("deleting a protected file: %v", err)
	}
	rules := SlimProtectedRules([]string{"map/"})
	if last := rules[len(rules)-1]; last.Scope != "map/**" || last.Reason != "自定义保留前缀" {
		t.Errorf("own rule %+v", last)
	}
	for _, r := range rules {
		if r.Scope == "" || r.Reason == "" {
			t.Errorf("rule without words: %+v", r)
		}
	}
	for _, r := range slimming.DefaultPVFProtectedRules() {
		if slimRuleNotes[r.Pattern] == "" {
			t.Errorf("the rule for %q has no Chinese note", r.Pattern)
		}
	}
}

func TestSlimClient(t *testing.T) {
	if _, err := openPages(t, false).SlimAnalyzeClient(""); !errors.Is(err, errMediaNoClient) {
		t.Errorf("without a client: %v", err)
	}
	p := openPages(t, true)
	r, err := p.SlimAnalyzeClient("")
	must(t, err)
	if r.TotalClientNPKs != 1 || r.TotalClientIMGs != 1 || r.ReferencedCount != 1 || len(r.ReclaimableImages) != 0 {
		t.Errorf("report %+v", r)
	}
	if len(r.MissingImages) != 1 || r.MissingImages[0].Path != "sprite/item/weapon/gone.img" || !slices.Contains(r.MissingImages[0].Samples, pagesANI) {
		t.Errorf("missing %+v", r.MissingImages)
	}
	if _, err := p.SlimAnalyzeClient(filepath.Join(t.TempDir(), "none.txt")); err == nil || !strings.Contains(err.Error(), "白名单") {
		t.Errorf("missing whitelist: %v", err)
	}

	client := filepath.Join(p.Info().ClientDir, "sprite_item_weapon.NPK")
	before, err := os.ReadFile(client)
	must(t, err)
	for _, mode := range []slimming.ExportMode{slimming.ExportSlim, slimming.ExportPatch} {
		out := filepath.Join(t.TempDir(), "out")
		dry, err := p.SlimExportClient(r, mode, out, true)
		must(t, err)
		if !dry.DryRun || dry.Images != 1 || dry.Files != 1 {
			t.Errorf("%s dry run %+v", mode, dry)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Errorf("%s: the dry run wrote %s", mode, out)
		}
		res, err := p.SlimExportClient(r, mode, out, false)
		must(t, err)
		if res.DryRun || res.Images != dry.Images || res.OutputBytes == 0 {
			t.Errorf("%s export %+v", mode, res)
		}
		found := 0
		must(t, filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
			if err == nil && strings.EqualFold(filepath.Ext(path), ".npk") {
				found++
			}
			return err
		}))
		if found != 1 {
			t.Errorf("%s wrote %d archives", mode, found)
		}
	}
	if _, err := p.SlimExportClient(r, slimming.ExportSlim, p.Info().ClientDir, false); err == nil {
		t.Error("exported into the client itself")
	}
	if after, _ := os.ReadFile(client); !bytes.Equal(before, after) {
		t.Error("the client changed")
	}
}
