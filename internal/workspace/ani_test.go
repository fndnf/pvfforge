package workspace

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
)

const (
	aniText = "#PVF_File\r\n\r\n[LOOP]\r\n\t1\r\n[FRAME MAX]\r\n\t1\r\n\r\n[FRAME000]\r\n\t[IMAGE]\r\n\t\t`Map/a.img`\t2\r\n" +
		"\t[IMAGE POS]\r\n\t\t-10\t-20\r\n\t[DELAY]\r\n\t\t80\r\n"
	aniUnknownTag = aniText + "\t[GLOW]\r\n\t\t1\r\n"

	newANI    = "map/town/new.ani"
	binANI    = "map/town/binary.ani"
	lossyANI  = "map/town/lossy.ani"
	scriptANI = "map/town/script.ani"
	brokenANI = "map/town/broken.ani"
)

func aniFixture(t *testing.T) fixture {
	t.Helper()
	bin, errs := domain.CompileANI(aniText, pvf.EncodingTW)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	f := baseFixture()
	f.texts[scriptANI] = aniText
	f.raw[binANI] = bin
	f.raw[lossyANI] = append(bytes.Clone(bin), 7)
	f.raw[brokenANI] = bin[:len(bin)-2]
	return f
}

func aniWS(t *testing.T) *Workspace {
	t.Helper()
	return openWS(t, filepath.Join(t.TempDir(), "s"), aniFixture(t).build(t, "Script.pvf"), nil)
}

func wantANI(t *testing.T, w *Workspace, p, format string) {
	t.Helper()
	raw := mustRead(t, w, p)
	got := "other"
	if domain.IsBinaryANI(raw) {
		got = "binary"
	} else if pvf.IsBinaryScript(raw) {
		got = "script"
	}
	if got != format {
		t.Fatalf("%s is stored as %s, want %s", p, got, format)
	}
}

func compiledANI(t *testing.T, w *Workspace) []byte {
	t.Helper()
	raw, errs := pvf.Compile(aniText, w.StringTable(), false)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return raw
}

func TestStageNewANI(t *testing.T) {
	w := aniWS(t)
	must(t, w.StageScriptText(newANI, aniText, ""))
	if !bytes.Equal(mustRead(t, w, newANI), mustRead(t, w, binANI)) {
		t.Error("the new animation differs from the original with the same text")
	}
	// Without the header, and in a batch.
	must(t, w.StageScriptTextBatchGuarded([]TextFile{
		{Path: "map/town/a.ani", Text: strings.TrimPrefix(aniText, "#PVF_File\r\n")},
		{Path: "map/town/b.ani", Text: aniText},
		{Path: "map/town/b.ani.als", Text: "#PVF_File\r\n[use animation]\r\n`a.ani`\r\n"},
	}, "", GuardOptions{Strict: true}))
	wantANI(t, w, "map/town/a.ani", "binary")
	wantANI(t, w, "map/town/b.ani", "binary")
	wantANI(t, w, "map/town/b.ani.als", "script")
	wantValid(t, w)

	before := len(w.Status().Files)
	for name, text := range map[string]string{
		"[GLOW]": aniUnknownTag, "needs 1 value(s), got 0": strings.Replace(aniText, "80", "", 1), "[FRAME MAX]": "",
	} {
		err := w.StageScriptText("map/town/bad.ani", text, "")
		wantErr(t, err, name)
		var se *ScriptError
		if !errors.As(err, &se) || len(se.Errors) == 0 {
			t.Errorf("%s: no compile errors in %v", name, err)
		}
		wantErr(t, w.StageScriptTextBatchGuarded([]TextFile{{"map/town/c.ani", aniText}, {"map/town/bad.ani", text}}, "", GuardOptions{}), name)
	}
	if len(w.Status().Files) != before || w.Has("map/town/c.ani") {
		t.Error("a rejected animation left staged files")
	}
}

func TestEditANI(t *testing.T) {
	w := aniWS(t)
	edited := strings.Replace(aniText, "80", "90", 1)

	must(t, w.StageScriptText(binANI, strings.ReplaceAll(aniText, "\r\n", "\n"), ""))
	must(t, w.StageScriptText(lossyANI, aniText, ""))
	wantStatus(t, w, "")
	must(t, w.StageScriptText(binANI, edited, ""))
	wantANI(t, w, binANI, "binary")
	wantErr(t, w.StageScriptText(binANI, aniUnknownTag, ""), "[GLOW]")
	wantErr(t, w.StageScriptText(lossyANI, edited, ""), "1 stray byte")
	wantErr(t, w.StageScriptText(brokenANI, edited, ""), "binary asset")
	wantErr(t, w.StagePatchFields(binANI, []FieldPatch{{Section: "[LOOP]", Ints: []int32{0}}}, ""), "edit its text")

	diffs, err := w.Diff(binANI)
	must(t, err)
	if len(diffs) != 1 || !strings.Contains(diffs[0].Unified, "+\t\t90") {
		t.Errorf("diff = %+v", diffs)
	}

	res, err := w.BatchEdit(BatchEditRequest{Paths: []string{binANI, scriptANI}, Find: "Map/a.img", Replace: "Map/b.img"})
	must(t, err)
	if len(res.Changed) != 2 {
		t.Errorf("batch = %+v", res)
	}
	wantANI(t, w, binANI, "binary")
	wantANI(t, w, scriptANI, "script")
	wantValid(t, w)
}

func TestScriptANIKeepsFormat(t *testing.T) {
	w := aniWS(t)
	must(t, w.StageScriptText(scriptANI, strings.Replace(aniText, "80", "90", 1), ""))
	must(t, w.StagePatchFields(scriptANI, []FieldPatch{{Section: "[LOOP]", Ints: []int32{0}}}, ""))
	wantANI(t, w, scriptANI, "script")
	r := w.Validate()
	if !r.OK || !hasIssue(r, SeverityWarning, IssuePreExisting, "already stores this animation as a token script") {
		t.Errorf("report = %+v", r)
	}

	// Deleting the file first is the way to convert it.
	must(t, w.StageDelete(scriptANI, ""))
	must(t, w.StageScriptText(scriptANI, aniText, ""))
	wantANI(t, w, scriptANI, "binary")
	must(t, w.StageScriptText(scriptANI, strings.Replace(aniText, "80", "70", 1), ""))
	wantANI(t, w, scriptANI, "binary")
	wantValid(t, w)
}

func TestValidateANIFormat(t *testing.T) {
	w := aniWS(t)
	script := compiledANI(t, w)
	for _, p := range []string{newANI, binANI} {
		must(t, w.StageRaw(p, script, ""))
		if r := w.Validate(); r.OK || r.Errors != 1 || !hasIssue(r, SeverityError, IssueANIFormat, "token script") {
			t.Errorf("%s: %+v", p, r)
		}
		// Staging the text again repairs a file that an older version stored in the wrong format.
		must(t, w.StageScriptText(p, aniText, ""))
		wantANI(t, w, p, "binary")
		wantValid(t, w)
	}
	must(t, w.StageRaw(newANI, script, ""))
	must(t, w.StagePatchFields(newANI, []FieldPatch{{Section: "[LOOP]", Ints: []int32{0}}}, ""))
	wantANI(t, w, newANI, "binary")

	must(t, w.StageRaw(newANI, []byte(aniText), ""))
	if r := w.Validate(); !hasIssue(r, SeverityError, IssueANIFormat, "plain text") {
		t.Errorf("plain text: %+v", r)
	}
	must(t, w.StageRaw(newANI, nil, ""))
	wantValid(t, w)
}

func TestCopiedANIIsBinary(t *testing.T) {
	f := aniFixture(t)
	f.texts[swordPath] += "[animation]\r\n`" + scriptANI + "`\r\n"
	f.lst["map/animation.lst"] = []pvf.LstEntry{{Code: 1, RelPath: "town/script.ani"}}
	ref := aniFixture(t)
	ref.texts["equipment/weapon/spear.equ"] = "#PVF_File\r\n[name]\r\n`槍`\r\n[animation]\r\n`map/town/spear.ani`\r\n"
	ref.texts["map/town/spear.ani"] = aniText
	refArc := ref.build(t, "Ref.pvf")
	w := openWS(t, filepath.Join(t.TempDir(), "s"), f.build(t, "Script.pvf"), refArc)

	fork, err := w.ForkAsset(ForkAssetRequest{AssetPath: scriptANI, TargetPath: swordPath})
	must(t, err)
	wantANI(t, w, fork.NewAssetPath, "binary")
	fork, err = w.ForkAsset(ForkAssetRequest{AssetPath: fork.NewAssetPath, TargetPath: swordPath, NewPath: "map/town/fork2.ani"})
	must(t, err)
	wantANI(t, w, fork.NewAssetPath, "binary")

	clone, err := w.CloneItem(CloneItemRequest{LstPath: "map/animation.lst", SourceCode: ptr(int32(1))})
	must(t, err)
	wantANI(t, w, clone.Path, "binary")
	created, err := w.CreateItem(CreateItemRequest{LstPath: "map/animation.lst", Path: "map/town/created.ani", ScriptText: aniText})
	must(t, err)
	wantANI(t, w, created.Path, "binary")
	_, err = w.CreateItem(CreateItemRequest{LstPath: "map/animation.lst", Path: "map/town/bad.ani", ScriptText: aniUnknownTag})
	wantErr(t, err, "[GLOW]")

	_, err = w.PortFromRef("equipment/weapon/spear.equ", nil, false)
	must(t, err)
	wantANI(t, w, "map/town/spear.ani", "binary")
	wantANI(t, w, scriptANI, "script")
	wantValid(t, w)

	// Packages carry the text of a script animation.
	src := openWS(t, filepath.Join(t.TempDir(), "src"), refArc, nil)
	out := filepath.Join(t.TempDir(), "p.pvfpkg.zip")
	_, err = src.ExportPackage(ExportPackageRequest{ExtraFiles: []string{"map/town/spear.ani", binANI, scriptANI}, OutPath: out})
	must(t, err)
	dst := openWS(t, filepath.Join(t.TempDir(), "dst"), baseFixture().build(t, "Dst.pvf"), nil)
	_, err = dst.ImportPackage(ImportPackageRequest{PackagePath: out})
	must(t, err)
	for _, p := range []string{"map/town/spear.ani", binANI, scriptANI} {
		wantANI(t, dst, p, "binary")
	}
	wantValid(t, dst)
	if n := len(dst.addedStrings()); n != 0 {
		t.Errorf("%d strings were added for binary animations", n)
	}
}
