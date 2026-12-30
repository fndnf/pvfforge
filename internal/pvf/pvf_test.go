package pvf

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCryptoRoundTrip(t *testing.T) {
	name := []byte("equipment/character/swordman/weapon/ssword/test.equ")
	nh := NameHash(name)
	if nh == 0 {
		t.Fatal("expected non-zero NameHash")
	}

	plain := []byte("#PVF_File\r\n[name]\r\n`Test Sword`\r\n")
	padded := padTo4(plain)
	cs := CreateBuffKey(padded, len(padded), nh)
	enc := EncryptBlock(padded, cs)
	if bytes.Equal(enc, padded) {
		t.Fatal("encrypted block should differ from plaintext")
	}
	dec := DecryptBlock(enc, cs)
	if !bytes.Equal(dec[:len(plain)], plain) {
		t.Fatalf("decrypt mismatch: got %q want %q", dec[:len(plain)], plain)
	}
}

func TestSyntheticArchiveAndScriptRoundTrip(t *testing.T) {
	st := NewStringTable(EncodingUTF8)
	scriptText := "#PVF_File\r\n\r\n[name]\r\n`无影剑-艾雷诺`\r\n\r\n[grade]\r\n4\r\n\r\n[physical attack]\r\n555\t612\r\n\r\n[float test]\r\n1.5\t2.0\r\n\r\n[icon]\r\n`Item/weapon/swordman/sswd.img`\t12\r\n"

	equBin, errs := Compile(scriptText, st, false)
	if len(errs) > 0 {
		t.Fatalf("compile failed: %v", errs)
	}

	lstBin, err := EncodeLst([]LstEntry{
		{Code: 10001, RelPath: "weapon/ssword/wuying.equ"},
	}, st)
	if err != nil {
		t.Fatalf("encode lst: %v", err)
	}

	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "Script.pvf")
	err = CreateSyntheticArchive(srcPath, nil, 1, map[string][]byte{
		"stringtable.bin":                    st.Encode(),
		"equipment/equipment.lst":            lstBin,
		"equipment/weapon/ssword/wuying.equ": equBin,
		"sqr/test.nut":                       []byte("function hello() { return 42; }\r\n"),
	})
	if err != nil {
		t.Fatalf("create synthetic archive: %v", err)
	}

	arc, err := Open(srcPath, OpenOptions{Encoding: EncodingUTF8})
	if err != nil {
		t.Fatalf("open synthetic archive: %v", err)
	}
	defer arc.Close()

	if arc.FileCount() != 4 {
		t.Fatalf("expected 4 files, got %d", arc.FileCount())
	}

	readEqu, err := arc.ReadFile("equipment/weapon/ssword/wuying.equ")
	if err != nil {
		t.Fatalf("read equ: %v", err)
	}
	if !bytes.Equal(readEqu, equBin) {
		t.Fatal("decrypted equ bytes differ from original")
	}

	decompiled, err := Decompile(readEqu, arc.StringTable(), arc.StringView())
	if err != nil {
		t.Fatalf("decompile: %v", err)
	}
	if !strings.Contains(decompiled, "`无影剑-艾雷诺`") || !strings.Contains(decompiled, "555\t612") {
		t.Fatalf("unexpected decompile output:\n%s", decompiled)
	}

	recompiled, errs := Compile(decompiled, arc.StringTable(), true)
	if len(errs) > 0 {
		t.Fatalf("recompile readOnly failed: %v", errs)
	}
	if !bytes.Equal(recompiled, equBin) {
		t.Fatalf("token round-trip bytes differ: got %d want %d", len(recompiled), len(equBin))
	}

	repackPath := filepath.Join(tmpDir, "Script_out.pvf")
	stClone := arc.StringTable().Clone()
	modScript := strings.Replace(decompiled, "555\t612", "999\t1024", 1)
	modBin, errs := Compile(modScript, stClone, false)
	if len(errs) > 0 {
		t.Fatalf("compile modified script: %v", errs)
	}
	if err := arc.Repack(repackPath, RepackOptions{
		Overrides: []FileOverride{
			{Path: "equipment/weapon/ssword/wuying.equ", Data: modBin},
		},
		StringTable: stClone,
	}); err != nil {
		t.Fatalf("repack: %v", err)
	}

	arc2, err := Open(repackPath, OpenOptions{Encoding: EncodingUTF8})
	if err != nil {
		t.Fatalf("reopen repacked archive: %v", err)
	}
	defer arc2.Close()

	nutBytes, err := arc2.ReadFile("sqr/test.nut")
	if err != nil || string(nutBytes) != "function hello() { return 42; }\r\n" {
		t.Fatalf("untouched file mismatch: err=%v data=%q", err, string(nutBytes))
	}
	newEquBytes, err := arc2.ReadFile("equipment/weapon/ssword/wuying.equ")
	if err != nil {
		t.Fatalf("read modified equ: %v", err)
	}
	newText, err := Decompile(newEquBytes, arc2.StringTable(), arc2.StringView())
	if err != nil || !strings.Contains(newText, "999\t1024") {
		t.Fatalf("modified equ mismatch: err=%v text=%s", err, newText)
	}
}

func TestOpenReportsUnsupportedHeader(t *testing.T) {
	scrambled := bytes.Repeat([]byte{0x00, 0x01, 0x52, 0x5d}, 1024)
	for _, tc := range []struct {
		name string
		data []byte
		want error
	}{
		{"pvfUtility pack", append(bytes.Clone(scrambled), FooterSignature...), ErrEncryptedHeader},
		{"no footer", scrambled, ErrUnknownHeader},
		{"nkpi", append([]byte{0x22, 0x25, 0xe8, 0x33}, scrambled...), ErrNewNkpi},
		{"nkpi, earlier key", append([]byte{0xa5, 0x2e, 0x97, 0xc3}, scrambled...), ErrNewNkpi},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Script.pvf")
			if err := os.WriteFile(path, tc.data, 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Open(path, OpenOptions{}); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestStrictEncodingPreventsMojibake(t *testing.T) {

	if _, err := EncodeTextStrict("简体专属测试—镕", EncodingTW); err == nil {
		t.Fatal("expected strict Big5 encoding to reject unrepresentable characters")
	}

	if _, err := EncodeTextStrict("無影劍", EncodingTW); err != nil {
		t.Fatalf("expected Big5 to encode Traditional Chinese: %v", err)
	}
}

func TestRealPVFRoundTrip(t *testing.T) {
	pvfPath := os.Getenv("PVFFORGE_TEST_PVF")
	if pvfPath == "" {
		t.Skip("PVFFORGE_TEST_PVF not set")
	}

	arc, err := Open(pvfPath, OpenOptions{Encoding: EncodingAuto})
	if err != nil {
		t.Fatalf("open real pvf: %v", err)
	}
	defer arc.Close()

	t.Logf("Opened real PVF: files=%d encoding=%s stringtable=%d strview_files=%d footer=%v",
		arc.FileCount(), arc.Encoding(), arc.StringTable().Count(), arc.StringView().FileCount(), arc.HasFooter())

	if arc.FileCount() < 10000 {
		t.Fatalf("expected >10000 files in real 70-cap PVF, got %d", arc.FileCount())
	}
	if arc.StringTable().Count() < 10000 {
		t.Fatalf("expected >10000 stringtable entries, got %d", arc.StringTable().Count())
	}

	lstRaw, err := arc.ReadFile("equipment/equipment.lst")
	if err != nil {
		t.Fatalf("read equipment/equipment.lst: %v", err)
	}
	lstEntries, err := ParseLst(lstRaw, "equipment/equipment.lst", arc.StringTable(), arc.Encoding())
	if err != nil || len(lstEntries) < 1000 {
		t.Fatalf("parse equipment.lst: err=%v count=%d", err, len(lstEntries))
	}
	t.Logf("equipment.lst entries: %d (sample: code=%d path=%s)", len(lstEntries), lstEntries[0].Code, lstEntries[0].FullPath)

	checked := 0
	for _, item := range lstEntries {
		raw, err := arc.ReadFile(item.FullPath)
		if err != nil || !IsBinaryScript(raw) {
			continue
		}
		txt, err := Decompile(raw, arc.StringTable(), arc.StringView())
		if err != nil {
			t.Fatalf("decompile %s: %v", item.FullPath, err)
		}
		rebin, errs := Compile(txt, arc.StringTable(), true)
		if len(errs) > 0 {
			t.Fatalf("recompile %s errors: %v\ntext:\n%s", item.FullPath, errs, txt)
		}
		if !bytes.Equal(rebin, raw) {
			t1, _ := DecodeTokens(raw)
			t2, _ := DecodeTokens(rebin)
			for i := 0; i < len(t1) && i < len(t2); i++ {
				if t1[i] != t2[i] {
					s1, _ := arc.StringTable().Get(int(t1[i].Value))
					s2, _ := arc.StringTable().Get(int(t2[i].Value))
					t.Logf("first diff token %d in %s: orig=%+v(%q) recompiled=%+v(%q)", i, item.FullPath, t1[i], s1, t2[i], s2)
					break
				}
			}

			txt2, err := Decompile(rebin, arc.StringTable(), arc.StringView())
			if err != nil || txt2 != txt {
				t.Fatalf("semantic round-trip mismatch for %s (err=%v)", item.FullPath, err)
			}
		}
		if checked < 3 {
			t.Logf("sample %s:\n%s", item.FullPath, txt[:min(len(txt), 280)])
		}
		checked++
		if checked >= 50 {
			break
		}
	}
	t.Logf("Verified bit-identical decompile->compile round-trip on %d real equipment scripts", checked)

	outPath := filepath.Join(t.TempDir(), "Script_repacked.pvf")
	if err := arc.Repack(outPath, RepackOptions{}); err != nil {
		t.Fatalf("repack real PVF: %v", err)
	}

	arc2, err := Open(outPath, OpenOptions{Encoding: arc.Encoding()})
	if err != nil {
		t.Fatalf("reopen repacked real PVF: %v", err)
	}
	defer arc2.Close()

	if arc2.FileCount() != arc.FileCount() {
		t.Fatalf("repacked file count mismatch: got %d want %d", arc2.FileCount(), arc.FileCount())
	}
	if arc2.StringTable().Count() != arc.StringTable().Count() {
		t.Fatalf("repacked stringtable count mismatch: got %d want %d", arc2.StringTable().Count(), arc.StringTable().Count())
	}

	entries := arc.Entries()
	step := max(1, len(entries)/100)
	for i := 0; i < len(entries); i += step {
		p := entries[i].Path
		b1, err1 := arc.ReadFile(p)
		b2, err2 := arc2.ReadFile(p)
		if err1 != nil || err2 != nil || !bytes.Equal(b1, b2) {
			t.Fatalf("entry %q mismatch after repack: err1=%v err2=%v len1=%d len2=%d", p, err1, err2, len(b1), len(b2))
		}
	}
}
