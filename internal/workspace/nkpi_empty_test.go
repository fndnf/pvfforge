package workspace

import (
	"path/filepath"
	"strings"
	"testing"

	"pvfforge/internal/pvf"
)

func TestCompileTextPreservesEmptyStringMarker(t *testing.T) {
	base := baseFixture().build(t, "Script.pvf")
	defer base.Close()

	ws, err := Open(filepath.Join(t.TempDir(), "session"), base, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	st := ws.base.StringTable().Clone()
	nameTag, err := st.Intern("[name]")
	if err != nil {
		t.Fatal(err)
	}
	gradeTag, err := st.Intern("[grade]")
	if err != nil {
		t.Fatal(err)
	}
	original := pvf.EncodeTokens([]pvf.Token{
		{Type: pvf.TokenSection, Value: uint32(nameTag)},
		{Type: pvf.TokenString, Value: pvf.NkpiEmptyString},
		{Type: pvf.TokenSection, Value: uint32(gradeTag)},
		{Type: pvf.TokenInt, Value: 76},
	})

	decompiled, err := pvf.Decompile(original, st, ws.base.StringView())
	if err != nil {
		t.Fatal(err)
	}
	editedText := strings.Replace(decompiled, "76", "77", 1)

	tx := ws.begin()
	beforeStrings := tx.st.Count()
	compiled, err := tx.compileText("equipment/weapon/test.equ", editedText, original)
	if err != nil {
		t.Fatalf("compileText: %v", err)
	}
	if tx.st.Count() != beforeStrings {
		t.Fatalf("string table grew from %d to %d; empty marker should not be interned", beforeStrings, tx.st.Count())
	}
	toks, err := pvf.DecodeTokens(compiled)
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) != 4 || toks[1].Value != pvf.NkpiEmptyString || toks[3].Value != 77 {
		t.Fatalf("unexpected compiled tokens: %+v", toks)
	}
}

func TestExportBinaryScriptHandlesEmptyStringMarker(t *testing.T) {
	st := pvf.NewStringTable(pvf.EncodingUTF8)
	nameTag, err := st.Intern("[name]")
	if err != nil {
		t.Fatal(err)
	}
	raw := pvf.EncodeTokens([]pvf.Token{
		{Type: pvf.TokenSection, Value: uint32(nameTag)},
		{Type: pvf.TokenString, Value: pvf.NkpiEmptyString},
	})
	text, warn, err := exportBinaryScript("equipment/weapon/test.equ", raw, st, pvf.NewStringView())
	if err != nil {
		t.Fatalf("exportBinaryScript: %v", err)
	}
	if warn != "" {
		t.Fatalf("unexpected warning: %q", warn)
	}
	if !strings.Contains(text, "[name]") || !strings.Contains(text, "``") {
		t.Fatalf("unexpected exported text:\n%s", text)
	}
}

func TestInspectScriptSkipsEmptyMarkerInNkpi(t *testing.T) {
	nkpiPath := filepath.Join("..", "pvf", "testdata", "nkpi.bin")
	base, err := pvf.Open(nkpiPath, pvf.OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer base.Close()

	ws, err := Open(filepath.Join(t.TempDir(), "session"), base, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	nameTag, _ := ws.st.Get(0)
	_ = nameTag
	raw := pvf.EncodeTokens([]pvf.Token{
		{Type: pvf.TokenSection, Value: 0},
		{Type: pvf.TokenString, Value: pvf.NkpiEmptyString},
	})
	if findings := ws.inspectScript("equipment/weapon/test.equ", raw, raw); len(findings) != 0 {
		t.Fatalf("expected no findings for NkpiEmptyString, got %+v", findings)
	}
}
