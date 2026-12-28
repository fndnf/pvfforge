package pvfpkg

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
)

func TestScanAndPackLooseCommunityFolder(t *testing.T) {
	dir := t.TempDir()

	// 1. GBK-encoded weapon script missing #PVF_File header and containing // comments.
	equText := "[name]\r\n`无影魔剑` // 武器名称\r\n[rarity]\r\n4\r\n[minimum level]\r\n55\r\n[equipment type]\r\n`[weapon]`\r\n"
	equGBK, err := pvf.EncodeTextStrict(equText, pvf.EncodingCN)
	if err != nil {
		t.Fatal(err)
	}
	equPath := filepath.Join(dir, "魔剑补丁", "Script", "equipment", "weapon", "mojian.equ")
	if err := os.MkdirAll(filepath.Dir(equPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(equPath, equGBK, 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. Unrooted gift box .stk referencing weapon 88888.
	boxText := "#PVF_File\r\n[name]\r\n`魔剑礼盒`\r\n[stackable type]\r\n`[booster]`\t1\r\n[package data]\r\n88888\t1\r\n[/package data]\r\n"
	if err := os.WriteFile(filepath.Join(dir, "魔剑补丁", "mojian_box.stk"), []byte(boxText), 0o644); err != nil {
		t.Fatal(err)
	}

	// 3. Author readme / 代码.txt in GBK with .lst snippet + NUT instructions.
	readmeGBK, err := pvf.EncodeTextStrict("安装说明：\r\n88888\t`weapon/mojian.equ`\r\n请在 sqr/loadstate.nut 末尾追加 sq_RunScript(\"custom/mojian.nut\");\r\n", pvf.EncodingCN)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "魔剑补丁", "说明.txt"), readmeGBK, 0o644); err != nil {
		t.Fatal(err)
	}

	// 4. Bundled client .npk containing an .img file.
	imgBytes := make([]byte, 32)
	copy(imgBytes[0:16], "Neople Img File\x00")
	binary.LittleEndian.PutUint32(imgBytes[24:28], 2)
	if err := npk.WriteNPK(filepath.Join(dir, "魔剑补丁", "补丁.npk"), []npk.RawEntry{
		{Path: "sprite/item/weapon/mojian.img", Data: imgBytes},
	}); err != nil {
		t.Fatal(err)
	}

	// Scan loose folder (read-only).
	scan, err := ScanLoose(dir)
	if err != nil {
		t.Fatalf("ScanLoose: %v", err)
	}
	if len(scan.PVFFiles) != 2 {
		t.Fatalf("expected 2 PVF files, got %+v", scan.PVFFiles)
	}
	if len(scan.LstSnippets) != 1 || scan.LstSnippets[0].Code != 88888 {
		t.Fatalf("expected parsed .lst snippet 88888, got %+v", scan.LstSnippets)
	}
	if len(scan.Docs) != 1 || !strings.Contains(scan.Docs[0].Content, "loadstate.nut") {
		t.Fatalf("expected decoded readme doc, got %+v", scan.Docs)
	}
	if len(scan.ClientAssets) != 1 || len(scan.ClientAssets[0].ContainedIMGs) != 1 {
		t.Fatalf("expected NPK with 1 IMG, got %+v", scan.ClientAssets)
	}

	var foundEqu bool
	for _, f := range scan.PVFFiles {
		if strings.HasSuffix(f.SuggestedPath, "mojian.equ") {
			foundEqu = true
			if !f.PathConfident || f.SuggestedCode != 88888 || !f.MissingHeader || !f.HasComments || f.ItemName != "无影魔剑" {
				t.Fatalf("unexpected scanned equ metadata: %+v", f)
			}
		}
	}
	if !foundEqu {
		t.Fatalf("mojian.equ not found in scan: %+v", scan.PVFFiles)
	}

	// Pack into standard .pvfpkg.zip with Agent-resolved TextPatch.
	outZip := filepath.Join(t.TempDir(), "mojian.pvfpkg.zip")
	packed, err := PackLoose(PackLooseRequest{
		InputPath: dir,
		OutPath:   outZip,
		ID:        "mojian-pack",
		Author:    "agent",
		TextPatches: []TextPatchSpec{
			{Path: "sqr/loadstate.nut", Mode: "append", Content: `sq_RunScript("custom/mojian.nut");`},
		},
	})
	if err != nil {
		t.Fatalf("PackLoose: %v", err)
	}
	if len(packed.Manifest.Entries) != 2 || len(packed.Manifest.ClientAssets) != 1 || len(packed.Manifest.TextPatches) != 1 {
		t.Fatalf("unexpected packed manifest: %+v", packed.Manifest)
	}

	loaded, err := ReadZip(outZip)
	if err != nil {
		t.Fatalf("ReadZip packed: %v", err)
	}
	cleanedEqu := string(loaded.Files["equipment/weapon/mojian.equ"])
	if !strings.HasPrefix(cleanedEqu, "#PVF_File") || strings.Contains(cleanedEqu, "// 武器名称") || !strings.Contains(cleanedEqu, "`无影魔剑`") {
		t.Fatalf("unexpected cleaned equ script:\n%s", cleanedEqu)
	}
}
