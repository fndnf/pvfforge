package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
)

const (
	swordPath = "equipment/weapon/sword.equ"
	axePath   = "equipment/weapon/axe.equ"
	potion    = "stackable/potion.stk"
)

const swordText = "#PVF_File\r\n[name]\r\n`無影劍`\r\n[rarity]\r\n4\r\n[minimum level]\r\n50\r\n" +
	"[usable job]\r\n`[swordman]`\r\n[/usable job]\r\n[equipment type]\r\n`[weapon]`\r\n" +
	"[equipment physical attack]\r\n500\t520\r\n[pvp]\r\n[probability]\r\n10\r\n[/pvp]\r\n" +
	"[scale]\r\n1.5\t2.0\r\n[icon]\r\n`item/sword.img`\t12\r\n"

const axeText = "#PVF_File\r\n[name]\r\n`巨斧`\r\n[rarity]\r\n2\r\n[minimum level]\r\n30\r\n" +
	"[usable job]\r\n`[fighter]`\r\n[/usable job]\r\n[equipment type]\r\n`[weapon]`\r\n"

type fixture struct {
	texts map[string]string
	raw   map[string][]byte
	lst   map[string][]pvf.LstEntry
	enc   pvf.Encoding
}

func baseFixture() fixture {
	return fixture{
		enc: pvf.EncodingTW,
		texts: map[string]string{
			swordPath: swordText,
			axePath:   axeText,
			potion:    "#PVF_File\r\n[name]\r\n`藥水`\r\n[stackable type]\r\n`[waste]`\t1\r\n",
		},
		raw: map[string][]byte{
			"sqr/a.nut":        []byte("// item 10001\r\nlocal x = 1;\r\n"),
			"sprite/image.bin": {1, 0, 2, 3},
		},
		lst: map[string][]pvf.LstEntry{
			equipmentLst: {{Code: 10001, RelPath: "Weapon/Sword.equ"}, {Code: 10002, RelPath: "weapon/axe.equ"}},
			stackableLst: {{Code: 10003, RelPath: "potion.stk"}},
		},
	}
}

func (f fixture) build(t *testing.T, name string) *pvf.Archive {
	t.Helper()
	st := pvf.NewStringTable(f.enc)
	files := map[string][]byte{}
	for _, p := range sortedKeys(f.texts) {
		bin, errs := pvf.Compile(f.texts[p], st, false)
		if len(errs) > 0 {
			t.Fatalf("compile %s: %v", p, errs)
		}
		files[p] = bin
	}
	for _, p := range sortedKeys(f.lst) {
		bin, err := pvf.EncodeLst(f.lst[p], st)
		if err != nil {
			t.Fatal(err)
		}
		files[p] = bin
	}
	for p, b := range f.raw {
		files[p] = b
	}
	files[stringTablePath] = st.Encode()
	path := filepath.Join(t.TempDir(), name)
	if err := pvf.CreateSyntheticArchive(path, nil, 1, files); err != nil {
		t.Fatal(err)
	}
	return openArchive(t, path, f.enc)
}

func openArchive(t *testing.T, path string, enc pvf.Encoding) *pvf.Archive {
	t.Helper()
	a, err := pvf.Open(path, pvf.OpenOptions{Encoding: enc})
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() { _ = a.Close() })
	return a
}

func openWS(t *testing.T, dir string, base, ref *pvf.Archive) *Workspace {
	t.Helper()
	w, err := Open(dir, base, Options{Ref: ref})
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w
}

func newWS(t *testing.T) *Workspace {
	t.Helper()
	return openWS(t, filepath.Join(t.TempDir(), "s1"), baseFixture().build(t, "Script.pvf"), nil)
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantErr(t *testing.T, err error, substr string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), substr) {
		t.Fatalf("error = %v, want one containing %q", err, substr)
	}
}

func text(t *testing.T, w *Workspace, p string) string {
	t.Helper()
	s, _, err := w.ReadText(p)
	must(t, err)
	return s
}

func wantStatus(t *testing.T, w *Workspace, want string) {
	t.Helper()
	var parts []string
	for _, f := range w.Status().Files {
		parts = append(parts, f.Status+":"+f.Path)
	}
	if got := strings.Join(parts, " "); got != want {
		t.Fatalf("status = %q, want %q", got, want)
	}
}

func wantValid(t *testing.T, w *Workspace) {
	t.Helper()
	if r := w.Validate(); !r.OK {
		t.Fatalf("unexpected validation errors: %+v", r.Issues)
	}
}

func hasIssue(r ValidationReport, severity, code, substr string) bool {
	for _, i := range r.Issues {
		if i.Severity == severity && i.Code == code && strings.Contains(i.Path+" "+i.Message, substr) {
			return true
		}
	}
	return false
}

func lastOp(t *testing.T, w *Workspace) Operation {
	t.Helper()
	h := w.History()
	if len(h) == 0 {
		t.Fatal("history is empty")
	}
	return h[len(h)-1]
}

func ptr[T any](v T) *T { return &v }

func TestSessionDir(t *testing.T) {
	got, err := SessionDir("work", "abc-1")
	must(t, err)
	if want := filepath.Join("work", ".pvfforge", "sessions", "abc-1"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, bad := range []string{"", "../x", "a/b", "a:b", "CON", "lpt1", "中文", "-x"} {
		if _, err := SessionDir("work", bad); err == nil {
			t.Errorf("id %q should be rejected", bad)
		}
	}
}

func TestStageTextOverlayAndPersistence(t *testing.T) {
	base := baseFixture().build(t, "Script.pvf")
	before, err := os.ReadFile(base.FilePath())
	must(t, err)
	dir := filepath.Join(t.TempDir(), "s1")
	w := openWS(t, dir, base, nil)
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Error("opening a session must not write anything")
	}

	must(t, w.StageScriptText(swordPath, text(t, w, swordPath), ""))
	if !w.Status().Clean || len(w.History()) != 0 {
		t.Fatalf("unedited text was staged: %+v", w.Status())
	}

	edited := strings.Replace(text(t, w, swordPath), "無影劍", "全新名稱", 1)
	must(t, w.StageScriptText(strings.ToUpper(`\`+strings.ReplaceAll(swordPath, "/", `\`)), edited, "rename"))

	weird := "etc/con/a:b?.txt"
	must(t, w.StageScriptText(weird, "怪檔名\n", ""))
	must(t, w.StageDelete("sprite/image.bin", ""))

	wantOps := 3
	check := func(w *Workspace) {
		t.Helper()
		wantStatus(t, w, "modified:"+swordPath+" added:"+weird+" deleted:sprite/image.bin")
		if got := text(t, w, swordPath); got != edited {
			t.Fatalf("staged text differs:\n%s", got)
		}
		if got := text(t, w, weird); got != "怪檔名\n" {
			t.Errorf("weird file = %q", got)
		}
		if w.Has("sprite/image.bin") {
			t.Error("deleted file still visible")
		}
		if _, err := w.ReadFile("sprite/image.bin"); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("read deleted: %v", err)
		}
		if w.FileCount() != base.FileCount() || len(w.Entries()) != w.FileCount() {
			t.Errorf("FileCount=%d entries=%d base=%d", w.FileCount(), len(w.Entries()), base.FileCount())
		}
		if s := w.Status(); s.StringsAdded != 1 || s.Operations != wantOps {
			t.Errorf("status = %+v", s)
		}
		idx, err := w.Index()
		must(t, err)
		if r := idx.Search(index.SearchQuery{Query: "全新名稱"}); r.Total != 1 || r.Items[0].Code != 10001 {
			t.Errorf("index does not see staged name: %+v", r)
		}
		if r := idx.Search(index.SearchQuery{Query: "無影劍"}); r.Total != 0 {
			t.Errorf("index still sees old name: %+v", r)
		}
	}
	check(w)

	if base.StringTable().Dirty() || base.StringTable().Lookup("全新名稱") >= 0 {
		t.Error("base string table was mutated")
	}
	after, err := os.ReadFile(base.FilePath())
	must(t, err)
	if !bytes.Equal(before, after) {
		t.Error("source PVF was modified")
	}
	must(t, filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		rel, _ := filepath.Rel(dir, p)
		ok := rel == "." || rel == blobsDir || rel == manifestFile || rel == historyFile || rel == stringsFile ||
			(filepath.Dir(rel) == blobsDir && len(filepath.Base(rel)) == 64)
		if !ok {
			t.Errorf("unexpected session file %q", rel)
		}
		return err
	}))

	reopened := openWS(t, dir, base, nil)
	check(reopened)
	if h := reopened.History(); len(h) != 3 || h[0].Note != "rename" || h[0].Kind != opStageText {
		t.Errorf("restored history = %+v", h)
	}

	must(t, reopened.StageRaw("etc/x.bin", []byte{0, 1}, ""))
	if err := w.StageDelete(axePath, ""); !errors.Is(err, ErrSessionConflict) {
		t.Fatalf("concurrent change: %v", err)
	}
	must(t, w.Reload())
	must(t, w.StageDelete("etc/x.bin", ""))
	wantOps = 5
	check(w)
}

func TestSessionFollowsEncodingOnlyWhenClean(t *testing.T) {
	base := baseFixture().build(t, "Script.pvf")
	other := openArchive(t, base.FilePath(), pvf.EncodingCN)
	dir := filepath.Join(t.TempDir(), "s1")
	w := openWS(t, dir, base, nil)
	must(t, w.StageScriptText(swordPath, strings.Replace(swordText, "[name]", "[name]\r\n`新增文字`\r\n[name]", 1), ""))

	var mismatch *EncodingMismatchError
	if _, err := Open(dir, other, Options{}); !errors.As(err, &mismatch) || mismatch.Session != pvf.EncodingTW || mismatch.Opened != pvf.EncodingCN {
		t.Fatalf("staged changes in another encoding: %v", err)
	}

	must(t, w.RollbackAll())
	moved := openWS(t, dir, other, nil)
	if s := moved.Status(); !s.Clean || s.Encoding != pvf.EncodingCN || s.StringsAdded != 0 || len(moved.History()) != 0 {
		t.Errorf("moved session = %+v, history %+v", s, moved.History())
	}
	must(t, moved.StageScriptText("sqr/a.nut", "local y = 2;\r\n", ""))
	if again := openWS(t, dir, other, nil); again.Status().Modified != 1 {
		t.Errorf("reopened = %+v", again.Status())
	}
}

func TestSessionFollowsReplacedBaseOnlyWhenClean(t *testing.T) {
	base := baseFixture().build(t, "Script.pvf")
	changed := baseFixture()
	changed.texts[axePath] = strings.Replace(axeText, "[fighter]", "[swordman]", 1)
	replaced := changed.build(t, "Script.pvf")
	dir := filepath.Join(t.TempDir(), "s1")
	w := openWS(t, dir, base, nil)
	must(t, w.StageScriptText(swordPath, strings.Replace(swordText, "[name]", "[name]\r\n`新增文字`\r\n[name]", 1), ""))

	var mismatch *BaseMismatchError
	if _, err := Open(dir, replaced, Options{}); !errors.As(err, &mismatch) || !errors.Is(err, ErrBaseMismatch) ||
		mismatch.Dir != dir || mismatch.StagedOn != base.FilePath() || mismatch.Opened != replaced.FilePath() || mismatch.Files != 1 {
		t.Fatalf("staged changes on other content: %v", err)
	}

	must(t, w.RollbackAll())
	moved := openWS(t, dir, replaced, nil)
	if s := moved.Status(); !s.Clean || s.StringsAdded != 0 || len(moved.History()) != 0 {
		t.Errorf("moved session = %+v, history %+v", s, moved.History())
	}
	must(t, moved.StageScriptText("sqr/a.nut", "local y = 2;\r\n", ""))
	wantStatus(t, openWS(t, dir, replaced, nil), "modified:sqr/a.nut")
	wantErr(t, w.StageScriptText("sqr/a.nut", "local y = 3;\r\n", ""), "modified by another process")
}

func TestSetAside(t *testing.T) {
	base := baseFixture().build(t, "Script.pvf")
	dir := filepath.Join(t.TempDir(), "s1")
	seen := map[string]bool{dir: true}
	for range 3 {
		must(t, openWS(t, dir, base, nil).StageScriptText("sqr/a.nut", "local y = 2;\r\n", ""))
		kept, err := SetAside(dir)
		must(t, err)
		if seen[kept] {
			t.Fatalf("%q was used twice", kept)
		}
		seen[kept] = true
		wantStatus(t, openWS(t, dir, base, nil), "")
		wantStatus(t, openWS(t, kept, base, nil), "modified:sqr/a.nut")
	}
}

func TestOpenRejectsForeignOrDamagedSession(t *testing.T) {
	base := baseFixture().build(t, "Script.pvf")
	dir := filepath.Join(t.TempDir(), "s1")
	w := openWS(t, dir, base, nil)
	must(t, w.StageScriptText("sqr/a.nut", "local y = 2;\r\n", ""))

	other := baseFixture()
	other.texts[axePath] = swordText
	if _, err := Open(dir, other.build(t, "Other.pvf"), Options{}); !errors.Is(err, ErrBaseMismatch) {
		t.Errorf("foreign base: %v", err)
	}
	if _, err := Open(dir, openArchive(t, base.FilePath(), pvf.EncodingCN), Options{}); !errors.Is(err, ErrBaseMismatch) {
		t.Errorf("other encoding: %v", err)
	}

	blob := filepath.Join(dir, blobsDir, w.files["sqr/a.nut"].BlobHash)
	must(t, os.WriteFile(blob, []byte("tampered"), 0o644))
	if _, err := w.ReadFile("sqr/a.nut"); err == nil || errors.Is(err, os.ErrNotExist) {
		t.Errorf("corrupted blob: %v", err)
	}
	if r := w.Validate(); !hasIssue(r, SeverityError, IssueRead, "corrupted") {
		t.Errorf("validate misses corruption: %+v", r)
	}
	must(t, os.Remove(blob))
	if _, err := Open(dir, base, Options{}); err == nil {
		t.Error("missing blob should fail to open")
	}
	must(t, os.WriteFile(filepath.Join(dir, manifestFile), []byte("{"), 0o644))
	if _, err := Open(dir, base, Options{}); err == nil {
		t.Error("damaged manifest should fail to open")
	}
}

func TestInterruptedCommitIsIgnored(t *testing.T) {
	base := baseFixture().build(t, "Script.pvf")
	dir := filepath.Join(t.TempDir(), "s1")
	w := openWS(t, dir, base, nil)
	must(t, w.StageScriptText("sqr/a.nut", "local y = 2;\r\n", ""))
	saved, err := os.ReadFile(filepath.Join(dir, manifestFile))
	must(t, err)
	must(t, w.StagePatchFields(swordPath, []FieldPatch{{Section: "name", Strings: []string{"另一個"}}}, ""))

	must(t, os.WriteFile(filepath.Join(dir, manifestFile), saved, 0o644))

	w = openWS(t, dir, base, nil)
	wantStatus(t, w, "modified:sqr/a.nut")
	if h := w.History(); len(h) != 1 {
		t.Errorf("history = %+v", h)
	}
	must(t, w.StagePatchFields(swordPath, []FieldPatch{{Section: "name", Strings: []string{"第三個"}}}, ""))
	if got := text(t, w, swordPath); !strings.Contains(got, "`第三個`") {
		t.Errorf("text after recovery:\n%s", got)
	}
	wantValid(t, w)
}

func TestStageTextEncodingSafety(t *testing.T) {
	f := baseFixture()
	gbk, err := pvf.EncodeTextStrict("// 简体注释：修改伤害\nlocal a = 1;\n", pvf.EncodingCN)
	must(t, err)
	f.raw["sqr/gbk.nut"] = gbk
	w := openWS(t, t.TempDir(), f.build(t, "Script.pvf"), nil)

	err = w.StageScriptText(swordPath, strings.Replace(text(t, w, swordPath), "無影劍", "简体剑", 1), "")
	wantErr(t, err, "cannot be encoded as tw")
	var se *ScriptError
	if !errors.As(err, &se) || len(se.Errors) != 1 || se.Errors[0].Line == 0 {
		t.Errorf("script error = %+v", se)
	}
	wantErr(t, w.StageScriptText("sqr/a.nut", "// 简体", ""), "cannot be encoded")
	wantErr(t, w.StagePatchFields(swordPath, []FieldPatch{{Section: "[name]", Strings: []string{"剑"}}}, ""), "cannot be encoded")
	if s := w.Status(); !s.Clean || s.StringsAdded != 0 {
		t.Fatalf("failed edits left traces: %+v", s)
	}

	src := text(t, w, "sqr/gbk.nut")
	if !strings.Contains(src, "简体注释") {
		t.Fatalf("gbk file read as %q", src)
	}
	must(t, w.StageScriptText("sqr/gbk.nut", strings.ReplaceAll(strings.Replace(src, "修改伤害", "修改伤害倍率", 1), "\n", "\r\n"), ""))
	want, _ := pvf.EncodeTextStrict("// 简体注释：修改伤害倍率\nlocal a = 1;\n", pvf.EncodingCN)
	if got, _ := w.ReadFile("sqr/gbk.nut"); !bytes.Equal(got, want) {
		t.Errorf("gbk rewrite = %q", got)
	}
	wantValid(t, w)

	lossy, _ := pvf.DecodeText(gbk, pvf.EncodingTW)
	if strings.ContainsRune(lossy, '\ufffd') {
		wantErr(t, w.StageScriptText("sqr/gbk.nut", lossy, ""), "U+FFFD")
	}

	must(t, w.StageScriptText("sqr/a.nut", "// item 10001\nlocal x = 2;\n", ""))
	d, err := w.Diff("sqr/a.nut")
	must(t, err)
	if len(d) != 1 || d[0].EOL != "" || d[0].Unified != "--- a/sqr/a.nut\n+++ b/sqr/a.nut\n@@ -1,2 +1,2 @@\n // item 10001\n-local x = 1;\n+local x = 2;\n" {
		t.Errorf("diff = %+v", d)
	}

	must(t, w.StageRaw("sqr/a.nut", []byte("// item 10001\nlocal x = 1;\n"), ""))
	d, err = w.Diff("sqr/a.nut")
	must(t, err)
	if d[0].EOL != "crlf -> lf" || d[0].Unified != "" || d[0].Note == "" {
		t.Errorf("eol diff = %+v", d[0])
	}
	wantErr(t, w.StageScriptText("sprite/image.bin", "text", ""), "binary asset")
}

func TestDetectTextEncoding(t *testing.T) {
	for _, c := range []struct {
		text string
		enc  pvf.Encoding
	}{
		{"// 이곳은 던파 소스에 없는 순수 스크립트로만 개발", pvf.EncodingKR},
		{"// 简体注释：修改技能的伤害倍率", pvf.EncodingCN},
		{"// 繁體註解：修改技能的傷害倍率", pvf.EncodingTW},
		{"// 繁體", pvf.EncodingTW},
		{"// 简体注释", pvf.EncodingUTF8},
	} {
		raw, err := pvf.EncodeTextStrict(c.text, c.enc)
		must(t, err)
		if got, clean := pvf.DetectTextEncoding(raw, pvf.EncodingTW); got != c.enc || !clean {
			t.Errorf("%q in %s detected as %s (clean %t)", c.text, c.enc, got, clean)
		}
	}
	if enc, clean := pvf.DetectTextEncoding([]byte("plain"), pvf.EncodingKR); enc != pvf.EncodingKR || !clean {
		t.Errorf("ascii: %s %t", enc, clean)
	}
	if _, clean := pvf.DetectTextEncoding([]byte("\xff\xff\xff"), pvf.EncodingTW); clean {
		t.Error("garbage must not be clean")
	}

	f := baseFixture()
	f.raw["sqr/damaged.nut"] = []byte("// \ufffd 简体\nx = 1;\n")
	w := openWS(t, t.TempDir(), f.build(t, "Script.pvf"), nil)
	must(t, w.StageScriptText("sqr/damaged.nut", "// \ufffd 简体\nx = 2;\n", ""))
	wantErr(t, w.StageScriptText("sqr/damaged.nut", "// \ufffd\ufffd 简体\nx = 2;\n", ""), "U+FFFD")
}

func TestStagePathRules(t *testing.T) {
	w := newWS(t)
	for _, p := range []string{"", "/", "a//b.txt", "../x.txt", "a/./b.txt", "a/b\n.txt", "stringtable.bin", "etc/简.txt"} {
		if err := w.StageRaw(p, []byte("x"), ""); err == nil {
			t.Errorf("path %q should be rejected", p)
		}
	}
	wantErr(t, w.StageDelete("nope.txt", ""), "does not exist")
	wantErr(t, w.StagePatchFields("nope.equ", []FieldPatch{{Section: "x"}}, ""), "does not exist")
	wantErr(t, w.StagePatchFields("sqr/a.nut", []FieldPatch{{Section: "x"}}, ""), "not a binary script")
	wantErr(t, w.StagePatchFields(swordPath, nil, ""), "at least one")
	if err := w.StageScriptText("etc/new.etc", "[broken", ""); err == nil {
		t.Error("syntax error should be rejected")
	}
	if !w.Status().Clean {
		t.Error("rejected edits must not stage anything")
	}
}

func TestCompileKeepsOriginalIndices(t *testing.T) {
	entries := [][]byte{[]byte("[a]"), []byte("dup"), []byte("dup"), {0xff, 0x41}, {0x80, 0x41}, []byte("line1\nline2"), []byte("[/b][c]")}
	raw := pvf.EncodeTokens([]pvf.Token{
		{Type: pvf.TokenSection, Value: 0},
		{Type: pvf.TokenString, Value: 2}, {Type: pvf.TokenString, Value: 1},
		{Type: pvf.TokenString, Value: 4}, {Type: pvf.TokenString, Value: 3},
		{Type: pvf.TokenString, Value: 5}, {Type: pvf.TokenSection, Value: 6},
		floatToken(7e6), floatToken(1.5),
	})
	raw = append(raw, 9, 9)
	path := filepath.Join(t.TempDir(), "Script.pvf")
	must(t, pvf.CreateSyntheticArchive(path, nil, 1, map[string][]byte{stringTablePath: rawStringTable(entries), "etc/x.etc": raw}))
	w := openWS(t, t.TempDir(), openArchive(t, path, pvf.EncodingTW), nil)

	src := text(t, w, "etc/x.etc")
	must(t, w.StageScriptText("etc/x.etc", src, ""))
	if !w.Status().Clean {
		got, _ := w.ReadFile("etc/x.etc")
		t.Fatalf("round trip changed the file:\n got %v\nwant %v", got, raw)
	}
	must(t, w.StageScriptText("etc/x.etc", strings.Replace(src, "1.5", "2.5", 1), ""))
	got, err := w.ReadFile("etc/x.etc")
	must(t, err)
	want := bytes.Replace(raw, encodeScript([]pvf.Token{floatToken(1.5)}, nil)[2:], encodeScript([]pvf.Token{floatToken(2.5)}, nil)[2:], 1)
	if !bytes.Equal(got, want) {
		t.Errorf("edit touched other tokens:\n got %v\nwant %v", got, want)
	}

	wantErr(t, w.StageScriptText("etc/x.etc", src+"`\ufffdA`", ""), "ambiguous")
	wantErr(t, w.StageScriptText("etc/y.etc", "#PVF_File\n[a]\n`\ufffdA`", ""), "U+FFFD")
}

func rawStringTable(entries [][]byte) []byte {
	n := len(entries)
	var head, data []byte
	put := func(v int) { head = append(head, byte(v), byte(v>>8), byte(v>>16), byte(v>>24)) }
	put(n)
	for _, e := range entries {
		put((n+1)*4 + len(data))
		data = append(data, e...)
	}
	put((n+1)*4 + len(data))
	return append(head, data...)
}

func TestStagePatchFields(t *testing.T) {
	w := newWS(t)
	orig := text(t, w, swordPath)
	patch := func(p ...FieldPatch) error { return w.StagePatchFields(swordPath, p, "") }

	must(t, patch(
		FieldPatch{Section: "[name]", Strings: []string{"無影劍"}},
		FieldPatch{Section: "minimum level", Ints: []int32{55}},
		FieldPatch{Section: "[usable job]", Strings: []string{"[swordman]", "[fighter]"}},
		FieldPatch{Section: "[icon]", Strings: []string{"item/new.img"}, Ints: []int32{3}},
		FieldPatch{Section: "[scale]", Floats: []float32{0.25}},
		FieldPatch{Section: "[probability]", Ints: []int32{20}},
		FieldPatch{Section: "[skill levelup]", Closed: true, Values: []PatchValue{StringValue("[swordman]"), IntValue(47), IntValue(2), FloatValue(1)}},
		FieldPatch{Section: "[possible kiri protect]"},
	))
	want := orig
	for _, r := range [][2]string{
		{"50\t", "55\t"}, {"`[swordman]`\r\n", "`[swordman]`\r\n`[fighter]`\r\n"}, {"`item/sword.img`\r\n12\t", "`item/new.img`\r\n3\t"},
		{"1.5\t2.0\t", "0.25\t"}, {"10\t", "20\t"},
	} {
		want = strings.Replace(want, r[0], r[1], 1)
	}
	want = strings.TrimSuffix(want, "\r\n") + "\r\n[skill levelup]\r\n`[swordman]`\r\n47\t2\t1.0\t\r\n[/skill levelup]\r\n\r\n[possible kiri protect]\r\n\r\n"
	if got := text(t, w, swordPath); got != want {
		t.Fatalf("patched text:\n%s\nwant:\n%s", got, want)
	}
	wantValid(t, w)

	must(t, patch(FieldPatch{Section: "[scale]", Delete: true}, FieldPatch{Section: "[absent]", Delete: true}))
	if got := text(t, w, swordPath); strings.Contains(got, "[scale]") || !strings.Contains(got, "item/new.img") {
		t.Errorf("after delete:\n%s", got)
	}

	stored, _ := w.ReadFile(swordPath)
	for _, c := range []struct {
		p    FieldPatch
		want string
	}{
		{FieldPatch{Section: "[pvp]", Ints: []int32{1}}, "nested section"},
		{FieldPatch{Section: "[/pvp]", Ints: []int32{1}}, "invalid section"},
		{FieldPatch{Section: ""}, "invalid section"},
		{FieldPatch{Section: "[a]b]"}, "invalid section"},
		{FieldPatch{Section: "[name]", Strings: []string{"a`b"}}, "backtick"},
		{FieldPatch{Section: "[name]", Occurrence: 2}, "occurrence 2"},
		{FieldPatch{Section: "[name]", Values: []PatchValue{{}}}, "exactly one"},
		{FieldPatch{Section: "[name]", Ints: []int32{1}, Values: []PatchValue{IntValue(1)}}, "not both"},
		{FieldPatch{Section: "[name]", Ints: []int32{1}, Delete: true}, "delete"},
	} {

		wantErr(t, patch(FieldPatch{Section: "[rarity]", Ints: []int32{0}}, c.p), c.want)
	}
	if now, _ := w.ReadFile(swordPath); !bytes.Equal(now, stored) {
		t.Error("failed patch changed the file")
	}
}

func TestPatchOccurrence(t *testing.T) {
	w := newWS(t)
	must(t, w.StageScriptText("etc/x.etc", "#PVF_File\n[layer]\n1\n[other]\n5\n[layer]\n2\n", ""))
	must(t, w.StagePatchFields("etc/x.etc", []FieldPatch{{Section: "layer", Occurrence: 2, Ints: []int32{9}, Closed: true}}, ""))
	if got := text(t, w, "etc/x.etc"); !strings.Contains(got, "[layer]\r\n1\t\r\n[other]\r\n5\t\r\n[layer]\r\n9\t\r\n[/layer]") {
		t.Errorf("text = %q", got)
	}
}

func TestFieldPatchTopLevelOnlyProtectsNestedBlocks(t *testing.T) {
	w := newWS(t)
	equPath := "equipment/weapon/pvp_only.equ"
	orig := "#PVF_File\r\n[name]\r\n`測試`\r\n[pvp]\r\n[attack speed]\r\n20\r\n[/pvp]\r\n[level linear ability]\r\n[physical attack]\r\n5\t28\r\n[/level linear ability]\r\n"
	must(t, w.StageScriptText(equPath, orig, ""))

	must(t, w.StagePatchFields(equPath, []FieldPatch{
		{Section: "[attack speed]", Ints: []int32{80}, TopLevelOnly: true},
		{Section: "[physical attack]", Ints: []int32{99}, TopLevelOnly: true},
	}, "add top-level stats"))

	got := text(t, w, equPath)
	if !strings.Contains(got, "[pvp]\r\n\r\n[attack speed]\r\n20\t\r\n[/pvp]") {
		t.Errorf("pvp [attack speed] was corrupted:\n%s", got)
	}
	if !strings.Contains(got, "[level linear ability]\r\n\r\n[physical attack]\r\n5\t28\t\r\n[/level linear ability]") {
		t.Errorf("[level linear ability] was corrupted:\n%s", got)
	}
	if !strings.Contains(got, "[/level linear ability]\r\n\r\n[attack speed]\r\n80\t\r\n[physical attack]\r\n99\t") {
		t.Errorf("expected top-level stats to be appended:\n%s", got)
	}

	// Deleting a missing top-level stat with TopLevelOnly must also leave nested blocks untouched.
	must(t, w.StagePatchFields(equPath, []FieldPatch{
		{Section: "[attack speed]", Delete: true, TopLevelOnly: true},
		{Section: "[attack speed]", Delete: true, TopLevelOnly: true},
	}, "delete top-level stat"))
	got = text(t, w, equPath)
	if !strings.Contains(got, "[pvp]\r\n\r\n[attack speed]\r\n20\t\r\n[/pvp]") {
		t.Errorf("pvp [attack speed] was deleted:\n%s", got)
	}
}

func TestStagePatchLst(t *testing.T) {
	f := baseFixture()
	f.raw["etc/text.lst"] = []byte("#PVF_File\r\n1\t`a.etc`\r\n2\t`b.etc`\r\n")
	w := openWS(t, t.TempDir(), f.build(t, "Script.pvf"), nil)

	must(t, w.StagePatchLst(equipmentLst, []pvf.LstPatchOp{
		{Action: "delete", Code: 10002},
		{Action: "set", Code: 10001, RelPath: "weapon/sword.equ"},
		{Action: "set", Code: 10010, RelPath: "equipment/weapon/axe.equ"},
	}, ""))
	want := []pvf.LstEntry{
		{Code: 10001, RelPath: "Weapon/Sword.equ", FullPath: swordPath},
		{Code: 10010, RelPath: "weapon/axe.equ", FullPath: axePath},
	}
	raw, err := w.ReadFile(equipmentLst)
	must(t, err)
	if got, _ := pvf.ParseLst(raw, equipmentLst, w.StringTable(), w.Encoding()); !reflect.DeepEqual(got, want) {
		t.Errorf("entries = %+v", got)
	}
	d, err := w.Diff(".lst")
	must(t, err)
	if want := []LstChange{{Code: 10002, Status: "removed", Old: "weapon/axe.equ"}, {Code: 10010, Status: "added", New: "weapon/axe.equ"}}; !reflect.DeepEqual(d[0].Codes, want) {
		t.Errorf("codes = %+v", d[0].Codes)
	}

	must(t, w.StagePatchLst("etc/text.lst", []pvf.LstPatchOp{{Action: "set", Code: 2, RelPath: "c.etc"}, {Action: "set", Code: 3, RelPath: "d.etc"}}, ""))
	if got, _ := w.ReadFile("etc/text.lst"); string(got) != "#PVF_File\r\n1\t`a.etc`\r\n2\t`c.etc`\r\n3\t`d.etc`\r\n" {
		t.Errorf("text lst = %q", got)
	}

	for _, c := range []struct {
		op   pvf.LstPatchOp
		want string
	}{
		{pvf.LstPatchOp{Action: "delete", Code: 5}, "not registered"},
		{pvf.LstPatchOp{Action: "set", Code: 5}, "requires rel_path"},
		{pvf.LstPatchOp{Action: "set", Code: 5, RelPath: "../x.equ"}, "invalid path"},
		{pvf.LstPatchOp{Action: "zap", Code: 5}, "unsupported"},
	} {
		wantErr(t, w.StagePatchLst(equipmentLst, []pvf.LstPatchOp{c.op}, ""), c.want)
	}
	wantErr(t, w.StagePatchLst("etc/none.lst", []pvf.LstPatchOp{{Action: "set", Code: 1, RelPath: "a"}}, ""), "does not exist")
}

func TestCreateItem(t *testing.T) {
	w := newWS(t)
	preview, err := w.CreateItem(CreateItemRequest{Registry: "equipment", Path: "equipment/weapon/new.equ", Name: "新劍", DryRun: true})
	must(t, err)
	if len(preview.Diffs) != 2 || preview.OpID != "" || preview.Code != 10004 || !w.Status().Clean || w.Status().StringsAdded != 0 {
		t.Fatalf("dry run = %+v, status %+v", preview, w.Status())
	}
	if !strings.Contains(preview.Diffs[0].Unified, "+`新劍`") {
		t.Errorf("dry run diff lacks pending string:\n%s", preview.Diffs[0].Unified)
	}

	res, err := w.CreateItem(CreateItemRequest{
		Registry: "equipment", StartCode: 10002, Path: "equipment/weapon/new.equ", ScriptText: axeText, Name: "新劍",
		Fields: []FieldPatch{{Section: "[rarity]", Ints: []int32{3}}}, Note: "create",
	})
	must(t, err)
	if res.Code != 10004 || res.RelPath != "weapon/new.equ" || res.LstPath != equipmentLst {
		t.Errorf("result = %+v", res)
	}
	op := lastOp(t, w)
	if len(w.History()) != 1 || op.ID != res.OpID || op.Kind != opCreateItem || len(op.Changes) != 2 || op.Note != "create" {
		t.Errorf("history = %+v", w.History())
	}
	wantStatus(t, w, "modified:"+equipmentLst+" added:equipment/weapon/new.equ")
	idx, err := w.Index()
	must(t, err)
	if items := idx.LookupByCode(10004, domain.CategoryEquipment); len(items) != 1 || items[0].Name != "新劍" || items[0].Rarity != 3 || items[0].MinLevel != 30 {
		t.Errorf("indexed item = %+v", items)
	}
	wantValid(t, w)

	wantErr(t, func() error {
		_, err := w.CreateItem(CreateItemRequest{LstPath: equipmentLst, Code: ptr(int32(10003)), Path: "equipment/weapon/n3.equ", SourcePath: swordPath})
		return err
	}(), "collides with")

	n := len(w.History())
	for _, c := range []struct {
		req  CreateItemRequest
		want string
	}{
		{CreateItemRequest{Registry: "equipment", Code: ptr(int32(10001)), Path: "equipment/a.equ", Name: "x"}, "already registered"},
		{CreateItemRequest{Registry: "equipment", Path: swordPath, Name: "x"}, "already exists"},
		{CreateItemRequest{Registry: "equipment", Path: "stackable/a.equ", Name: "x"}, "must be inside"},
		{CreateItemRequest{Registry: "nope", Path: "nope/a.equ", Name: "x"}, "unknown registry"},
		{CreateItemRequest{Registry: "equipment", Path: "equipment/a.equ"}, "is required"},
		{CreateItemRequest{Registry: "equipment", Name: "x"}, "path is required"},
		{CreateItemRequest{Registry: "equipment", Code: ptr(int32(-1)), Path: "equipment/a.equ", Name: "x"}, "invalid code"},
		{CreateItemRequest{Registry: "equipment", Path: "equipment/a.equ", ScriptText: axeText, Name: "剑"}, "cannot be encoded"},
		{CreateItemRequest{Path: "equipment/a.equ", Name: "x"}, "registry or lst_path"},
	} {
		_, err := w.CreateItem(c.req)
		wantErr(t, err, c.want)
	}
	if len(w.History()) != n {
		t.Error("failed creates were journaled")
	}
}

func TestCloneItem(t *testing.T) {
	f := baseFixture()
	f.texts["equipment/weapon/ref.equ"] = "#PVF_File\n[name]\n`甲`\n[ani]\n`motion/a.ani`\n"
	f.raw["equipment/weapon/motion/a.ani"] = []byte{0, 1}
	f.lst[equipmentLst] = append(f.lst[equipmentLst], pvf.LstEntry{Code: 10005, RelPath: "weapon/ref.equ"})
	w := openWS(t, t.TempDir(), f.build(t, "Script.pvf"), nil)

	res, err := w.CloneItem(CloneItemRequest{Registry: "equipment", SourceCode: ptr(int32(10001)), Name: "複製品",
		Fields: []FieldPatch{{Section: "[minimum level]", Ints: []int32{70}}}})
	must(t, err)
	if res.Code != 10004 || res.Path != "equipment/weapon/sword_10004.equ" || res.SourcePath != swordPath || len(res.Warnings) != 0 {
		t.Errorf("result = %+v", res)
	}
	want := strings.NewReplacer("無影劍", "複製品", "\n50\t", "\n70\t").Replace(text(t, w, swordPath))
	if got := text(t, w, res.Path); got != want {
		t.Errorf("clone text:\n%s\nwant:\n%s", got, want)
	}

	res, err = w.CloneItem(CloneItemRequest{SourcePath: "Equipment/Weapon/Ref.equ", NewCode: ptr(int32(20000)), NewPath: "equipment/other/x.equ"})
	must(t, err)
	if res.Code != 20000 || res.LstPath != equipmentLst || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "motion/a.ani") {
		t.Errorf("clone to another directory = %+v", res)
	}
	wantValid(t, w)

	for _, c := range []struct {
		req  CloneItemRequest
		want string
	}{
		{CloneItemRequest{Registry: "equipment"}, "is required"},
		{CloneItemRequest{Registry: "equipment", SourceCode: ptr(int32(1))}, "not registered"},
		{CloneItemRequest{SourcePath: "sqr/a.nut"}, "not registered"},
		{CloneItemRequest{SourcePath: swordPath, SourceCode: ptr(int32(1))}, "not both"},
		{CloneItemRequest{SourcePath: swordPath, NewCode: ptr(int32(10002))}, "already registered"},
	} {
		_, err := w.CloneItem(c.req)
		wantErr(t, err, c.want)
	}
}

func TestBatchEdit(t *testing.T) {
	w := newWS(t)
	req := BatchEditRequest{
		Query:   index.SearchQuery{Category: domain.CategoryEquipment},
		Patches: []FieldPatch{{Section: "[minimum level]", Ints: []int32{50}}, {Section: "[flag]", Strings: []string{"批次"}}},
		DryRun:  true,
	}
	dry, err := w.BatchEdit(req)
	must(t, err)
	if !w.Status().Clean || w.Status().StringsAdded != 0 || dry.Matched != 2 || dry.Total != 2 || len(dry.Diffs) != 2 || dry.OpID != "" {
		t.Fatalf("dry run = %+v", dry)
	}
	req.DryRun = false
	done, err := w.BatchEdit(req)
	must(t, err)
	if done.OpID == "" || !reflect.DeepEqual(done.Changed, dry.Changed) || len(done.Diffs) != 0 {
		t.Errorf("applied = %+v", done)
	}
	applied, err := w.Diff("")
	must(t, err)
	byPath := map[string]FileDiff{}
	for _, d := range dry.Diffs {
		byPath[d.Path] = d
	}
	for _, d := range applied {
		if !reflect.DeepEqual(d, byPath[d.Path]) {
			t.Errorf("dry run promised\n%+v\nbut got\n%+v", byPath[d.Path], d)
		}
	}
	if len(w.History()) != 1 {
		t.Error("a batch must be a single operation")
	}
	again, err := w.BatchEdit(req)
	must(t, err)
	if len(again.Changed) != 0 || len(again.Skipped) != 2 || again.OpID != "" {
		t.Errorf("repeated batch = %+v", again)
	}
	must(t, w.RollbackOp(done.OpID))
	wantStatus(t, w, "")

	res, err := w.BatchEdit(BatchEditRequest{
		Query: index.SearchQuery{Tag: "[usable job]", TagValue: "fighter"}, Paths: []string{"sqr/a.nut", "etc/none.txt"},
		Find: "1", Replace: "7",
	})
	must(t, err)
	if !reflect.DeepEqual(res.Changed, []string{"sqr/a.nut"}) || len(res.Skipped) != 2 || res.Matched != 3 {
		t.Errorf("text batch = %+v", res)
	}
	if got := text(t, w, "sqr/a.nut"); got != "// item 70007\r\nlocal x = 7;\r\n" {
		t.Errorf("nut = %q", got)
	}
	res, err = w.BatchEdit(BatchEditRequest{Paths: []string{swordPath}, Find: "[scale]\n1.5", Replace: "[scale]\n3.5"})
	must(t, err)
	if len(res.Changed) != 1 || !strings.Contains(text(t, w, swordPath), "3.5\t2.0") {
		t.Errorf("multi-line replace = %+v", res)
	}

	n := len(w.History())
	_, err = w.BatchEdit(BatchEditRequest{Find: "a", Replace: "b"})
	wantErr(t, err, "refusing")
	_, err = w.BatchEdit(BatchEditRequest{Query: index.SearchQuery{Query: "  "}, Find: "a"})
	wantErr(t, err, "refusing")
	_, err = w.BatchEdit(BatchEditRequest{Paths: []string{swordPath}})
	wantErr(t, err, "is required")
	_, err = w.BatchEdit(BatchEditRequest{Paths: []string{axePath, "sqr/a.nut"}, Patches: []FieldPatch{{Section: "x", Ints: []int32{1}}}})
	wantErr(t, err, "nothing was staged")
	if len(w.History()) != n {
		t.Error("failed batch was journaled")
	}
}

func TestBatchEditIsNotCappedBySearchPaging(t *testing.T) {
	f := baseFixture()
	const extra = 1200
	for i := range extra {
		f.texts[fmt.Sprintf("equipment/bulk/%04d.equ", i)] = "#PVF_File\n[rarity]\n1\n"
		f.lst[equipmentLst] = append(f.lst[equipmentLst], pvf.LstEntry{Code: int32(20000 + i), RelPath: fmt.Sprintf("bulk/%04d.equ", i)})
	}
	w := openWS(t, t.TempDir(), f.build(t, "Script.pvf"), nil)
	req := BatchEditRequest{Query: index.SearchQuery{PathPrefix: "equipment/bulk/"}, Patches: []FieldPatch{{Section: "rarity", Ints: []int32{2}}}, DryRun: true}
	res, err := w.BatchEdit(req)
	must(t, err)
	if len(res.Changed) != extra || res.Total != extra {
		t.Errorf("changed %d of %d", len(res.Changed), res.Total)
	}
	req.Query.Limit, req.Query.Offset = 700, 100
	res, err = w.BatchEdit(req)
	must(t, err)
	if len(res.Changed) != 700 || res.Total != extra || res.Changed[0] != "equipment/bulk/0100.equ" {
		t.Errorf("limited: changed %d of %d, first %s", len(res.Changed), res.Total, res.Changed[0])
	}
}

func TestRollback(t *testing.T) {
	base := baseFixture().build(t, "Script.pvf")
	dir := filepath.Join(t.TempDir(), "s1")
	w := openWS(t, dir, base, nil)
	create := func(name string) *CreateItemResult {
		t.Helper()
		r, err := w.CreateItem(CreateItemRequest{Registry: "equipment", Path: "equipment/weapon/" + name + ".equ", Name: name})
		must(t, err)
		return r
	}
	a, b := create("a"), create("b")

	must(t, w.RollbackOp(a.OpID))
	wantStatus(t, w, "modified:"+equipmentLst+" added:"+b.Path)
	d, err := w.Diff(equipmentLst)
	must(t, err)
	if len(d[0].Codes) != 1 || d[0].Codes[0].Code != b.Code {
		t.Errorf("codes = %+v", d[0].Codes)
	}
	wantValid(t, w)
	wantErr(t, w.RollbackOp(a.OpID), "already rolled back")

	must(t, w.RollbackOp(lastOp(t, w).ID))
	wantStatus(t, w, "modified:"+equipmentLst+" added:"+a.Path+" added:"+b.Path)
	if w.History()[0].RolledBack {
		t.Error("redone operation is still marked as rolled back")
	}
	must(t, w.RollbackOp(a.OpID))

	must(t, w.StagePatchFields(swordPath, []FieldPatch{{Section: "rarity", Ints: []int32{1}}}, ""))
	first := lastOp(t, w)
	must(t, w.StagePatchFields(swordPath, []FieldPatch{{Section: "rarity", Ints: []int32{2}}}, ""))
	second := lastOp(t, w)
	if err := w.RollbackOp(first.ID); !errors.Is(err, ErrRollbackConflict) || !strings.Contains(err.Error(), second.ID) {
		t.Fatalf("conflict = %v", err)
	}

	w = openWS(t, dir, base, nil)
	must(t, w.RollbackOp(second.ID))
	must(t, w.RollbackOp(first.ID))
	must(t, w.StagePatchFields(swordPath, []FieldPatch{{Section: "rarity", Ints: []int32{3}}}, ""))
	must(t, w.RollbackFile(swordPath))
	if err := w.RollbackFile(swordPath); !errors.Is(err, ErrNotStaged) {
		t.Errorf("second rollback: %v", err)
	}
	if got, _ := w.ReadFile(swordPath); !bytes.Equal(got, mustRead(t, base, swordPath)) {
		t.Error("file rollback did not restore base content")
	}
	must(t, w.RollbackOp(b.OpID))
	wantStatus(t, w, "")
	wantErr(t, w.RollbackOp("op-999999"), "not found")

	create("c")
	must(t, w.RollbackAll())
	s := w.Status()
	if !s.Clean || s.StringsAdded != 0 || s.Operations != 0 || w.StringTable().Count() != base.StringTable().Count() {
		t.Errorf("after RollbackAll: %+v", s)
	}
	wantErr(t, w.RollbackOp(lastOp(t, w).ID), "cannot be rolled back")
	wantErr(t, w.RollbackOp(a.OpID), "already rolled back")
	create("d")
	w = openWS(t, dir, base, nil)
	wantStatus(t, w, "modified:"+equipmentLst+" added:equipment/weapon/d.equ")
	wantValid(t, w)
}

func mustRead(t *testing.T, a interface{ ReadFile(string) ([]byte, error) }, p string) []byte {
	t.Helper()
	b, err := a.ReadFile(p)
	must(t, err)
	return b
}

func TestDiffStructure(t *testing.T) {
	w := newWS(t)
	must(t, w.StageScriptText(swordPath, strings.NewReplacer("50\t\r\n", "60\t\r\n", "[scale]", "[new]\r\n1\r\n[scale]").Replace(text(t, w, swordPath)), ""))
	must(t, w.StageDelete(axePath, ""))
	must(t, w.StageRaw("sprite/image.bin", []byte{9, 0, 9}, ""))
	must(t, w.StageScriptText("sqr/new.nut", "a\nb", ""))
	diffs, err := w.Diff("")
	must(t, err)
	got := map[string]FileDiff{}
	for _, d := range diffs {
		got[d.Path] = d
	}
	if want := []SectionChange{{"[minimum level]", "modified", "50", "60"}, {"[new]", "added", "", "1"}}; !reflect.DeepEqual(got[swordPath].Sections, want) {
		t.Errorf("sections = %+v", got[swordPath].Sections)
	}
	if u := got[swordPath].Unified; strings.Count(u, "@@ -") != 2 || !strings.Contains(u, "\n-50\t\n+60\t\n") || strings.Contains(u, "\r") {
		t.Errorf("unified:\n%s", u)
	}
	if d := got[axePath]; d.Status != "deleted" || !strings.Contains(d.Unified, "+++ /dev/null\n@@ -1,") || !strings.Contains(d.Unified, " +0,0 @@") {
		t.Errorf("deleted diff = %+v", d)
	}
	if d := got["sprite/image.bin"]; d.Note != "binary content" || d.Unified != "" {
		t.Errorf("binary diff = %+v", d)
	}
	if u := got["sqr/new.nut"].Unified; u != "--- /dev/null\n+++ b/sqr/new.nut\n@@ -0,0 +1,2 @@\n+a\n+b\n\\ No newline at end of file\n" {
		t.Errorf("added diff = %q", u)
	}
	for filter, n := range map[string]int{"weapon": 2, "sqr/*.nut": 1, "*.nut": 0, "zzz": 0} {
		if d, err := w.Diff(filter); err != nil || len(d) != n {
			t.Errorf("filter %q: %d diffs, %v", filter, len(d), err)
		}
	}
}

func TestDiffLines(t *testing.T) {
	split := func(s string) []string { return strings.Split(s, "") }
	cases := [][2]string{{"", ""}, {"abc", "abc"}, {"abcabba", "cbabac"}, {"abc", "xyz"}, {"a", ""}, {"", "b"}, {"aXbXc", "abc"},
		{"xaxbxcx", "abc"}, {"aaaa", "aa"}, {"kitten", "sitting"}, {"abcdef", "defabc"}}
	for _, c := range cases {
		a, b := split(c[0]), split(c[1])
		if c[0] == "" {
			a = nil
		}
		if c[1] == "" {
			b = nil
		}
		var oldGot, newGot []string
		for _, e := range diffLines(a, b) {
			if e.op != '+' {
				oldGot = append(oldGot, a[e.a])
			}
			if e.op != '-' {
				newGot = append(newGot, b[e.b])
			}
			if e.op == ' ' && a[e.a] != b[e.b] {
				t.Errorf("%q: context mismatch", c)
			}
		}
		if strings.Join(oldGot, "") != c[0] || strings.Join(newGot, "") != c[1] {
			t.Errorf("%q replays to %q / %q", c, oldGot, newGot)
		}
	}
	changes := 0
	for _, e := range diffLines(split("abcabba"), split("cbabac")) {
		if e.op != ' ' {
			changes++
		}
	}
	if changes != 5 {
		t.Errorf("edit distance = %d, want 5", changes)
	}

	var a, b []string
	for i := range maxEditDistance {
		a, b = append(a, fmt.Sprint("a", i)), append(b, fmt.Sprint("b", i))
	}
	if n := len(diffLines(a, b)); n != 2*maxEditDistance {
		t.Errorf("fallback produced %d edits", n)
	}
}

func TestValidate(t *testing.T) {
	f := baseFixture()

	f.texts["equipment/weapon/bad.equ"] = "#PVF_File\n[name]\n`壞`\n[/orphan]\n[usable job]\n`[mage]`\n"
	f.lst[equipmentLst] = append(f.lst[equipmentLst],
		pvf.LstEntry{Code: 10002, RelPath: "weapon/axe.equ"}, pvf.LstEntry{Code: 10009, RelPath: "weapon/lost.equ"})
	base := f.build(t, "Script.pvf")
	fresh := func() *Workspace { return openWS(t, filepath.Join(t.TempDir(), "s"), base, nil) }
	stage := func(p, text string) ValidationReport {
		t.Helper()
		w := fresh()
		must(t, w.StageScriptText(p, text, ""))
		return w.Validate()
	}

	w := fresh()
	must(t, w.StagePatchFields("equipment/weapon/bad.equ", []FieldPatch{{Section: "name", Strings: []string{"好"}}}, ""))
	_, err := w.CloneItem(CloneItemRequest{SourcePath: swordPath})
	must(t, err)
	_, err = w.CreateItem(CreateItemRequest{Registry: "equipment", Path: "equipment/weapon/badcopy.equ", SourcePath: "equipment/weapon/bad.equ"})
	must(t, err)
	r := w.Validate()
	if !r.OK || !hasIssue(r, SeverityWarning, IssuePreExisting, "bad.equ") || !hasIssue(r, SeverityWarning, IssuePreExisting, "badcopy.equ") ||
		!hasIssue(r, SeverityWarning, IssuePreExisting, equipmentLst) {
		t.Errorf("inherited defects = %+v", r)
	}

	stageRawScript := func(p, txt string) ValidationReport {
		t.Helper()
		w := fresh()
		raw, errs := pvf.Compile(txt, w.StringTable(), false)
		if len(errs) > 0 {
			t.Fatalf("compile %s: %v", p, errs)
		}
		must(t, w.StageRaw(p, raw, ""))
		return w.Validate()
	}

	sword := text(t, w, swordPath)
	wantErr(t, fresh().StageScriptText(swordPath, strings.Replace(sword, "[/usable job]", "", 1), ""), "[usable job] is not closed")
	if r := stageRawScript(swordPath, strings.Replace(sword, "[/usable job]", "", 1)); !hasIssue(r, SeverityError, IssueSyntax, "[usable job] is not closed") {
		t.Errorf("removed closing tag: %+v", r)
	}
	wantErr(t, fresh().StageScriptText(swordPath, strings.Replace(sword, "[pvp]", "", 1), ""), "[/pvp] has no matching")
	if r := stageRawScript(swordPath, strings.Replace(sword, "[pvp]", "", 1)); !hasIssue(r, SeverityError, IssueSyntax, "[/pvp] has no matching") {
		t.Errorf("removed opening tag: %+v", r)
	}

	wantErr(t, fresh().StageScriptText("equipment/n.equ", "[name]\n`x`\n[pvp]\n1\n", ""), "[pvp] is not closed")
	if r := stageRawScript("equipment/n.equ", "[name]\n`x`\n[pvp]\n1\n"); r.Errors != 1 || !hasIssue(r, SeverityError, IssueSyntax, "[pvp] is not closed") {
		t.Errorf("unclosed tag in new file: %+v", r)
	}
	_ = stage

	w = fresh()
	must(t, w.StageRaw("etc/oob.etc", pvf.EncodeTokens([]pvf.Token{{Type: pvf.TokenString, Value: 99999}}), ""))
	must(t, w.StageRaw("etc/type.etc", pvf.EncodeTokens([]pvf.Token{{Type: 42, Value: 1}, {Type: pvf.TokenStringLinkIndex}}), ""))
	must(t, w.StageRaw("sqr/utf8.nut", []byte("// 简体 UTF-8"), ""))
	must(t, w.StageRaw("sqr/junk.nut", []byte("// \xff\xff\xff"), ""))
	r = w.Validate()
	for _, want := range [][2]string{{IssueStringIndex, "99999"}, {IssueSyntax, "unknown type 42"}, {IssueSyntax, "without its key"},
		{IssueEncoding, "encoded as utf8"}, {IssueEncoding, "junk.nut"}} {
		if !hasIssue(r, SeverityError, want[0], want[1]) {
			t.Errorf("missing %v in %+v", want, r.Issues)
		}
	}

	w = fresh()
	wantErr(t, w.StagePatchLst(equipmentLst, []pvf.LstPatchOp{{Action: "set", Code: 10003, RelPath: "weapon/axe.equ"}}, ""), "collides with")
	must(t, w.StagePatchLst(equipmentLst, []pvf.LstPatchOp{{Action: "set", Code: 7, RelPath: "nope.equ"}}, ""))
	must(t, w.StageDelete(potion, ""))
	r = w.Validate()
	if r.Errors != 2 || !hasIssue(r, SeverityError, IssueLstMissing, `code 7 points to "equipment/nope.equ"`) ||
		!hasIssue(r, SeverityError, IssueLstMissing, "deleted file") {
		t.Errorf("lst issues = %+v", r)
	}

	w = fresh()
	raw := mustRead(t, w, stackableLst)
	must(t, w.StageRaw(stackableLst, append(raw, raw[2:]...), ""))
	if r := w.Validate(); r.Errors != 1 || !hasIssue(r, SeverityError, IssueLstDuplicate, "10003") {
		t.Errorf("duplicate code = %+v", r)
	}
}

func TestRepack(t *testing.T) {
	base := baseFixture().build(t, "Script.pvf")
	dir := filepath.Join(t.TempDir(), "s1")
	w := openWS(t, dir, base, nil)
	res, err := w.CloneItem(CloneItemRequest{Registry: "equipment", SourceCode: ptr(int32(10001)), Name: "成品"})
	must(t, err)
	must(t, w.StageDelete("sprite/image.bin", ""))
	outDir := t.TempDir()
	out := filepath.Join(outDir, "子目录", "New.pvf")

	rep, err := w.Repack(out, RepackOptions{})
	must(t, err)
	if rep.FileCount != base.FileCount() || rep.Applied != 3 || rep.StringsAdded == 0 || rep.BackupPath != "" {
		t.Errorf("result = %+v", rep)
	}
	arc := openArchive(t, out, pvf.EncodingAuto)
	idx, err := index.Build(arc, index.BuildOptions{})
	must(t, err)
	if items := idx.LookupByCode(res.Code, ""); len(items) != 1 || items[0].Name != "成品" || items[0].Path != res.Path {
		t.Errorf("repacked item = %+v", items)
	}
	if arc.Has("sprite/image.bin") || !bytes.Equal(mustRead(t, arc, swordPath), mustRead(t, base, swordPath)) {
		t.Error("repacked archive content is wrong")
	}
	if diff := index.CompareArchives(w, arc, "", 0); len(diff.Entries) != 0 {
		t.Errorf("overlay and repacked archive differ: %+v", diff)
	}

	_, err = w.Repack(out, RepackOptions{})
	wantErr(t, err, "already exists")
	_, err = w.Repack(base.FilePath(), RepackOptions{AllowOverwrite: true})
	wantErr(t, err, "is the source PVF")
	link := filepath.Join(outDir, "link.pvf")
	if os.Symlink(base.FilePath(), link) == nil {
		_, err = w.Repack(link, RepackOptions{AllowOverwrite: true})
		wantErr(t, err, "is the source PVF")
	}
	withRef := openWS(t, t.TempDir(), base, arc)
	_, err = withRef.Repack(out, RepackOptions{AllowOverwrite: true, ReplaceOriginal: true})
	wantErr(t, err, "reference PVF")
	_, err = w.Repack(" ", RepackOptions{})
	wantErr(t, err, "is required")

	bad := openWS(t, t.TempDir(), base, nil)
	must(t, bad.StageDelete(axePath, ""))
	badOut := filepath.Join(outDir, "bad.pvf")
	rep, err = bad.Repack(badOut, RepackOptions{})
	if !errors.Is(err, ErrValidation) || rep == nil || rep.Validation.OK {
		t.Fatalf("invalid repack: %+v %v", rep, err)
	}
	if _, err := os.Stat(badOut); !errors.Is(err, os.ErrNotExist) {
		t.Error("rejected repack wrote a file")
	}
	_, err = bad.Repack(badOut, RepackOptions{Force: true})
	must(t, err)
	must(t, os.WriteFile(badOut, []byte("previous"), 0o644))
	rep, err = bad.Repack(badOut, RepackOptions{Force: true, AllowOverwrite: true, CreateBackup: true})
	must(t, err)
	if b, _ := os.ReadFile(rep.BackupPath); string(b) != "previous" {
		t.Errorf("backup = %q", b)
	}

	original, err := os.ReadFile(base.FilePath())
	must(t, err)
	rep, err = w.Repack(base.FilePath(), RepackOptions{ReplaceOriginal: true})
	must(t, err)
	if b, _ := os.ReadFile(rep.BackupPath); !rep.ReplacedOriginal || !bytes.Equal(b, original) {
		t.Error("original was not backed up")
	}
	if !w.Status().Clean || !strings.Contains(text(t, w, res.Path), "成品") {
		t.Error("workspace does not continue on the new archive")
	}
	must(t, w.StagePatchFields(res.Path, []FieldPatch{{Section: "rarity", Ints: []int32{1}}}, ""))
	wantErr(t, w.RollbackOp(res.OpID), "already rolled back")
	wantValid(t, w)
	w2 := openWS(t, dir, openArchive(t, rep.OutputPath, pvf.EncodingTW), nil)
	wantStatus(t, w2, "modified:"+res.Path)
	leftovers, _ := filepath.Glob(filepath.Join(outDir, "*", ".pvfforge-*"))
	more, _ := filepath.Glob(filepath.Join(filepath.Dir(base.FilePath()), ".pvfforge-*"))
	if len(leftovers)+len(more) > 0 {
		t.Errorf("temporary files left behind: %v %v", leftovers, more)
	}
}

func TestRepackFailureRemovesTemp(t *testing.T) {
	const nut = "sqr/a.nut"
	stage := func(t *testing.T, w *Workspace, p string, action Action, data string) {
		t.Helper()
		must(t, os.MkdirAll(filepath.Join(w.dir, blobsDir), 0o755))
		hash, err := w.writeBlob([]byte(data))
		must(t, err)
		w.files[p] = &StagedFile{Path: p, Action: action, BlobHash: hash}
	}
	for _, tc := range []struct {
		name, want string
		breakIt    func(t *testing.T, w *Workspace)
	}{
		{"write", "pvf archive is closed", func(t *testing.T, w *Workspace) {
			stage(t, w, nut, ActionModify, "x")
			must(t, w.base.Close())
		}},
		{"reopen", "parse stringtable.bin", func(t *testing.T, w *Workspace) {
			stage(t, w, stringTablePath, ActionModify, "\xff\xff\xff\x7f")
		}},
		{"file count", "files, expected", func(t *testing.T, w *Workspace) {
			stage(t, w, nut, ActionAdd, "x")
		}},
		{"content", "does not match the staged content", func(t *testing.T, w *Workspace) {
			// Both keys name the same file, so only the later one is written.
			stage(t, w, "SQR/a.nut", ActionModify, "x")
			stage(t, w, nut, ActionModify, "y")
		}},
		{"string count", "string table has", func(t *testing.T, w *Workspace) {
			stage(t, w, stringTablePath, ActionModify, string(mustRead(t, w.base, stringTablePath)))
			_, err := w.st.Intern("extra")
			must(t, err)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWS(t)
			src := w.base.FilePath()
			original, err := os.ReadFile(src)
			must(t, err)
			tc.breakIt(t, w)

			_, err = w.Repack(src, RepackOptions{Force: true, ReplaceOriginal: true})
			wantErr(t, err, tc.want)
			entries, err := os.ReadDir(filepath.Dir(src))
			must(t, err)
			for _, e := range entries {
				if e.Name() != filepath.Base(src) {
					t.Errorf("failed repack left %q behind", e.Name())
				}
			}
			if b, err := os.ReadFile(src); err != nil || !bytes.Equal(b, original) {
				t.Errorf("failed repack changed the original PVF (read error: %v)", err)
			}
		})
	}
}

func TestPortFromRef(t *testing.T) {
	ref := fixture{
		enc: pvf.EncodingUTF8,
		texts: map[string]string{
			"equipment/weapon/boss.equ": "#PVF_File\n[name]\n<0::boss_name`x`>\n[usable job]\n`[all]`\n[/usable job]\n[obj]\n`passiveobject/fx.obj`\n[old]\n`" +
				swordPath + "`\n[ani]\n`missing/z.ani`\n[icon]\n`item/boss.img` 1\n",
			"passiveobject/fx.obj": "#PVF_File\n[name]\n`特效`\n[script]\n`sqr/fx.nut`\n",
			swordPath:              strings.Replace(swordText, "500", "999", 1),
			"n_string.lst":         "#PVF_File\n0 `str/equipment.str`\n",
		},
		raw: map[string][]byte{"sqr/fx.nut": []byte("// 繁體\n"), "str/equipment.str": []byte("boss_name>魔王劍\r\n")},
		lst: map[string][]pvf.LstEntry{
			equipmentLst:                      {{Code: 1, RelPath: "weapon/sword.equ"}, {Code: 10002, RelPath: "weapon/boss.equ"}},
			"passiveobject/passiveobject.lst": {{Code: 77, RelPath: "fx.obj"}},
		},
	}.build(t, "Ref.pvf")
	f := baseFixture()
	f.texts["passiveobject/other.obj"] = "#PVF_File\n[name]\n`其他`\n"
	f.lst["passiveobject/passiveobject.lst"] = []pvf.LstEntry{{Code: 5, RelPath: "other.obj"}}
	base := f.build(t, "Script.pvf")
	w := openWS(t, t.TempDir(), base, ref)
	const boss = "equipment/weapon/boss.equ"

	if _, err := openWS(t, t.TempDir(), base, nil).PortFromRef(boss, nil, true); !errors.Is(err, ErrNoReference) {
		t.Errorf("no reference: %v", err)
	}
	_, err := w.PortFromRef("equipment/none.equ", nil, true)
	wantErr(t, err, "not found")
	_, err = w.PortFromRef(boss, ptr(int32(10001)), true)
	wantErr(t, err, "already registered")

	dry, err := w.PortFromRef(boss, nil, true)
	must(t, err)
	if !w.Status().Clean || w.Status().StringsAdded != 0 || len(dry.Diffs) != 5 {
		t.Fatalf("dry run = %+v", dry)
	}
	res, err := w.PortFromRef(boss, nil, false)
	must(t, err)

	if res.RefCode != 10002 || res.Code != 10004 || !res.CodeRemapped || res.LstPath != equipmentLst {
		t.Errorf("registration = %+v", res)
	}
	if !reflect.DeepEqual(res.Copied, []string{boss, "passiveobject/fx.obj", "sqr/fx.nut"}) ||
		!reflect.DeepEqual(res.Existing, []string{swordPath}) || !reflect.DeepEqual(res.Missing, []string{"missing/z.ani"}) ||
		!reflect.DeepEqual(res.ClientImages, []string{"item/boss.img", "item/sword.img"}) {
		t.Errorf("files = %+v", res)
	}
	if !strings.Contains(strings.Join(res.Warnings, "\n"), "different content") {
		t.Errorf("warnings = %q", res.Warnings)
	}

	if got := text(t, w, boss); !strings.Contains(got, "[name]\r\n`魔王劍`") || !strings.Contains(got, "`[all]`\r\n\r\n[/usable job]") {
		t.Errorf("ported script:\n%s", got)
	}
	big5, _ := pvf.EncodeTextStrict("// 繁體\n", pvf.EncodingTW)
	if got := mustRead(t, w, "sqr/fx.nut"); !bytes.Equal(got, big5) {
		t.Errorf("ported nut = %q", got)
	}
	if got := text(t, w, swordPath); !strings.Contains(got, "500\t520") {
		t.Error("existing dependency was overwritten")
	}
	idx, err := w.Index()
	must(t, err)
	if it, ok := idx.LookupByPath("passiveobject/fx.obj"); !ok || it.Code != 77 {
		t.Errorf("dependency registration = %+v", it)
	}
	wantValid(t, w)
	if len(w.History()) != 1 {
		t.Error("a port must be a single operation")
	}

	out := filepath.Join(t.TempDir(), "out.pvf")
	_, err = w.Repack(out, RepackOptions{})
	must(t, err)
	arc := openArchive(t, out, pvf.EncodingTW)
	if s, _ := pvf.Decompile(mustRead(t, arc, boss), arc.StringTable(), arc.StringView()); !strings.Contains(s, "`魔王劍`") {
		t.Errorf("repacked port:\n%s", s)
	}

	must(t, w.RollbackOp(res.OpID))
	wantStatus(t, w, "")
	res, err = w.PortFromRef(boss, ptr(int32(30000)), false)
	must(t, err)
	if res.Code != 30000 || !res.CodeRemapped {
		t.Errorf("explicit code = %+v", res)
	}

	res, err = w.PortFromRef(swordPath, nil, false)
	must(t, err)
	if res.Code != 10001 || !strings.Contains(text(t, w, swordPath), "999\t520") {
		t.Errorf("port over existing = %+v", res)
	}
}

func TestPortRejectsUnrepresentableText(t *testing.T) {
	ref := fixture{enc: pvf.EncodingUTF8, texts: map[string]string{"etc/cn.etc": "#PVF_File\n[name]\n`简体剑`\n"}}.build(t, "Ref.pvf")
	w := openWS(t, t.TempDir(), baseFixture().build(t, "Script.pvf"), ref)
	_, err := w.PortFromRef("etc/cn.etc", nil, false)
	wantErr(t, err, "cannot be encoded as tw")
	if !w.Status().Clean {
		t.Error("failed port staged something")
	}
}

func TestStringViewFollowsStagedStr(t *testing.T) {
	f := baseFixture()
	f.texts["n_string.lst"] = "#PVF_File\n0 `str/a.str`\n"
	f.raw["str/a.str"] = []byte("k>one\r\n")
	f.texts["etc/s.etc"] = "#PVF_File\n[name]\n<0::k`one`>\n"
	base := f.build(t, "Script.pvf")
	dir := t.TempDir()
	w := openWS(t, dir, base, nil)
	must(t, w.StageScriptText("str/a.str", "k>two\r\n", ""))
	for _, w := range []*Workspace{w, openWS(t, dir, base, nil)} {
		if got := text(t, w, "etc/s.etc"); !strings.Contains(got, "<0::k`two`>") {
			t.Errorf("staged .str is not reflected:\n%s", got)
		}
	}
	must(t, w.RollbackFile("str/a.str"))
	if got := text(t, w, "etc/s.etc"); !strings.Contains(got, "<0::k`one`>") {
		t.Errorf("rollback is not reflected:\n%s", got)
	}

	res, err := w.BatchEdit(BatchEditRequest{Paths: []string{"etc/s.etc"}, Find: "one", Replace: "zzz"})
	must(t, err)
	if len(res.Skipped) != 1 || !strings.Contains(res.Skipped[0].Reason, ".str") {
		t.Errorf("result = %+v", res)
	}
	must(t, w.StageScriptText("etc/s.etc", "#PVF_File\n[name]\n<0::nokey``>\n", ""))
	if r := w.Validate(); !r.OK || !hasIssue(r, SeverityWarning, IssueStringMissing, "nokey") {
		t.Errorf("missing key = %+v", r)
	}
}

func TestConcurrentReadsDuringEdits(t *testing.T) {
	w := newWS(t)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 30 {
			_, _ = w.Index()
			_ = w.Entries()
			_ = w.Status()
			_ = w.Validate()
			_, _ = w.Diff("")
		}
	}()
	for i := range 30 {
		must(t, w.StagePatchFields(swordPath, []FieldPatch{{Section: "rarity", Ints: []int32{int32(i % 5)}}, {Section: "s", Strings: []string{fmt.Sprint(i)}}}, ""))
	}
	<-done
}

func TestRealPVFWorkspace(t *testing.T) {
	pvfPath := os.Getenv("PVFFORGE_TEST_PVF")
	if pvfPath == "" {
		t.Skip("PVFFORGE_TEST_PVF not set")
	}
	before, err := os.Stat(pvfPath)
	must(t, err)
	base := openArchive(t, pvfPath, pvf.EncodingAuto)
	dir := filepath.Join(t.TempDir(), "s1")
	w := openWS(t, dir, base, nil)

	tx := w.begin()
	checked := 0
	entries := base.Entries()
	for i := 0; i < len(entries); i += 7 {
		raw, err := base.ReadEntry(entries[i])
		must(t, err)
		if !pvf.IsBinaryScript(raw) {
			continue
		}
		src, err := pvf.Decompile(raw, base.StringTable(), base.StringView())
		must(t, err)
		again, err := tx.compileText(entries[i].Path, src, raw)
		must(t, err)
		if !bytes.Equal(again, raw) {
			t.Fatalf("%s changes when recompiled unedited", entries[i].Path)
		}
		checked++
	}
	t.Logf("%d scripts recompile byte for byte", checked)

	idx, err := w.Index()
	must(t, err)
	src := idx.Search(index.SearchQuery{Query: "羊毛背心", Category: domain.CategoryEquipment}).Items[0]
	clone, err := w.CloneItem(CloneItemRequest{Registry: "equipment", SourceCode: &src.Code, Name: "測試背心",
		Fields: []FieldPatch{{Section: "[minimum level]", Ints: []int32{33}}}})
	must(t, err)
	t.Logf("cloned %d %s -> %d %s", src.Code, src.Path, clone.Code, clone.Path)

	batch := BatchEditRequest{Query: index.SearchQuery{Registry: "equipment", Query: "羊毛"}, Patches: []FieldPatch{{Section: "[weight]", Ints: []int32{1}}}, DryRun: true}
	dry, err := w.BatchEdit(batch)
	must(t, err)
	batch.DryRun = false
	applied, err := w.BatchEdit(batch)
	must(t, err)
	if len(applied.Changed) == 0 || !reflect.DeepEqual(applied.Changed, dry.Changed) || len(dry.Diffs) != len(dry.Changed) {
		t.Fatalf("batch: %d dry, %d applied", len(dry.Changed), len(applied.Changed))
	}

	w = openWS(t, dir, base, nil)
	report := w.Validate()
	if !report.OK {
		t.Fatalf("validation: %+v", report)
	}
	diffs, err := w.Diff(equipmentLst)
	must(t, err)
	if len(diffs) != 1 || len(diffs[0].Codes) != 1 || strings.Count(diffs[0].Unified, "\n+") != 2 {
		t.Fatalf("registry diff: %+v", diffs)
	}
	t.Logf("%d files staged, %d warnings\n%s", report.Checked, report.Warnings, diffs[0].Unified)

	out := filepath.Join(t.TempDir(), "Script_new.pvf")
	res, err := w.Repack(out, RepackOptions{})
	must(t, err)
	if res.FileCount != base.FileCount()+1 {
		t.Errorf("file count = %d, base %d", res.FileCount, base.FileCount())
	}
	arc := openArchive(t, out, pvf.EncodingAuto)
	if diff := index.CompareArchives(base, arc, "", 1<<30); diff.AddedInRef != 1 || diff.OnlyInPrimary != 0 || diff.Modified != len(w.Status().Files) {

		t.Errorf("archive diff: added=%d removed=%d modified=%d staged=%d", diff.AddedInRef, diff.OnlyInPrimary, diff.Modified, len(w.Status().Files))
	}
	newIdx, err := index.Build(arc, index.BuildOptions{})
	must(t, err)
	if items := newIdx.LookupByCode(clone.Code, domain.CategoryEquipment); len(items) != 1 || items[0].Name != "測試背心" || items[0].MinLevel != 33 {
		t.Errorf("repacked clone = %+v", items)
	}

	w2 := openWS(t, filepath.Join(t.TempDir(), "s2"), base, arc)
	port, err := w2.PortFromRef(clone.Path, nil, false)
	must(t, err)
	if port.Code != clone.Code || !strings.Contains(text(t, w2, clone.Path), "測試背心") {
		t.Errorf("port = %+v", port)
	}
	if r := w2.Validate(); !r.OK {
		t.Errorf("port validation: %+v", r)
	}
	must(t, w.RollbackAll())
	if !w.Status().Clean {
		t.Error("rollback left changes")
	}
	after, err := os.Stat(pvfPath)
	must(t, err)
	if after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		t.Error("the source PVF was touched")
	}
}
