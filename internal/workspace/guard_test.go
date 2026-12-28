package workspace

import (
	"errors"
	"strings"
	"testing"

	"pvfforge/internal/pvf"
)

func TestGuardRedTeamSuite(t *testing.T) {
	f := baseFixture()
	f.lst["appendage/appendage.lst"] = []pvf.LstEntry{{Code: 147, RelPath: "shared_buff.apd"}}
	f.texts["appendage/shared_buff.apd"] = "#PVF_File\r\n[name]\r\n`Shared Buff`\r\n[physical attack]\r\n10\r\n"
	f.texts[swordPath] = "#PVF_File\r\n[name]\r\n`Sword`\r\n[price]\r\n100\r\n[need material]\r\n10003\t10\r\n[need material]\r\n10003\t50\r\n[appendage]\r\n147\r\n"
	f.texts[axePath] = "#PVF_File\r\n[name]\r\n`Axe`\r\n[price]\r\n200\r\n[appendage]\r\n147\r\n"
	f.texts["n_quest/party.qst"] = "#PVF_File\r\n[type]\r\n`[condition under clear]`\r\n[sub type]\r\n5\r\n[int data]\r\n100\t3\t2\r\n[/int data]\r\n"
	f.texts["etc/emblem_compound.etc"] = "#PVF_File\r\n[emblem compound result]\r\n1\t10\t20\t30\t40\t50\r\n2\t10\t20\t30\t40\t50\r\n[/emblem compound result]\r\n"
	f.raw["sqr/skill.nut"] = []byte("function onProc(obj) {\n    local s = \"ignore { in string\";\n    return 1;\n}\n")

	w := openWS(t, t.TempDir(), f.build(t, "Script.pvf"), nil)
	strict := GuardOptions{Strict: true}

	err := w.StagePatchFieldsGuarded(swordPath, []FieldPatch{{Section: "[need material]", Ints: []int32{10003, 99}}}, "", strict)
	if err == nil || !strings.Contains(err.Error(), "appears 2 times") {
		t.Fatalf("expected duplicate section rejection, got: %v", err)
	}
	must(t, w.StagePatchFieldsGuarded(swordPath, []FieldPatch{{Section: "[need material]", Ints: []int32{10003, 99}, Duplicates: "collapse"}}, "", strict))
	gotSword := text(t, w, swordPath)
	if strings.Count(gotSword, "[need material]") != 1 || !strings.Contains(gotSword, "99") {
		t.Fatalf("expected single collapsed [need material] with 99, got:\n%s", gotSword)
	}

	err = w.StagePatchLstGuarded(equipmentLst, []pvf.LstPatchOp{{Action: "add", Code: 10003, RelPath: "weapon/sword.equ"}}, "", strict)
	if err == nil || !strings.Contains(err.Error(), "collides with") {
		t.Fatalf("expected equipment/stackable collision rejection, got: %v", err)
	}

	err = w.StagePatchLstGuarded(equipmentLst, []pvf.LstPatchOp{{Action: "add", Code: 10001, RelPath: "weapon/axe.equ"}}, "", strict)
	if err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("expected lst add rejection, got: %v", err)
	}
	err = w.StagePatchLstGuarded(equipmentLst, []pvf.LstPatchOp{{Action: "set", Code: 10001, RelPath: "weapon/axe.equ"}}, "", strict)
	if err == nil || !strings.Contains(err.Error(), "old_path") {
		t.Fatalf("expected strict lst repoint old_path requirement, got: %v", err)
	}

	err = w.StagePatchFieldsGuarded("n_quest/party.qst", []FieldPatch{{Section: "[int data]", Ints: []int32{100, 3, 2, 101, 3, 2}}}, "", strict)
	if err == nil || !strings.Contains(err.Error(), "requires exactly 3 integers") {
		t.Fatalf("expected quest sub type 5 rejection, got: %v", err)
	}

	err = w.StageScriptTextGuarded("sqr/skill.nut", "function onProc(obj) {\n    return 1;\n", "", strict)
	if err == nil || !strings.Contains(err.Error(), "unclosed '{'") {
		t.Fatalf("expected .nut brace rejection, got: %v", err)
	}
	must(t, w.StageScriptTextGuarded("sqr/skill.nut", "function onProc(obj) {\n    // comment }\n    local s = \"{\";\n    return 2;\n}\n", "", strict))

	err = w.StageDeleteGuarded("appendage/shared_buff.apd", "", strict)
	var ge *GuardError
	if !errors.As(err, &ge) || ge.Code != "referenced_delete" || ge.RefCount != 2 || !strings.HasPrefix(ge.Ack, "delete:") {
		t.Fatalf("expected referenced_delete GuardError, got: %v", err)
	}

	err = w.StageScriptTextGuarded(axePath, "#PVF_File\r\n[name]\r\n`Axe`\r\n", "", strict)
	if !errors.As(err, &ge) || ge.Code != "dropped_sections" || len(ge.DroppedSections) == 0 {
		t.Fatalf("expected dropped_sections GuardError, got: %v", err)
	}

	err = w.StagePatchFieldsGuarded("appendage/shared_buff.apd", []FieldPatch{{Section: "[physical attack]", Ints: []int32{999}}}, "", strict)
	if !errors.As(err, &ge) || ge.Code != "shared_asset" || ge.RefCount != 2 || !strings.Contains(ge.Alternative, "pvf_fork_asset") {
		t.Fatalf("expected shared_asset GuardError, got: %v", err)
	}

	forkRes, err := w.ForkAsset(ForkAssetRequest{
		AssetPath:  "appendage/shared_buff.apd",
		TargetPath: swordPath,
		Patches:    []FieldPatch{{Section: "[physical attack]", Ints: []int32{999}}},
	})
	must(t, err)
	if forkRes.OldCode != 147 || forkRes.NewCode == 147 || forkRes.Repointed != 1 {
		t.Fatalf("unexpected forkRes: %+v", forkRes)
	}
	if !strings.Contains(text(t, w, "appendage/shared_buff.apd"), "10") {
		t.Fatal("original shared_buff.apd should remain untouched")
	}
	if !strings.Contains(text(t, w, forkRes.NewAssetPath), "999") {
		t.Fatalf("forked asset should contain 999:\n%s", text(t, w, forkRes.NewAssetPath))
	}
	if !strings.Contains(text(t, w, axePath), "147") {
		t.Fatal("axePath should still point to original code 147")
	}

	err = w.StagePatchFieldsGuarded("etc/emblem_compound.etc", []FieldPatch{{
		Section: "[emblem compound result]",
		Ints:    []int32{1, 10, 20, 30, 40, 50, 1, 10, 20, 30, 40, 50},
	}}, "", strict)
	if err == nil || !strings.Contains(err.Error(), "duplicate grade 1") {
		t.Fatalf("expected duplicate grade rejection, got: %v", err)
	}

	wantValid(t, w)
}

func TestPvfTextLintAndWriteGate(t *testing.T) {
	f := baseFixture()
	f.raw["sqr/proc.nut"] = []byte("function onAttack(obj) {\n    local x = 1;\n    return x;\n}\n")
	var tbl strings.Builder
	for i := 1; i <= 12; i++ {
		tbl.WriteString("100\t200\t300\n")
	}
	f.raw["etc/rates.tbl"] = []byte(tbl.String())
	f.texts["etc/independent_drop.etc"] = "#PVF_File\r\n[independent drop]\r\n" +
		"0\t61165\t0\t1000000\t1000000\t1000000\t1000000\t1000000\t1\t2\t3\t4\t4\t0\t0\t-1\t1\r\n" +
		"[list]\r\n10003\t1000\r\n[/list]\r\n[/independent drop]\r\n"

	w := openWS(t, t.TempDir(), f.build(t, "Script.pvf"), nil)
	var ge *GuardError

	flat := strings.Repeat("local a = 1; ", 30)
	err := w.StageScriptText("sqr/proc.nut", flat, "")
	if !errors.As(err, &ge) || ge.Code != IssueCollapsedNewlines {
		t.Fatalf("expected collapsed_newlines GuardError, got: %v", err)
	}

	compressed := "function onAttack(obj) {\n    local a = 1; local b = 2; local c = 3; local d = obj.getLevel(); return a + b + c + d;\n}\n"
	err = w.StageScriptText("sqr/proc.nut", compressed, "")
	if !errors.As(err, &ge) || ge.Code != IssueCompressedNut {
		t.Fatalf("expected compressed_nut GuardError, got: %v", err)
	}

	forLoop := "function onAttack(obj) {\n    for (local i = 0; i < 10; i++) {\n        obj.sendPacket(i);\n    }\n    return 1;\n}\n"
	must(t, w.StageScriptText("sqr/proc.nut", forLoop, ""))

	err = w.StageScriptText(swordPath, "#PVF_File\r\n[name]\r\n`broken\r\n[usable job]\r\n`[swordman]`\r\n[/usable job]\r\n", "")
	if !errors.As(err, &ge) || ge.Code != IssueBacktickUnbalanced {
		t.Fatalf("expected backtick_unbalanced GuardError, got: %v", err)
	}

	sword := text(t, w, swordPath)
	err = w.StageScriptText(swordPath, strings.Replace(sword, "[pvp]", "", 1), "")
	if !errors.As(err, &ge) || ge.Code != IssueSyntax {
		t.Fatalf("expected syntax GuardError for orphan [/pvp], got: %v", err)
	}
	err = w.StageScriptText(swordPath, strings.Replace(sword, "[/usable job]", "", 1), "")
	if !errors.As(err, &ge) || ge.Code != IssueSyntax {
		t.Fatalf("expected syntax GuardError for unclosed [usable job], got: %v", err)
	}

	drifted := tbl.String() + "100\t200\n"
	err = w.StageScriptText("etc/rates.tbl", drifted, "")
	if !errors.As(err, &ge) || ge.Code != IssueColumnMismatch || !strings.Contains(err.Error(), "line 13") {
		t.Fatalf("expected column_mismatch GuardError on line 13, got: %v", err)
	}
	must(t, w.StageScriptText("etc/rates.tbl", tbl.String()+"100\t200\t400\n", ""))

	badRule := "#PVF_File\r\n[independent drop]\r\n" +
		"0\t61165\t0\t1000000\t1000000\t1000000\t1000000\t1000000\t1\t2\t3\t4\t4\t0\t0\t-1\r\n" +
		"[list]\r\n10003\t1000\r\n[/list]\r\n[/independent drop]\r\n"
	err = w.StageScriptText("etc/independent_drop.etc", badRule, "")
	if !errors.As(err, &ge) || ge.Code != IssueColumnMismatch || !strings.Contains(err.Error(), "17") {
		t.Fatalf("expected 17-column independent_drop rejection, got: %v", err)
	}
	badList := "#PVF_File\r\n[independent drop]\r\n" +
		"0\t61165\t0\t1000000\t1000000\t1000000\t1000000\t1000000\t1\t2\t3\t4\t4\t0\t0\t-1\t1\r\n" +
		"[list]\r\n10003\t1000\t9999\r\n[/list]\r\n[/independent drop]\r\n"
	err = w.StageScriptText("etc/independent_drop.etc", badList, "")
	if !errors.As(err, &ge) || ge.Code != IssueColumnMismatch || !strings.Contains(err.Error(), "[list]") {
		t.Fatalf("expected [list] column mismatch rejection, got: %v", err)
	}
	goodDrop := "#PVF_File\r\n[independent drop]\r\n" +
		"0\t61165\t0\t1000000\t1000000\t1000000\t1000000\t1000000\t1\t2\t3\t4\t4\t0\t0\t-1\t1\r\n" +
		"[list]\r\n10003\t1000\t10001\t500\r\n[/list]\r\n[/independent drop]\r\n"
	must(t, w.StageScriptText("etc/independent_drop.etc", goodDrop, ""))

	dupLst := "#PVF_File\r\n10003\t`potion.stk`\r\n10003\t`potion.stk`\r\n"
	err = w.StageScriptText(stackableLst, dupLst, "")
	if !errors.As(err, &ge) || ge.Code != IssueLstDuplicate {
		t.Fatalf("expected lst_duplicate GuardError, got: %v", err)
	}

	wantValid(t, w)
}
