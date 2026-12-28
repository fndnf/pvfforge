package pvfpkg

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeSamplePackage(t *testing.T, dir, filename, id, name, category string) string {
	t.Helper()
	pkg := &Package{
		Manifest: Manifest{
			FormatVersion: FormatVersion,
			ID:            id,
			Name:          name,
			Version:       "1.2.0",
			Category:      category,
			Author:        "tester",
			Description:   "sample package " + name,
			Tags:          []string{category, "demo"},
			Entries: []EntrySpec{
				{Registry: "equipment", LstPath: "equipment/equipment.lst", Code: 50001, Path: "equipment/weapon/" + id + ".equ", Name: name},
			},
			Files: []FileSpec{
				{Path: "equipment/weapon/" + id + ".equ", Format: FormatScript},
			},
		},
		Files: map[string][]byte{
			"equipment/weapon/" + id + ".equ": []byte("#PVF_File\r\n[name]\r\n`" + name + "`\r\n"),
		},
	}
	out := filepath.Join(dir, filename)
	if err := WriteZip(out, pkg); err != nil {
		t.Fatalf("WriteZip: %v", err)
	}
	return out
}

func TestBuildIndexAndLocalFolderStore(t *testing.T) {
	repoDir := t.TempDir()
	makeSamplePackage(t, filepath.Join(repoDir, "packs"), "sword.pvfpkg.zip", "holy-sword", "圣光剑", "equipment")
	makeSamplePackage(t, filepath.Join(repoDir, "packs"), "box.pvfpkg.zip", "hero-box", "勇者礼盒", "giftbox")

	// 1. Plain folder without index.json auto-discovers packages.
	st := NewStore(t.TempDir())
	loaded, err := st.FetchSource(context.Background(), SourceConfig{Name: "本地库", URL: repoDir, Enabled: true})
	if err != nil {
		t.Fatalf("FetchSource local dir: %v", err)
	}
	if len(loaded.Items) != 2 {
		t.Fatalf("expected 2 auto-discovered items, got %+v", loaded.Items)
	}

	// 2. FilterCatalog matches by query and category.
	hits := FilterCatalog(loaded.Items, "勇者", "giftbox")
	if len(hits) != 1 || hits[0].ID != "hero-box" {
		t.Fatalf("FilterCatalog = %+v", hits)
	}

	// 3. BuildRegistryIndex + WriteRegistryIndex + FetchSource via index.json.
	idx, err := BuildRegistryIndex(repoDir, "社区示例源", "测试索引", "")
	if err != nil {
		t.Fatalf("BuildRegistryIndex: %v", err)
	}
	idxPath := filepath.Join(repoDir, "index.json")
	if err := WriteRegistryIndex(idxPath, idx); err != nil {
		t.Fatalf("WriteRegistryIndex: %v", err)
	}
	loaded2, err := st.FetchSource(context.Background(), SourceConfig{URL: idxPath, Enabled: true})
	if err != nil {
		t.Fatalf("FetchSource index.json: %v", err)
	}
	if loaded2.Index.Name != "社区示例源" || len(loaded2.Items) != 2 {
		t.Fatalf("loaded2 = %+v", loaded2)
	}
	localFile, err := st.ResolvePackage(context.Background(), loaded2.Items[0])
	if err != nil || !strings.HasSuffix(localFile, ".pvfpkg.zip") {
		t.Fatalf("ResolvePackage local = %q, %v", localFile, err)
	}
}

func TestRemoteStoreFetchCacheAndChecksumGuard(t *testing.T) {
	repoDir := t.TempDir()
	makeSamplePackage(t, filepath.Join(repoDir, "files"), "sword.pvfpkg.zip", "remote-sword", "远程魔剑", "equipment")
	idx, err := BuildRegistryIndex(repoDir, "远程测试源", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteRegistryIndex(filepath.Join(repoDir, "index.json"), idx); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.FileServer(http.Dir(repoDir)))
	cacheDir := t.TempDir()
	st := NewStore(cacheDir)
	st.HTTPClient = srv.Client()

	loaded, err := st.FetchSource(context.Background(), SourceConfig{URL: srv.URL + "/index.json", Enabled: true})
	if err != nil {
		srv.Close()
		t.Fatalf("FetchSource remote: %v", err)
	}
	if len(loaded.Items) != 1 || loaded.Items[0].ID != "remote-sword" {
		srv.Close()
		t.Fatalf("unexpected remote items: %+v", loaded.Items)
	}

	// First download populates cache and verifies SHA256.
	cachedPath, err := st.ResolvePackage(context.Background(), loaded.Items[0])
	if err != nil {
		srv.Close()
		t.Fatalf("ResolvePackage remote: %v", err)
	}
	if _, err := os.Stat(cachedPath); err != nil {
		srv.Close()
		t.Fatalf("cached file missing: %v", err)
	}

	// Close server: second resolve must succeed purely from verified cache!
	srv.Close()
	cachedAgain, err := st.ResolvePackage(context.Background(), loaded.Items[0])
	if err != nil || cachedAgain != cachedPath {
		t.Fatalf("expected cache hit after server shutdown, got %q, %v", cachedAgain, err)
	}

	// Tampered expected SHA256 must fail cleanly!
	badItem := loaded.Items[0]
	badItem.SHA256 = strings.Repeat("0", 64)
	srv2 := httptest.NewServer(http.FileServer(http.Dir(repoDir)))
	defer srv2.Close()
	badItem.Resolved = srv2.URL + "/files/sword.pvfpkg.zip"
	st.HTTPClient = srv2.Client()
	if _, err := st.ResolvePackage(context.Background(), badItem); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}
}
