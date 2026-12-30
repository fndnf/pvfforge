package workspace

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"pvfforge/internal/pvf"
)

const nkpiSamplePath = "../pvf/testdata/nkpi.bin"

func TestNkpiSession(t *testing.T) {
	base := openArchive(t, nkpiSamplePath, pvf.EncodingAuto)
	dir := filepath.Join(t.TempDir(), "s1")
	w := openWS(t, dir, base, nil)

	idx, err := w.Index()
	must(t, err)
	if it, ok := idx.LookupByPath("equipment/weapon/a.equ"); !ok || it.Name != "时空主宰者项链" || it.Code != 100 {
		t.Errorf("item: %+v", it)
	}

	const source, ani = "equipment/weapon/a.equ", "equipment/new/motion/a.ani"
	must(t, w.StageScriptText("equipment/weapon/b.equ", "#PVF_File\r\n[name]\r\n`新名字`\r\n[grade]\r\n5\r\n", ""))
	item, err := w.CloneItem(CloneItemRequest{SourcePath: source, NewPath: "equipment/new/c.equ", Name: "复制品"})
	must(t, err)
	must(t, w.StageScriptText(ani, "#PVF_File\r\n[FRAME MAX]\r\n1\r\n[LOOP]\r\n1\r\n", ""))
	must(t, w.StageScriptText("etc/dropped.etc", "#PVF_File\r\n[only here]\r\n1\r\n", ""))
	must(t, w.StageDelete("etc/dropped.etc", ""))
	wantValid(t, w)

	if raw, err := w.ReadFile(ani); err != nil || !pvf.IsBinaryScript(raw) {
		t.Errorf("animations of this format are scripts, got % x, %v", raw, err)
	}
	if w.Has(stringTablePath) || w.FileCount() != base.FileCount()+2 || len(w.Entries()) != w.FileCount() {
		t.Errorf("%d files, %d entries, stringtable.bin: %v", w.FileCount(), len(w.Entries()), w.Has(stringTablePath))
	}

	// The staged changes survive a restart.
	want := map[string]string{}
	for _, f := range w.Status().Files {
		want[f.Path] = text(t, w, f.Path)
	}
	must(t, w.Close())
	w = openWS(t, dir, openArchive(t, nkpiSamplePath, pvf.EncodingAuto), nil)

	out := filepath.Join(t.TempDir(), "out.pvf")
	res, err := w.Repack(out, RepackOptions{})
	must(t, err)
	if res.Applied != 4 || res.FileCount != base.FileCount()+2 {
		t.Errorf("result: %+v", res)
	}
	saved := openWS(t, filepath.Join(t.TempDir(), "s2"), openArchive(t, out, pvf.EncodingAuto), nil)
	for p, s := range want {
		if got := text(t, saved, p); got != s {
			t.Errorf("%s: got %q, want %q", p, got, s)
		}
	}
	if saved.StringTable().Lookup("[only here]") >= 0 {
		t.Error("a string of a dropped file was stored")
	}
	idx, err = saved.Index()
	must(t, err)
	if it, ok := idx.LookupByPath("equipment/new/c.equ"); !ok || it.Name != "复制品" || it.Code != item.Code {
		t.Errorf("new item: %+v", it)
	}

	// A session belongs to one arrangement of the strings, not only to equal files.
	if _, err := Open(dir, saved.Archive(), Options{}); !errors.Is(err, ErrBaseMismatch) {
		t.Errorf("session opened with another archive: %v", err)
	}
}

func TestNkpiLimits(t *testing.T) {
	base := openArchive(t, nkpiSamplePath, pvf.EncodingAuto)
	w := openWS(t, filepath.Join(t.TempDir(), "s1"), base, nil)
	before, err := os.ReadFile(nkpiSamplePath)
	must(t, err)
	for name, change := range map[string]func() error{
		"text file":        func() error { return w.StageScriptText("ui/a.xui", "<b/>", "") },
		"new text file":    func() error { return w.StageRaw("etc/new.txt", []byte("x"), "") },
		"delete":           func() error { return w.StageDelete("equipment/weapon/b.equ", "") },
		"port":             func() error { _, err := w.PortFromRef("equipment/weapon/a.equ", nil, true); return err },
		"import":           func() error { _, err := w.ImportPackage(ImportPackageRequest{DryRun: true}); return err },
		"replace original": func() error { _, err := w.Repack(nkpiSamplePath, RepackOptions{ReplaceOriginal: true}); return err },
	} {
		if err := change(); !errors.Is(err, pvf.ErrNkpiLimit) {
			t.Errorf("%s: got %v, want ErrNkpiLimit", name, err)
		}
	}
	must(t, w.StageScriptText("ui/a.xui", "<a>窗口</a>", "")) // unchanged
	if s := w.Status(); !s.Clean || s.StringsAdded != 0 {
		t.Errorf("refused changes left traces: %+v", s)
	}
	if after, err := os.ReadFile(nkpiSamplePath); err != nil || !bytes.Equal(before, after) {
		t.Errorf("the original changed: %v", err)
	}
}

func TestPortFromNkpiReference(t *testing.T) {
	ref := openArchive(t, nkpiSamplePath, pvf.EncodingAuto)
	base := baseFixture()
	base.enc = pvf.EncodingCN
	w := openWS(t, filepath.Join(t.TempDir(), "s1"), base.build(t, "Script.pvf"), ref)
	if _, err := w.PortFromRef("equipment/weapon/a.equ", nil, false); err != nil {
		t.Fatal(err)
	}
	got, _, err := w.ReadText("equipment/weapon/a.equ")
	want, _, _ := openWS(t, filepath.Join(t.TempDir(), "s2"), ref, nil).ReadText("equipment/weapon/a.equ")
	if err != nil || got != want {
		t.Errorf("ported script: %q, %v\nwant %q", got, err, want)
	}
}
