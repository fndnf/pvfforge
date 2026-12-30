package app

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"pvfforge/internal/workspace"
)

// userDataDir is where the system expects files that the user cannot get back. Unlike the cache
// directory, clean-up tools leave it alone. On Windows both are %LocalAppData%; the roaming
// directory is no place for staged files, which can be large.
func userDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return os.UserCacheDir()
	case "darwin", "ios":
		return os.UserConfigDir()
	}
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share"), nil
}

func DefaultSessionDir(pvfPath string) (string, error) {
	abs, err := filepath.Abs(pvfPath)
	if err != nil {
		abs = pvfPath
	}
	sum := sha256.Sum256([]byte(strings.ToLower(abs)))
	id := hex.EncodeToString(sum[:8])

	baseDir, err := userDataDir()
	if err != nil || baseDir == "" {
		baseDir = filepath.Dir(abs)
	}
	return workspace.SessionDir(filepath.Join(baseDir, "pvfforge"), id)
}

// sessionDirFor returns the session directory to use for a PVF. Sessions used to be kept in the
// cache directory; one that is still there is moved, also if a saved configuration names it.
func sessionDirFor(pvfPath, given string) (string, error) {
	dir, err := DefaultSessionDir(pvfPath)
	if err != nil {
		return "", err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		if given != "" {
			return given, nil
		}
		return dir, nil
	}
	oldRoot := filepath.Join(cache, "pvfforge", ".pvfforge", "sessions")
	if given != "" {
		abs, err := filepath.Abs(given)
		if err != nil || filepath.Dir(abs) != oldRoot {
			return given, nil
		}
		dir = filepath.Join(filepath.Dir(dir), filepath.Base(abs))
	}
	old := filepath.Join(oldRoot, filepath.Base(dir))
	if old == dir || !exists(old) {
		return dir, nil
	}
	if exists(dir) {
		// An older version was used again after the move. Neither session replaces the other.
		if given != "" {
			return given, nil
		}
		return dir, nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return old, nil
	}
	if err := os.Rename(old, dir); err != nil && !exists(dir) {
		// The old place still works, for example if the new one is on another volume.
		return old, nil
	}
	// Sessions that were set aside for this PVF.
	kept, _ := filepath.Glob(old + "-old-*")
	for _, k := range kept {
		if to := filepath.Join(filepath.Dir(dir), filepath.Base(k)); !exists(to) {
			_ = os.Rename(k, to)
		}
	}
	return dir, nil
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
