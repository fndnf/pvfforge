package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pvfforge/internal/aradgate"
)

const (
	EnvAradGateURL   = "PVFFORGE_ARADGATE_URL"
	EnvAradGateToken = "PVFFORGE_ARADGATE_TOKEN"

	aradGateTokenFile = "aradgate_token"
)

var ErrNoAradGate = errors.New("not connected to AradGate; run 'pvfforge aradgate login <url>', or set " + EnvAradGateURL + " and " + EnvAradGateToken)

// AradGateConn is a gateway and the token for it. The token shows only in the requests of Client.
type AradGateConn struct {
	URL string
	// TokenFromEnv means that the saved token is not in use.
	TokenFromEnv bool

	token string
}

func (c AradGateConn) Connected() bool { return c.URL != "" && c.token != "" }

func (c AradGateConn) Client() (*aradgate.Client, error) {
	if !c.Connected() {
		return nil, ErrNoAradGate
	}
	return aradgate.New(c.URL, c.token)
}

// savedToken remembers its gateway, so that another URL never gets the token.
type savedToken struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

func aradGateTokenPath(cfgPath string) string {
	if cfgPath == "" {
		cfgPath = DefaultConfigPath()
	}
	return filepath.Join(filepath.Dir(cfgPath), aradGateTokenFile)
}

func ResolveAradGate(cfg Config, cfgPath string) AradGateConn {
	conn := AradGateConn{URL: cfg.AradGateURL}
	if v := strings.TrimSpace(os.Getenv(EnvAradGateURL)); v != "" {
		conn.URL = v
	}
	if u, err := aradgate.ParseURL(conn.URL); err == nil {
		conn.URL = u
	}
	if v := strings.TrimSpace(os.Getenv(EnvAradGateToken)); v != "" {
		conn.token, conn.TokenFromEnv = v, true
		return conn
	}
	var saved savedToken
	if data, err := os.ReadFile(aradGateTokenPath(cfgPath)); err == nil && json.Unmarshal(data, &saved) == nil && saved.URL == conn.URL {
		conn.token = saved.Token
	}
	return conn
}

// SaveAradGate stores the token next to the config file, readable by the user only. Nothing but the
// URL of the config file changes.
func SaveAradGate(cfgPath, url, token string) (AradGateConn, error) {
	conn := AradGateConn{token: strings.TrimSpace(token)}
	var err error
	if conn.URL, err = aradgate.ParseURL(url); err != nil {
		return AradGateConn{}, err
	}
	if _, err := conn.Client(); err != nil {
		return AradGateConn{}, err
	}
	if cfgPath == "" {
		cfgPath = DefaultConfigPath()
	}
	var cfg Config
	data, err := os.ReadFile(cfgPath)
	if err == nil {
		err = json.Unmarshal(data, &cfg)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return AradGateConn{}, fmt.Errorf("config file %q: %w", cfgPath, err)
	}
	if err := writeSecret(aradGateTokenPath(cfgPath), savedToken{URL: conn.URL, Token: conn.token}); err != nil {
		return AradGateConn{}, fmt.Errorf("save the AradGate token: %w", err)
	}
	cfg.AradGateURL = conn.URL
	return conn, SaveConfig(cfgPath, cfg)
}

func ClearAradGate(cfgPath string) error {
	if err := os.Remove(aradGateTokenPath(cfgPath)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func writeSecret(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*") // has mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// CheckDownloadDest refuses to replace a PVF that is in use, which would orphan its staged edits.
func (c Config) CheckDownloadDest(dest string) error {
	fi, err := os.Stat(dest)
	if err != nil {
		return nil
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%q is not a regular file", dest)
	}
	for _, used := range []string{c.PVFPath, c.RefPVFPath} {
		if other, err := os.Stat(used); used != "" && err == nil && os.SameFile(fi, other) {
			return fmt.Errorf("%q is a PVF that is in use; choose another file", dest)
		}
	}
	return nil
}

// PublishNote is the default note of an uploaded version.
func PublishNote(stagedFiles int) string { return fmt.Sprintf("PvfForge: %d处修改", stagedFiles) }
