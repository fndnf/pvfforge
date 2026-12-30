package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"
	"time"
	"unicode"

	"pvfforge/internal/pvf"
)

type txn struct {
	w     *Workspace
	enc   pvf.Encoding
	st    *pvf.StringTable
	files map[string]txnFile
	order []string

	strBase    int
	pending    []string
	pendingIdx map[string]uint32

	guardStrict bool
	guardAck    string
}

type txnFile struct {
	data    []byte
	deleted bool
	origin  []byte
	restore bool
	state   *StagedFile
}

func (w *Workspace) begin() *txn {
	st := w.StringTable()
	return &txn{
		w: w, enc: w.Encoding(), st: st, strBase: st.Count(),
		files: make(map[string]txnFile), pendingIdx: make(map[string]uint32),
	}
}

func (tx *txn) set(path string, f txnFile) {
	if _, seen := tx.files[path]; !seen {
		tx.order = append(tx.order, path)
	}
	tx.files[path] = f
}

func (tx *txn) put(path string, data []byte) { tx.set(path, txnFile{data: data}) }
func (tx *txn) del(path string)              { tx.set(path, txnFile{deleted: true}) }

func (tx *txn) read(path string) ([]byte, error) {
	f, ok := tx.files[path]
	switch {
	case !ok:
		return tx.w.ReadFile(path)
	case f.deleted:
		return nil, os.ErrNotExist
	case f.restore && f.state == nil:
		return tx.w.Archive().ReadFile(path)
	case f.restore:
		return tx.w.readStaged(f.state)
	}
	return f.data, nil
}

func (tx *txn) has(path string) bool {
	if _, ok := tx.files[path]; ok {
		_, err := tx.read(path)
		return !errors.Is(err, os.ErrNotExist)
	}
	return tx.w.Has(path)
}

func (tx *txn) mustRead(path string) ([]byte, error) {
	raw, err := tx.read(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%q does not exist in the workspace: %w", path, err)
	}
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", path, err)
	}
	return raw, nil
}

func (tx *txn) str(idx uint32) (string, bool) {
	if i := int(idx) - tx.strBase; i >= 0 {
		if i < len(tx.pending) {
			return tx.pending[i], true
		}
		return "", false
	}
	return tx.st.Get(int(idx))
}

func (tx *txn) intern(s string) (uint32, error) {
	if strings.ContainsRune(s, unicode.ReplacementChar) {
		return 0, fmt.Errorf("%s contains U+FFFD, the mark of text that was decoded with the wrong encoding", quoteShort(s))
	}
	if strings.ContainsRune(s, 0) {
		return 0, fmt.Errorf("%s contains a NUL character", quoteShort(s))
	}
	if i := tx.st.Lookup(s); i >= 0 {
		return uint32(i), nil
	}
	if i, ok := tx.pendingIdx[s]; ok {
		return i, nil
	}
	if err := checkEncodable(s, tx.enc); err != nil {
		return 0, err
	}
	i := uint32(tx.strBase + len(tx.pending))
	tx.pending = append(tx.pending, s)
	tx.pendingIdx[s] = i
	return i, nil
}

func checkEncodable(s string, enc pvf.Encoding) error {
	raw, err := pvf.EncodeTextStrict(s, enc)
	if err != nil {
		for _, r := range s {
			if _, rerr := pvf.EncodeTextStrict(string(r), enc); rerr != nil {
				return fmt.Errorf("%s cannot be encoded as %s: character %q (U+%04X) is not representable", quoteShort(s), enc, r, r)
			}
		}
		return err
	}
	if back, _ := pvf.DecodeText(raw, enc); back != s {
		return fmt.Errorf("%s does not survive a round trip through %s", quoteShort(s), enc)
	}
	return nil
}

func quoteShort(s string) string {
	if rs := []rune(s); len(rs) > 60 {
		s = string(rs[:60]) + "..."
	}
	return fmt.Sprintf("%q", s)
}

func (tx *txn) commit(kind, note, reverts string) (*Operation, error) {
	w := tx.w
	base := w.Archive()
	now := time.Now().UTC()
	op := &Operation{Seq: w.seq + 1, ID: opID(w.seq + 1), Kind: kind, Note: note, Time: now, Reverts: reverts}
	files := maps.Clone(w.files)

	if err := w.checkUnchangedOnDisk(); err != nil {
		return nil, err
	}
	if err := w.ensureDirs(); err != nil {
		return nil, err
	}
	for _, p := range tx.order {
		before := w.files[p]
		after, err := tx.stagedState(base, p, tx.files[p], before, now)
		if err != nil {
			return nil, err
		}
		if sameState(before, after) {
			continue
		}
		if f := tx.files[p]; after != nil && !f.restore {
			if err := base.CheckOverride(pvf.FileOverride{Path: p, Data: f.data, Deleted: f.deleted}); err != nil {
				return nil, err
			}
		}
		op.Changes = append(op.Changes, Change{Path: p, Before: before, After: after})
		if after == nil {
			delete(files, p)
		} else {
			files[p] = after
		}
	}
	if len(op.Changes) == 0 && reverts == "" {
		return nil, nil
	}
	if !isExemptGuardKind(kind) {
		if err := tx.checkGuards(kind); err != nil {
			return nil, err
		}
	}

	history := append(w.history[:len(w.history):len(w.history)], op)
	if err := w.persist(w.baseInfo, files, history, op.Seq, append(w.addedStrings(), tx.pending...)); err != nil {
		return nil, err
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	for _, s := range tx.pending {
		if _, err := w.st.Intern(s); err != nil {
			return nil, fmt.Errorf("intern %q: %w", s, err)
		}
	}
	w.files, w.history, w.seq = files, history, op.Seq
	markRolledBack(w.history)
	w.gen++
	for _, c := range op.Changes {
		if affectsStringView(c.Path) {
			w.refreshStringView()
			break
		}
	}
	return op, nil
}

func (tx *txn) stagedState(base *pvf.Archive, path string, f txnFile, before *StagedFile, now time.Time) (*StagedFile, error) {
	inBase := base.Has(path)
	switch {
	case f.restore:
		return f.state, nil
	case f.deleted && inBase:
		return &StagedFile{Path: path, Action: ActionDelete, UpdatedAt: now}, nil
	case f.deleted:
		return nil, nil
	}
	out := &StagedFile{Path: path, Action: ActionAdd, Size: len(f.data), UpdatedAt: now}
	if inBase {
		out.Action = ActionModify
		orig, err := base.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read base %q: %w", path, err)
		}
		if bytes.Equal(orig, f.data) {
			return nil, nil
		}
	}
	var err error
	if out.BlobHash, err = tx.w.writeBlob(f.data); err != nil {
		return nil, err
	}
	if f.origin != nil {
		if out.OriginHash, err = tx.w.writeBlob(f.origin); err != nil {
			return nil, err
		}
	} else if before != nil {
		out.OriginHash = before.OriginHash
	}
	return out, nil
}

func (w *Workspace) checkPath(path string) (string, error) {
	norm := pvf.NormalizePath(path)
	if norm == "" {
		return "", errors.New("path is required")
	}
	if norm == stringTablePath {
		return "", fmt.Errorf("%s is maintained automatically and cannot be edited directly", stringTablePath)
	}
	if w.Archive().Has(norm) {
		return norm, nil
	}
	for _, seg := range strings.Split(norm, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", fmt.Errorf("invalid path %q", path)
		}
	}
	if strings.ContainsFunc(norm, unicode.IsControl) || strings.Contains(norm, "`") {
		return "", fmt.Errorf("path %q contains invalid characters", path)
	}
	raw, err := pvf.EncodeFileName(norm)
	if err != nil {
		return "", fmt.Errorf("path %q cannot be stored in a PVF file name: %w", path, err)
	}
	if pvf.DecodeFileName(raw) != norm {
		return "", fmt.Errorf("path %q does not survive PVF file name encoding", path)
	}
	return norm, nil
}
