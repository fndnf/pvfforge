package workspace

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"pvfforge/internal/pvf"
)

// Payloads are stored by content hash rather than PVF virtual path to avoid illegal, reserved, long, or case-colliding NTFS filenames.
const (
	manifestFile = "manifest.json"
	historyFile  = "history.json"
	stringsFile  = "stringtable.json"
	blobsDir     = "blobs"

	storeVersion = 1
)

type Action string

const (
	ActionModify Action = "modify"
	ActionAdd    Action = "add"
	ActionDelete Action = "delete"
)

func (a Action) status() string {
	switch a {
	case ActionAdd:
		return "added"
	case ActionDelete:
		return "deleted"
	}
	return "modified"
}

type StagedFile struct {
	Path      string    `json:"path"`
	Action    Action    `json:"action"`
	BlobHash  string    `json:"blob_hash,omitempty"`
	Size      int       `json:"size"`
	UpdatedAt time.Time `json:"updated_at"`

	OriginHash string `json:"origin_hash,omitempty"`
}

func sameState(a, b *StagedFile) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Action == b.Action && a.BlobHash == b.BlobHash
}

type Change struct {
	Path   string      `json:"path"`
	Before *StagedFile `json:"before,omitempty"`
	After  *StagedFile `json:"after,omitempty"`
}

const (
	opStageRaw     = "stage_raw"
	opStageText    = "stage_text"
	opStageDelete  = "stage_delete"
	opPatchFields  = "patch_fields"
	opPatchLst     = "patch_lst"
	opCreateItem   = "create_item"
	opCloneItem    = "clone_item"
	opForkAsset    = "fork_asset"
	opBatchEdit     = "batch_edit"
	opPort          = "port_from_ref"
	opImportPackage = "import_package"
	opRollbackFile  = "rollback_file"
	opRollbackOp   = "rollback_op"
	opRollbackAll  = "rollback_all"
	opRepackBase   = "repack_original"
)

type Operation struct {
	ID      string    `json:"id"`
	Seq     int64     `json:"seq"`
	Kind    string    `json:"kind"`
	Note    string    `json:"note,omitempty"`
	Time    time.Time `json:"time"`
	Changes []Change  `json:"changes,omitempty"`
	Reverts string    `json:"reverts,omitempty"`

	RolledBack bool `json:"rolled_back,omitempty"`
}

func (op *Operation) isBarrier() bool { return op.Kind == opRollbackAll || op.Kind == opRepackBase }

func markRolledBack(history []*Operation) {
	reverted := make(map[string]bool)
	barrier := false
	for i := len(history) - 1; i >= 0; i-- {
		op := history[i]
		op.RolledBack = barrier || reverted[op.ID]
		if op.isBarrier() {
			barrier = true
			op.RolledBack = false
		}
		if op.Reverts != "" && !op.RolledBack {
			reverted[op.Reverts] = true
		}
	}
}

type baseInfo struct {
	Path        string       `json:"path"`
	Fingerprint string       `json:"fingerprint"`
	Encoding    pvf.Encoding `json:"encoding"`
	StringCount int          `json:"string_count"`
	FileCount   int          `json:"file_count"`
}

type manifest struct {
	Version   int                    `json:"version"`
	Seq       int64                  `json:"seq"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
	Base      baseInfo               `json:"base"`
	Files     map[string]*StagedFile `json:"files"`
}

type stringAdditions struct {
	Version   int          `json:"version"`
	BaseCount int          `json:"base_count"`
	Encoding  pvf.Encoding `json:"encoding"`
	Added     []string     `json:"added"`
}

func describeBase(a *pvf.Archive) baseInfo {
	h := sha256.New()
	h.Write(a.Identity())
	buf := make([]byte, 0, 256)
	for _, e := range a.Entries() {
		buf = append(buf[:0], e.Path...)
		buf = append(buf, 0)
		buf = binary.LittleEndian.AppendUint64(buf, uint64(e.DataLen))
		buf = binary.LittleEndian.AppendUint32(buf, e.Checksum)
		h.Write(buf)
	}
	return baseInfo{
		Path:        a.FilePath(),
		Fingerprint: hex.EncodeToString(h.Sum(nil)),
		Encoding:    a.Encoding(),
		StringCount: a.StringTable().Count(),
		FileCount:   a.FileCount(),
	}
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data, true)
}

func writeFileAtomic(path string, data []byte, sync bool) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = f.Close()
			_ = os.Remove(f.Name())
		}
	}()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if sync {
		if err = f.Sync(); err != nil {
			return err
		}
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (w *Workspace) load() error {
	w.mu.RLock()
	base, info := w.base, w.baseInfo
	w.mu.RUnlock()

	st := base.StringTable().Clone()
	m := manifest{CreatedAt: time.Now().UTC(), Files: map[string]*StagedFile{}}
	var history []*Operation

	err := readJSON(filepath.Join(w.dir, manifestFile), &m)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return fmt.Errorf("load session: %w", err)
	default:
		if err := w.checkManifest(&m, info); err != nil {
			return err
		}
		if m.Base.Fingerprint != info.Fingerprint || m.Base.Encoding != info.Encoding {
			// Nothing is staged, so the session can move to the new content or encoding. Its history
			// refers to files and strings of the old one and cannot be restored.
			break
		}
		if err := w.loadStrings(st, info); err != nil {
			return err
		}
		if err := readJSON(filepath.Join(w.dir, historyFile), &history); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load session history: %w", err)
		}

		for len(history) > 0 && history[len(history)-1].Seq > m.Seq {
			history = history[:len(history)-1]
		}
		markRolledBack(history)
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	w.files, w.history, w.seq, w.createdAt, w.st = m.Files, history, m.Seq, m.CreatedAt, st
	w.gen++
	w.refreshStringView()
	return nil
}

// SetAside renames a session directory so that a new session can start in its place, and returns the
// new path. Nothing is deleted.
func SetAside(dir string) (string, error) {
	stamp := dir + "-old-" + time.Now().Format("20060102-150405")
	to := stamp
	for i := 1; ; i++ {
		_, err := os.Lstat(to)
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err != nil {
			return "", err
		}
		to = fmt.Sprintf("%s-%d", stamp, i)
	}
	if err := os.Rename(dir, to); err != nil {
		return "", fmt.Errorf("set the old session aside: %w", err)
	}
	return to, nil
}

func (w *Workspace) checkManifest(m *manifest, info baseInfo) error {
	if m.Version != storeVersion {
		return fmt.Errorf("session %q uses unsupported format version %d", w.dir, m.Version)
	}
	if m.Base.Fingerprint != info.Fingerprint && len(m.Files) > 0 {
		return &BaseMismatchError{Dir: w.dir, StagedOn: m.Base.Path, Opened: info.Path, Files: len(m.Files)}
	}
	if m.Base.Encoding != info.Encoding && len(m.Files) > 0 {
		return &EncodingMismatchError{Session: m.Base.Encoding, Opened: info.Encoding}
	}
	if m.Files == nil {
		m.Files = map[string]*StagedFile{}
	}
	for p, f := range m.Files {
		if f == nil || p != pvf.NormalizePath(p) {
			return fmt.Errorf("session %q: invalid manifest entry %q", w.dir, p)
		}
		if f.Action != ActionDelete {
			if _, err := os.Stat(w.blobPath(f.BlobHash)); err != nil {
				return fmt.Errorf("session %q: staged content of %q is missing: %w", w.dir, p, err)
			}
		}
	}
	return nil
}

func (w *Workspace) loadStrings(st *pvf.StringTable, info baseInfo) error {
	var sa stringAdditions
	err := readJSON(filepath.Join(w.dir, stringsFile), &sa)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load session strings: %w", err)
	}
	if sa.BaseCount != info.StringCount || sa.Encoding != info.Encoding {
		return fmt.Errorf("%w: string table has %d entries, session expects %d", ErrBaseMismatch, info.StringCount, sa.BaseCount)
	}
	for i, s := range sa.Added {
		idx, err := st.Intern(s)
		if err != nil {
			return fmt.Errorf("restore staged string %q: %w", s, err)
		}
		if idx != sa.BaseCount+i {
			return fmt.Errorf("restore staged string %q: index %d, want %d", s, idx, sa.BaseCount+i)
		}
	}
	return nil
}

func (w *Workspace) refreshStringView() {
	w.sv = w.base.StringView()
	staged := false
	for p := range w.files {
		if affectsStringView(p) {
			staged = true
			break
		}
	}
	if !staged {
		return
	}
	read := func(p string) ([]byte, error) {
		p = pvf.NormalizePath(p)
		if f, ok := w.files[p]; ok {
			return w.readStaged(f)
		}
		return w.base.ReadFile(p)
	}
	lst, err := read(stringListPath)
	if err != nil {
		w.sv = pvf.NewStringView()
		return
	}
	if sv, err := pvf.LoadStringView(lst, w.st, w.base.Encoding(), read); err == nil {
		w.sv = sv
	}
}

func affectsStringView(path string) bool {
	return path == stringListPath || filepath.Ext(path) == ".str"
}

func (w *Workspace) blobPath(hash string) string { return filepath.Join(w.dir, blobsDir, hash) }

func (w *Workspace) writeBlob(data []byte) (string, error) {
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	p := w.blobPath(hash)
	if fi, err := os.Stat(p); err == nil && fi.Size() == int64(len(data)) {
		return hash, nil
	}

	if err := writeFileAtomic(p, data, false); err != nil {
		return "", fmt.Errorf("write staged content: %w", err)
	}
	return hash, nil
}

func (w *Workspace) readBlob(hash string) ([]byte, error) {
	data, err := os.ReadFile(w.blobPath(hash))
	if err != nil {

		return nil, fmt.Errorf("read staged content: %v", err)
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != hash {
		return nil, fmt.Errorf("staged content %s is corrupted", hash)
	}
	return data, nil
}

func (w *Workspace) checkUnchangedOnDisk() error {
	var m struct {
		Seq int64 `json:"seq"`
	}
	err := readJSON(filepath.Join(w.dir, manifestFile), &m)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check session: %w", err)
	}
	if m.Seq != w.seq {
		return ErrSessionConflict
	}
	return nil
}

func (w *Workspace) persist(info baseInfo, files map[string]*StagedFile, history []*Operation, seq int64, added []string) error {
	err := writeJSON(filepath.Join(w.dir, stringsFile), stringAdditions{
		Version: storeVersion, BaseCount: info.StringCount, Encoding: info.Encoding, Added: added,
	})
	if err == nil {
		err = writeJSON(filepath.Join(w.dir, historyFile), history)
	}
	if err == nil {
		err = writeJSON(filepath.Join(w.dir, manifestFile), manifest{
			Version: storeVersion, Seq: seq, CreatedAt: w.createdAt, UpdatedAt: time.Now().UTC(), Base: info, Files: files,
		})
	}
	if err != nil {
		return fmt.Errorf("save session: %w", err)
	}
	return nil
}

func (w *Workspace) reset(kind, note string, base *pvf.Archive, info baseInfo) error {
	if err := w.ensureDirs(); err != nil {
		return err
	}
	op := &Operation{Seq: w.seq + 1, ID: opID(w.seq + 1), Kind: kind, Note: note, Time: time.Now().UTC()}
	history := append(w.history[:len(w.history):len(w.history)], op)

	added := w.addedStrings()
	if info.Fingerprint != w.baseInfo.Fingerprint {
		added = nil
	}
	if err := w.persist(info, map[string]*StagedFile{}, history, op.Seq, added); err != nil {
		return err
	}
	if err := w.persist(info, map[string]*StagedFile{}, history, op.Seq, nil); err != nil {
		return err
	}

	st := base.StringTable().Clone()
	w.mu.Lock()
	w.files, w.history, w.seq, w.st, w.baseInfo = map[string]*StagedFile{}, history, op.Seq, st, info
	markRolledBack(w.history)
	w.gen++
	w.refreshStringView()
	w.mu.Unlock()
	w.cacheMu.Lock()
	w.tagStats = nil
	w.cacheMu.Unlock()

	_ = os.RemoveAll(filepath.Join(w.dir, blobsDir))
	return nil
}

func (w *Workspace) ensureDirs() error {
	if err := os.MkdirAll(filepath.Join(w.dir, blobsDir), 0o755); err != nil {
		return fmt.Errorf("create session directory: %w", err)
	}
	return nil
}

func (w *Workspace) addedStrings() []string {
	st, from := w.StringTable(), w.baseInfo.StringCount
	out := make([]string, 0, max(0, st.Count()-from))
	for i := from; i < st.Count(); i++ {
		s, _ := st.Get(i)
		out = append(out, s)
	}
	return out
}

func opID(seq int64) string { return fmt.Sprintf("op-%06d", seq) }
