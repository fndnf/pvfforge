package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"pvfforge/internal/pvf"
)

type RepackOptions struct {
	Force bool `json:"force,omitempty"`

	AllowOverwrite bool `json:"allow_overwrite,omitempty"`

	CreateBackup bool `json:"create_backup,omitempty"`

	ReplaceOriginal bool `json:"replace_original,omitempty"`
}

type RepackResult struct {
	OutputPath       string           `json:"output_path"`
	BackupPath       string           `json:"backup_path,omitempty"`
	Size             int64            `json:"size"`
	FileCount        int              `json:"file_count"`
	Applied          int              `json:"applied"`
	StringsAdded     int              `json:"strings_added"`
	ReplacedOriginal bool             `json:"replaced_original,omitempty"`
	Validation       ValidationReport `json:"validation"`
}

func (w *Workspace) Repack(destPath string, opts RepackOptions) (*RepackResult, error) {
	w.opMu.Lock()
	defer w.opMu.Unlock()

	dest, isBase, exists, err := w.checkDest(destPath, opts)
	if err != nil {
		return nil, err
	}
	if isBase && w.isNkpi() {
		return nil, fmt.Errorf("%w：只能另存为新文件，不能覆盖原 PVF", pvf.ErrNkpiLimit)
	}
	res := &RepackResult{OutputPath: dest, Applied: len(w.files), Validation: w.validate()}
	if !res.Validation.OK && !opts.Force {
		return res, fmt.Errorf("%w: %d error(s), first: %s", ErrValidation, res.Validation.Errors, firstError(res.Validation))
	}

	tmp, err := w.writeVerified(dest, res)
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp)

	mode := os.FileMode(0o644)
	if fi, err := os.Stat(dest); err == nil {
		mode = fi.Mode().Perm()
	}
	if err := os.Chmod(tmp, mode); err != nil {
		return nil, err
	}
	if isBase || (exists && opts.CreateBackup) {
		if res.BackupPath, err = backupFile(dest); err != nil {
			return nil, fmt.Errorf("create backup: %w", err)
		}
	}
	if !isBase {
		if err := os.Rename(tmp, dest); err != nil {
			return nil, fmt.Errorf("move new archive to %q (is it open in another program?): %w", dest, err)
		}
		return res, nil
	}
	if err := w.replaceBase(tmp, dest); err != nil {
		return nil, fmt.Errorf("%w (backup: %s)", err, res.BackupPath)
	}
	res.ReplacedOriginal = true
	if err := w.reset(opRepackBase, "repacked over the original; backup: "+filepath.Base(res.BackupPath), w.base, describeBase(w.base)); err != nil {
		return res, fmt.Errorf("the original PVF was replaced, but the session could not be reset: %w", err)
	}
	return res, nil
}

func firstError(r ValidationReport) string {
	for _, i := range r.Issues {
		if i.Severity == SeverityError {
			return i.Path + ": " + i.Message
		}
	}
	return ""
}

func (w *Workspace) checkDest(destPath string, opts RepackOptions) (dest string, isBase, exists bool, err error) {
	if strings.TrimSpace(destPath) == "" {
		return "", false, false, errors.New("destination path is required")
	}
	if dest, err = filepath.Abs(destPath); err != nil {
		return "", false, false, err
	}
	fi, err := os.Stat(dest)
	if errors.Is(err, os.ErrNotExist) {
		return dest, false, false, nil
	}
	if err != nil {
		return "", false, false, err
	}
	if !fi.Mode().IsRegular() {
		return "", false, false, fmt.Errorf("destination %q is not a regular file", dest)
	}

	same := func(a *pvf.Archive) bool {
		if a == nil {
			return false
		}
		other, err := os.Stat(a.FilePath())
		return err == nil && os.SameFile(fi, other)
	}
	if same(w.ref) {
		return "", false, false, fmt.Errorf("destination %q is the read-only reference PVF", dest)
	}
	if isBase = same(w.base); isBase && !opts.ReplaceOriginal {
		return "", false, false, fmt.Errorf("destination %q is the source PVF; choose another path or set ReplaceOriginal", dest)
	}
	if !isBase && !opts.AllowOverwrite {
		return "", false, false, fmt.Errorf("destination %q already exists; choose another path or set AllowOverwrite", dest)
	}
	if isBase {
		dest = w.base.FilePath()
	}

	if dest, err = filepath.EvalSymlinks(dest); err != nil {
		return "", false, false, err
	}
	return dest, isBase, true, nil
}

func (w *Workspace) writeVerified(dest string, res *RepackResult) (tmp string, err error) {
	overrides := make([]pvf.FileOverride, 0, len(w.files))
	want := w.base.FileCount()
	for _, p := range sortedKeys(w.files) {
		f := w.files[p]
		ov := pvf.FileOverride{Path: p, Deleted: f.Action == ActionDelete}
		switch f.Action {
		case ActionAdd:
			want++
		case ActionDelete:
			want--
		}
		if !ov.Deleted {
			if ov.Data, err = w.readStaged(f); err != nil {
				return "", fmt.Errorf("repack %q: %w", p, err)
			}
		}
		overrides = append(overrides, ov)
	}

	var st *pvf.StringTable
	if len(w.files) > 0 && w.stringsAdded() > 0 {
		st = w.st
		res.StringsAdded = w.stringsAdded()
		if w.stringFileAdded() && !w.base.Has(stringTablePath) {
			want++
		}
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}
	f, err := os.CreateTemp(filepath.Dir(dest), ".pvfforge-*.tmp")
	if err != nil {
		return "", fmt.Errorf("create temporary archive: %w", err)
	}
	tmp = f.Name()
	_ = f.Close()
	// The name is passed in because the error returns below reset tmp to "".
	defer func(name string) {
		if err != nil {
			_ = os.Remove(name)
		}
	}(tmp)

	repack := pvf.RepackOptions{Overrides: overrides, StringTable: st, AllowOverwrite: true}
	if err := w.base.Repack(tmp, repack); err != nil {
		return "", fmt.Errorf("repack: %w", err)
	}
	out, err := pvf.Open(tmp, pvf.OpenOptions{Encoding: w.base.Encoding()})
	if err != nil {
		return "", fmt.Errorf("verify new archive: %w", err)
	}
	defer out.Close()
	if out.FileCount() != want {
		return "", fmt.Errorf("verify new archive: %d files, expected %d", out.FileCount(), want)
	}
	if w.isNkpi() {
		if err := out.CheckRepacked(w.base, repack); err != nil {
			return "", fmt.Errorf("verify new archive: %w", err)
		}
		// Only strings that a staged file still uses are stored.
		res.StringsAdded = out.StringTable().Count() - w.base.StringTable().Count()
		overrides, st = nil, nil
	}
	for _, ov := range overrides {
		got, err := out.ReadFile(ov.Path)
		switch {
		case ov.Deleted && errors.Is(err, os.ErrNotExist):
		case ov.Deleted:
			return "", fmt.Errorf("verify new archive: deleted file %q is still present", ov.Path)
		case err != nil:
			return "", fmt.Errorf("verify new archive: %q: %w", ov.Path, err)
		case !bytes.Equal(got, ov.Data):
			return "", fmt.Errorf("verify new archive: %q does not match the staged content", ov.Path)
		}
	}
	if st != nil && out.StringTable().Count() != st.Count() {
		return "", fmt.Errorf("verify new archive: string table has %d entries, expected %d", out.StringTable().Count(), st.Count())
	}
	fi, err := os.Stat(tmp)
	if err != nil {
		return "", err
	}
	res.Size, res.FileCount = fi.Size(), out.FileCount()
	return tmp, nil
}

// Windows cannot replace an open file handle, so the base archive closes before rename.
func (w *Workspace) replaceBase(tmp, dest string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	path, enc := w.base.FilePath(), w.base.Encoding()
	if err := w.base.Close(); err != nil {
		return fmt.Errorf("close the original PVF: %w", err)
	}
	moveErr := os.Rename(tmp, dest)
	reopened, err := pvf.Open(path, pvf.OpenOptions{Encoding: enc})
	if err != nil {
		return errors.Join(moveErr, fmt.Errorf("reopen %q: %w", path, err))
	}
	w.base, w.ownsBase = reopened, true
	w.gen++
	if moveErr != nil {
		return fmt.Errorf("replace %q (is it open in another program?): %w", dest, moveErr)
	}
	return nil
}

func backupFile(path string) (string, error) {
	in, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer in.Close()
	stamp := path + "." + time.Now().Format("20060102-150405")
	var out *os.File
	name := stamp + ".bak"
	for i := 1; ; i++ {
		if out, err = os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644); err == nil {
			break
		}
		if !errors.Is(err, os.ErrExist) || i > 100 {
			return "", err
		}
		name = fmt.Sprintf("%s-%d.bak", stamp, i)
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}
