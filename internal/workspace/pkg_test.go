package workspace

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
	"pvfforge/internal/pvfpkg"
)

func TestPackageGiftBoxAndAppendageRemap(t *testing.T) {
	// Source PVF (GBK / CN): a gift box referencing a custom sword + potion,
	// where the sword references a custom appendage which references an .ani.
	src := fixture{
		enc: pvf.EncodingCN,
		texts: map[string]string{
			"stackable/giftbox.stk": "#PVF_File\r\n[name]\r\n`勇者禮盒`\r\n[stackable type]\r\n`[booster]`\t1\r\n" +
				"[package data]\r\n10002\t1\t10003\t5\r\n[/package data]\r\n" +
				"[random list]\r\n10002\t100\r\n[/random list]\r\n",
			"equipment/weapon/magic_sword.equ": "#PVF_File\r\n[name]\r\n`魔劍`\r\n[rarity]\r\n4\r\n[minimum level]\r\n55\r\n" +
				"[equipment type]\r\n`[weapon]`\r\n[icon]\r\n`item/weapon/magic_sword.img`\t0\r\n" +
				"[appendage]\r\n501\r\n[/appendage]\r\n",
			"stackable/hero_potion.stk": "#PVF_File\r\n[name]\r\n`英雄藥水`\r\n[stackable type]\r\n`[waste]`\t1\r\n",
			"appendage/custom/slash.apd": "#PVF_File\r\n[name]\r\n`斬擊特效`\r\n[animation]\r\n`equipment/effect/slash.ani`\r\n",
			"equipment/effect/slash.ani": "#PVF_File\r\n[FRAME MAX]\r\n1\r\n[FRAME000]\r\n[IMAGE]\r\n`Item/Weapon/magic_sword.img`\t0\r\n[IMAGE POS]\r\n0\t0\r\n",
		},
		lst: map[string][]pvf.LstEntry{
			equipmentLst:               {{Code: 10002, RelPath: "weapon/magic_sword.equ"}},
			stackableLst:               {{Code: 10001, RelPath: "giftbox.stk"}, {Code: 10003, RelPath: "hero_potion.stk"}},
			"appendage/appendage.lst": {{Code: 501, RelPath: "custom/slash.apd"}},
		},
	}
	srcWS := openWS(t, filepath.Join(t.TempDir(), "src"), src.build(t, "Src.pvf"), nil)

	pkgPath := filepath.Join(t.TempDir(), "hero-box.pvfpkg.zip")
	exp, err := srcWS.ExportPackage(ExportPackageRequest{
		Roots:   []string{"stackable/giftbox.stk"},
		OutPath: pkgPath,
		Author:  "modder",
	})
	must(t, err)

	if exp.Manifest.Category != "giftbox" {
		t.Errorf("Category = %q, want giftbox", exp.Manifest.Category)
	}
	if len(exp.Manifest.Files) != 5 {
		t.Fatalf("expected 5 exported PVF files (box+sword+potion+apd+ani), got %d: %+v", len(exp.Manifest.Files), exp.Manifest.Files)
	}
	if len(exp.Manifest.Entries) != 4 {
		t.Fatalf("expected 4 registry entries, got %d: %+v", len(exp.Manifest.Entries), exp.Manifest.Entries)
	}
	if len(exp.Manifest.RequiredClientImages) != 1 || exp.Manifest.RequiredClientImages[0] != "item/weapon/magic_sword.img" {
		t.Errorf("RequiredClientImages = %+v", exp.Manifest.RequiredClientImages)
	}

	// Target PVF (Big5 / TW) ALREADY occupies 10001, 10002, 10003 and appendage 501,
	// AND already has a file at equipment/weapon/magic_sword.equ!
	dst := baseFixture()
	dst.texts["equipment/weapon/magic_sword.equ"] = axeText
	dst.texts["appendage/existing.apd"] = "#PVF_File\r\n[name]\r\n`舊特效`\r\n"
	dst.lst[equipmentLst] = append(dst.lst[equipmentLst], pvf.LstEntry{Code: 10004, RelPath: "weapon/magic_sword.equ"})
	dst.lst["appendage/appendage.lst"] = []pvf.LstEntry{{Code: 501, RelPath: "existing.apd"}}
	dstWS := openWS(t, filepath.Join(t.TempDir(), "dst"), dst.build(t, "Dst.pvf"), nil)

	// Dry-run first: must leave workspace clean while reporting full remap plan.
	dry, err := dstWS.ImportPackage(ImportPackageRequest{PackagePath: pkgPath, DryRun: true})
	must(t, err)
	if !dstWS.Status().Clean {
		t.Fatal("dry-run modified workspace")
	}
	if len(dry.Entries) != 4 || len(dry.RewrittenRefs) < 4 || len(dry.Diffs) == 0 {
		t.Fatalf("unexpected dry-run result: entries=%d rewritten=%d diffs=%d", len(dry.Entries), len(dry.RewrittenRefs), len(dry.Diffs))
	}

	// Commit import!
	res, err := dstWS.ImportPackage(ImportPackageRequest{PackagePath: pkgPath})
	must(t, err)
	if res.OpID == "" {
		t.Fatal("expected non-empty OpID")
	}

	byOldPath := map[string]ImportedEntry{}
	seenEquipStackCode := map[int32]string{}
	for _, e := range res.Entries {
		byOldPath[e.OldPath] = e
		if !e.CodeRemapped {
			t.Errorf("expected %s (old code %d) to be remapped", e.OldPath, e.OldCode)
		}
		if e.Registry == "equipment" || e.Registry == "stackable" {
			if prev, dup := seenEquipStackCode[e.NewCode]; dup {
				t.Fatalf("shared equipment/stackable ID collision: %d assigned to both %s and %s", e.NewCode, prev, e.NewPath)
			}
			seenEquipStackCode[e.NewCode] = e.NewPath
		}
	}

	swordEntry := byOldPath["equipment/weapon/magic_sword.equ"]
	if !swordEntry.PathRemapped {
		t.Errorf("expected colliding sword path to be disambiguated, got %+v", swordEntry)
	}
	potionEntry := byOldPath["stackable/hero_potion.stk"]
	boxEntry := byOldPath["stackable/giftbox.stk"]
	apdEntry := byOldPath["appendage/custom/slash.apd"]

	// Verify gift box's [package data] and [random list] point to the NEW remapped codes!
	boxRaw, err := dstWS.ReadFile(boxEntry.NewPath)
	must(t, err)
	boxText, err := pvf.Decompile(boxRaw, dstWS.StringTable(), dstWS.StringView())
	must(t, err)
	if !strings.Contains(boxText, "\t") || !strings.Contains(boxText, formatCode(swordEntry.NewCode)) || !strings.Contains(boxText, formatCode(potionEntry.NewCode)) {
		t.Fatalf("giftbox references were not rewritten to new codes (%d, %d):\n%s", swordEntry.NewCode, potionEntry.NewCode, boxText)
	}
	if strings.Contains(boxText, "10002") || strings.Contains(boxText, "10003") {
		t.Fatalf("stale old codes remained in giftbox:\n%s", boxText)
	}

	// Verify weapon's [appendage] points to the NEW remapped appendage code!
	swRaw, err := dstWS.ReadFile(swordEntry.NewPath)
	must(t, err)
	swText, err := pvf.Decompile(swRaw, dstWS.StringTable(), dstWS.StringView())
	must(t, err)
	if !strings.Contains(swText, formatCode(apdEntry.NewCode)) || strings.Contains(swText, "501") {
		t.Fatalf("weapon [appendage] was not rewritten to %d:\n%s", apdEntry.NewCode, swText)
	}

	// Verify full workspace validation passes cleanly!
	val := dstWS.Validate()
	if !val.OK {
		t.Fatalf("validation failed after package import: %+v", val.Issues)
	}

	// Verify single-op rollback completely undoes the entire package!
	must(t, dstWS.RollbackOp(res.OpID))
	if !dstWS.Status().Clean {
		t.Fatalf("workspace not clean after RollbackOp: %+v", dstWS.Status().Files)
	}
}

func TestPackageAPCAndExternalMissingRefs(t *testing.T) {
	// Source PVF has a summon APC doll -> .aic -> ai/action.ai + key/a.key + local custom weapon + external weapon 99999.
	src := fixture{
		enc: pvf.EncodingTW,
		texts: map[string]string{
			"stackable/summon_hero.stk": "#PVF_File\r\n[name]\r\n`英雄人偶`\r\n[stackable type]\r\n`[waste]`\t1\r\n[summon apc]\r\n700\t1\r\n[/summon apc]\r\n",
			"aicharacter/custom/hero.aic": "#PVF_File\r\n[minimum info]\r\n`傳說劍士`\t0\r\n" +
				"[equipment]\r\n20001\t10\t0\t99999\t0\t0\r\n[/equipment]\r\n" +
				"[ai pattern]\r\n`Action.ai`\r\n[/ai pattern]\r\n" +
				"[key stream]\r\n`combo`\t`a.key`\r\n[/key stream]\r\n",
			"aicharacter/custom/ai/action.ai": "#PVF_File\r\n[think]\r\n[/think]\r\n",
			"aicharacter/custom/key/a.key":    "#PVF_File\r\n[key]\r\n1\r\n",
			"equipment/weapon/hero_blade.equ": "#PVF_File\r\n[name]\r\n`英雄之刃`\r\n[rarity]\r\n4\r\n[minimum level]\r\n60\r\n[equipment type]\r\n`[weapon]`\r\n",
		},
		lst: map[string][]pvf.LstEntry{
			equipmentLst:                     {{Code: 20001, RelPath: "weapon/hero_blade.equ"}},
			stackableLst:                     {{Code: 20002, RelPath: "summon_hero.stk"}},
			"aicharacter/aicharacter.lst":    {{Code: 700, RelPath: "custom/hero.aic"}},
		},
	}
	srcWS := openWS(t, filepath.Join(t.TempDir(), "src"), src.build(t, "Src.pvf"), nil)
	exp, err := srcWS.ExportPackage(ExportPackageRequest{
		Roots: []string{"stackable/summon_hero.stk"},
	})
	must(t, err)

	if exp.Manifest.Category != "apc" {
		t.Errorf("Category = %q, want apc", exp.Manifest.Category)
	}
	if len(exp.Manifest.Files) != 5 {
		t.Fatalf("expected 5 APC files (stk+aic+ai+key+equ), got %d: %+v", len(exp.Manifest.Files), exp.Manifest.Files)
	}

	// Target PVF already uses APC 700 and equipment 20001, and does NOT have equipment 99999.
	dst := baseFixture()
	dst.texts["aicharacter/old.aic"] = "#PVF_File\r\n[minimum info]\r\n`舊人偶`\t0\r\n"
	dst.texts["equipment/weapon/taken.equ"] = axeText
	dst.lst["aicharacter/aicharacter.lst"] = []pvf.LstEntry{{Code: 700, RelPath: "old.aic"}}
	dst.lst[equipmentLst] = append(dst.lst[equipmentLst], pvf.LstEntry{Code: 20001, RelPath: "weapon/taken.equ"})
	dstWS := openWS(t, filepath.Join(t.TempDir(), "dst"), dst.build(t, "Dst.pvf"), nil)

	res, err := dstWS.ImportPackage(ImportPackageRequest{Package: exp.Package})
	must(t, err)

	if len(res.MissingExternalRefs) != 1 || res.MissingExternalRefs[0].Code != 99999 || res.MissingExternalRefs[0].Section != "[equipment]" {
		t.Fatalf("expected missing external ref 99999 in [equipment], got %+v", res.MissingExternalRefs)
	}

	var newAPCCode, newWeaponCode int32
	for _, e := range res.Entries {
		switch e.OldPath {
		case "aicharacter/custom/hero.aic":
			newAPCCode = e.NewCode
		case "equipment/weapon/hero_blade.equ":
			newWeaponCode = e.NewCode
		}
	}
	if newAPCCode == 700 || newWeaponCode == 20001 {
		t.Fatalf("expected APC and weapon codes to remap, got apc=%d weapon=%d", newAPCCode, newWeaponCode)
	}

	dollRaw, err := dstWS.ReadFile("stackable/summon_hero.stk")
	must(t, err)
	dollText, err := pvf.Decompile(dollRaw, dstWS.StringTable(), dstWS.StringView())
	must(t, err)
	if !strings.Contains(dollText, formatCode(newAPCCode)) || strings.Contains(dollText, "700") {
		t.Fatalf("summon_hero.stk [summon apc] not rewritten to %d:\n%s", newAPCCode, dollText)
	}

	aicRaw, err := dstWS.ReadFile("aicharacter/custom/hero.aic")
	must(t, err)
	aicText, err := pvf.Decompile(aicRaw, dstWS.StringTable(), dstWS.StringView())
	must(t, err)
	if !strings.Contains(aicText, formatCode(newWeaponCode)) || strings.Contains(aicText, "20001") {
		t.Fatalf("hero.aic [equipment] not rewritten to %d:\n%s", newWeaponCode, aicText)
	}
}

func TestPackageSetAndTextPatchIdempotent(t *testing.T) {
	src := fixture{
		enc: pvf.EncodingTW,
		texts: map[string]string{
			"equipment/armor/set_coat.equ": "#PVF_File\r\n[name]\r\n`星辰上衣`\r\n[rarity]\r\n4\r\n[minimum level]\r\n55\r\n" +
				"[equipment type]\r\n`[coat]`\r\n[set item master]\r\n10001\r\n[set item]\r\n10001\t10002\r\n[/set item]\r\n",
			"equipment/armor/set_pants.equ": "#PVF_File\r\n[name]\r\n`星辰下裝`\r\n[rarity]\r\n4\r\n[minimum level]\r\n55\r\n" +
				"[equipment type]\r\n`[pants]`\r\n[set item master]\r\n10001\r\n",
		},
		raw: map[string][]byte{
			"sqr/custom/star_set.nut": []byte("function onStarSet() { return 1; }\r\n"),
		},
		lst: map[string][]pvf.LstEntry{
			equipmentLst: {
				{Code: 10001, RelPath: "armor/set_coat.equ"},
				{Code: 10002, RelPath: "armor/set_pants.equ"},
			},
		},
	}
	srcWS := openWS(t, filepath.Join(t.TempDir(), "src"), src.build(t, "Src.pvf"), nil)
	exp, err := srcWS.ExportPackage(ExportPackageRequest{
		ID:         "star-set",
		Roots:      []string{"equipment/armor/set_coat.equ"},
		ExtraFiles: []string{"sqr/custom/star_set.nut"},
		TextPatches: []pvfpkg.TextPatchSpec{
			{Path: "sqr/loadstate.nut", Mode: "append", Content: `sq_RunScript("custom/star_set.nut");`},
		},
	})
	must(t, err)

	if exp.Manifest.Category != "set" {
		t.Errorf("Category = %q, want set", exp.Manifest.Category)
	}
	if len(exp.Manifest.Entries) != 2 {
		t.Fatalf("expected both set pieces exported via [set item], got %+v", exp.Manifest.Entries)
	}

	dst := baseFixture()
	dst.raw["sqr/loadstate.nut"] = []byte("// base loader\r\n")
	dstWS := openWS(t, filepath.Join(t.TempDir(), "dst"), dst.build(t, "Dst.pvf"), nil)

	res, err := dstWS.ImportPackage(ImportPackageRequest{Package: exp.Package})
	must(t, err)

	coatCode := res.Entries[0].NewCode
	pantsCode := res.Entries[1].NewCode
	if res.Entries[0].OldPath != "equipment/armor/set_coat.equ" {
		coatCode, pantsCode = pantsCode, coatCode
	}

	coatRaw, err := dstWS.ReadFile("equipment/armor/set_coat.equ")
	must(t, err)
	coatText, _ := pvf.Decompile(coatRaw, dstWS.StringTable(), dstWS.StringView())
	if !strings.Contains(coatText, formatCode(coatCode)) || !strings.Contains(coatText, formatCode(pantsCode)) {
		t.Fatalf("set_coat.equ set codes not rewritten to (%d, %d):\n%s", coatCode, pantsCode, coatText)
	}

	pantsRaw, err := dstWS.ReadFile("equipment/armor/set_pants.equ")
	must(t, err)
	pantsText, _ := pvf.Decompile(pantsRaw, dstWS.StringTable(), dstWS.StringView())
	if !strings.Contains(pantsText, formatCode(coatCode)) || strings.Contains(pantsText, "10001") {
		t.Fatalf("set_pants.equ [set item master] not rewritten to %d:\n%s", coatCode, pantsText)
	}

	// Verify declarative text patch was applied cleanly.
	loaderRaw, err := dstWS.ReadFile("sqr/loadstate.nut")
	must(t, err)
	loaderText := string(loaderRaw)
	if strings.Count(loaderText, "// [begin pvfpkg:star-set]") != 1 || !strings.Contains(loaderText, `sq_RunScript("custom/star_set.nut");`) {
		t.Fatalf("unexpected loadstate.nut:\n%s", loaderText)
	}

	// Re-importing with overwrite must update the marked block idempotently (no duplicate lines).
	_, err = dstWS.ImportPackage(ImportPackageRequest{Package: exp.Package, ConflictPolicy: "overwrite"})
	must(t, err)
	loaderRaw2, _ := dstWS.ReadFile("sqr/loadstate.nut")
	if strings.Count(string(loaderRaw2), "// [begin pvfpkg:star-set]") != 1 {
		t.Fatalf("text patch duplicated on re-import:\n%s", string(loaderRaw2))
	}
}

func TestPackageClientNPKRoundTrip(t *testing.T) {
	// Build a minimal valid v2 IMG payload inside a synthetic client NPK.
	clientDir := t.TempDir()
	imgBytes := makeSyntheticIMGv2()
	srcNPK := filepath.Join(clientDir, "sprite_item.NPK")
	must(t, npk.WriteNPK(srcNPK, []npk.RawEntry{
		{Path: "sprite/item/sword.img", Data: imgBytes},
	}))
	packs, err := npk.OpenPackSet(clientDir)
	must(t, err)

	srcWS := newWS(t)
	pkgPath := filepath.Join(t.TempDir(), "sword-with-img.pvfpkg.zip")
	exp, err := srcWS.ExportPackage(ExportPackageRequest{
		Roots:              []string{swordPath},
		OutPath:            pkgPath,
		BundleClientAssets: true,
		ClientPacks:        packs,
	})
	must(t, err)
	if len(exp.Manifest.ClientAssets) != 1 || exp.Manifest.ClientAssets[0].Path != "sprite/item/sword.img" {
		t.Fatalf("expected bundled client img, got %+v (warnings=%+v)", exp.Manifest.ClientAssets, exp.Warnings)
	}

	dstWS := newWS(t)
	patchNPK := filepath.Join(t.TempDir(), "!patch_sword.npk")
	res, err := dstWS.ImportPackage(ImportPackageRequest{
		PackagePath:    pkgPath,
		ClientPatchOut: patchNPK,
	})
	must(t, err)
	if res.ClientPatchWritten != patchNPK {
		t.Fatalf("ClientPatchWritten = %q, want %q", res.ClientPatchWritten, patchNPK)
	}
	if _, err := os.Stat(patchNPK); err != nil {
		t.Fatalf("patch NPK missing: %v", err)
	}
	patchPacks, err := npk.OpenPackSet(filepath.Dir(patchNPK))
	must(t, err)
	gotImg, err := patchPacks.ReadIMG("item/sword.img")
	must(t, err)
	if string(gotImg) != string(imgBytes) {
		t.Fatalf("extracted patch IMG bytes differ from original")
	}
}

func TestPackagePoliciesAndEncodingGuard(t *testing.T) {
	srcWS := newWS(t)
	exp, err := srcWS.ExportPackage(ExportPackageRequest{Roots: []string{swordPath}})
	must(t, err)

	dstWS := newWS(t)
	// ConflictPolicy "fail" rejects colliding code 10001.
	_, err = dstWS.ImportPackage(ImportPackageRequest{Package: exp.Package, ConflictPolicy: "fail"})
	wantErr(t, err, "already in use")

	// CodeOverrides pins exact target code.
	res, err := dstWS.ImportPackage(ImportPackageRequest{
		Package:       exp.Package,
		CodeOverrides: map[string]int32{swordPath: 55555},
	})
	must(t, err)
	if len(res.Entries) != 1 || res.Entries[0].NewCode != 55555 {
		t.Fatalf("expected code override 55555, got %+v", res.Entries)
	}

	// Unencodable simplified-only Chinese text must fail cleanly when importing into Big5 (TW) PVF...
	cnPkg := &pvfpkg.Package{
		Manifest: pvfpkg.Manifest{
			FormatVersion: pvfpkg.FormatVersion,
			ID:            "cn-only",
			Name:          "简体装备",
			Entries:       []pvfpkg.EntrySpec{{Registry: "equipment", Code: 60001, Path: "equipment/weapon/cn.equ"}},
			Files:         []pvfpkg.FileSpec{{Path: "equipment/weapon/cn.equ", Format: pvfpkg.FormatScript}},
		},
		Files: map[string][]byte{
			"equipment/weapon/cn.equ": []byte("#PVF_File\r\n[name]\r\n`无影剑-战神礼盒装备`\r\n[rarity]\r\n4\r\n[minimum level]\r\n55\r\n[equipment type]\r\n`[weapon]`\r\n"),
		},
	}
	_, err = dstWS.ImportPackage(ImportPackageRequest{Package: cnPkg})
	wantErr(t, err, "cannot be encoded as tw")

	// ...and succeed cleanly with AutoConvertZH=true, converting only unencodable simplified runes!
	zhRes, err := dstWS.ImportPackage(ImportPackageRequest{Package: cnPkg, AutoConvertZH: true})
	must(t, err)
	if zhRes.ConvertedZHCount < 5 {
		t.Fatalf("expected >=5 simplified runes converted for TW/Big5, got %d", zhRes.ConvertedZHCount)
	}
	cnRaw, err := dstWS.ReadFile("equipment/weapon/cn.equ")
	must(t, err)
	cnDec, err := pvf.Decompile(cnRaw, dstWS.StringTable(), dstWS.StringView())
	must(t, err)
	if !strings.Contains(cnDec, "無影劍-戰神禮盒裝備") {
		t.Fatalf("expected Traditional Big5 name after AutoConvertZH, got:\n%s", cnDec)
	}
	if val := dstWS.Validate(); !val.OK {
		t.Fatalf("validation failed after AutoConvertZH import: %+v", val.Issues)
	}
}

func formatCode(code int32) string {
	return strconv.FormatInt(int64(code), 10)
}

func makeSyntheticIMGv2() []byte {
	// Valid Neople Img File v2 header (32 bytes) with 0 frames.
	buf := make([]byte, 32)
	copy(buf[0:16], "Neople Img File\x00")
	binary.LittleEndian.PutUint32(buf[16:20], 0) // index size
	binary.LittleEndian.PutUint32(buf[20:24], 0) // reserved
	binary.LittleEndian.PutUint32(buf[24:28], 2) // version = 2
	binary.LittleEndian.PutUint32(buf[28:32], 0) // frame count = 0
	return buf
}
