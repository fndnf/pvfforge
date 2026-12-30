package workspace

import (
	"errors"
	"path/filepath"
	"testing"

	"pvfforge/internal/pvf"
)

func TestNkpiWorkspaceIsReadOnly(t *testing.T) {
	base := openArchive(t, "../pvf/testdata/nkpi.bin", pvf.EncodingAuto)
	w := openWS(t, filepath.Join(t.TempDir(), "s1"), base, nil)

	idx, err := w.Index()
	if err != nil {
		t.Fatal(err)
	}
	if it, ok := idx.LookupByPath("equipment/weapon/a.equ"); !ok || it.Name != "时空主宰者项链" || it.Code != 100 {
		t.Errorf("item: %+v", it)
	}

	const p = "equipment/weapon/b.equ"
	out := filepath.Join(t.TempDir(), "out.pvf")
	for name, change := range map[string]func() error{
		"text":   func() error { return w.StageScriptText(p, "#PVF_File\r\n[name]\r\n`new`\r\n", "") },
		"raw":    func() error { return w.StageRaw("etc/new.txt", []byte("x"), "") },
		"delete": func() error { return w.StageDelete(p, "") },
		"repack": func() error { _, err := w.Repack(out, RepackOptions{}); return err },
	} {
		if err := change(); !errors.Is(err, pvf.ErrReadOnly) {
			t.Errorf("%s: got %v, want ErrReadOnly", name, err)
		}
	}
	if s := w.Status(); !s.Clean || s.StringsAdded != 0 {
		t.Errorf("refused changes left traces: %+v", s)
	}
}

func TestPortFromNkpiReference(t *testing.T) {
	ref := openArchive(t, "../pvf/testdata/nkpi.bin", pvf.EncodingAuto)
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
