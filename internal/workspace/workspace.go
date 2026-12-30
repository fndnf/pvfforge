package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
)

const (
	stringTablePath = "stringtable.bin"
	stringListPath  = "n_string.lst"
)

var (
	ErrNoReference = errors.New("no reference PVF is mounted")

	ErrNotStaged = errors.New("file has no staged change")

	ErrBaseMismatch = errors.New("session belongs to a different PVF")

	ErrSessionConflict = errors.New("session was modified by another process; call Reload and retry")

	ErrValidation = errors.New("staged changes failed validation")

	ErrRollbackConflict = errors.New("rollback conflicts with later edits")
)

var _ index.FileProvider = (*Workspace)(nil)

type Options struct {
	Ref *pvf.Archive
}

// EncodingMismatchError reports staged changes that were made with the PVF open in another encoding.
type EncodingMismatchError struct {
	Session, Opened pvf.Encoding
}

func (e *EncodingMismatchError) Error() string {
	return fmt.Sprintf("the session has changes staged in encoding %s but the PVF was opened as %s; open it as %s, or discard the changes first",
		e.Session, e.Opened, e.Session)
}

func (e *EncodingMismatchError) Unwrap() error { return ErrBaseMismatch }

// BaseMismatchError reports staged changes that were made on a PVF with other content.
type BaseMismatchError struct {
	Dir, StagedOn, Opened string
	Files                 int
}

func (e *BaseMismatchError) Error() string {
	return fmt.Sprintf("%v: %q holds %d changed file(s) staged against %q, whose content differs from %q; open the PVF they were staged on, or use another session directory",
		ErrBaseMismatch, e.Dir, e.Files, e.StagedOn, e.Opened)
}

func (e *BaseMismatchError) Unwrap() error { return ErrBaseMismatch }

type Workspace struct {
	dir string

	opMu sync.RWMutex

	mu        sync.RWMutex
	base      *pvf.Archive
	ownsBase  bool
	baseInfo  baseInfo
	files     map[string]*StagedFile
	history   []*Operation
	seq       int64
	createdAt time.Time
	st        *pvf.StringTable
	sv        *pvf.StringView
	gen       int64

	ref *pvf.Archive

	idxMu   sync.Mutex
	full    cachedIndex
	regs    cachedIndex
	refFull *index.Index
	refRegs *index.Index

	cacheMu    sync.Mutex
	entries    []*pvf.Entry
	entriesGen int64
	tagStats   map[string]map[string]tagStat
}

type cachedIndex struct {
	idx *index.Index
	gen int64
}

var sessionIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

func SessionDir(workDir, id string) (string, error) {
	if !sessionIDRe.MatchString(id) || isWindowsReserved(id) {
		return "", fmt.Errorf("invalid session id %q (use letters, digits, '-' and '_')", id)
	}
	return filepath.Join(workDir, ".pvfforge", "sessions", id), nil
}

func isWindowsReserved(name string) bool {
	n := strings.ToUpper(name)
	switch n {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(n) == 4 && (strings.HasPrefix(n, "COM") || strings.HasPrefix(n, "LPT")) && n[3] >= '0' && n[3] <= '9'
}

func Open(sessionDir string, base *pvf.Archive, opts Options) (*Workspace, error) {
	if base == nil {
		return nil, errors.New("base PVF archive is required")
	}
	if strings.TrimSpace(sessionDir) == "" {
		return nil, errors.New("session directory is required")
	}
	abs, err := filepath.Abs(sessionDir)
	if err != nil {
		return nil, err
	}
	w := &Workspace{dir: abs, base: base, ref: opts.Ref, baseInfo: describeBase(base)}
	if err := w.load(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Workspace) Close() error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ownsBase {
		w.ownsBase = false
		return w.base.Close()
	}
	return nil
}

func (w *Workspace) Reload() error {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	return w.load()
}

func (w *Workspace) Dir() string { return w.dir }

func (w *Workspace) Archive() *pvf.Archive {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.base
}

func (w *Workspace) Ref() *pvf.Archive { return w.ref }

func (w *Workspace) StringTable() *pvf.StringTable {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.st
}

func (w *Workspace) StringView() *pvf.StringView {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.sv
}

func (w *Workspace) Encoding() pvf.Encoding { return w.Archive().Encoding() }

func (w *Workspace) Has(path string) bool {
	norm := pvf.NormalizePath(path)
	w.mu.RLock()
	defer w.mu.RUnlock()
	if f, ok := w.files[norm]; ok {
		return f.Action != ActionDelete
	}
	return w.base.Has(norm) || (norm == stringTablePath && w.stringFileAdded())
}

func (w *Workspace) ReadFile(path string) ([]byte, error) {
	norm := pvf.NormalizePath(path)
	w.mu.RLock()
	defer w.mu.RUnlock()
	if f, ok := w.files[norm]; ok {
		return w.readStaged(f)
	}
	if norm == stringTablePath && w.stringFileAdded() {
		return w.st.Encode(), nil
	}
	return w.base.ReadFile(norm)
}

func (w *Workspace) readStaged(f *StagedFile) ([]byte, error) {
	if f.Action == ActionDelete {
		return nil, os.ErrNotExist
	}
	return w.readBlob(f.BlobHash)
}

func (w *Workspace) stringsAdded() int { return w.st.Count() - w.baseInfo.StringCount }

// isNkpi reports whether the PVF uses the newer container, which differs from the legacy one in what it
// can store: it has no stringtable.bin, and its animations are always token scripts.
func (w *Workspace) isNkpi() bool { return w.base.Format() == pvf.FormatNewNkpi }

// stringFileAdded reports whether the staged strings have to be written to stringtable.bin.
func (w *Workspace) stringFileAdded() bool { return w.stringsAdded() > 0 && !w.isNkpi() }

func (w *Workspace) FileCount() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	n := w.base.FileCount()
	for _, f := range w.files {
		switch f.Action {
		case ActionAdd:
			n++
		case ActionDelete:
			n--
		}
	}
	if w.stringFileAdded() && !w.base.Has(stringTablePath) {
		n++
	}
	return n
}

func (w *Workspace) Entries() []*pvf.Entry {
	w.mu.RLock()
	defer w.mu.RUnlock()
	w.cacheMu.Lock()
	defer w.cacheMu.Unlock()
	if w.entries == nil || w.entriesGen != w.gen {
		w.entries = w.buildEntries()
		w.entriesGen = w.gen
	}
	return slices.Clone(w.entries)
}

func (w *Workspace) buildEntries() []*pvf.Entry {
	baseEntries := w.base.Entries()
	out := make([]*pvf.Entry, 0, len(baseEntries)+len(w.files))
	addStrings := w.stringFileAdded()
	for _, e := range baseEntries {
		if f, ok := w.files[e.Path]; ok {
			if f.Action != ActionDelete {
				data, _ := w.readStaged(f)
				out = append(out, overlayEntry(e.Path, e.NameBytes, data))
			}
			continue
		}
		if e.Path == stringTablePath && addStrings {
			out = append(out, overlayEntry(e.Path, e.NameBytes, w.st.Encode()))
			addStrings = false
			continue
		}
		out = append(out, e)
	}
	for _, p := range sortedKeys(w.files) {
		if f := w.files[p]; f.Action == ActionAdd {
			data, _ := w.readStaged(f)
			name, _ := pvf.EncodeFileName(p)
			out = append(out, overlayEntry(p, name, data))
		}
	}
	if addStrings {
		out = append(out, overlayEntry(stringTablePath, []byte(stringTablePath), w.st.Encode()))
	}
	return out
}

func overlayEntry(path string, nameBytes, data []byte) *pvf.Entry {
	hash := pvf.NameHash(nameBytes)
	e := &pvf.Entry{Path: path, NameBytes: nameBytes, NameHash: hash, DataLen: len(data), Checksum: hash, DataOffset: -1}
	if len(data) > 0 {
		padded := make([]byte, pvf.AlignedLen(len(data)))
		copy(padded, data)
		e.Checksum = pvf.CreateBuffKey(padded, len(padded), hash)
	}
	return e
}

func (w *Workspace) Index() (*index.Index, error) {
	return w.cachedIndex(&w.full, index.BuildOptions{})
}

func (w *Workspace) RefreshIndex() (*index.Index, error) {
	w.idxMu.Lock()
	w.full, w.regs = cachedIndex{}, cachedIndex{}
	w.idxMu.Unlock()
	return w.Index()
}

func (w *Workspace) registryIndex() (*index.Index, error) {
	return w.cachedIndex(&w.regs, index.BuildOptions{SkipMetadata: true})
}

func (w *Workspace) cachedIndex(slot *cachedIndex, opts index.BuildOptions) (*index.Index, error) {
	w.idxMu.Lock()
	defer w.idxMu.Unlock()
	w.mu.RLock()
	gen := w.gen
	w.mu.RUnlock()
	if slot.idx != nil && slot.gen == gen {
		return slot.idx, nil
	}
	idx, err := index.Build(w, opts)
	if err != nil {
		return nil, fmt.Errorf("build index: %w", err)
	}
	*slot = cachedIndex{idx: idx, gen: gen}
	return idx, nil
}

func (w *Workspace) RefIndex() (*index.Index, error) {
	return w.buildRefIndex(&w.refFull, index.BuildOptions{})
}

func (w *Workspace) refRegistryIndex() (*index.Index, error) {
	return w.buildRefIndex(&w.refRegs, index.BuildOptions{SkipMetadata: true})
}

func (w *Workspace) buildRefIndex(slot **index.Index, opts index.BuildOptions) (*index.Index, error) {
	if w.ref == nil {
		return nil, ErrNoReference
	}
	w.idxMu.Lock()
	defer w.idxMu.Unlock()
	if *slot == nil {
		idx, err := index.Build(w.ref, opts)
		if err != nil {
			return nil, fmt.Errorf("build reference index: %w", err)
		}
		*slot = idx
	}
	return *slot, nil
}

type FileStatus struct {
	Path      string    `json:"path"`
	Status    string    `json:"status"`
	BaseSize  int       `json:"base_size"`
	Size      int       `json:"size"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WorkspaceStatus struct {
	SessionDir   string       `json:"session_dir"`
	BasePath     string       `json:"base_path"`
	RefPath      string       `json:"ref_path,omitempty"`
	Encoding     pvf.Encoding `json:"encoding"`
	Clean        bool         `json:"clean"`
	Added        int          `json:"added"`
	Modified     int          `json:"modified"`
	Deleted      int          `json:"deleted"`
	StringsAdded int          `json:"strings_added"`
	Operations   int          `json:"operations"`
	Files        []FileStatus `json:"files"`
}

func (w *Workspace) Status() WorkspaceStatus {
	w.mu.RLock()
	defer w.mu.RUnlock()
	s := WorkspaceStatus{
		SessionDir:   w.dir,
		BasePath:     w.base.FilePath(),
		Encoding:     w.base.Encoding(),
		Clean:        len(w.files) == 0,
		StringsAdded: w.stringsAdded(),
		Files:        make([]FileStatus, 0, len(w.files)),
	}
	if w.ref != nil {
		s.RefPath = w.ref.FilePath()
	}
	for _, op := range w.history {
		if !op.RolledBack && op.Kind != opRollbackFile && op.Kind != opRollbackOp && !op.isBarrier() {
			s.Operations++
		}
	}
	for _, p := range sortedKeys(w.files) {
		f := w.files[p]
		fs := FileStatus{Path: p, Status: f.Action.status(), Size: f.Size, UpdatedAt: f.UpdatedAt}
		if e, ok := w.base.Entry(p); ok {
			fs.BaseSize = e.DataLen
		}
		switch f.Action {
		case ActionAdd:
			s.Added++
		case ActionModify:
			s.Modified++
		case ActionDelete:
			s.Deleted++
		}
		s.Files = append(s.Files, fs)
	}
	return s
}

func (w *Workspace) History() []Operation {
	w.mu.RLock()
	defer w.mu.RUnlock()
	out := make([]Operation, len(w.history))
	for i, op := range w.history {
		out[i] = *op
	}
	return out
}

func (w *Workspace) ReadText(path string) (text string, isScript bool, err error) {
	raw, err := w.ReadFile(path)
	if err != nil {
		return "", false, fmt.Errorf("read %q: %w", pvf.NormalizePath(path), err)
	}
	if pvf.IsBinaryScript(raw) {
		text, err = pvf.Decompile(raw, w.StringTable(), w.StringView())
		return text, true, err
	}
	if isBinaryAsset(raw) {
		return "", false, fmt.Errorf("%q is a binary asset, not text", pvf.NormalizePath(path))
	}
	enc, _ := pvf.DetectTextEncoding(raw, w.Encoding())
	text, err = pvf.DecodeText(raw, enc)
	return text, false, err
}

func isBinaryAsset(raw []byte) bool {
	return bytes.IndexByte(bytes.TrimRight(raw, "\x00"), 0) >= 0
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
