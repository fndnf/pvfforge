package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"pvfforge/internal/pvf"
	"pvfforge/internal/pvfpkg"
	"pvfforge/internal/workspace"
)

const DefaultMCPPort = 27810

type Config struct {
	PVFPath           string       `json:"pvf_path,omitempty"`
	RefPVFPath        string       `json:"ref_pvf_path,omitempty"`
	ClientDir         string       `json:"client_dir,omitempty"`
	KBDir             string       `json:"kb_dir,omitempty"`
	SessionDir        string       `json:"session_dir,omitempty"`
	Encoding          pvf.Encoding `json:"encoding,omitempty"`
	MCPAutoStart      bool         `json:"mcp_auto_start,omitempty"`
	MCPHost           string       `json:"mcp_host,omitempty"`
	MCPPort           int          `json:"mcp_port,omitempty"`
	MCPToken          string       `json:"mcp_token,omitempty"`
	MCPReadOnly       bool         `json:"mcp_read_only,omitempty"`
	MCPAllowedOrigins []string              `json:"mcp_allowed_origins,omitempty"`
	AradGateURL       string                `json:"aradgate_url,omitempty"`
	PackageSources    []pvfpkg.SourceConfig `json:"package_sources,omitempty"`
}

// MCPSettings groups persisted HTTP MCP / REST API server settings.
type MCPSettings struct {
	AutoStart      bool
	Host           string
	Port           int
	Token          string
	ReadOnly       bool
	AllowedOrigins []string
}

func DefaultConfigPath() string {
	if exe, err := os.Executable(); err == nil {
		portable := filepath.Join(filepath.Dir(exe), "pvfforge.json")
		if _, err := os.Stat(portable); err == nil {
			return portable
		}
	}
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "pvfforge", "config.json")
	}
	return filepath.Join(".", ".pvfforge", "config.json")
}

func LoadConfig(path string) Config {
	var cfg Config
	if path == "" {
		path = DefaultConfigPath()
	}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	applyEnv(&cfg)
	if cfg.Encoding == "" {
		cfg.Encoding = pvf.EncodingAuto
	}
	return cfg
}

func SaveConfig(path string, cfg Config) error {
	if path == "" {
		path = DefaultConfigPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func applyEnv(cfg *Config) {
	if v := strings.TrimSpace(os.Getenv("PVFFORGE_PVF")); v != "" {
		cfg.PVFPath = v
	}
	if v := strings.TrimSpace(os.Getenv("PVFFORGE_REF_PVF")); v != "" {
		cfg.RefPVFPath = v
	}
	if v := strings.TrimSpace(os.Getenv("PVFFORGE_CLIENT_DIR")); v != "" {
		cfg.ClientDir = v
	}
	if v := strings.TrimSpace(os.Getenv("PVFFORGE_KB_DIR")); v != "" {
		cfg.KBDir = v
	}
	if v := strings.TrimSpace(os.Getenv("PVFFORGE_SESSION_DIR")); v != "" {
		cfg.SessionDir = v
	}
	if v := strings.TrimSpace(os.Getenv("PVFFORGE_ENCODING")); v != "" {
		if enc, err := pvf.ParseEncoding(v); err == nil {
			cfg.Encoding = enc
		}
	}
	if v, ok := os.LookupEnv("PVFFORGE_MCP_ALLOWED_ORIGINS"); ok {
		cfg.MCPAllowedOrigins = ParseAllowedOrigins(v)
	}
	if v := strings.TrimSpace(os.Getenv("PVFFORGE_MCP_HOST")); v != "" {
		cfg.MCPHost = v
	}
	if v := strings.TrimSpace(os.Getenv("PVFFORGE_API_TOKEN")); v != "" {
		cfg.MCPToken = v
	} else if v := strings.TrimSpace(os.Getenv("PVFFORGE_MCP_TOKEN")); v != "" {
		cfg.MCPToken = v
	}
}

func ParseAllowedOrigins(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r'
	})
	var out []string
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "*" {
			p = strings.TrimRight(p, "/")
		}
		if p == "" {
			continue
		}
		key := strings.ToLower(p)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, p)
	}
	return out
}

func DefaultSessionDir(pvfPath string) (string, error) {
	abs, err := filepath.Abs(pvfPath)
	if err != nil {
		abs = pvfPath
	}
	sum := sha256.Sum256([]byte(strings.ToLower(abs)))
	id := hex.EncodeToString(sum[:8])

	baseDir, err := os.UserCacheDir()
	if err != nil || baseDir == "" {
		baseDir = filepath.Dir(abs)
	}
	return workspace.SessionDir(filepath.Join(baseDir, "pvfforge"), id)
}

func DefaultStoreCacheDir() string {
	baseDir, err := os.UserCacheDir()
	if err != nil || baseDir == "" {
		baseDir = os.TempDir()
	}
	return filepath.Join(baseDir, "pvfforge", "store")
}
