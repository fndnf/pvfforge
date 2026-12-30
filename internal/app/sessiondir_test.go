package app_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"pvfforge/internal/app"
	"pvfforge/internal/presenter/presentertest"
	"pvfforge/internal/pvf"
)

func TestSessionMovesOutOfCache(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the session directory did not move on Windows")
	}
	must := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	isDir := func(path string) bool {
		fi, err := os.Stat(path)
		return err == nil && fi.IsDir()
	}
	// open opens the PVF and returns the session directory in use and the staged text, if any.
	open := func(t *testing.T, path, session, stage string) (dir, text string) {
		t.Helper()
		svc := app.New(app.Config{}, filepath.Join(t.TempDir(), "config.json"))
		defer svc.Close()
		must(t, svc.OpenPVF(path, "", session, pvf.EncodingTW))
		ws, err := svc.Workspace()
		must(t, err)
		if stage != "" {
			must(t, ws.StageScriptText("sqr/a.nut", stage, ""))
		}
		if ws.Status().Modified > 0 {
			raw, err := ws.ReadFile("sqr/a.nut")
			must(t, err)
			text = string(raw)
		}
		if got := svc.Config().SessionDir; got != ws.Dir() {
			t.Errorf("configured session %q, open session %q", got, ws.Dir())
		}
		return ws.Dir(), text
	}
	// setup returns a PVF with a staged change in the cache directory, as left by an older version.
	setup := func(t *testing.T) (path, old, dir string) {
		t.Helper()
		home := presentertest.Home(t)
		path = filepath.Join(home, "Script.pvf")
		must(t, pvf.CreateSyntheticArchive(path, nil, 1, map[string][]byte{"sqr/a.nut": []byte("x = 1;")}))
		dir, err := app.DefaultSessionDir(path)
		must(t, err)
		cache, err := os.UserCacheDir()
		must(t, err)
		if !strings.HasPrefix(dir, home) || strings.HasPrefix(dir, cache) {
			t.Fatalf("default session directory %q, cache %q", dir, cache)
		}
		old = filepath.Join(cache, "pvfforge", ".pvfforge", "sessions", filepath.Base(dir))
		made := filepath.Join(home, "made")
		open(t, path, made, "x = 2;")
		must(t, os.MkdirAll(filepath.Dir(old), 0o755))
		must(t, os.Rename(made, old))
		return path, old, dir
	}

	for _, saved := range []bool{false, true} {
		name := map[bool]string{false: "default", true: "saved in the configuration"}[saved]
		t.Run(name, func(t *testing.T) {
			path, old, dir := setup(t)
			other := filepath.Join(filepath.Dir(old), "0123456789abcdef")
			must(t, os.Mkdir(old+"-old-20260101-000000", 0o755))
			must(t, os.Mkdir(other, 0o755))
			given := ""
			if saved {
				given = old
			}
			// The second time, the old directory is gone.
			for range 2 {
				if got, text := open(t, path, given, ""); got != dir || text != "x = 2;" {
					t.Fatalf("session %q has %q, want %q", got, text, dir)
				}
			}
			if isDir(old) || isDir(old+"-old-20260101-000000") || !isDir(dir+"-old-20260101-000000") {
				t.Error("the sessions of this PVF were not moved")
			}
			if !isDir(other) {
				t.Error("the session of another PVF was moved")
			}
		})
	}

	t.Run("chosen directory", func(t *testing.T) {
		path, old, dir := setup(t)
		chosen := filepath.Join(t.TempDir(), "s")
		if got, text := open(t, path, chosen, "x = 3;"); got != chosen || text != "x = 3;" {
			t.Errorf("session %q has %q", got, text)
		}
		if !isDir(old) || isDir(dir) {
			t.Error("the default session was touched")
		}
	})

	t.Run("both exist", func(t *testing.T) {
		path, old, dir := setup(t)
		must(t, os.CopyFS(dir, os.DirFS(old)))
		open(t, path, dir, "x = 4;")
		if got, text := open(t, path, "", ""); got != dir || text != "x = 4;" {
			t.Errorf("default: session %q has %q", got, text)
		}
		if got, text := open(t, path, old, ""); got != old || text != "x = 2;" {
			t.Errorf("given: session %q has %q", got, text)
		}
	})

	t.Run("cannot move", func(t *testing.T) {
		path, old, dir := setup(t)
		root := filepath.Dir(filepath.Dir(filepath.Dir(dir)))
		must(t, os.MkdirAll(filepath.Dir(root), 0o755))
		must(t, os.WriteFile(root, nil, 0o644))
		if got, text := open(t, path, "", ""); got != old || text != "x = 2;" {
			t.Errorf("session %q has %q, want %q", got, text, old)
		}
	})
}
