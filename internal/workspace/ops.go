package workspace

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"pvfforge/internal/pvf"
)

func floatToken(f float32) pvf.Token {
	return pvf.Token{Type: pvf.TokenFloat, Value: math.Float32bits(f)}
}

func (w *Workspace) StageRaw(path string, data []byte, note string) error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	norm, err := w.checkPath(path)
	if err != nil {
		return err
	}
	tx := w.begin()
	tx.put(norm, append([]byte{}, data...))
	_, err = tx.commit(opStageRaw, note, "")
	return err
}

func (w *Workspace) StageScriptText(path string, text string, note string) error {
	return w.StageScriptTextGuarded(path, text, note, GuardOptions{})
}

func (w *Workspace) StageScriptTextGuarded(path string, text string, note string, guard GuardOptions) error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	norm, err := w.checkPath(path)
	if err != nil {
		return err
	}
	tx := w.begin()
	tx.guardStrict, tx.guardAck = guard.Strict, guard.Ack
	data, err := tx.encodeText(norm, text)
	if err != nil {
		return err
	}
	tx.put(norm, data)
	_, err = tx.commit(opStageText, note, "")
	return err
}

type TextFile struct {
	Path string
	Text string
}

func (w *Workspace) StageScriptTextBatchGuarded(files []TextFile, note string, guard GuardOptions) error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	tx := w.begin()
	tx.guardStrict, tx.guardAck = guard.Strict, guard.Ack
	for _, f := range files {
		norm, err := w.checkPath(f.Path)
		if err != nil {
			return err
		}
		data, err := tx.encodeText(norm, f.Text)
		if err != nil {
			return err
		}
		tx.put(norm, data)
	}
	_, err := tx.commit(opStageText, note, "")
	return err
}

func (w *Workspace) StageDelete(path string, note string) error {
	return w.StageDeleteBatchGuarded([]string{path}, note, GuardOptions{})
}

func (w *Workspace) StageDeleteGuarded(path string, note string, guard GuardOptions) error {
	return w.StageDeleteBatchGuarded([]string{path}, note, guard)
}

func (w *Workspace) StageDeleteBatch(paths []string, note string) error {
	return w.StageDeleteBatchGuarded(paths, note, GuardOptions{})
}

func (w *Workspace) StageDeleteBatchGuarded(paths []string, note string, guard GuardOptions) error {
	if len(paths) == 0 {
		return nil
	}
	w.opMu.Lock()
	defer w.opMu.Unlock()
	tx := w.begin()
	tx.guardStrict, tx.guardAck = guard.Strict, guard.Ack
	seen := make(map[string]bool, len(paths))
	for _, path := range paths {
		norm, err := w.checkPath(path)
		if err != nil {
			return err
		}
		if seen[norm] {
			continue
		}
		seen[norm] = true
		if !tx.has(norm) {
			return fmt.Errorf("%q does not exist in the workspace", norm)
		}
		tx.del(norm)
	}
	_, err := tx.commit(opStageDelete, note, "")
	return err
}

func (w *Workspace) StagePatchFields(path string, patches []FieldPatch, note string) error {
	return w.StagePatchFieldsGuarded(path, patches, note, GuardOptions{})
}

func (w *Workspace) StagePatchFieldsGuarded(path string, patches []FieldPatch, note string, guard GuardOptions) error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	norm, err := w.checkPath(path)
	if err != nil {
		return err
	}
	tx := w.begin()
	tx.guardStrict, tx.guardAck = guard.Strict, guard.Ack
	raw, err := tx.mustRead(norm)
	if err != nil {
		return err
	}
	data, err := tx.patchFields(norm, raw, patches)
	if err != nil {
		return err
	}
	tx.put(norm, data)
	_, err = tx.commit(opPatchFields, note, "")
	return err
}

func (w *Workspace) StagePatchLst(lstPath string, ops []pvf.LstPatchOp, note string) error {
	return w.StagePatchLstGuarded(lstPath, ops, note, GuardOptions{})
}

func (w *Workspace) StagePatchLstGuarded(lstPath string, ops []pvf.LstPatchOp, note string, guard GuardOptions) error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	norm, err := w.checkPath(lstPath)
	if err != nil {
		return err
	}
	if !strings.HasSuffix(norm, ".lst") {
		return fmt.Errorf("%q is not a .lst registry", norm)
	}
	tx := w.begin()
	tx.guardStrict, tx.guardAck = guard.Strict, guard.Ack
	d, err := tx.openLst(norm)
	if err != nil {
		return err
	}
	if err := tx.applyLstOps(d, ops); err != nil {
		return err
	}
	if err := tx.saveLst(d); err != nil {
		return err
	}
	_, err = tx.commit(opPatchLst, note, "")
	return err
}

func (w *Workspace) RollbackFile(path string) error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	norm := pvf.NormalizePath(path)
	if _, ok := w.files[norm]; !ok {
		return fmt.Errorf("%w: %q", ErrNotStaged, norm)
	}
	tx := w.begin()
	tx.set(norm, txnFile{restore: true})
	_, err := tx.commit(opRollbackFile, "rollback "+norm, "")
	return err
}

func (w *Workspace) RollbackOp(opID string) error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	var op *Operation
	for _, h := range w.history {
		if h.ID == opID {
			op = h
			break
		}
	}
	switch {
	case op == nil:
		return fmt.Errorf("operation %q not found", opID)
	case op.isBarrier():
		return fmt.Errorf("operation %q (%s) cannot be rolled back", opID, op.Kind)
	case op.RolledBack:
		return fmt.Errorf("operation %q is already rolled back", opID)
	}

	tx := w.begin()
	var conflicts []string
	for _, c := range op.Changes {
		cur := w.files[c.Path]
		switch {
		case sameState(cur, c.After):
			tx.set(c.Path, txnFile{restore: true, state: c.Before})
		case sameState(cur, c.Before):
		case strings.HasSuffix(c.Path, ".lst"):
			if err := tx.revertLst(c, cur); err != nil {
				conflicts = append(conflicts, fmt.Sprintf("%s (%v)", c.Path, err))
			}
		default:
			conflicts = append(conflicts, fmt.Sprintf("%s (changed by %s)", c.Path, strings.Join(w.laterEditors(op, c.Path), ", ")))
		}
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("%w: %s; roll back the later operations first", ErrRollbackConflict, strings.Join(conflicts, "; "))
	}
	_, err := tx.commit(opRollbackOp, "rollback "+opID, opID)
	return err
}

func (w *Workspace) laterEditors(op *Operation, path string) []string {
	var ids []string
	for _, h := range w.history {
		if h.Seq <= op.Seq || h.RolledBack || h.Reverts != "" {
			continue
		}
		for _, c := range h.Changes {
			if c.Path == path {
				ids = append(ids, h.ID)
				break
			}
		}
	}
	return ids
}

func (tx *txn) revertLst(c Change, cur *StagedFile) error {
	open := func(state *StagedFile) (*lstDoc, error) {
		var raw []byte
		var err error
		if state == nil {
			raw, err = tx.w.Archive().ReadFile(c.Path)
		} else {
			raw, err = tx.w.readStaged(state)
		}
		if err != nil {
			return nil, errors.New("registry was added or deleted")
		}
		return tx.parseLst(c.Path, raw)
	}
	before, err := open(c.Before)
	if err != nil {
		return err
	}
	after, err := open(c.After)
	if err != nil {
		return err
	}
	now, err := open(cur)
	if err != nil {
		return err
	}

	codes := make(map[int32]bool)
	for code := range before.byCode {
		codes[code] = true
	}
	for code := range after.byCode {
		codes[code] = true
	}
	for _, e := range append(before.entries(), after.entries()...) {
		code := e.Code
		if !codes[code] {
			continue
		}
		delete(codes, code)
		oldRel, inOld := before.lookup(code)
		newRel, inNew := after.lookup(code)
		if inOld == inNew && oldRel == newRel {
			continue
		}
		if rel, ok := now.lookup(code); ok != inNew || rel != newRel {
			return fmt.Errorf("code %d was changed again", code)
		}
		if inOld {
			now.set(code, oldRel)
		} else {
			now.remove(code)
		}
	}
	return tx.saveLst(now)
}

func (w *Workspace) RollbackAll() error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	if len(w.files) == 0 && w.StringTable().Count() == w.baseInfo.StringCount {
		return nil
	}
	if err := w.checkUnchangedOnDisk(); err != nil {
		return err
	}
	return w.reset(opRollbackAll, "", w.base, w.baseInfo)
}
