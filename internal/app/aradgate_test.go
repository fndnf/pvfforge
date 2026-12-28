package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAradGateConnection(t *testing.T) {
	t.Setenv(EnvAradGateURL, "")
	t.Setenv(EnvAradGateToken, "")
	const secret = "ag_pat_secret"
	dir := t.TempDir()
	cfgPath, tokenPath := filepath.Join(dir, "config.json"), filepath.Join(dir, aradGateTokenFile)
	if err := SaveConfig(cfgPath, Config{KBDir: "saved"}); err != nil {
		t.Fatal(err)
	}
	// Loose permissions of an old file must not survive.
	if err := os.WriteFile(tokenPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := New(Config{KBDir: "unsaved"}, cfgPath)
	if _, err := svc.AradGate().Client(); err != ErrNoAradGate {
		t.Fatal(err)
	}
	if err := svc.SetAradGate("https://Gate.example.com/", " "+secret+"\n"); err != nil {
		t.Fatal(err)
	}
	conn := svc.AradGate()
	if conn.URL != "https://gate.example.com" || conn.token != secret || conn.TokenFromEnv {
		t.Errorf("%+v", conn)
	}
	fi, err := os.Stat(tokenPath)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Errorf("token file has mode %v", fi.Mode())
	}
	if files, _ := os.ReadDir(dir); len(files) != 2 {
		t.Errorf("files %v", files)
	}
	cfg := LoadConfig(cfgPath)
	if cfg.AradGateURL != conn.URL || cfg.KBDir != "saved" {
		t.Errorf("config %+v", cfg)
	}
	raw, _ := os.ReadFile(cfgPath)
	inMemory, _ := json.Marshal(svc.Config())
	info, _ := json.Marshal(svc.Info(false))
	if all := string(raw) + string(inMemory) + string(info); strings.Contains(all, secret) {
		t.Errorf("the token leaks: %s", all)
	}

	// A saved token belongs to its gateway.
	t.Setenv(EnvAradGateURL, "https://other.example.com")
	if conn := svc.AradGate(); conn.Connected() || conn.URL != "https://other.example.com" {
		t.Errorf("%+v", conn)
	}
	t.Setenv(EnvAradGateToken, "env")
	if conn := svc.AradGate(); !conn.TokenFromEnv || conn.token != "env" {
		t.Errorf("%+v", conn)
	}
	if err := svc.SaveConfig(); err != nil || LoadConfig(cfgPath).AradGateURL != "https://gate.example.com" {
		t.Errorf("the environment was saved: %v", err)
	}
	t.Setenv(EnvAradGateURL, "")
	t.Setenv(EnvAradGateToken, "")

	if err := svc.ClearAradGate(); err != nil || svc.ClearAradGate() != nil || svc.AradGate().Connected() {
		t.Errorf("clear: %v", err)
	}
	if _, err := os.Stat(tokenPath); err == nil {
		t.Error("the token file is left")
	}
	for _, bad := range [][2]string{{"gate", secret}, {"https://a.b", ""}, {"https://a.b", "a b"}} {
		if err := svc.SetAradGate(bad[0], bad[1]); err == nil || strings.Contains(err.Error(), secret) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if err := os.WriteFile(cfgPath, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetAradGate("https://a.b", secret); err == nil {
		t.Error("a broken config file was replaced")
	}
}

func TestCheckDownloadDest(t *testing.T) {
	dir := t.TempDir()
	file := func(name string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cfg := Config{PVFPath: file("a.pvf"), RefPVFPath: file("b.pvf")}
	for dest, ok := range map[string]bool{cfg.PVFPath: false, cfg.RefPVFPath: false, dir: false, file("c.pvf"): true, filepath.Join(dir, "new.pvf"): true} {
		if err := cfg.CheckDownloadDest(dest); (err == nil) != ok {
			t.Errorf("%s: %v", dest, err)
		}
	}
}
