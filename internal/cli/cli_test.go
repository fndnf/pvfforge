package cli

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pvfforge/internal/index"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/mcp/ops/opstest"
	"pvfforge/internal/pvf"
	"pvfforge/internal/pvfpkg"
	"pvfforge/internal/slimming"
	"pvfforge/internal/workspace"
)

type cliEnv struct {
	opstest.Env
	t *testing.T
}

func newEnv(t *testing.T) cliEnv { return cliEnv{opstest.New(t), t} }

func (e cliEnv) flags() []string {
	return []string{"--config", e.ConfigFile, "--pvf", e.PVF, "--ref", e.Ref, "--client", e.Client, "--kb", e.KB, "--session", e.Session}
}

func (e cliEnv) run(wantExit int, stdin string, args ...string) (stdout, stderr string) {
	e.t.Helper()
	var out, errOut bytes.Buffer
	if code := Run(append(e.flags(), args...), strings.NewReader(stdin), &out, &errOut); code != wantExit {
		e.t.Fatalf("%q: exit %d, want %d\nstdout: %s\nstderr: %s", args, code, wantExit, out.String(), errOut.String())
	}
	return out.String(), errOut.String()
}

func (e cliEnv) ok(args ...string) string {
	e.t.Helper()
	out, _ := e.run(0, "", args...)
	return out
}

func runJSON[T any](e cliEnv, wantExit int, args ...string) T {
	e.t.Helper()
	out, errOut := e.run(wantExit, "", append(args, "--json")...)
	if errOut != "" {
		e.t.Errorf("%q wrote to stderr in JSON mode: %s", args, errOut)
	}
	var v T
	dec := json.NewDecoder(strings.NewReader(out))
	if err := dec.Decode(&v); err != nil {
		e.t.Fatalf("%q: invalid JSON: %v\n%s", args, err, out)
	}
	if dec.More() {
		e.t.Fatalf("%q printed more than one JSON value:\n%s", args, out)
	}
	return v
}

type jsonError struct {
	Error   string          `json:"error"`
	Details json.RawMessage `json:"details"`
}

func wantContains(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("output lacks %q:\n%s", w, got)
		}
	}
}

func TestHelpAndUsage(t *testing.T) {
	e := newEnv(t)
	help := e.ok("help")
	for _, c := range commands {
		wantContains(t, help, c.name)
		wantContains(t, e.ok(append(strings.Fields(c.name), "-h")...), "Usage: pvfforge "+c.name, "--json")
		wantContains(t, e.ok(append([]string{"help"}, strings.Fields(c.name)...)...), "Usage: pvfforge "+c.name)
	}
	wantContains(t, e.ok("help", "stage"), "stage edit", "stage delete")
	wantContains(t, e.ok("version"), Version)
	if v := runJSON[map[string]string](e, 0, "version"); v["version"] != Version {
		t.Errorf("version = %v", v)
	}

	for _, args := range [][]string{
		{"bogus"}, {"ref"}, {"ref", "bogus"}, {"help", "bogus"}, {"list", "--bogus"}, {"list", "extra"}, {"read"}, {"read", "a", "b"},
		{"search", "--rarity", "x"}, {"stage", "edit", opstest.Sword}, {"stage", "edit", opstest.Sword, "--stdin", "--file", "x"},
		{"stage", "patch-fields", opstest.Sword}, {"stage", "patch-fields", opstest.Sword, "--patch-json", `[{"sektion":"[name]"}]`},
		{"rollback"}, {"rollback", "--all", "--op", "op-000001"}, {"repack"}, {"create-item", "--registry", "equipment"},
		{"batch", "--query-json", "{}"}, {"batch", "--query-json", `{"bogus":1}`, "--replace-old", "x"},
		{"icon", "export", "--item", "1", "--img", "x", "--out", "y"}, {"slim"}, {"npk"}, {"ani"}, {"ani", "x.ani", "--render-frame", "0"},
		{"ani", "x.ani", "--out", "x.png"}, {"ani", "x.ani", "--render-frame", "-1", "--out", "x.png"}, {"npk", "export", "x.img"}, {"npk", "export", "--out", "x.png"},
		{"npk", "list", "extra"}, {"slim", "pvf", "extra"}, {"slim", "pvf", "--paths", ","}, {"slim", "client", "--mode", "slim"}, {"slim", "client", "--dry-run"},
		{"slim", "client", "--export", "x", "--mode", "x"}, {"slim", "client", "--export", "x", "--missing-only"}, {"--encoding", "klingon", "list"},
	} {
		_, errOut := e.run(2, "", args...)
		wantContains(t, errOut, "pvfforge: ")
	}
	if got := runJSON[jsonError](e, 2, "read"); !strings.Contains(got.Error, "path is required") {
		t.Errorf("JSON usage error = %+v", got)
	}
}

func TestReadCommands(t *testing.T) {
	e := newEnv(t)

	info := runJSON[ops.InfoResult](e, 0, "info")
	if info.FileCount != 11 || info.Encoding != pvf.EncodingTW || len(info.Registries) != 3 || info.Categories["equipment"] != 2 ||
		!info.StagingClean || !info.KBLoaded || !info.ClientLoaded || info.IMGCount != 1 || info.RefPVFPath != e.Ref || len(info.Warnings) != 0 {
		t.Errorf("info = %+v", info)
	}
	wantContains(t, e.ok("info"), "Encoding       tw", "equipment/equipment.lst", "clean")

	list := runJSON[ops.ListResult](e, 0, "list", "--prefix", "Equipment\\", "--query", ".equ", "--limit", "1", "--offset", "1")
	if list.Total != 2 || list.Offset != 1 || len(list.Paths) != 1 || list.Paths[0] != opstest.Sword {
		t.Errorf("list = %+v", list)
	}
	if out := e.ok("list", "--query", ".equ"); out != opstest.Axe+"\n"+opstest.Sword+"\n" {
		t.Errorf("list output = %q", out)
	}

	if out := e.ok("read", opstest.Sword); !strings.HasPrefix(out, "#PVF_File\r\n") || !strings.Contains(out, "`無影劍`") {
		t.Errorf("read = %q", out)
	}
	if r := runJSON[ops.ReadResult](e, 0, "read", opstest.Script); r.IsScript || r.Partial || r.TotalLines != 2 || r.Text != "// item 10001\r\nlocal x = 1;\r\n" {
		t.Errorf("read nut = %+v", r)
	}
	_, errOut := e.run(1, "", "read", "no/such.file")
	wantContains(t, errOut, `"no/such.file" does not exist`)
	_, errOut = e.run(1, "", "read", opstest.Binary)
	wantContains(t, errOut, "binary asset")
	if got := runJSON[jsonError](e, 1, "read", "no/such.file"); got.Error == "" {
		t.Error("missing JSON error")
	}

	item := runJSON[ops.ItemResult](e, 0, "item", "10001")
	if item.Summary.Path != opstest.Sword || item.Summary.Name != "無影劍" || item.RarityName != "史诗" || len(item.BaseStats) == 0 || len(item.OtherMatches) != 1 {
		t.Errorf("item = %+v", item)
	}
	wantContains(t, e.ok("item", opstest.Sword), "無影劍", "4 史诗", "item/sword.img frame 1")
	wantContains(t, e.ok("item", "10001", "--registry", "monster"), "史萊姆")

	res := runJSON[index.SearchResult](e, 0, "search", "--category", "equipment", "--min-level", "40", "--rarity", "4", "--tag", "minimum level", "--tag-val", "50")
	if res.Total != 1 || res.Items[0].Code != 10001 {
		t.Errorf("search = %+v", res)
	}
	if res := runJSON[index.SearchResult](e, 0, "search", "巨斧"); res.Total != 1 {
		t.Errorf("positional search = %+v", res)
	}
	if out, _ := e.run(0, "", "search", "--code", "999", "--json"); !strings.Contains(out, `"items": []`) {
		t.Errorf("empty search = %s", out)
	}
	_, errOut = e.run(1, "", "search", "--category", "weapons")
	wantContains(t, errOut, "unknown category")

	refs := runJSON[ops.RefsResult](e, 0, "refs", "10001", "--prefix", "etc/")
	if len(refs.Hits) != 1 || refs.Hits[0].SourcePath != opstest.Shop || refs.Truncated || len(refs.TargetItems) != 2 {
		t.Errorf("refs = %+v", refs)
	}
	if refs := runJSON[ops.RefsResult](e, 0, "refs", "10001", "--limit", "1", "--include-lst"); len(refs.Hits) != 1 || !refs.Truncated {
		t.Errorf("limited refs = %+v", refs)
	}
	deps := runJSON[index.DependencyGraph](e, 0, "deps", opstest.Sword)
	if len(deps.ClientImages) != 1 || deps.ClientImages[0] != "item/sword.img" {
		t.Errorf("deps = %+v", deps)
	}
}

func TestEditReviewRepack(t *testing.T) {
	e := newEnv(t)
	original, err := os.ReadFile(e.PVF)
	if err != nil {
		t.Fatal(err)
	}

	text := strings.ReplaceAll(strings.Replace(e.ok("read", opstest.Sword), "無影劍", "無影劍改", 1), "\r\n", "\n")
	local := filepath.Join(e.Dir, "sword.txt")
	if err := os.WriteFile(local, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	st := runJSON[ops.StageResult](e, 0, "stage", "edit", opstest.Sword, "--file", local, "--note", "改名")
	if !st.Changed || st.OpID != "op-000001" || st.Diff == nil || len(st.Diff.Sections) != 1 || st.StagedFiles != 1 {
		t.Errorf("stage edit = %+v", st)
	}
	if out, _ := e.run(0, "\ufeff"+text, "stage", "edit", opstest.Sword, "--stdin"); !strings.Contains(out, "no change") {
		t.Errorf("repeated edit = %s", out)
	}
	if out, _ := e.run(0, "local x = 2;\r\n", "stage", "edit", opstest.Script, "--stdin"); !strings.Contains(out, "+local x = 2;") {
		t.Errorf("nut edit = %s", out)
	}
	_, errOut := e.run(1, "\xff\xfe#\x00", "stage", "edit", opstest.Sword, "--stdin")
	wantContains(t, errOut, "UTF-8")
	_, errOut = e.run(1, strings.Replace(text, "無影劍改", "한글", 1), "stage", "edit", opstest.Sword, "--stdin")
	wantContains(t, errOut, "cannot be encoded as tw")

	patchFile := filepath.Join(e.Dir, "patch.json")
	if err := os.WriteFile(patchFile, []byte("\ufeff"+`{"section":"[minimum level]","ints":[60]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	wantContains(t, e.ok("stage", "patch-fields", opstest.Sword, "--patch-json", "@"+patchFile), "[minimum level] modified: 50 -> 60")

	clone := runJSON[workspace.CreateItemResult](e, 0, "clone-item", "--source", "10001", "--path", "weapon/new.equ", "--name", "新劍", "--dry-run")
	if clone.OpID != "" || len(clone.Diffs) != 2 || clone.Path != "equipment/weapon/new.equ" {
		t.Errorf("dry-run clone = %+v", clone)
	}
	clone = runJSON[workspace.CreateItemResult](e, 0, "clone-item", "--source", opstest.Sword, "--path", "weapon/new.equ", "--code", "20000", "--name", "新劍",
		"--patch-json", `[{"section":"rarity","ints":[3]}]`)
	if clone.Code != 20000 || clone.OpID == "" || clone.LstPath != "equipment/equipment.lst" {
		t.Errorf("clone = %+v", clone)
	}
	wantContains(t, e.ok("create-item", "--registry", "stackable", "--path", "box.stk", "--name", "禮盒", "--template-path", opstest.Potion), "20001 stackable/box.stk")
	wantContains(t, e.ok("stage", "patch-lst", "equipment", "--ops-json", `[{"action":"delete","code":10002}]`), "# code 10002 removed")
	wantContains(t, e.ok("stage", "delete", opstest.Axe), "staged as")

	batch := []string{"batch", "--query-json", `{"registry":"equipment","min_level":60}`, "--patch-json", `{"section":"[weight]","ints":[1]}`}
	dry := runJSON[ops.BatchResult](e, 0, append(batch, "--dry-run")...)
	if dry.ChangedCount != 2 || len(dry.Diffs) != 2 || dry.OpID != "" {
		t.Errorf("batch dry run = %+v", dry)
	}
	if b := runJSON[ops.BatchResult](e, 0, append(batch, "--limit", "1")...); b.ChangedCount != 1 || b.OpID == "" || b.Total != 2 {
		t.Errorf("batch = %+v", b)
	}
	wantContains(t, e.ok("batch", "--query-json", `{"code":10003}`, "--replace-old", "藥水", "--replace-new", "大藥水"), "1 changed")

	status := runJSON[workspace.WorkspaceStatus](e, 0, "status")
	if status.Clean || status.Added != 2 || status.Deleted != 1 {
		t.Errorf("status = %+v", status)
	}
	diff := runJSON[ops.DiffResult](e, 0, "diff", opstest.Sword)
	if diff.Total != 1 || !strings.Contains(diff.Diffs[0].Unified, "+`無影劍改`") {
		t.Errorf("diff = %+v", diff)
	}
	history := runJSON[ops.HistoryResult](e, 0, "history")
	if history.Total != 9 || history.Operations[0].Note != "改名" {
		t.Errorf("history = %+v", history)
	}
	wantContains(t, e.ok("validate"), "OK: ")

	out := filepath.Join(e.Dir, "out", "New.pvf")
	packed := runJSON[workspace.RepackResult](e, 0, "repack", "--out", out)
	if packed.FileCount != 12 || packed.Applied != len(status.Files) {
		t.Errorf("repack = %+v, status %+v", packed, status)
	}
	_, errOut = e.run(1, "", "repack", "--out", out)
	wantContains(t, errOut, "already exists")
	wantContains(t, e.ok("repack", "--out", out, "--overwrite", "--backup"), "Backup", ".bak")

	reopened := e
	reopened.PVF, reopened.Session = out, filepath.Join(e.Dir, "session2")
	item := runJSON[ops.ItemResult](reopened, 0, "item", "20000")
	if item.Summary.Name != "新劍" || item.Summary.MinLevel != 60 || item.Summary.Rarity != 3 {
		t.Errorf("reopened item = %+v", item.Summary)
	}
	wantContains(t, reopened.ok("item", "10003"), "大藥水")
	reopened.run(1, "", "read", opstest.Axe)
	if s := runJSON[workspace.WorkspaceStatus](reopened, 0, "status"); !s.Clean {
		t.Errorf("reopened status = %+v", s)
	}

	e.ok("rollback", "--op", clone.OpID)
	e.run(1, "", "read", clone.Path)
	e.ok("rollback", "--file", opstest.Script)
	wantContains(t, e.ok("read", opstest.Script), "local x = 1;")
	wantContains(t, e.ok("rollback", "--all"), "clean")
	if now, _ := os.ReadFile(e.PVF); !bytes.Equal(now, original) {
		t.Error("the source PVF was modified")
	}
}

func TestValidationFailure(t *testing.T) {
	e := newEnv(t)
	e.ok("stage", "patch-lst", "equipment/equipment.lst", "--ops-json", `{"action":"set","code":30000,"rel_path":"weapon/missing.equ"}`)
	out, _ := e.run(1, "", "validate")
	wantContains(t, out, "FAILED", "weapon/missing.equ")
	if r := runJSON[workspace.ValidationReport](e, 1, "validate"); r.OK || r.Errors != 1 {
		t.Errorf("report = %+v", r)
	}
	dest := filepath.Join(e.Dir, "bad.pvf")
	failed := runJSON[jsonError](e, 1, "repack", "--out", dest)
	var details workspace.RepackResult
	if err := json.Unmarshal(failed.Details, &details); err != nil || details.Validation.Errors != 1 || !strings.Contains(failed.Error, "validation") {
		t.Errorf("repack error = %+v (%v)", failed, err)
	}
	if _, err := os.Stat(dest); err == nil {
		t.Error("an invalid archive was written without --force")
	}
	e.ok("repack", "--out", dest, "--force")
}

func TestReplaceOriginal(t *testing.T) {
	e := newEnv(t)
	e.ok("stage", "patch-fields", opstest.Axe, "--patch-json", `{"section":"name","strings":["新斧"]}`)
	_, errOut := e.run(1, "", "repack", "--out", e.PVF, "--overwrite")
	wantContains(t, errOut, "source PVF")
	r := runJSON[workspace.RepackResult](e, 0, "repack", "--replace-original")
	if !r.ReplacedOriginal || r.BackupPath == "" {
		t.Errorf("repack = %+v", r)
	}
	wantContains(t, e.ok("status"), "clean")
	wantContains(t, e.ok("item", "10002"), "新斧")
}

func TestReferenceCommands(t *testing.T) {
	e := newEnv(t)
	diff := runJSON[index.ArchiveDiffSummary](e, 0, "ref", "diff", "--prefix", "equipment/weapon/")
	if diff.AddedInRef != 2 || diff.OnlyInPrimary != 2 {
		t.Errorf("ref diff = %+v", diff)
	}
	if r := runJSON[index.SearchResult](e, 0, "ref", "search", "長槍"); r.Total != 1 || r.Items[0].Path != opstest.RefSpear {
		t.Errorf("ref search = %+v", r)
	}
	wantContains(t, e.ok("ref", "read", opstest.RefSpear), "`長槍`")
	e.run(1, "", "ref", "read", opstest.Sword)
	plan := runJSON[index.PortPlan](e, 0, "ref", "port-plan", opstest.RefSpear)
	if len(plan.FilesToCopy) != 2 || len(plan.CodeConflicts) != 1 {
		t.Errorf("plan = %+v", plan)
	}
	if p := runJSON[workspace.PortResult](e, 0, "ref", "port", opstest.RefSpear, "--dry-run"); p.OpID != "" || len(p.Diffs) == 0 {
		t.Errorf("dry-run port = %+v", p)
	}
	port := runJSON[workspace.PortResult](e, 0, "ref", "port", "10001", "--code", "30001")
	if port.Code != 30001 || !port.CodeRemapped || len(port.Copied) != 2 {
		t.Errorf("port = %+v", port)
	}
	wantContains(t, e.ok("item", "30001"), "長槍")

	e.Ref = filepath.Join(e.Dir, "missing.pvf")
	_, errOut := e.run(1, "", "ref", "diff")
	wantContains(t, errOut, "missing.pvf")
	if info := runJSON[ops.InfoResult](e, 0, "info"); len(info.Warnings) != 1 {
		t.Errorf("info warnings = %q", info.Warnings)
	}
	e.Ref = ""
	_, errOut = e.run(1, "", "ref", "diff")
	wantContains(t, errOut, "no reference PVF", "--ref")
}

func TestKBAndIcons(t *testing.T) {
	e := newEnv(t)
	e.PVF = ""
	if r := runJSON[ops.KBHits](e, 0, "kb", "search", "暴击率", "公式", "--domain", "doc"); len(r.Hits) != 1 || r.Hits[0].KBID != "doc_1" {
		t.Errorf("kb search = %+v", r)
	}
	wantContains(t, e.ok("kb", "show", "doc_1"), "暴击率的公式说明")
	wantContains(t, e.ok("kb", "nut", "sq_getx"), "取得坐标")
	wantContains(t, e.ok("kb", "field", "[minimum level]", "--limit", "1"), "等级限制")
	_, errOut := e.run(1, "", "kb", "show", "nope")
	wantContains(t, errOut, "not found")
	_, errOut = e.run(1, "", "status")
	wantContains(t, errOut, "--pvf")

	e = newEnv(t)
	for _, c := range []struct {
		args  []string
		width int
	}{{[]string{"--item", "10001"}, 2}, {[]string{"--img", "item/sword.img", "--frame", "0"}, 1}} {
		dest := filepath.Join(e.Dir, "icons", "圖示.png")
		e.ok(append([]string{"icon", "export", "--out", dest}, c.args...)...)
		f, err := os.Open(dest)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil || img.Bounds().Dx() != c.width {
			t.Errorf("%q: %v, %v", c.args, img.Bounds(), err)
		}
	}
	_, errOut = e.run(1, "", "icon", "export", "--img", "item/sword.img", "--frame", "9", "--out", "x.png")
	wantContains(t, errOut, "2 frames")
	_, errOut = e.run(1, "", "icon", "export", "--item", opstest.Axe, "--out", "x.png")
	wantContains(t, errOut, "no [icon]")
}

func pngWidth(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img.Bounds().Dx()
}

func TestANICommands(t *testing.T) {
	e := cliEnv{opstest.NewAssets(t), t}
	out, errOut := e.run(0, "", "read", opstest.BinaryAni)
	if !strings.HasPrefix(out, "#PVF_File") || !strings.Contains(out, "`Item/Sword.img`\t1") {
		t.Errorf("read = %q", out)
	}
	wantContains(t, errOut, "binary .ani")
	if r := runJSON[ops.ReadResult](e, 0, "read", opstest.BinaryAni); !r.BinaryANI || r.Text != out {
		t.Errorf("read --json = %+v", r)
	}
	ref := e
	ref.Ref = e.PVF
	if got, _ := ref.run(0, "", "ref", "read", opstest.BinaryAni); got != out {
		t.Errorf("ref read = %q", got)
	}
	_, errOut = e.run(1, "", "read", opstest.Binary)
	wantContains(t, errOut, "binary asset")

	wantContains(t, e.ok("ani", opstest.BinaryAni), "binary", "3, 450 ms", "Item/Lost.img", "#PVF_File", "[FRAME002]")
	type aniJSON struct {
		ops.ANIResult
		OutputPath string `json:"output_path"`
		Animation  struct {
			RawIsBinary bool `json:"raw_is_binary"`
			Frames      []struct {
				ImagePath string  `json:"image_path"`
				PosX      int     `json:"pos_x"`
				ScaleX    float64 `json:"scale_x"`
				DelayMs   int     `json:"delay_ms"`
			}
		} `json:"animation"`
	}
	dest := filepath.Join(e.Dir, "frames", "f.png")
	a := runJSON[aniJSON](e, 0, "ani", opstest.BinaryAni, "--render-frame", "1", "--out", dest)
	if f := a.Animation.Frames; !a.Animation.RawIsBinary || len(f) != 3 || f[2].ImagePath != "Item/Lost.img" || f[0].PosX != -10 || f[0].ScaleX != 1 || f[0].DelayMs != 150 {
		t.Errorf("animation = %+v", a.Animation)
	}
	if a.OutputPath != dest || a.Render == nil || a.Render.Width != 2 || pngWidth(t, dest) != 2 {
		t.Errorf("render = %+v", a)
	}
	wantContains(t, e.ok("ani", opstest.TextAni, "--render-frame", "0", "--out", dest), "script", "f.png: frame 0, 2x1 at 8,10")
	_, errOut = e.run(1, "", "ani", opstest.BinaryAni, "--render-frame", "2", "--out", dest)
	wantContains(t, errOut, "Lost.img", "client lacks")
	_, errOut = e.run(1, "", "ani", opstest.BinaryAni, "--render-frame", "9", "--out", dest)
	wantContains(t, errOut, "3 frames")
	_, errOut = e.run(1, "", "ani", opstest.BrokenAni)
	wantContains(t, errOut, "truncated")
}

func TestNPKCommands(t *testing.T) {
	e := cliEnv{opstest.NewAssets(t), t}
	wantContains(t, e.ok("npk", "list", "--filter", "sword"), "2 frames", "sprite/item/sword.img  !patch.NPK", "(shadowed)", "2 of 2 images in 2 of 3 NPK files")
	if r := runJSON[ops.NPKListResult](e, 0, "npk", "list", "--limit", "1"); r.Total != 4 || len(r.Images) != 1 {
		t.Errorf("npk list = %+v", r)
	}
	dest := filepath.Join(e.Dir, "sword.png")
	wantContains(t, e.ok("npk", "export", "Item/Sword.img", "--frame", "1", "--out", dest), "2x1")
	if pngWidth(t, dest) != 2 {
		t.Error("wrong frame exported")
	}
	e.run(1, "", "npk", "export", "sprite/none.img", "--out", dest)

	before, err := os.ReadFile(e.PVF)
	if err != nil {
		t.Fatal(err)
	}
	_, errOut := e.run(1, "", "npk", "export", "Item/Sword.img", "--out", e.PVF)
	wantContains(t, errOut, "not a PNG")
	if now, _ := os.ReadFile(e.PVF); !bytes.Equal(now, before) {
		t.Error("the PVF was overwritten")
	}
}

func TestSlimPVFCommand(t *testing.T) {
	e := cliEnv{opstest.NewAssets(t), t}
	wantContains(t, e.ok("slim", "pvf"), "安全孤儿 (safe): 2 个", "僵尸注册 (zombie .lst): 1 条", "未使用字符串", opstest.OrphanSword, "10099 -> weapon/gone.equ")
	wantContains(t, e.ok("slim", "pvf", "--limit", "1", "--no-stringtable"), "... 1 of ")
	r := runJSON[ops.PVFAnalysis](e, 0, "slim", "pvf", "--keep-prefix", "itemshop/", "--keep-prefix", "nothing/", "--keep-path", opstest.OrphanAct)
	if r.SafeCount != 1 || r.Orphans[0].Path != opstest.OrphanSword || len(r.Orphans) != r.OrphansTotal || len(r.ZombieLstEntries) != 1 {
		t.Errorf("slim pvf = %+v", r)
	}

	apply := []string{"slim", "pvf", "--apply-safe", "--apply-zombies"}
	wantContains(t, e.ok(append(apply, "--dry-run")...), "预演", "删除 2 个文件", "清理 1 条", opstest.ItemShop)
	wantContains(t, e.ok("status"), "clean")
	_, errOut := e.run(1, "", "slim", "pvf", "--paths", opstest.OrphanSword+","+opstest.Protected)
	wantContains(t, errOut, "protected")

	list, _ := e.run(0, opstest.OrphanAct+"\r\n\r\n"+opstest.Sword+"\n", "slim", "pvf", "--paths", "-", "--note", "清理", "--json")
	var s ops.PVFSlimResult
	if err := json.Unmarshal([]byte(list), &s); err != nil || s.DeletedCount != 1 || s.SkippedCount != 1 || len(s.OpIDs) != 1 {
		t.Errorf("slim pvf --paths = %s (%v)", list, err)
	}
	if h := runJSON[ops.HistoryResult](e, 0, "history"); h.Total != 1 || h.Operations[0].Note != "清理" {
		t.Errorf("history = %+v", h)
	}
	wantContains(t, e.ok(apply...), "已暂存: 删除 2 个文件", "rollback --op")
	wantContains(t, e.ok("validate"), "OK: ")
	if r := runJSON[ops.PVFAnalysis](e, 0, "slim", "pvf"); r.SafeCount != 0 || r.ZombiesTotal != 0 {
		t.Errorf("after slimming = %+v", r)
	}
}

func TestSlimClientCommand(t *testing.T) {
	e := cliEnv{opstest.NewAssets(t), t}
	wantContains(t, e.ok("slim", "client"), "3 个 NPK, 4 个 IMG", "缺图: 1 个", "sprite/item/lost.img", opstest.BinaryAni, "sprite_unused.NPK  整包移除", "no whitelist")
	if out := e.ok("slim", "client", "--missing-only"); strings.Contains(out, "可精简") || !strings.Contains(out, "lost.img") {
		t.Errorf("--missing-only = %s", out)
	}
	if r := runJSON[ops.ClientAnalysis](e, 0, "slim", "client"); len(r.ReclaimableImages) != 2 || len(r.ReclaimableNPKs) != 1 {
		t.Errorf("slim client = %+v", r)
	}
	list := filepath.Join(e.Dir, "keep.txt")
	if err := os.WriteFile(list, []byte("unused/a.img\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := runJSON[ops.ClientAnalysis](e, 0, "slim", "client", "--whitelist", list, "--keep-prefix", "unused/b"); r.WhitelistedCount != 2 || r.ReclaimableIMGsTotal != 0 {
		t.Errorf("whitelisted = %+v", r)
	}

	source := map[string][]byte{}
	files, _ := filepath.Glob(filepath.Join(e.ImagePacks(), "*"))
	for _, f := range files {
		source[f], _ = os.ReadFile(f)
	}
	for _, dir := range []string{e.ImagePacks(), filepath.Join(e.ImagePacks(), "sub")} {
		_, errOut := e.run(1, "", "slim", "client", "--export", dir)
		wantContains(t, errOut, "inside the source")
	}
	slim, patch := filepath.Join(e.Dir, "slim"), filepath.Join(e.Dir, "patch")
	wantContains(t, e.ok("slim", "client", "--export", slim, "--dry-run"), "预演", "移除 1")
	if _, err := os.Stat(slim); err == nil {
		t.Error("a dry run created the output directory")
	}
	if r := runJSON[slimming.ClientExportResult](e, 0, "slim", "client", "--export", slim); r.Files != 2 || r.DroppedNPKs != 1 || r.SavedBytes <= 0 {
		t.Errorf("slim export = %+v", r)
	}
	_, errOut := e.run(1, "", "slim", "client", "--export", slim)
	wantContains(t, errOut, "already contains NPK")
	if r := runJSON[slimming.ClientExportResult](e, 0, "slim", "client", "--export", patch, "--mode", "patch"); r.Files != 1 || r.Images != 1 || len(r.OutputFiles) != 1 {
		t.Errorf("patch export = %+v", r)
	}
	after, _ := filepath.Glob(filepath.Join(e.ImagePacks(), "*"))
	if len(after) != len(source) {
		t.Errorf("the client directory changed: %v", after)
	}
	for f, data := range source {
		if now, _ := os.ReadFile(f); !bytes.Equal(now, data) {
			t.Errorf("%s was modified", f)
		}
	}
}

func TestConfigPrecedence(t *testing.T) {
	e := newEnv(t)
	load := func(g globals) (string, string, pvf.Encoding) {
		t.Helper()
		g.config = e.ConfigFile
		cfg, err := g.load()
		if err != nil {
			t.Fatal(err)
		}
		return cfg.PVFPath, cfg.SessionDir, cfg.Encoding
	}
	if err := os.WriteFile(e.ConfigFile, []byte(`{"pvf_path":"file.pvf","session_dir":"file-session","encoding":"cn"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, s, enc := load(globals{}); p != "file.pvf" || s != "file-session" || enc != pvf.EncodingCN {
		t.Errorf("file: %s %s %s", p, s, enc)
	}
	if p, s, enc := load(globals{pvf: "flag.pvf"}); p != "flag.pvf" || s != "" || enc != pvf.EncodingAuto {
		t.Errorf("flag: %s %s %s", p, s, enc)
	}
	t.Setenv("PVFFORGE_PVF", "env.pvf")
	t.Setenv("PVFFORGE_SESSION_DIR", "env-session")
	if p, s, _ := load(globals{}); p != "env.pvf" || s != "env-session" {
		t.Errorf("env: %s %s", p, s)
	}
	if p, s, _ := load(globals{pvf: "flag.pvf", session: "flag-session"}); p != "flag.pvf" || s != "flag-session" {
		t.Errorf("flags: %s %s", p, s)
	}

	var out, errOut bytes.Buffer
	if code := Run([]string{"--config", filepath.Join(e.Dir, "nope.json"), "status"}, strings.NewReader(""), &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "nope.json") {
		t.Errorf("missing config: exit %d, %s", code, errOut.String())
	}
}

func TestMCPCommand(t *testing.T) {
	e := newEnv(t)
	in := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"pvf_lookup_codes","arguments":{"code":10002}}}` + "\r\n"
	out, errOut := e.run(0, in, "mcp")
	if strings.Count(out, "\n") != 1 || !strings.Contains(out, "巨斧") {
		t.Errorf("mcp stdout = %q", out)
	}
	wantContains(t, errOut, "pvfforge mcp: ")
}

func TestRealCLI(t *testing.T) {
	pvfPath := os.Getenv("PVFFORGE_TEST_PVF")
	if pvfPath == "" {
		t.Skip("PVFFORGE_TEST_PVF not set")
	}
	e := newEnv(t)
	e.PVF, e.Ref, e.KB, e.Client = pvfPath, "", "", ""
	info := runJSON[ops.InfoResult](e, 0, "info")
	if info.FileCount < 100000 || info.Encoding == pvf.EncodingAuto || info.Encoding == "" {
		t.Fatalf("info = %+v", info)
	}
	clone := runJSON[workspace.CreateItemResult](e, 0, "clone-item", "--source", "10018", "--name", "測試背心", "--patch-json", `{"section":"[minimum level]","ints":[33]}`)
	e.ok("validate")
	out := filepath.Join(e.Dir, "Script_new.pvf")
	packed := runJSON[workspace.RepackResult](e, 0, "repack", "--out", out)
	if packed.FileCount != info.FileCount+1 {
		t.Errorf("file count = %d, want %d", packed.FileCount, info.FileCount+1)
	}
	e.PVF, e.Session = out, filepath.Join(e.Dir, "session2")
	if it := runJSON[ops.ItemResult](e, 0, "item", clone.Path); it.Summary.Name != "測試背心" || it.Summary.MinLevel != 33 || it.Summary.Code != clone.Code {
		t.Errorf("reopened clone = %+v", it.Summary)
	}
}

func TestPkgCommands(t *testing.T) {
	e := newEnv(t)
	repoDir := filepath.Join(e.Dir, "repo")
	pkgPath := filepath.Join(repoDir, "sword.pvfpkg.zip")

	expOut := e.ok("pkg", "export", "10001", "--out", pkgPath, "--id", "demo-sword", "--author", "cli-test")
	wantContains(t, expOut, pkgPath, "10001")

	ins := runJSON[pvfpkg.InspectSummary](e, 0, "pkg", "inspect", pkgPath)
	if ins.Manifest.Author != "cli-test" || ins.EntryCount != 1 {
		t.Fatalf("pkg inspect = %+v", ins)
	}

	dryOut := e.ok("pkg", "import", pkgPath, "--dry-run")
	wantContains(t, dryOut, "Dry-run", "10001 ->")

	imp := runJSON[workspace.ImportPackageResult](e, 0, "pkg", "import", pkgPath, "--code", "equipment:10001=77777")
	if imp.OpID == "" || len(imp.Entries) != 1 || imp.Entries[0].NewCode != 77777 {
		t.Fatalf("pkg import = %+v", imp)
	}
	e.ok("validate")
	e.ok("rollback", "--op", imp.OpID)
	wantContains(t, e.ok("status"), "clean")

	// Build store index.json, manage sources, search, and install by package ID.
	idxOut := e.ok("pkg", "index", repoDir, "--name", "本地源")
	wantContains(t, idxOut, "index.json", "demo-sword")

	cfgFile := filepath.Join(e.Dir, "cli-store-config.json")
	e.ok("pkg", "source", "add", repoDir, "--name", "本地测试源", "--config", cfgFile)
	wantContains(t, e.ok("pkg", "source", "list", "--config", cfgFile), "本地测试源")
	wantContains(t, e.ok("pkg", "search", "demo-sword", "--config", cfgFile), "demo-sword")

	inst := runJSON[workspace.ImportPackageResult](e, 0, "pkg", "install", "demo-sword", "--config", cfgFile)
	if inst.OpID == "" || len(inst.Entries) != 1 || !inst.Entries[0].CodeRemapped {
		t.Fatalf("pkg install = %+v", inst)
	}
	e.ok("pkg", "source", "remove", repoDir, "--config", cfgFile)
	wantContains(t, e.ok("pkg", "source", "list", "--config", cfgFile), "no package sources")

	// Loose folder scan -> pack -> import with --convert-zh!
	looseDir := filepath.Join(e.Dir, "loose_pack")
	if err := os.MkdirAll(filepath.Join(looseDir, "equipment", "weapon"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(looseDir, "equipment", "weapon", "cn_blade.equ"),
		[]byte("[name]\r\n`战神之剑`\r\n[rarity]\r\n4\r\n[minimum level]\r\n55\r\n[equipment type]\r\n`[weapon]`\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantContains(t, e.ok("pkg", "scan-loose", looseDir), "cn_blade.equ")
	looseOut := filepath.Join(e.Dir, "loose_blade.pvfpkg.zip")
	wantContains(t, e.ok("pkg", "pack-loose", looseDir, "--out", looseOut), looseOut)
	zhImp := runJSON[workspace.ImportPackageResult](e, 0, "pkg", "import", looseOut, "--convert-zh")
	if zhImp.ConvertedZHCount < 2 || zhImp.OpID == "" {
		t.Fatalf("pkg import --convert-zh = %+v", zhImp)
	}
}
