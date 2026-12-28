package pvfpkg

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	RegistryFormatVersion = 1
	maxIndexBytes         = 16 << 20  // 16 MiB
	maxDownloadBytes      = 128 << 20 // 128 MiB
)

// SourceConfig configures one store subscription source (remote index.json URL,
// local index.json file, or local directory of .pvfpkg.zip archives).
type SourceConfig struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
}

// RegistryIndex is the static JSON schema served by a decentralized package source.
type RegistryIndex struct {
	FormatVersion int             `json:"format_version"`
	Name          string          `json:"name"`
	Description   string          `json:"description,omitempty"`
	Homepage      string          `json:"homepage,omitempty"`
	UpdatedAt     time.Time       `json:"updated_at,omitempty"`
	Packages      []RegistryEntry `json:"packages"`
}

// RegistryEntry describes one downloadable .pvfpkg.zip package in a RegistryIndex.
type RegistryEntry struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Version         string   `json:"version,omitempty"`
	Category        string   `json:"category,omitempty"`
	Author          string   `json:"author,omitempty"`
	Description     string   `json:"description,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	SourceEncoding  string   `json:"source_encoding,omitempty"`
	DownloadURL     string   `json:"download_url"`
	SHA256          string   `json:"sha256,omitempty"`
	Size            int64    `json:"size,omitempty"`
	EntryCount      int      `json:"entry_count,omitempty"`
	PVFFileCount    int      `json:"pvf_file_count,omitempty"`
	HasNutScripts   bool     `json:"has_nut_scripts,omitempty"`
	HasClientAssets bool     `json:"has_client_assets,omitempty"`
}

// CatalogItem is a resolved package entry annotated with its origin source.
type CatalogItem struct {
	RegistryEntry
	SourceName string `json:"source_name"`
	SourceURL  string `json:"source_url"`
	Resolved   string `json:"resolved_url"` // absolute HTTP(S) URL or absolute local file path
	Local      bool   `json:"local,omitempty"`
}

// LoadedSource holds the result of refreshing a single subscription source.
type LoadedSource struct {
	Source SourceConfig  `json:"source"`
	Index  RegistryIndex `json:"index"`
	Items  []CatalogItem `json:"items"`
	Error  string        `json:"error,omitempty"`
}

// Store fetches static store indices and caches verified .pvfpkg.zip downloads.
type Store struct {
	CacheDir   string
	HTTPClient *http.Client
}

func NewStore(cacheDir string) *Store {
	return &Store{
		CacheDir: cacheDir,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *Store) httpClient() *http.Client {
	if s != nil && s.HTTPClient != nil {
		return s.HTTPClient
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// IsRemoteURL reports whether raw uses http:// or https://.
func IsRemoteURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return (scheme == "http" || scheme == "https") && u.Host != ""
}

// NormalizeSource validates and normalizes a SourceConfig.
func NormalizeSource(src SourceConfig) (SourceConfig, error) {
	src.URL = strings.TrimSpace(src.URL)
	src.Name = strings.TrimSpace(src.Name)
	if src.URL == "" {
		return SourceConfig{}, errors.New("source url or local path is required")
	}
	if strings.HasPrefix(strings.ToLower(src.URL), "file://") {
		u, err := url.Parse(src.URL)
		if err != nil {
			return SourceConfig{}, fmt.Errorf("invalid file URL %q: %w", src.URL, err)
		}
		src.URL = filepath.Clean(u.Path)
	} else if !IsRemoteURL(src.URL) {
		if abs, err := filepath.Abs(src.URL); err == nil {
			src.URL = abs
		}
	}
	if src.Name == "" {
		if IsRemoteURL(src.URL) {
			if u, err := url.Parse(src.URL); err == nil {
				src.Name = u.Host
			}
		} else {
			src.Name = filepath.Base(src.URL)
		}
		if src.Name == "" {
			src.Name = "未命名源"
		}
	}
	return src, nil
}

// FetchSource loads a remote index.json URL, a local index.json file, or a
// local folder of .pvfpkg.zip files.
func (s *Store) FetchSource(ctx context.Context, src SourceConfig) (*LoadedSource, error) {
	norm, err := NormalizeSource(src)
	if err != nil {
		return nil, err
	}
	if IsRemoteURL(norm.URL) {
		return s.fetchRemoteSource(ctx, norm)
	}
	return s.fetchLocalSource(norm)
}

func (s *Store) fetchRemoteSource(ctx context.Context, src SourceConfig) (*LoadedSource, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := s.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %q: %w", src.URL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %q: HTTP %d", src.URL, resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxIndexBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", src.URL, err)
	}
	if int64(len(raw)) > maxIndexBytes {
		return nil, fmt.Errorf("index %q exceeds %d bytes", src.URL, maxIndexBytes)
	}

	idx, err := parseRegistryIndex(raw)
	if err != nil {
		return nil, fmt.Errorf("parse index %q: %w", src.URL, err)
	}
	if idx.Name == "" {
		idx.Name = src.Name
	}

	baseURL, err := url.Parse(src.URL)
	if err != nil {
		return nil, err
	}
	items := make([]CatalogItem, 0, len(idx.Packages))
	for _, entry := range idx.Packages {
		ref, err := url.Parse(strings.TrimSpace(entry.DownloadURL))
		if err != nil || ref.String() == "" {
			continue
		}
		resolved := baseURL.ResolveReference(ref)
		if scheme := strings.ToLower(resolved.Scheme); scheme != "http" && scheme != "https" {
			continue
		}
		items = append(items, CatalogItem{
			RegistryEntry: entry,
			SourceName:    idx.Name,
			SourceURL:     src.URL,
			Resolved:      resolved.String(),
			Local:         false,
		})
	}
	return &LoadedSource{Source: src, Index: *idx, Items: items}, nil
}

func (s *Store) fetchLocalSource(src SourceConfig) (*LoadedSource, error) {
	st, err := os.Stat(src.URL)
	if err != nil {
		return nil, fmt.Errorf("open local source %q: %w", src.URL, err)
	}

	var idxPath string
	var baseDir string
	if st.IsDir() {
		baseDir = src.URL
		cand := filepath.Join(src.URL, "index.json")
		if _, err := os.Stat(cand); err == nil {
			idxPath = cand
		}
	} else {
		idxPath = src.URL
		baseDir = filepath.Dir(src.URL)
	}

	if idxPath != "" {
		raw, err := os.ReadFile(idxPath)
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", idxPath, err)
		}
		idx, err := parseRegistryIndex(raw)
		if err != nil {
			return nil, fmt.Errorf("parse %q: %w", idxPath, err)
		}
		if idx.Name == "" {
			idx.Name = src.Name
		}
		items := make([]CatalogItem, 0, len(idx.Packages))
		for _, entry := range idx.Packages {
			dl := strings.TrimSpace(entry.DownloadURL)
			if dl == "" {
				continue
			}
			if IsRemoteURL(dl) {
				items = append(items, CatalogItem{
					RegistryEntry: entry,
					SourceName:    idx.Name,
					SourceURL:     src.URL,
					Resolved:      dl,
					Local:         false,
				})
				continue
			}
			target := dl
			if !filepath.IsAbs(target) {
				target = filepath.Join(baseDir, filepath.FromSlash(dl))
			}
			// Guard against escaping outside baseDir for relative paths in local index.json.
			if !filepath.IsAbs(dl) {
				rel, err := filepath.Rel(baseDir, target)
				if err != nil || strings.HasPrefix(rel, "..") {
					continue
				}
			}
			items = append(items, CatalogItem{
				RegistryEntry: entry,
				SourceName:    idx.Name,
				SourceURL:     src.URL,
				Resolved:      target,
				Local:         true,
			})
		}
		return &LoadedSource{Source: src, Index: *idx, Items: items}, nil
	}

	// Plain folder without index.json: auto-discover *.pvfpkg.zip archives.
	idx, err := BuildRegistryIndex(baseDir, src.Name, "本地素材包目录", "")
	if err != nil {
		return nil, err
	}
	items := make([]CatalogItem, 0, len(idx.Packages))
	for _, entry := range idx.Packages {
		items = append(items, CatalogItem{
			RegistryEntry: entry,
			SourceName:    idx.Name,
			SourceURL:     src.URL,
			Resolved:      filepath.Join(baseDir, filepath.FromSlash(entry.DownloadURL)),
			Local:         true,
		})
	}
	return &LoadedSource{Source: src, Index: *idx, Items: items}, nil
}

// ResolvePackage returns a verified local file path for item, downloading and
// caching remote packages when needed.
func (s *Store) ResolvePackage(ctx context.Context, item CatalogItem) (string, error) {
	if item.Local || !IsRemoteURL(item.Resolved) {
		if item.SHA256 != "" {
			if err := verifyFileSHA256(item.Resolved, item.SHA256); err != nil {
				return "", err
			}
		}
		if _, err := ReadZip(item.Resolved); err != nil {
			return "", err
		}
		return item.Resolved, nil
	}

	cacheDir := ""
	if s != nil {
		cacheDir = s.CacheDir
	}
	if cacheDir == "" {
		base, err := os.UserCacheDir()
		if err != nil || base == "" {
			base = os.TempDir()
		}
		cacheDir = filepath.Join(base, "pvfforge", "store")
	}
	pkgDir := filepath.Join(cacheDir, "packages")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		return "", fmt.Errorf("create store cache dir: %w", err)
	}

	key := item.SHA256
	if key == "" {
		sum := sha256.Sum256([]byte(item.Resolved + "\x00" + item.Version))
		key = hex.EncodeToString(sum[:16])
	}
	cachePath := filepath.Join(pkgDir, SanitizeID(item.ID)+"-"+strings.ToLower(key[:min(len(key), 16)])+".pvfpkg.zip")

	// Return cached file if already verified.
	if _, err := os.Stat(cachePath); err == nil {
		ok := true
		if item.SHA256 != "" && verifyFileSHA256(cachePath, item.SHA256) != nil {
			ok = false
		}
		if ok {
			if _, err := ReadZip(cachePath); err == nil {
				return cachePath, nil
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, item.Resolved, nil)
	if err != nil {
		return "", err
	}
	resp, err := s.httpClient().Do(req)
	if err != nil {
		return "", fmt.Errorf("download %q: %w", item.Resolved, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %q: HTTP %d", item.Resolved, resp.StatusCode)
	}

	tmp := cachePath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxDownloadBytes+1))
	cerr := f.Close()
	if err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("download %q: %w", item.Resolved, err)
	}
	if cerr != nil {
		_ = os.Remove(tmp)
		return "", cerr
	}
	if n > maxDownloadBytes {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("package %q exceeds max download size (%d bytes)", item.ID, maxDownloadBytes)
	}

	gotHash := hex.EncodeToString(h.Sum(nil))
	if item.SHA256 != "" && !strings.EqualFold(gotHash, item.SHA256) {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("downloaded package %q checksum mismatch: expected %s, got %s", item.ID, item.SHA256, gotHash)
	}
	if _, err := ReadZip(tmp); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("downloaded package %q failed verification: %w", item.ID, err)
	}
	if err := os.Rename(tmp, cachePath); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return cachePath, nil
}

// BuildRegistryIndex scans dir (recursively) for valid .pvfpkg.zip archives and
// builds a canonical RegistryIndex ready to be saved as index.json.
func BuildRegistryIndex(dir, name, description, baseURL string) (*RegistryIndex, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(absDir)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", dir)
	}
	if strings.TrimSpace(name) == "" {
		name = filepath.Base(absDir)
	}

	var pkgs []RegistryEntry
	err = filepath.WalkDir(absDir, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".pvfpkg.zip") {
			return nil
		}
		sum, err := Inspect(p)
		if err != nil {
			return fmt.Errorf("inspect %q: %w", p, err)
		}
		hash, err := fileSHA256Hex(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(absDir, p)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		dl := relSlash
		if base := strings.TrimRight(strings.TrimSpace(baseURL), "/"); base != "" {
			dl = base + "/" + path.Clean(relSlash)
		}
		m := sum.Manifest
		pkgs = append(pkgs, RegistryEntry{
			ID:              m.ID,
			Name:            m.Name,
			Version:         m.Version,
			Category:        m.Category,
			Author:          m.Author,
			Description:     m.Description,
			Tags:            slices.Clone(m.Tags),
			SourceEncoding:  m.SourceEncoding,
			DownloadURL:     dl,
			SHA256:          hash,
			Size:            sum.ArchiveSize,
			EntryCount:      sum.EntryCount,
			PVFFileCount:    sum.PVFFileCount,
			HasNutScripts:   sum.HasNutScripts,
			HasClientAssets: sum.ClientAssetCount > 0,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	slices.SortFunc(pkgs, func(a, b RegistryEntry) int {
		if c := strings.Compare(a.Category, b.Category); c != 0 {
			return c
		}
		if c := strings.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		return strings.Compare(a.Version, b.Version)
	})

	return &RegistryIndex{
		FormatVersion: RegistryFormatVersion,
		Name:          name,
		Description:   strings.TrimSpace(description),
		UpdatedAt:     time.Now().UTC(),
		Packages:      pkgs,
	}, nil
}

// WriteRegistryIndex serializes idx to outPath as formatted JSON.
func WriteRegistryIndex(outPath string, idx *RegistryIndex) error {
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(outPath, data, 0o644)
}

// FilterCatalog filters catalog items by free-text query and optional category.
func FilterCatalog(items []CatalogItem, query, category string) []CatalogItem {
	q := strings.ToLower(strings.TrimSpace(query))
	cat := strings.ToLower(strings.TrimSpace(category))
	if q == "" && cat == "" {
		return slices.Clone(items)
	}
	terms := strings.Fields(q)
	var out []CatalogItem
	for _, it := range items {
		if cat != "" && strings.ToLower(it.Category) != cat {
			continue
		}
		if len(terms) > 0 {
			haystack := strings.ToLower(strings.Join([]string{
				it.ID, it.Name, it.Author, it.Description, it.Category, it.SourceName,
				strings.Join(it.Tags, " "),
			}, " "))
			matched := true
			for _, term := range terms {
				if !strings.Contains(haystack, term) {
					matched = false
					break
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, it)
	}
	return out
}

func parseRegistryIndex(raw []byte) (*RegistryIndex, error) {
	var idx RegistryIndex
	if err := json.Unmarshal(raw, &idx); err != nil {
		return nil, err
	}
	if idx.FormatVersion != RegistryFormatVersion {
		return nil, fmt.Errorf("unsupported registry format_version %d (expected %d)", idx.FormatVersion, RegistryFormatVersion)
	}
	return &idx, nil
}

func fileSHA256Hex(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func verifyFileSHA256(p, want string) error {
	got, err := fileSHA256Hex(p)
	if err != nil {
		return err
	}
	if !strings.EqualFold(got, strings.TrimSpace(want)) {
		return fmt.Errorf("checksum mismatch for %q: expected %s, got %s", p, want, got)
	}
	return nil
}
