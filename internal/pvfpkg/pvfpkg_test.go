package pvfpkg

import (
	"archive/zip"
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteAndReadZipRoundTrip(t *testing.T) {
	pkg := &Package{
		Manifest: Manifest{
			FormatVersion: FormatVersion,
			ID:            "test-sword",
			Name:          "测试魔剑",
			Version:       "1.0.0",
			Category:      "equipment",
			Author:        "tester",
			Roots:         []string{"equipment/weapon/test_sword.equ"},
			Entries: []EntrySpec{
				{Registry: "equipment", LstPath: "equipment/equipment.lst", Code: 90001, Path: "equipment/weapon/test_sword.equ", Name: "测试魔剑"},
			},
			Files: []FileSpec{
				{Path: "equipment/weapon/test_sword.equ", Format: FormatScript},
				{Path: "sqr/custom/test_sword.nut", Format: FormatText},
			},
			TextPatches: []TextPatchSpec{
				{Path: "sqr/loadstate.nut", Mode: "append", Content: `sq_RunScript("custom/test_sword.nut");`},
			},
			ClientAssets: []ClientAssetSpec{
				{Path: "sprite/item/test_sword.img", Kind: "img"},
			},
			RequiredClientImages: []string{"sprite/item/test_sword.img", "sprite/item/other.img"},
		},
		Files: map[string][]byte{
			"equipment/weapon/test_sword.equ": []byte("#PVF_File\r\n[name]\r\n`测试魔剑`\r\n"),
			"sqr/custom/test_sword.nut":       []byte("// custom nut\n"),
		},
		ClientAssets: map[string][]byte{
			"sprite/item/test_sword.img": []byte("Neople Img File\x00"),
		},
	}

	out := filepath.Join(t.TempDir(), "test-sword.pvfpkg.zip")
	if err := WriteZip(out, pkg); err != nil {
		t.Fatalf("WriteZip: %v", err)
	}

	got, err := ReadZip(out)
	if err != nil {
		t.Fatalf("ReadZip: %v", err)
	}
	if got.Manifest.ID != "test-sword" || len(got.Files) != 2 || len(got.ClientAssets) != 1 {
		t.Fatalf("unexpected round-trip package: %+v", got.Manifest)
	}
	if got.Manifest.Files[0].SHA256 == "" {
		t.Fatal("expected SHA256 to be populated")
	}

	sum := got.Summary()
	if !sum.HasNutScripts {
		t.Fatal("expected HasNutScripts=true")
	}
	if len(sum.Warnings) < 2 {
		t.Fatalf("expected nut and unbundled image warnings, got %+v", sum.Warnings)
	}
}

func TestReadZipRejectsTraversalAndTamperedChecksum(t *testing.T) {
	// 1. Zip slip path traversal
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("../evil.txt")
	_, _ = w.Write([]byte("boom"))
	_ = zw.Close()
	if _, err := ReadZipBytes(buf.Bytes()); err == nil || !strings.Contains(err.Error(), "unsafe zip entry") {
		t.Fatalf("expected traversal rejection, got %v", err)
	}

	// 2. Tampered file checksum
	pkg := &Package{
		Manifest: Manifest{
			FormatVersion: FormatVersion,
			ID:            "tamper-test",
			Name:          "Tamper",
			Files:         []FileSpec{{Path: "equipment/a.equ", Format: FormatScript}},
		},
		Files: map[string][]byte{"equipment/a.equ": []byte("#PVF_File\r\n")},
	}
	raw, err := WriteZipBytes(pkg)
	if err != nil {
		t.Fatal(err)
	}
	// Replace payload content without updating manifest checksum.
	zr, _ := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	var bad bytes.Buffer
	bw := zip.NewWriter(&bad)
	for _, f := range zr.File {
		rc, _ := f.Open()
		var data bytes.Buffer
		_, _ = data.ReadFrom(rc)
		_ = rc.Close()
		ew, _ := bw.Create(f.Name)
		if f.Name == "pvf/equipment/a.equ" {
			_, _ = ew.Write([]byte("#PVF_File\r\n[tampered]\r\n"))
		} else {
			_, _ = ew.Write(data.Bytes())
		}
	}
	_ = bw.Close()
	if _, err := ReadZipBytes(bad.Bytes()); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}
}

func TestManifestValidationRejectsLstInFiles(t *testing.T) {
	m := Manifest{
		FormatVersion: FormatVersion,
		ID:            "bad-lst",
		Name:          "Bad",
		Files:         []FileSpec{{Path: "equipment/equipment.lst", Format: FormatText}},
	}
	if err := m.Validate(); err == nil || !strings.Contains(err.Error(), ".lst") {
		t.Fatalf("expected .lst rejection, got %v", err)
	}
}

func TestSanitizeID(t *testing.T) {
	cases := map[string]string{
		"My Sword Pack!": "my-sword-pack",
		"  测试装备  ":       "pvf-package",
		"apc_gsd.v2":     "apc_gsd.v2",
	}
	for in, want := range cases {
		if got := SanitizeID(in); got != want {
			t.Errorf("SanitizeID(%q) = %q, want %q", in, got, want)
		}
	}
}
