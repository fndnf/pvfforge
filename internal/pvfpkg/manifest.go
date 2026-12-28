package pvfpkg

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"pvfforge/internal/pvf"
)

const (
	FormatVersion = 1

	ManifestFile = "manifest.json"
	PVFPrefix    = "pvf/"
	ClientPrefix = "client/"
)

// FileFormat describes how a PVF payload inside pvf/ is stored.
type FileFormat string

const (
	// FormatScript is a decompiled UTF-8 #PVF_File script compiled on import.
	FormatScript FileFormat = "script"
	// FormatText is a UTF-8 plain-text script/config (.nut, .str, .txt, etc.) encoded on import.
	FormatText FileFormat = "text"
	// FormatBinary is a raw binary payload copied verbatim on import.
	FormatBinary FileFormat = "binary"
)

// Manifest describes a portable .pvfpkg.zip asset/mod package.
type Manifest struct {
	FormatVersion  int       `json:"format_version"`
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Version        string    `json:"version,omitempty"`
	Category       string    `json:"category,omitempty"`
	Author         string    `json:"author,omitempty"`
	Description    string    `json:"description,omitempty"`
	Tags           []string  `json:"tags,omitempty"`
	SourceEncoding string    `json:"source_encoding,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`

	Roots        []string          `json:"roots,omitempty"`
	Entries      []EntrySpec       `json:"entries,omitempty"`
	Files        []FileSpec        `json:"files"`
	TextPatches  []TextPatchSpec   `json:"text_patches,omitempty"`
	ClientAssets []ClientAssetSpec `json:"client_assets,omitempty"`

	RequiredClientImages []string `json:"required_client_images,omitempty"`
	RequiredClientSounds []string `json:"required_client_sounds,omitempty"`
}

// EntrySpec declares a .lst registry entry carried by the package.
type EntrySpec struct {
	Registry string `json:"registry"`
	LstPath  string `json:"lst_path,omitempty"`
	Code     int32  `json:"code"`
	Path     string `json:"path"`
	Name     string `json:"name,omitempty"`
	Category string `json:"category,omitempty"`
}

// FileSpec describes one PVF file stored under pvf/<Path>.
type FileSpec struct {
	Path   string     `json:"path"`
	Format FileFormat `json:"format"`
	SHA256 string     `json:"sha256,omitempty"`
	Size   int        `json:"size,omitempty"`
}

// TextPatchSpec declares an idempotent patch against a shared plain-text PVF
// file (such as sqr/loadstate.nut) instead of overwriting the whole file.
type TextPatchSpec struct {
	Path    string `json:"path"`
	Mode    string `json:"mode,omitempty"` // "append" (default) or "prepend"
	Content string `json:"content"`
	Marker  string `json:"marker,omitempty"`
	Note    string `json:"note,omitempty"`
}

// ClientAssetSpec describes one client media file stored under client/<Path>.
type ClientAssetSpec struct {
	Path   string `json:"path"`
	Kind   string `json:"kind,omitempty"` // "img", "npk", "sound", "other"
	SHA256 string `json:"sha256,omitempty"`
	Size   int    `json:"size,omitempty"`
}

// InspectSummary is a lightweight overview returned when inspecting a package.
type InspectSummary struct {
	Manifest         Manifest `json:"manifest"`
	ArchiveSize      int64    `json:"archive_size,omitempty"`
	PVFFileCount     int      `json:"pvf_file_count"`
	EntryCount       int      `json:"entry_count"`
	TextPatchCount   int      `json:"text_patch_count"`
	ClientAssetCount int      `json:"client_asset_count"`
	HasNutScripts    bool     `json:"has_nut_scripts,omitempty"`
	Warnings         []string `json:"warnings,omitempty"`
}

var validIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// SanitizeID turns an arbitrary string into a valid package ID slug.
func SanitizeID(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_':
			b.WriteRune(r)
			prevDash = false
		default:
			if b.Len() > 0 && !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
		if b.Len() >= 64 {
			break
		}
	}
	out := strings.Trim(b.String(), "-._")
	if out == "" {
		return "pvf-package"
	}
	if !validIDRe.MatchString(out) {
		return "pkg-" + out
	}
	return out
}

// ValidateSafePath ensures a virtual path has no traversal, absolute prefix,
// control characters, or forbidden PVF system targets.
func ValidateSafePath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", errors.New("path is empty")
	}
	if strings.ContainsFunc(raw, unicode.IsControl) {
		return "", fmt.Errorf("path %q contains control characters", raw)
	}
	norm := pvf.NormalizePath(raw)
	if norm == "" || strings.HasPrefix(norm, "/") {
		return "", fmt.Errorf("invalid path %q", raw)
	}
	for _, seg := range strings.Split(norm, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", fmt.Errorf("path %q contains disallowed segment %q", raw, seg)
		}
	}
	return norm, nil
}

// Validate checks manifest structural integrity and normalizes paths in-place.
func (m *Manifest) Validate() error {
	if m.FormatVersion != FormatVersion {
		return fmt.Errorf("unsupported package format_version %d (expected %d)", m.FormatVersion, FormatVersion)
	}
	m.ID = strings.TrimSpace(m.ID)
	if !validIDRe.MatchString(m.ID) {
		return fmt.Errorf("invalid package id %q (use 1-64 ASCII letters, digits, '.', '_' or '-')", m.ID)
	}
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		return errors.New("package name is required")
	}
	if m.Version == "" {
		m.Version = "1.0.0"
	}
	if len(m.Files) == 0 && len(m.TextPatches) == 0 && len(m.ClientAssets) == 0 {
		return errors.New("package contains no files, text patches or client assets")
	}

	fileSet := make(map[string]bool, len(m.Files))
	for i := range m.Files {
		f := &m.Files[i]
		norm, err := ValidateSafePath(f.Path)
		if err != nil {
			return fmt.Errorf("files[%d]: %w", i, err)
		}
		if norm == "stringtable.bin" || strings.HasSuffix(norm, ".lst") {
			return fmt.Errorf("files[%d]: %q cannot be shipped as a raw file (use entries for .lst registrations)", i, norm)
		}
		if fileSet[norm] {
			return fmt.Errorf("files[%d]: duplicate path %q", i, norm)
		}
		fileSet[norm] = true
		f.Path = norm
		switch f.Format {
		case FormatScript, FormatText, FormatBinary:
		case "":
			return fmt.Errorf("files[%d] (%q): format is required", i, norm)
		default:
			return fmt.Errorf("files[%d] (%q): unsupported format %q", i, norm, f.Format)
		}
	}

	for i := range m.Roots {
		norm, err := ValidateSafePath(m.Roots[i])
		if err != nil {
			return fmt.Errorf("roots[%d]: %w", i, err)
		}
		m.Roots[i] = norm
	}

	type regCode struct {
		reg  string
		code int32
	}
	seenRegCode := make(map[regCode]bool, len(m.Entries))
	for i := range m.Entries {
		e := &m.Entries[i]
		e.Registry = strings.ToLower(strings.TrimSpace(e.Registry))
		if e.Registry == "" && strings.TrimSpace(e.LstPath) == "" {
			return fmt.Errorf("entries[%d]: registry or lst_path is required", i)
		}
		if e.LstPath != "" {
			normLst, err := ValidateSafePath(e.LstPath)
			if err != nil {
				return fmt.Errorf("entries[%d] lst_path: %w", i, err)
			}
			if !strings.HasSuffix(normLst, ".lst") {
				return fmt.Errorf("entries[%d] lst_path %q must end with .lst", i, normLst)
			}
			e.LstPath = normLst
			if e.Registry == "" {
				e.Registry = strings.TrimSuffix(path.Base(normLst), ".lst")
			}
		}
		norm, err := ValidateSafePath(e.Path)
		if err != nil {
			return fmt.Errorf("entries[%d] path: %w", i, err)
		}
		e.Path = norm
		if !fileSet[norm] {
			return fmt.Errorf("entries[%d]: registered file %q is not in files[]", i, norm)
		}
		if e.Code < 0 {
			return fmt.Errorf("entries[%d] (%q): code %d must be non-negative", i, norm, e.Code)
		}
		rc := regCode{reg: e.Registry, code: e.Code}
		if seenRegCode[rc] {
			return fmt.Errorf("entries[%d]: duplicate code %d in registry %q", i, e.Code, e.Registry)
		}
		seenRegCode[rc] = true
	}

	for i := range m.TextPatches {
		tp := &m.TextPatches[i]
		norm, err := ValidateSafePath(tp.Path)
		if err != nil {
			return fmt.Errorf("text_patches[%d]: %w", i, err)
		}
		if norm == "stringtable.bin" || strings.HasSuffix(norm, ".lst") {
			return fmt.Errorf("text_patches[%d]: cannot text-patch %q", i, norm)
		}
		tp.Path = norm
		mode := strings.ToLower(strings.TrimSpace(tp.Mode))
		if mode == "" {
			mode = "append"
		}
		if mode != "append" && mode != "prepend" {
			return fmt.Errorf("text_patches[%d] (%q): unsupported mode %q (expected append or prepend)", i, norm, tp.Mode)
		}
		tp.Mode = mode
		if strings.TrimSpace(tp.Content) == "" {
			return fmt.Errorf("text_patches[%d] (%q): content is empty", i, norm)
		}
	}

	clientSet := make(map[string]bool, len(m.ClientAssets))
	for i := range m.ClientAssets {
		ca := &m.ClientAssets[i]
		norm, err := ValidateSafePath(ca.Path)
		if err != nil {
			return fmt.Errorf("client_assets[%d]: %w", i, err)
		}
		if clientSet[norm] {
			return fmt.Errorf("client_assets[%d]: duplicate path %q", i, norm)
		}
		clientSet[norm] = true
		ca.Path = norm
		if ca.Kind == "" {
			ca.Kind = InferClientAssetKind(norm)
		}
	}

	slices.Sort(m.RequiredClientImages)
	m.RequiredClientImages = slices.Compact(m.RequiredClientImages)
	slices.Sort(m.RequiredClientSounds)
	m.RequiredClientSounds = slices.Compact(m.RequiredClientSounds)
	return nil
}

// InferClientAssetKind infers an asset kind from its file extension.
func InferClientAssetKind(p string) string {
	switch strings.ToLower(path.Ext(p)) {
	case ".img":
		return "img"
	case ".npk":
		return "npk"
	case ".ogg", ".wav", ".mp3":
		return "sound"
	default:
		return "other"
	}
}
