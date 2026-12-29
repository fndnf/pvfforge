package app

import (
	"errors"
	"path/filepath"
	"testing"

	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

func TestServiceLifecycle(t *testing.T) {
	tmpDir := t.TempDir()
	st := pvf.NewStringTable(pvf.EncodingUTF8)
	equBin, errs := pvf.Compile("#PVF_File\r\n[name]\r\n`测试长剑`\r\n[rarity]\r\n4\r\n[minimum level]\r\n60\r\n[equipment physical attack]\r\n700\t750\r\n[icon]\r\n`item/weapon/sword.img`\t3\r\n", st, false)
	if len(errs) > 0 {
		t.Fatalf("compile: %v", errs)
	}
	lstBin, err := pvf.EncodeLst([]pvf.LstEntry{{Code: 20001, RelPath: "weapon/test.equ"}}, st)
	if err != nil {
		t.Fatalf("encode lst: %v", err)
	}
	pvfPath := filepath.Join(tmpDir, "Script.pvf")
	if err := pvf.CreateSyntheticArchive(pvfPath, nil, 1, map[string][]byte{
		"stringtable.bin":           st.Encode(),
		"equipment/equipment.lst":   lstBin,
		"equipment/weapon/test.equ": equBin,
	}); err != nil {
		t.Fatalf("create archive: %v", err)
	}

	svc := New(Config{
		PVFPath:    pvfPath,
		SessionDir: filepath.Join(tmpDir, "session"),
		Encoding:   pvf.EncodingUTF8,
	}, filepath.Join(tmpDir, "config.json"))
	defer svc.Close()

	if err := svc.OpenFromConfig(); err != nil {
		t.Fatalf("OpenFromConfig: %v", err)
	}
	info := svc.Info(true)
	if info.FileCount != 3 || info.RegistryCount != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	detail, err := svc.GetItemDetail("equipment/weapon/test.equ")
	if err != nil {
		t.Fatalf("GetItemDetail: %v", err)
	}
	if detail.Summary.Name != "测试长剑" || detail.Summary.Rarity != 4 || len(detail.BaseStats) == 0 {
		t.Fatalf("unexpected detail: %+v", detail)
	}
}

func TestAutoEncodingKeepsStagedChanges(t *testing.T) {
	dir := t.TempDir()
	path, session := filepath.Join(dir, "Script.pvf"), filepath.Join(dir, "session")
	if err := pvf.CreateSyntheticArchive(path, nil, 1, map[string][]byte{"sqr/a.nut": []byte("x = 1;")}); err != nil {
		t.Fatal(err)
	}
	svc := New(Config{}, filepath.Join(dir, "config.json"))
	defer svc.Close()

	// The archive has no text to judge, so auto resolves to tw, unlike the session.
	if err := svc.OpenPVF(path, "", session, pvf.EncodingCN); err != nil {
		t.Fatal(err)
	}
	ws, err := svc.Workspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.StageScriptText("sqr/a.nut", "x = 2;", ""); err != nil {
		t.Fatal(err)
	}
	if err := svc.OpenPVF(path, "", session, pvf.EncodingAuto); err != nil {
		t.Fatalf("auto must fall back to the encoding of the session: %v", err)
	}
	if ws, err = svc.Workspace(); err != nil || ws.Encoding() != pvf.EncodingCN || ws.Status().Modified != 1 {
		t.Errorf("err=%v status=%+v", err, ws.Status())
	}
	var mismatch *workspace.EncodingMismatchError
	if err := svc.OpenPVF(path, "", session, pvf.EncodingTW); !errors.As(err, &mismatch) {
		t.Errorf("explicit other encoding: %v", err)
	}
}
