package slimming

import (
	"bytes"
	"encoding/binary"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

func ani(images ...string) []byte {
	b := binary.LittleEndian.AppendUint16(nil, 1)
	b = binary.LittleEndian.AppendUint16(b, uint16(len(images)))
	for _, p := range images {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(p)))
		b = append(b, p...)
	}
	return append(b, 0, 0, 0, 0, 75, 0)
}

type lst []pvf.LstEntry

func openWorkspace(t *testing.T, files map[string]any) *workspace.Workspace {
	t.Helper()
	st := pvf.NewStringTable(pvf.EncodingTW)
	for _, s := range []string{"這個裝備會在攻擊時增加傷害", "繁體中文字串範例", "與龍戰鬥時獲得經驗值"} {
		if _, err := st.Intern(s); err != nil {
			t.Fatal(err)
		}
	}
	raw := map[string][]byte{}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		switch v := files[p].(type) {
		case []byte:
			raw[p] = v
		case string:
			data, errs := pvf.Compile("#PVF_File\r\n"+v, st, false)
			if len(errs) > 0 {
				t.Fatalf("%s: %v", p, errs)
			}
			raw[p] = data
		case lst:
			data, err := pvf.EncodeLst(v, st)
			if err != nil {
				t.Fatal(err)
			}
			raw[p] = data
		}
	}
	raw[stringTablePath] = st.Encode()
	dir := t.TempDir()
	file := filepath.Join(dir, "Script.pvf")
	if err := pvf.CreateSyntheticArchive(file, nil, 1, raw); err != nil {
		t.Fatal(err)
	}
	a, err := pvf.Open(file, pvf.OpenOptions{Encoding: pvf.EncodingTW})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	ws, err := workspace.Open(filepath.Join(dir, "session"), a, workspace.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return ws
}

func pvfFiles() map[string]any {
	return map[string]any{
		"equipment/equipment.lst": lst{
			{Code: 1, RelPath: "Character/Swordman/Weapon/Club/club.equ"}, {Code: 2, RelPath: "gone.equ"},
			{Code: 3, RelPath: "gone_too.equ"}, {Code: 3, RelPath: "title.equ"},
		},
		"names.lst": lst{{Code: 9, RelPath: "Goblin King"}},
		"equipment/character/swordman/weapon/club/club.equ":        "[icon]\r\n`Item/Club.img`\t3\r\n[layer variation]\r\n2790\t`ClubC`\r\n[basic explain]\r\n`看 item\\inline.img 圖`\r\n",
		"equipment/title.equ":                                      "[icon]\r\n`Item/Title.img`\t0\r\n[animation]\r\n`../PassiveObject/Glow.ani`\r\n",
		"equipment/orphan.equ":                                     "[name]\r\n`孤兒`\r\n[icon]\r\n`Item/Orphan.img`\t0\r\n",
		"equipment/character/swordman/weapon/club/clubc/stay.ani":  ani("Character/Swordman/Equipment/Weapon/club/club%02d%02dc.img"),
		"equipment/character/swordman/weapon/club/cluby/stay.ani":  ani(""),
		"equipment/character/fighter/weapon/claw/at_claw/stay.ani": ani("%s"),
		"passiveobject/glow.ani":                                   ani("PassiveObject/Glow.IMG", "PassiveObject/Lost.img"),
		"passiveobject/glow.ani.als":                               "[use animation]\r\n`glow2.ani`\r\n",
		"passiveobject/glow2.ani":                                  ani(),
		"passiveobject/glow.[arr].ani":                             ani(),
		"passiveobject/dead.ani":                                   ani(),
		"passiveobject/dead.ani.als":                               "[none]\r\n",
		"passiveobject/squirrel.ani":                               ani(),
		"aicharacter/aicharacter.lst":                              lst{{Code: 1, RelPath: "bob/bob.aic"}},
		"aicharacter/bob/bob.aic":                                  "[ai pattern]\r\n`Action.ai`\r\n",
		"aicharacter/bob/ai/action.ai":                             "[think]\r\n",
		"monster/bossbase.tbl":                                     "[x]\r\n1\r\n",
		"monster/orphan.mob":                                       "[self]\r\n`Monster/Orphan.mob`\r\n",
		"etc/unused.etc":                                           "[x]\r\n1\r\n",
		"character/swordman/swordman.chr":                          "[job]\r\n",
		"sqr/a.nut":                                                []byte("local a = \"Object/../squirrel.ani\";\r\nlocal b = \"squirrel.ani\"; draw(\"Common/My Font.img\"); // see ui\\x.img, 'Snd/Boom.OGG'\r\n"),
	}
}

func orphanTiers(r *PVFHealthReport) map[string]Tier {
	m := map[string]Tier{}
	for _, o := range r.Orphans {
		m[o.Path] = o.Tier
	}
	return m
}

func TestAnalyzePVF(t *testing.T) {
	ws := openWorkspace(t, pvfFiles())
	idx, err := ws.Index()
	if err != nil {
		t.Fatal(err)
	}
	r, err := AnalyzePVF(ws, idx, PVFAnalyzeOptions{})
	if err != nil || len(r.Warnings) > 0 {
		t.Fatal(err, r.Warnings)
	}
	want := map[string]Tier{
		"equipment/orphan.equ": TierSafe,
		"monster/orphan.mob":   TierSafe,
		"equipment/character/swordman/weapon/club/cluby/stay.ani":  TierReview,
		"equipment/character/fighter/weapon/claw/at_claw/stay.ani": TierReview,
		"passiveobject/dead.ani":                                   TierReview,
		"passiveobject/dead.ani.als":                               TierReview,
	}
	if got := orphanTiers(r); !reflect.DeepEqual(got, want) {
		t.Errorf("orphans = %v\nwant %v", got, want)
	}
	if r.Orphans[0].Tier != TierSafe || r.SafeCount != 2 || r.ReviewCount != 4 || r.ReclaimableBytes != r.SafeBytes+r.ReviewBytes || r.SafeBytes == 0 {
		t.Errorf("totals = %+v", r)
	}

	if r.ProtectedSkippedCount != 8 {
		t.Errorf("protected = %d, want 8", r.ProtectedSkippedCount)
	}
	if len(r.ZombieLstEntries) != 2 {
		t.Fatalf("zombies = %+v", r.ZombieLstEntries)
	}
	if z := r.ZombieLstEntries[0]; z.Code != 2 || z.FullPath != "equipment/gone.equ" || z.Registry != "equipment" || z.Locked != "" {
		t.Errorf("zombie = %+v", z)
	}
	if z := r.ZombieLstEntries[1]; z.Code != 3 || z.Locked == "" {
		t.Errorf("a code shared with a live file must be locked: %+v", z)
	}

	if r.UnusedStringCount != 3 || r.UnusedStringBytes <= 12 || r.StringCount != ws.StringTable().Count() {
		t.Errorf("strings: %d of %d unused, %d bytes", r.UnusedStringCount, r.StringCount, r.UnusedStringBytes)
	}

	off := false
	r, err = AnalyzePVF(ws, nil, PVFAnalyzeOptions{
		CheckStringTable: &off, ExtraKeepPrefixes: []string{`PassiveObject\`}, ExtraKeepPaths: []string{"/Monster/Orphan.mob"},
	})
	if err != nil || r.StringTableChecked || r.UnusedStringCount != 0 || len(r.Orphans) != 3 || r.ProtectedSkippedCount != 11 {
		t.Errorf("with user rules: %+v, %v", r, err)
	}
}

func TestAnalyzePVFSeesStagedEdits(t *testing.T) {
	ws := openWorkspace(t, pvfFiles())
	if err := ws.StagePatchLst("equipment/equipment.lst", []pvf.LstPatchOp{{Action: "set", Code: 50, RelPath: "orphan.equ"}}, ""); err != nil {
		t.Fatal(err)
	}
	if err := ws.StageDelete("equipment/character/swordman/weapon/club/club.equ", ""); err != nil {
		t.Fatal(err)
	}
	r, err := AnalyzePVF(ws, nil, PVFAnalyzeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	got := orphanTiers(r)
	if _, ok := got["equipment/orphan.equ"]; ok {
		t.Error("a file registered in staging is still an orphan")
	}
	if got["equipment/character/swordman/weapon/club/clubc/stay.ani"] != TierReview {
		t.Error("the animation of the deleted weapon is not an orphan")
	}
	if len(r.ZombieLstEntries) != 3 {
		t.Errorf("zombies = %+v", r.ZombieLstEntries)
	}
}

func TestApplyPVFSlim(t *testing.T) {
	ws := openWorkspace(t, pvfFiles())
	source := ws.Archive().FilePath()
	before, _ := os.ReadFile(source)

	for _, p := range []string{"etc/unused.etc", "equipment/equipment.lst", "character/swordman/swordman.chr", stringTablePath} {
		if _, err := ApplyPVFSlim(ws, PVFSlimRequest{Orphans: []string{"equipment/orphan.equ", p}}); err == nil {
			t.Errorf("protected %s was accepted", p)
		}
	}
	if _, err := ApplyPVFSlim(ws, PVFSlimRequest{Orphans: []string{"equipment/orphan.equ"}, ExtraKeepPrefixes: []string{"equipment/"}}); err == nil {
		t.Error("a user keep rule was ignored")
	}
	if _, err := ApplyPVFSlim(ws, PVFSlimRequest{Orphans: []string{stringTablePath}, ForceProtected: true}); err == nil {
		t.Error("the string table was deleted")
	}
	if _, err := ApplyPVFSlim(ws, PVFSlimRequest{}); err == nil {
		t.Error("an empty selection was accepted")
	}
	req := PVFSlimRequest{
		Orphans: []string{"Equipment/Orphan.equ", "equipment/orphan.equ", "equipment/title.equ", "nope.x/y"},
		Zombies: []LstRef{{"equipment/equipment.lst", 2}, {"Equipment/equipment.lst", 2}, {"equipment/equipment.lst", 3}, {"equipment/equipment.lst", 1}},
		DryRun:  true,
	}
	dry, err := ApplyPVFSlim(ws, req)
	if err != nil || !ws.Status().Clean {
		t.Fatalf("dry run staged something: %v", err)
	}
	calls := 0
	req.DryRun, req.Progress = false, func(done, total int) { calls += total }
	res, err := ApplyPVFSlim(ws, req)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Deleted, []string{"equipment/orphan.equ"}) || !slices.Equal(res.ZombiesRemoved, []LstRef{{"equipment/equipment.lst", 2}}) ||
		len(res.Skipped) != 4 || res.ReclaimedBytes == 0 || len(res.OpIDs) != 2 || calls != 1 {
		t.Errorf("result = %+v, %d progress calls", res, calls)
	}
	if !slices.Equal(dry.Deleted, res.Deleted) || !slices.Equal(dry.ZombiesRemoved, res.ZombiesRemoved) || dry.ReclaimedBytes != res.ReclaimedBytes {
		t.Errorf("dry run differs: %+v", dry)
	}
	if ws.Has("equipment/orphan.equ") {
		t.Error("orphan still present")
	}
	rows, _ := ws.ReadFile("equipment/equipment.lst")
	if parsed, _ := pvf.ParseLst(rows, "equipment/equipment.lst", ws.StringTable(), ws.Encoding()); len(parsed) != 3 {
		t.Errorf("registry = %+v", parsed)
	}
	if v := ws.Validate(); !v.OK {
		t.Errorf("validation: %+v", v)
	}
	if diffs, err := ws.Diff(""); err != nil || len(diffs) != 2 {
		t.Errorf("diff = %+v, %v", diffs, err)
	}
	for _, id := range slices.Backward(res.OpIDs) {
		if err := ws.RollbackOp(id); err != nil {
			t.Error(err)
		}
	}
	if !ws.Status().Clean {
		t.Error("rollback left changes")
	}
	if now, _ := os.ReadFile(source); !bytes.Equal(before, now) {
		t.Error("Script.pvf was modified")
	}

	forced, err := ApplyPVFSlim(ws, PVFSlimRequest{Orphans: []string{"etc/unused.etc"}, ForceProtected: true})
	if err != nil || len(forced.Deleted) != 1 {
		t.Errorf("forced deletion: %+v, %v", forced, err)
	}
}

func TestLoadClientWhitelist(t *testing.T) {
	file := filepath.Join(t.TempDir(), "img.txt")
	text := "\xef\xbb\xbf寻找img路径遍历的文件总数为：3个\r\n\r\nsprite/Login.img\r\nItem\\Club.img\r\n# comment.img\r\n// other.img\r\n" +
		"  `sprite//map/a b.img`  \r\nsprite/interface/\r\ncharacter/*/effect/*.img\r\n"
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	w, err := LoadClientWhitelist(file)
	if err != nil || w.Len() != 5 || w.Skipped != 1 {
		t.Fatalf("%+v, %v", w, err)
	}
	for p, want := range map[string]bool{
		"login.img": true, "SPRITE\\login.img": true, "item/club.img": true, "map/a b.img": true, "interface/x/y.img": true,
		"interface2/x.img": false, "sprite/character/mage/effect/a/b.img": true, "character/mage/b.img": false, "comment.img": false,
	} {
		if w.Contains(p) != want {
			t.Errorf("Contains(%q) = %v", p, !want)
		}
	}
	os.WriteFile(file, []byte("no paths here\r\n"), 0o644)
	if _, err := LoadClientWhitelist(file); err == nil {
		t.Error("a list without images was accepted")
	}
}

func img(tag byte) []byte {
	b := append([]byte("Neople Img File\x00"), make([]byte, 16)...)
	binary.LittleEndian.PutUint32(b[24:], 2)
	return append(b, bytes.Repeat([]byte{tag}, 100+int(tag))...)
}

func writeClient(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "客户端", "ImagePacks2")
	tag := byte(0)
	pack := func(name string, paths ...string) {
		var entries []npk.RawEntry
		for _, p := range paths {
			tag++
			data := img(tag)
			if !strings.HasSuffix(p, ".img") {
				data = []byte("banner text that is longer than an image header")
			}
			entries = append(entries, npk.RawEntry{Path: p, Data: data})
		}
		if err := npk.WriteNPK(filepath.Join(dir, name), entries); err != nil {
			t.Fatal(err)
		}
	}
	pack("sprite_item.NPK", "sprite/item/club.img", "sprite/item/title.img", "sprite/item/inline.img")
	pack("sprite_mixed.NPK", "制作人", "sprite/login.img", "sprite/junk/a.img", "sprite/passiveobject/glow.img", "sprite/passiveobject/glow_mask1.img",
		"sprite/passiveobject/glow_mask1_mask2.img", "sprite/junk/a_mask1.img")
	pack("sprite_junk.NPK", "sprite/junk/b.img", "sprite/junk/c.img")
	pack("sprite_weapon.NPK", "sprite/character/swordman/equipment/weapon/club/club0105c.img",
		"sprite/character/swordman/equipment/weapon/club/club0105b.img", "sprite/character/fighter/atequipment/weapon/claw/x.img")
	pack("zz_old.NPK", "sprite/ITEM/club.img", "sprite/junk/a.img")
	os.WriteFile(filepath.Join(dir, "broken.npk"), []byte("not an archive"), 0o644)
	os.WriteFile(filepath.Join(dir, "readme.txt"), nil, 0o644)
	return dir
}

func openPacks(t *testing.T, dir string) *npk.PackSet {
	t.Helper()
	ps, err := npk.OpenPackSet(dir)
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

func whitelistFile(t *testing.T, lines ...string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "wl.txt")
	if err := os.WriteFile(f, []byte(strings.Join(lines, "\r\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, f := range files {
		b, _ := os.ReadFile(filepath.Join(dir, f.Name()))
		m[f.Name()] = string(b)
	}
	return m
}

func TestExtractPVFClientRefs(t *testing.T) {
	refs, err := ExtractPVFClientRefs(openWorkspace(t, pvfFiles()))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"sprite/character/swordman/equipment/weapon/club/club%02d%02dc.img", "sprite/common/my font.img", "sprite/item/club.img",
		"sprite/item/inline.img", "sprite/item/orphan.img", "sprite/item/title.img", "sprite/passiveobject/glow.img",
		"sprite/passiveobject/lost.img", "sprite/ui/x.img",
	}
	if got := sortedKeys(refs.Images); !slices.Equal(got, want) {
		t.Errorf("images = %q", got)
	}
	if got := sortedKeys(refs.Sounds); !slices.Equal(got, []string{"snd/boom.ogg"}) {
		t.Errorf("sounds = %q", got)
	}
	if !slices.Contains(refs.DynamicPrefixes, "sprite/character/fighter/atequipment/weapon/") {
		t.Errorf("dynamic prefixes = %q", refs.DynamicPrefixes)
	}
}

func TestReferenceSamplesAreCapped(t *testing.T) {
	files := map[string]any{}
	for _, n := range "hgfedcba" {
		files["x/"+string(n)+".etc"] = "[a]\r\n`Item/A.img`\r\n[b]\r\n`item\\a.IMG`\r\n"
	}
	refs, _ := ExtractPVFClientRefs(openWorkspace(t, files))
	r := refs.Images["sprite/item/a.img"]
	if r == nil || r.RefCount != 8 || !slices.Equal(r.Samples, []string{"x/a.etc", "x/b.etc", "x/c.etc", "x/d.etc", "x/e.etc"}) {
		t.Errorf("%+v", r)
	}
}

func TestAnalyzeAndExportClient(t *testing.T) {
	ws, dir := openWorkspace(t, pvfFiles()), writeClient(t)
	before := snapshot(t, dir)
	ps := openPacks(t, dir)
	r, err := AnalyzeClient(ws, ps, ClientAnalyzeOptions{WhitelistPath: whitelistFile(t, "sprite/login.img")})
	if err != nil {
		t.Fatal(err)
	}
	var missing, removable, archives []string
	for _, m := range r.MissingImages {
		missing = append(missing, m.Path)
	}
	for _, x := range r.ReclaimableImages {
		removable = append(removable, x.NPK+":"+strings.TrimPrefix(x.Path, spriteRoot))
	}
	for _, n := range r.ReclaimableNPKs {
		archives = append(archives, n.NPK)
	}
	if want := []string{"sprite/common/my font.img", "sprite/item/orphan.img", "sprite/passiveobject/lost.img", "sprite/ui/x.img"}; !slices.Equal(missing, want) {
		t.Errorf("missing = %q", missing)
	}
	if want := []string{"passiveobject/glow.ani"}; !slices.Equal(r.MissingImages[2].Samples, want) {
		t.Errorf("samples = %q", r.MissingImages[2].Samples)
	}
	slices.Sort(removable)
	if want := []string{"sprite_junk.NPK:junk/b.img", "sprite_junk.NPK:junk/c.img", "sprite_mixed.NPK:junk/a.img", "sprite_mixed.NPK:junk/a_mask1.img",
		"sprite_weapon.NPK:character/swordman/equipment/weapon/club/club0105b.img", "zz_old.NPK:junk/a.img"}; !slices.Equal(removable, want) {
		t.Errorf("reclaimable = %q", removable)
	}
	if r.TotalClientNPKs != 6 || r.TotalClientIMGs != 16 || r.ReferencedCount != 9 || r.WhitelistedCount != 1 || r.ShadowedIMGs != 2 ||
		len(archives) != 4 || len(r.Warnings) != 1 || r.SlimmedBytes+r.ReclaimableBytes != r.TotalClientBytes {
		t.Errorf("report = %+v", r)
	}

	out := filepath.Join(t.TempDir(), "精简", "ImagePacks2")
	req := ClientExportRequest{Mode: ExportSlim, OutputDir: out, DryRun: true, KeepImages: []string{"junk/c.img"}}
	dry, err := ExportClientSlim(ps, r, req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Error("the dry run created the output directory")
	}
	req.DryRun = false
	real, err := ExportClientSlim(ps, r, req)
	if err != nil {
		t.Fatal(err)
	}
	dry.DryRun, dry.Duration, real.Duration = false, 0, 0
	if !reflect.DeepEqual(dry, real) {
		t.Errorf("dry run %+v\nreal run %+v", dry, real)
	}
	if real.CopiedNPKs != 2 || real.RepackedNPKs != 4 || real.DroppedNPKs != 0 || real.Files != 6 || len(real.Warnings) != 1 {
		t.Errorf("export = %+v", real)
	}
	written, total := snapshot(t, out), int64(0)
	for name, data := range written {
		total += int64(len(data))
		if name != "broken.npk" {
			if err := npk.VerifyNPKHeader(filepath.Join(out, name)); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
	if total != real.OutputBytes || len(written) != 6 || written["sprite_item.NPK"] != before["sprite_item.NPK"] || written["broken.npk"] != before["broken.npk"] {
		t.Errorf("wrote %d files with %d bytes, reported %d", len(written), total, real.OutputBytes)
	}
	slim := openPacks(t, out)
	for _, p := range []string{"login.img", "passiveobject/glow_mask1_mask2.img", "junk/c.img"} {
		want, _ := ps.ReadIMG(p)
		if got, err := slim.ReadIMG(p); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s was lost or changed: %v", p, err)
		}
	}
	if slim.HasImage("junk/a.img") || slim.HasImage("junk/b.img") {
		t.Error("removable images were exported")
	}
	if names, _ := npk.ReadNPKIndex(filepath.Join(out, "sprite_mixed.NPK")); names[0].Name != "制作人" {
		t.Error("the banner entry was lost")
	}
	again, err := AnalyzeClient(ws, slim, ClientAnalyzeOptions{WhitelistPath: whitelistFile(t, "login.img", "junk/c.img")})
	if err != nil || len(again.ReclaimableImages) != 0 || !reflect.DeepEqual(again.MissingImages, r.MissingImages) {
		t.Errorf("second analysis: %+v, %v", again, err)
	}
	if _, err := ExportClientSlim(ps, r, req); err == nil {
		t.Error("exporting into a directory with NPK files was allowed")
	}

	req = ClientExportRequest{Mode: ExportSlim, OutputDir: filepath.Join(t.TempDir(), "x")}
	if res, err := ExportClientSlim(ps, r, req); err != nil || res.DroppedNPKs != 1 || res.OutputBytes != r.SlimmedBytes || res.SavedBytes != r.ReclaimableBytes {
		t.Errorf("export = %+v, %v", res, err)
	}
	if !reflect.DeepEqual(snapshot(t, dir), before) {
		t.Error("the source directory was modified")
	}
}

func TestExportRefusesSourceDirectory(t *testing.T) {
	ws, dir := openWorkspace(t, pvfFiles()), writeClient(t)
	ps := openPacks(t, dir)
	r, err := AnalyzeClient(ws, ps, ClientAnalyzeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Warnings) != 2 {
		t.Errorf("no warning about the missing whitelist: %q", r.Warnings)
	}
	targets := []string{"", dir, dir + string(filepath.Separator), filepath.Join(dir, "new", "sub"), filepath.Join(dir, "..", "ImagePacks2")}
	if link := filepath.Join(t.TempDir(), "link"); os.Symlink(dir, link) == nil {
		targets = append(targets, link, filepath.Join(link, "sub"))
	}
	for _, mode := range []ExportMode{ExportSlim, ExportPatch} {
		for _, out := range targets {
			for _, dry := range []bool{true, false} {
				if _, err := ExportClientSlim(ps, r, ClientExportRequest{Mode: mode, OutputDir: out, DryRun: dry}); err == nil {
					t.Errorf("%s export to %q was allowed", mode, out)
				}
			}
		}
	}
	if _, err := ExportClientSlim(ps, r, ClientExportRequest{Mode: "x", OutputDir: t.TempDir()}); err == nil {
		t.Error("an unknown mode was accepted")
	}
}

func TestExportPatch(t *testing.T) {
	ws, dir := openWorkspace(t, pvfFiles()), writeClient(t)
	ps := openPacks(t, dir)
	r, err := AnalyzeClient(ws, ps, ClientAnalyzeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	req := ClientExportRequest{Mode: ExportPatch, OutputDir: out, Images: []string{"Item/Club.img", "sprite/item/club.img", "junk/b.img", "no/such.img"}, PatchName: "my.npk"}
	res, err := ExportClientSlim(ps, nil, req)
	if err != nil || res.Files != 1 || res.Images != 2 || !slices.Equal(res.NotFound, []string{"sprite/no/such.img"}) {
		t.Fatalf("%+v, %v", res, err)
	}
	file := filepath.Join(out, "my.NPK")
	if st, err := os.Stat(file); err != nil || st.Size() != res.OutputBytes || npk.VerifyNPKHeader(file) != nil {
		t.Errorf("patch file: %v", err)
	}
	want, _ := ps.ReadIMG("item/club.img")
	if got, err := openPacks(t, out).ReadIMG("item/club.img"); err != nil || !bytes.Equal(got, want) {
		t.Errorf("patched image differs: %v", err)
	}
	if _, err := ExportClientSlim(ps, nil, req); err == nil {
		t.Error("an existing patch was overwritten")
	}

	req = ClientExportRequest{Mode: ExportPatch, OutputDir: t.TempDir(), MaxPatchBytes: 1}
	res, err = ExportClientSlim(ps, r, req)
	if err != nil || res.Files != len(r.ReferencedImages) || res.Images != res.Files || res.Files == 0 || filepath.Base(res.OutputFiles[1]) != "!pvfforge_patch_2.NPK" {
		t.Errorf("%+v, %v", res, err)
	}
	if _, n := openPacks(t, req.OutputDir).Count(); n != len(r.ReferencedImages) {
		t.Errorf("patch holds %d images, want %d", n, len(r.ReferencedImages))
	}
	for _, name := range []string{"../x", `a\b`, ".npk"} {
		if _, err := ExportClientSlim(ps, r, ClientExportRequest{Mode: ExportPatch, OutputDir: t.TempDir(), PatchName: name}); err == nil {
			t.Errorf("patch name %q was accepted", name)
		}
	}
	if _, err := ExportClientSlim(ps, nil, ClientExportRequest{Mode: ExportPatch, OutputDir: t.TempDir()}); err == nil {
		t.Error("a patch without selection was accepted")
	}
}

func TestImagePattern(t *testing.T) {
	for _, c := range []struct {
		tmpl, img string
		want      bool
	}{
		{"a%02d%02db2.img", "a0105b2.img", true}, {"a%02d%02db2.img", "a105b2.img", false}, {"a%02d%02db2.img", "a0105b1.img", false},
		{"body%04d.img", "body0001.img", true}, {"body%04d.img", "body12345.img", true}, {"body%d.img", "body7.img", true},
		{"%s/x.img", "a/b/x.img", true}, {"v2_%d.img", "v2_10.img", true}, {"v2_%d.img", "v3_10.img", false}, {"a%99999d.img", "a1.img", true},
	} {
		p := newImagePattern(&AssetRef{Path: c.tmpl})
		got := p.re.MatchString(c.img) && (p.shape == "" || p.shape == imageShape(c.img))
		if got != c.want {
			t.Errorf("%s matches %s = %v", c.tmpl, c.img, got)
		}
	}
}

func TestDamagedInputDoesNotPanic(t *testing.T) {
	good := ani("a.img", "b.img")
	for i := range good {
		parseANI(good[:i])
	}
	if _, ok := parseANI([]byte{1, 0, 1, 0, 255, 255, 255, 255}); ok {
		t.Error("an impossible length was accepted")
	}
	var got []string
	findPaths([]byte(`"a b.img" x y.img .img z.imgs 'q.OGG`), assetExts, func(p []byte) { got = append(got, string(p)) })
	if !slices.Equal(got, []string{"a b.img", "y.img", ".img", "q.OGG"}) {
		t.Errorf("paths = %q", got)
	}
	ws := openWorkspace(t, map[string]any{
		"x/a.ani": good[:9], "x/b.ani": []byte{0}, "x/c.equ": []byte{0xb0, 0xd0, 7, 255, 255, 255, 255, 7}, "x/x.lst": []byte{0xb0, 0xd0, 2}, "x/e.etc": []byte{},
	})
	if _, err := AnalyzePVF(ws, nil, PVFAnalyzeOptions{}); err != nil {
		t.Error(err)
	}
	if _, err := ExtractPVFClientRefs(ws); err != nil {
		t.Error(err)
	}
}

func realPath(t *testing.T, env string) string {
	t.Helper()
	p := os.Getenv(env)
	if p == "" || testing.Short() {
		t.Skipf("%s is not set", env)
	}
	if _, err := os.Stat(p); err != nil {
		t.Skipf("%s is not available: %v", env, err)
	}
	return p
}

func TestRealSlimming(t *testing.T) {
	pvfPath := realPath(t, "PVFFORGE_TEST_PVF")
	a, err := pvf.Open(pvfPath, pvf.OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ws, err := workspace.Open(t.TempDir(), a, workspace.Options{})
	if err != nil {
		t.Fatal(err)
	}
	stat, _ := os.Stat(pvfPath)

	r, err := AnalyzePVF(ws, nil, PVFAnalyzeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PVF in %v: %d files (%.1f MB), safe %d (%.1f MB), review %d (%.1f MB), protected %d, zombies %d, unused strings %d/%d (%.1f MB), %d warnings",
		r.Duration, r.TotalFiles, mb(r.TotalBytes), r.SafeCount, mb(r.SafeBytes), r.ReviewCount, mb(r.ReviewBytes), r.ProtectedSkippedCount,
		len(r.ZombieLstEntries), r.UnusedStringCount, r.StringCount, mb(r.UnusedStringBytes), len(r.Warnings))
	if r.Duration > 30*time.Second || r.SafeCount*4 > r.TotalFiles {
		t.Error("implausible result")
	}

	idx, err := ws.Index()
	if err != nil {
		t.Fatal(err)
	}
	var pick []string
	for _, o := range r.Orphans {
		if it, ok := idx.LookupByPath(o.Path); ok && it.Code != 0 {
			t.Errorf("%s is registered as %s %d", o.Path, it.Registry, it.Code)
		}
		if o.Tier == TierSafe && len(pick) < 5 {
			pick = append(pick, o.Path)
		}
	}
	var refs []LstRef
	for _, z := range r.ZombieLstEntries {
		if z.Locked == "" {
			refs = append(refs, LstRef{z.LstPath, z.Code})
		}
	}
	applied, err := ApplyPVFSlim(ws, PVFSlimRequest{Orphans: pick, Zombies: refs})
	if err != nil || len(applied.Deleted) != len(pick) || len(applied.Skipped) != 0 {
		t.Fatalf("apply: %+v, %v", applied, err)
	}
	if v := ws.Validate(); !v.OK {
		t.Errorf("staged clean-up does not validate: %+v", v.Issues[:min(3, len(v.Issues))])
	}
	if after, err := AnalyzePVF(ws, nil, PVFAnalyzeOptions{}); err != nil || after.TotalFiles != r.TotalFiles-len(pick) || len(after.ZombieLstEntries) != len(r.ZombieLstEntries)-len(refs) {
		t.Errorf("after the clean-up: %d files, %d zombies, %v", after.TotalFiles, len(after.ZombieLstEntries), err)
	}
	if err := ws.RollbackAll(); err != nil {
		t.Fatal(err)
	}

	client := realPath(t, "PVFFORGE_TEST_CLIENT_DIR")
	if sub := filepath.Join(client, "ImagePacks2"); exists(sub) {
		client = sub
	}
	list := realPath(t, "PVFFORGE_TEST_WHITELIST")
	if w, err := LoadClientWhitelist(list); err != nil || w.Skipped > 1 {
		t.Errorf("whitelist: %v, %+v", err, w)
	} else {
		t.Logf("whitelist: %d entries, %d other lines", w.Len(), w.Skipped)
	}
	ps := openPacks(t, client)
	c, err := AnalyzeClient(ws, ps, ClientAnalyzeOptions{WhitelistPath: list})
	if err != nil {
		t.Fatal(err)
	}
	drop, templates := 0, 0
	for _, n := range c.ReclaimableNPKs {
		if n.Drop {
			drop++
		}
	}
	for _, m := range c.MissingImages {
		if m.Template {
			templates++
		}
	}
	t.Logf("client in %v: %d NPKs, %d IMGs, %.0f MB; %d PVF refs; referenced %d, whitelisted %d, reclaimable %d in %d NPKs (%d dropped) = %.0f MB; missing %d + %d templates",
		c.Duration, c.TotalClientNPKs, c.TotalClientIMGs, mb(c.TotalClientBytes), c.PVFImageRefs, c.ReferencedCount, c.WhitelistedCount,
		len(c.ReclaimableImages), len(c.ReclaimableNPKs), drop, mb(c.ReclaimableBytes), len(c.MissingImages)-templates, templates)
	if c.ReferencedCount+c.WhitelistedCount+len(c.ReclaimableImages) != c.TotalClientIMGs {
		t.Error("counts do not add up")
	}
	again, err := AnalyzeClient(ws, ps, ClientAnalyzeOptions{WhitelistPath: list})
	if err != nil {
		t.Fatal(err)
	}
	again.Duration, c.Duration = 0, 0
	if !reflect.DeepEqual(again, c) {
		t.Error("the analysis is not deterministic")
	}

	out := os.Getenv("PVFFORGE_TEST_SLIM_OUT")
	full := out != ""
	if !full {
		out = filepath.Join(t.TempDir(), "slim")
	}
	res, err := ExportClientSlim(ps, c, ClientExportRequest{Mode: ExportSlim, OutputDir: out, DryRun: !full})
	if err != nil || res.OutputBytes != c.SlimmedBytes {
		t.Fatalf("export: %+v, %v", res, err)
	}
	t.Logf("slim export (dry=%v) in %v: %+v", !full, res.Duration, res)
	if full {
		slim := openPacks(t, out)
		s, err := AnalyzeClient(ws, slim, ClientAnalyzeOptions{WhitelistPath: list})
		if err != nil || s.TotalClientBytes != c.SlimmedBytes || len(s.ReclaimableImages) != 0 || !reflect.DeepEqual(s.MissingImages, c.MissingImages) {
			t.Errorf("slimmed client: %d bytes, %d reclaimable, %d missing, %v", s.TotalClientBytes, len(s.ReclaimableImages), len(s.MissingImages), err)
		}
		compareImages(t, ps, slim, slim.ListImages("", 0), 25)
		files, _ := filepath.Glob(filepath.Join(out, "*.[nN][pP][kK]"))
		for _, f := range files {
			if err := npk.VerifyNPKHeader(f); err != nil {
				t.Errorf("%s: %v", f, err)
			}
		}
		t.Logf("verified %d slimmed archives", len(files))
	}

	images := c.ReferencedImages[:min(2000, len(c.ReferencedImages))]
	patchDir := t.TempDir()
	p, err := ExportClientSlim(ps, c, ClientExportRequest{Mode: ExportPatch, OutputDir: patchDir, Images: images})
	if err != nil || p.Images != len(images) {
		t.Fatalf("patch: %+v, %v", p, err)
	}
	t.Logf("patch in %v: %d images, %.0f MB, %d files", p.Duration, p.Images, mb(p.OutputBytes), p.Files)
	compareImages(t, ps, openPacks(t, patchDir), images, 10)

	if now, _ := os.Stat(pvfPath); now.Size() != stat.Size() || !now.ModTime().Equal(stat.ModTime()) {
		t.Error("the source PVF was modified")
	}
}

func compareImages(t *testing.T, want, got *npk.PackSet, images []string, step int) {
	t.Helper()
	for i := 0; i < len(images); i += step {
		a, err1 := want.ReadIMG(images[i])
		b, err2 := got.ReadIMG(images[i])
		if err1 != nil || err2 != nil || !bytes.Equal(a, b) {
			t.Fatalf("%s differs: %v, %v", images[i], err1, err2)
		}
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func mb(n int64) float64 { return float64(n) / (1 << 20) }
