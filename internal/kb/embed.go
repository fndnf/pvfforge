package kb

//go:generate go run ../../cmd/kbgen -src ../../kb -out embedded

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

//go:embed all:embedded
var embeddedFS embed.FS

var (
	embedMu  sync.Mutex
	embedDir string
)

func readEmbeddedBytes(name string) []byte {
	data, err := embeddedFS.ReadFile("embedded/" + name)
	if err != nil || len(data) == 0 {
		return nil
	}
	return data
}

func HasEmbedded() bool {
	return len(readEmbeddedBytes("kb.sqlite.gz")) > 0
}

func (k *KB) Embedded() bool {
	return k != nil && k.embedded
}

func OpenEmbedded() (*KB, error) {
	if !HasEmbedded() {
		return nil, errors.New("no embedded knowledge base in this binary (run 'make kb' or 'go generate ./internal/kb' before building)")
	}
	dir, err := ensureEmbeddedExtracted()
	if err != nil {
		return nil, err
	}
	k, err := Open(dir)
	if err != nil {
		return nil, err
	}
	k.embedded = true
	return k, nil
}

func ensureEmbeddedExtracted() (string, error) {
	embedMu.Lock()
	defer embedMu.Unlock()

	if embedDir != "" {
		if _, err := os.Stat(filepath.Join(embedDir, "data", "kb.sqlite")); err == nil {
			return embedDir, nil
		}
	}

	embeddedDB := readEmbeddedBytes("kb.sqlite.gz")
	embeddedNut := readEmbeddedBytes("nut_api_index.json.gz")

	h := sha256.New()
	h.Write(embeddedDB)
	h.Write(embeddedNut)
	tag := hex.EncodeToString(h.Sum(nil)[:6])

	cacheRoot, err := os.UserCacheDir()
	if err != nil || cacheRoot == "" {
		cacheRoot = os.TempDir()
	}
	baseDir := filepath.Join(cacheRoot, "pvfforge", "kb", "builtin-"+tag)
	dataDir := filepath.Join(baseDir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return "", fmt.Errorf("create embedded kb cache dir: %w", err)
	}

	dbTarget := filepath.Join(dataDir, "kb.sqlite")
	if err := extractGzipIfMissing(embeddedDB, dbTarget); err != nil {
		return "", fmt.Errorf("extract embedded kb.sqlite: %w", err)
	}
	if len(embeddedNut) > 0 {
		nutTarget := filepath.Join(dataDir, "nut_api_index.json")
		if err := extractGzipIfMissing(embeddedNut, nutTarget); err != nil {
			return "", fmt.Errorf("extract embedded nut_api_index.json: %w", err)
		}
	}

	embedDir = baseDir
	return baseDir, nil
}

func extractGzipIfMissing(gzData []byte, targetPath string) error {
	if fi, err := os.Stat(targetPath); err == nil && fi.Size() > 0 {
		return nil
	}
	gr, err := gzip.NewReader(bytes.NewReader(gzData))
	if err != nil {
		return err
	}
	defer gr.Close()

	dir := filepath.Dir(targetPath)
	tmp, err := os.CreateTemp(dir, ".extract-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmp, gr); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		// Another process may have extracted the same immutable file concurrently (especially on Windows).
		if fi, serr := os.Stat(targetPath); serr == nil && fi.Size() > 0 {
			return nil
		}
		return err
	}
	cleanup = false
	return nil
}
