package pvfpkg

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	maxSingleFileBytes = 64 << 20  // 64 MiB
	maxTotalBytes      = 256 << 20 // 256 MiB
)

// Package holds an in-memory .pvfpkg.zip archive (manifest + PVF & client payloads).
type Package struct {
	Manifest     Manifest
	Files        map[string][]byte // keyed by normalized PVF virtual path
	ClientAssets map[string][]byte // keyed by normalized client asset path
	ArchiveSize  int64
}

// WriteZip writes pkg to outPath atomically as a deterministic .pvfpkg.zip archive.
func WriteZip(outPath string, pkg *Package) error {
	raw, err := WriteZipBytes(pkg)
	if err != nil {
		return err
	}
	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}
	}
	tmp := outPath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, outPath); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// WriteZipBytes serializes pkg into a deterministic zip archive byte slice.
func WriteZipBytes(pkg *Package) ([]byte, error) {
	if pkg == nil {
		return nil, errors.New("package is nil")
	}
	m := pkg.Manifest
	if m.FormatVersion == 0 {
		m.FormatVersion = FormatVersion
	}

	// Copy slices so caller's struct is not unexpectedly aliased.
	m.Files = slices.Clone(m.Files)
	m.Entries = slices.Clone(m.Entries)
	m.TextPatches = slices.Clone(m.TextPatches)
	m.ClientAssets = slices.Clone(m.ClientAssets)
	m.Roots = slices.Clone(m.Roots)
	m.Tags = slices.Clone(m.Tags)
	m.RequiredClientImages = slices.Clone(m.RequiredClientImages)
	m.RequiredClientSounds = slices.Clone(m.RequiredClientSounds)

	// Populate SHA256 and Size for every declared file.
	for i := range m.Files {
		f := &m.Files[i]
		norm, err := ValidateSafePath(f.Path)
		if err != nil {
			return nil, fmt.Errorf("files[%d]: %w", i, err)
		}
		f.Path = norm
		data, ok := pkg.Files[norm]
		if !ok {
			return nil, fmt.Errorf("missing payload for declared PVF file %q", norm)
		}
		f.Size = len(data)
		f.SHA256 = sha256Hex(data)
	}
	for i := range m.ClientAssets {
		ca := &m.ClientAssets[i]
		norm, err := ValidateSafePath(ca.Path)
		if err != nil {
			return nil, fmt.Errorf("client_assets[%d]: %w", i, err)
		}
		ca.Path = norm
		data, ok := pkg.ClientAssets[norm]
		if !ok {
			return nil, fmt.Errorf("missing payload for declared client asset %q", norm)
		}
		ca.Size = len(data)
		ca.SHA256 = sha256Hex(data)
	}

	slices.SortFunc(m.Files, func(a, b FileSpec) int { return strings.Compare(a.Path, b.Path) })
	slices.SortFunc(m.ClientAssets, func(a, b ClientAssetSpec) int { return strings.Compare(a.Path, b.Path) })
	slices.SortFunc(m.Entries, func(a, b EntrySpec) int {
		if c := strings.Compare(a.Registry, b.Registry); c != 0 {
			return c
		}
		if a.Code != b.Code {
			if a.Code < b.Code {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Path, b.Path)
	})

	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("invalid manifest: %w", err)
	}

	manifestBytes, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal manifest: %w", err)
	}
	manifestBytes = append(manifestBytes, '\n')

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	if err := writeZipEntry(zw, ManifestFile, manifestBytes); err != nil {
		_ = zw.Close()
		return nil, err
	}
	for _, f := range m.Files {
		if err := writeZipEntry(zw, PVFPrefix+f.Path, pkg.Files[f.Path]); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}
	for _, ca := range m.ClientAssets {
		if err := writeZipEntry(zw, ClientPrefix+ca.Path, pkg.ClientAssets[ca.Path]); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("close zip: %w", err)
	}
	return buf.Bytes(), nil
}

func writeZipEntry(zw *zip.Writer, name string, data []byte) error {
	hdr := &zip.FileHeader{
		Name:   name,
		Method: zip.Deflate,
	}
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return fmt.Errorf("create zip entry %q: %w", name, err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write zip entry %q: %w", name, err)
	}
	return nil
}

// ReadZip opens, validates, and verifies a .pvfpkg.zip file from disk.
func ReadZip(inPath string) (*Package, error) {
	f, err := os.Open(inPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	return readZipReader(f, st.Size())
}

// ReadZipBytes reads, validates, and verifies a .pvfpkg.zip archive from memory.
func ReadZipBytes(raw []byte) (*Package, error) {
	return readZipReader(bytes.NewReader(raw), int64(len(raw)))
}

func readZipReader(r io.ReaderAt, size int64) (*Package, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("open zip archive: %w", err)
	}

	entries := make(map[string]*zip.File, len(zr.File))
	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		cleanName, err := ValidateSafePath(zf.Name)
		if err != nil {
			return nil, fmt.Errorf("unsafe zip entry %q: %w", zf.Name, err)
		}
		if _, dup := entries[cleanName]; dup {
			return nil, fmt.Errorf("duplicate zip entry %q", cleanName)
		}
		entries[cleanName] = zf
	}

	mf, ok := entries[ManifestFile]
	if !ok {
		return nil, fmt.Errorf("archive is missing %s", ManifestFile)
	}
	var totalRead int64
	manifestRaw, err := readZipFileLimited(mf, &totalRead)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", ManifestFile, err)
	}

	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(manifestRaw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("parse %s: %w", ManifestFile, err)
	}
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", ManifestFile, err)
	}

	pkg := &Package{
		Manifest:     m,
		Files:        make(map[string][]byte, len(m.Files)),
		ClientAssets: make(map[string][]byte, len(m.ClientAssets)),
		ArchiveSize:  size,
	}

	for _, f := range m.Files {
		zipPath := PVFPrefix + f.Path
		zf, ok := entries[zipPath]
		if !ok {
			return nil, fmt.Errorf("archive is missing declared PVF file %q", zipPath)
		}
		data, err := readZipFileLimited(zf, &totalRead)
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", zipPath, err)
		}
		if f.SHA256 != "" && !strings.EqualFold(sha256Hex(data), f.SHA256) {
			return nil, fmt.Errorf("checksum mismatch for %q: expected %s, got %s", f.Path, f.SHA256, sha256Hex(data))
		}
		pkg.Files[f.Path] = data
	}

	for _, ca := range m.ClientAssets {
		zipPath := ClientPrefix + ca.Path
		zf, ok := entries[zipPath]
		if !ok {
			return nil, fmt.Errorf("archive is missing declared client asset %q", zipPath)
		}
		data, err := readZipFileLimited(zf, &totalRead)
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", zipPath, err)
		}
		if ca.SHA256 != "" && !strings.EqualFold(sha256Hex(data), ca.SHA256) {
			return nil, fmt.Errorf("checksum mismatch for client asset %q: expected %s, got %s", ca.Path, ca.SHA256, sha256Hex(data))
		}
		pkg.ClientAssets[ca.Path] = data
	}

	return pkg, nil
}

func readZipFileLimited(zf *zip.File, total *int64) ([]byte, error) {
	rc, err := zf.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	remaining := maxTotalBytes - *total
	if remaining < 0 {
		remaining = 0
	}
	limit := min(int64(maxSingleFileBytes), remaining)
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("entry %q exceeds size limit", zf.Name)
	}
	*total += int64(len(data))
	return data, nil
}

// Inspect reads a package from disk and returns a structured summary.
func Inspect(inPath string) (*InspectSummary, error) {
	pkg, err := ReadZip(inPath)
	if err != nil {
		return nil, err
	}
	return pkg.Summary(), nil
}

// Summary produces an InspectSummary from a loaded Package.
func (p *Package) Summary() *InspectSummary {
	sum := &InspectSummary{
		Manifest:         p.Manifest,
		ArchiveSize:      p.ArchiveSize,
		PVFFileCount:     len(p.Manifest.Files),
		EntryCount:       len(p.Manifest.Entries),
		TextPatchCount:   len(p.Manifest.TextPatches),
		ClientAssetCount: len(p.Manifest.ClientAssets),
	}
	for _, f := range p.Manifest.Files {
		if strings.HasSuffix(f.Path, ".nut") {
			sum.HasNutScripts = true
		}
	}
	for _, tp := range p.Manifest.TextPatches {
		if strings.HasSuffix(tp.Path, ".nut") {
			sum.HasNutScripts = true
		}
	}
	if sum.HasNutScripts {
		sum.Warnings = append(sum.Warnings, "package contains .nut scripts or patches; review script contents before importing")
	}
	bundled := make(map[string]bool, len(p.Manifest.ClientAssets))
	for _, ca := range p.Manifest.ClientAssets {
		bundled[ca.Path] = true
	}
	unbundledImgs := 0
	for _, img := range p.Manifest.RequiredClientImages {
		if !bundled[img] {
			unbundledImgs++
		}
	}
	if unbundledImgs > 0 {
		sum.Warnings = append(sum.Warnings, fmt.Sprintf("%d referenced client image(s) are not bundled in this package", unbundledImgs))
	}
	return sum
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
