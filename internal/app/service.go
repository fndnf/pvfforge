package app

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/kb"
	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
	"pvfforge/internal/pvfpkg"
	"pvfforge/internal/workspace"
)

var ErrNoWorkspace = errors.New("no PVF archive is currently open")

var ErrNoKB = errors.New("local knowledge base is not configured")

var ErrNoClient = errors.New("client ImagePacks2 directory is not configured")

type InfoSummary struct {
	PVFPath       string                  `json:"pvf_path,omitempty"`
	RefPVFPath    string                  `json:"ref_pvf_path,omitempty"`
	ClientDir     string                  `json:"client_dir,omitempty"`
	KBDir         string                  `json:"kb_dir,omitempty"`
	SessionDir    string                  `json:"session_dir,omitempty"`
	Encoding      pvf.Encoding            `json:"encoding,omitempty"`
	FileCount     int                     `json:"file_count,omitempty"`
	ReadOnly      bool                    `json:"read_only,omitempty"`
	StringCount   int                     `json:"string_count,omitempty"`
	StrViewFiles  int                     `json:"str_view_files,omitempty"`
	RegistryCount int                     `json:"registry_count,omitempty"`
	Categories    map[domain.Category]int `json:"categories,omitempty"`
	NPKCount      int                     `json:"npk_count,omitempty"`
	IMGCount      int                     `json:"img_count,omitempty"`
	StagingClean  bool                    `json:"staging_clean"`
	StagedFiles   int                     `json:"staged_files,omitempty"`
	KBLoaded      bool                    `json:"kb_loaded"`
	KBEmbedded    bool                    `json:"kb_embedded,omitempty"`
	ClientLoaded  bool                    `json:"client_loaded"`
}

type Service struct {
	mu      sync.RWMutex
	cfg     Config
	cfgPath string

	ws      *workspace.Workspace
	baseArc *pvf.Archive
	refArc  *pvf.Archive
	kb      *kb.KB
	packs   *npk.PackSet
	store   *pvfpkg.Store
}

func New(cfg Config, cfgPath string) *Service {
	if cfg.Encoding == "" {
		cfg.Encoding = pvf.EncodingAuto
	}
	return &Service{
		cfg:     cfg,
		cfgPath: cfgPath,
	}
}

func (s *Service) OpenFromConfig() error {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	if cfg.KBDir != "" {
		_ = s.OpenKB(cfg.KBDir)
	} else if kb.HasEmbedded() {
		_ = s.OpenEmbeddedKB()
	}
	if cfg.ClientDir != "" {
		_ = s.OpenClientDir(cfg.ClientDir)
	}
	if cfg.PVFPath != "" {
		if err := s.OpenPVF(cfg.PVFPath, cfg.RefPVFPath, cfg.SessionDir, cfg.Encoding); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closeLocked()
}

func (s *Service) closeLocked() error {
	var firstErr error
	if s.ws != nil {
		if err := s.ws.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		s.ws = nil
	}
	if s.baseArc != nil {
		if err := s.baseArc.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		s.baseArc = nil
	}
	if s.refArc != nil {
		if err := s.refArc.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		s.refArc = nil
	}
	if s.kb != nil {
		if err := s.kb.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		s.kb = nil
	}
	s.packs = nil
	return firstErr
}

func (s *Service) Config() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func (s *Service) SaveConfig() error {
	s.mu.RLock()
	cfg := s.cfg
	cfgPath := s.cfgPath
	s.mu.RUnlock()
	return SaveConfig(cfgPath, cfg)
}

func (s *Service) ConfigPath() string {
	s.mu.RLock()
	p := s.cfgPath
	s.mu.RUnlock()
	if p == "" {
		return DefaultConfigPath()
	}
	return p
}

func (s *Service) SetMCPConfig(autoStart bool, port int, allowedOrigins []string) {
	s.mu.RLock()
	cur := MCPSettings{
		AutoStart:      autoStart,
		Host:           s.cfg.MCPHost,
		Port:           port,
		Token:          s.cfg.MCPToken,
		ReadOnly:       s.cfg.MCPReadOnly,
		AllowedOrigins: allowedOrigins,
	}
	s.mu.RUnlock()
	s.SetMCPServerConfig(cur)
}

func (s *Service) SetMCPServerConfig(ms MCPSettings) {
	if ms.Port <= 0 || ms.Port > 65535 {
		ms.Port = DefaultMCPPort
	}
	host := strings.Trim(strings.TrimSpace(ms.Host), "[]")
	if host == "" {
		host = "127.0.0.1"
	}
	var origins []string
	if len(ms.AllowedOrigins) > 0 {
		origins = ParseAllowedOrigins(strings.Join(ms.AllowedOrigins, ","))
	}
	s.mu.Lock()
	s.cfg.MCPAutoStart = ms.AutoStart
	s.cfg.MCPHost = host
	s.cfg.MCPPort = ms.Port
	s.cfg.MCPToken = strings.TrimSpace(ms.Token)
	s.cfg.MCPReadOnly = ms.ReadOnly
	s.cfg.MCPAllowedOrigins = origins
	s.mu.Unlock()
}

func (s *Service) AradGate() AradGateConn { return ResolveAradGate(s.Config(), s.ConfigPath()) }

func (s *Service) SetAradGate(url, token string) error {
	conn, err := SaveAradGate(s.ConfigPath(), url, token)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.cfg.AradGateURL = conn.URL
	s.mu.Unlock()
	return nil
}

func (s *Service) ClearAradGate() error { return ClearAradGate(s.ConfigPath()) }

func (s *Service) ClearClient() {
	s.mu.Lock()
	s.packs = nil
	s.cfg.ClientDir = ""
	s.mu.Unlock()
}

func (s *Service) ClearKB() {
	s.mu.Lock()
	if s.kb != nil {
		_ = s.kb.Close()
		s.kb = nil
	}
	s.cfg.KBDir = ""
	s.mu.Unlock()
	if kb.HasEmbedded() {
		_ = s.OpenEmbeddedKB()
	}
}

func (s *Service) OpenPVF(pvfPath, refPath, sessionDir string, enc pvf.Encoding) error {
	if strings.TrimSpace(pvfPath) == "" {
		return errors.New("pvf path is required")
	}
	if enc == "" {
		enc = pvf.EncodingAuto
	}

	base, err := pvf.Open(pvfPath, pvf.OpenOptions{Encoding: enc})
	if err != nil {
		return err
	}

	var ref *pvf.Archive
	if strings.TrimSpace(refPath) != "" {
		ref, err = pvf.Open(refPath, pvf.OpenOptions{Encoding: pvf.EncodingAuto})
		if err != nil {
			_ = base.Close()
			return fmt.Errorf("open reference pvf %q: %w", refPath, err)
		}
	}

	if strings.TrimSpace(sessionDir) == "" {
		sessionDir, err = DefaultSessionDir(pvfPath)
		if err != nil {
			_ = base.Close()
			if ref != nil {
				_ = ref.Close()
			}
			return err
		}
	}

	ws, err := workspace.Open(sessionDir, base, workspace.Options{Ref: ref})
	var mismatch *workspace.EncodingMismatchError
	if enc == pvf.EncodingAuto && errors.As(err, &mismatch) {
		// Detection changed since the changes were staged. They stay usable only in their own encoding.
		reopened, openErr := pvf.Open(pvfPath, pvf.OpenOptions{Encoding: mismatch.Session})
		if openErr == nil {
			_ = base.Close()
			base = reopened
			ws, err = workspace.Open(sessionDir, base, workspace.Options{Ref: ref})
		}
	}
	if err != nil {
		_ = base.Close()
		if ref != nil {
			_ = ref.Close()
		}
		return err
	}

	s.mu.Lock()
	if s.ws != nil {
		_ = s.ws.Close()
	}
	if s.baseArc != nil {
		_ = s.baseArc.Close()
	}
	if s.refArc != nil {
		_ = s.refArc.Close()
	}
	s.ws = ws
	s.baseArc = base
	s.refArc = ref
	s.cfg.PVFPath = pvfPath
	s.cfg.RefPVFPath = refPath
	s.cfg.SessionDir = sessionDir
	s.cfg.Encoding = base.Encoding()
	s.mu.Unlock()
	return nil
}

func (s *Service) MountRefPVF(refPath string) error {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()
	if cfg.PVFPath == "" {
		return ErrNoWorkspace
	}
	return s.OpenPVF(cfg.PVFPath, refPath, cfg.SessionDir, cfg.Encoding)
}

func (s *Service) OpenClientDir(dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return errors.New("client directory is required")
	}

	sub := filepath.Join(dir, "ImagePacks2")
	if fi, err := os.Stat(sub); err == nil && fi.IsDir() {
		dir = sub
	}
	ps, err := npk.OpenPackSet(dir)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.packs = ps
	s.cfg.ClientDir = dir
	s.mu.Unlock()
	return nil
}

func (s *Service) OpenKB(kbDir string) error {
	kbDir = strings.TrimSpace(kbDir)
	if kbDir == "" {
		return errors.New("kb directory is required")
	}
	k, err := kb.Open(kbDir)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if s.kb != nil {
		_ = s.kb.Close()
	}
	s.kb = k
	s.cfg.KBDir = kbDir
	s.mu.Unlock()
	return nil
}

func (s *Service) OpenEmbeddedKB() error {
	k, err := kb.OpenEmbedded()
	if err != nil {
		return err
	}
	s.mu.Lock()
	if s.kb != nil {
		_ = s.kb.Close()
	}
	s.kb = k
	s.mu.Unlock()
	return nil
}

func (s *Service) Workspace() (*workspace.Workspace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ws == nil {
		return nil, ErrNoWorkspace
	}
	return s.ws, nil
}

func (s *Service) KB() (*kb.KB, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.kb == nil {
		return nil, ErrNoKB
	}
	return s.kb, nil
}

func (s *Service) Packs() (*npk.PackSet, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packs == nil {
		return nil, ErrNoClient
	}
	return s.packs, nil
}

func (s *Service) Info(withIndex bool) InfoSummary {
	s.mu.RLock()
	ws := s.ws
	k := s.kb
	ps := s.packs
	cfg := s.cfg
	s.mu.RUnlock()

	info := InfoSummary{
		PVFPath:      cfg.PVFPath,
		RefPVFPath:   cfg.RefPVFPath,
		ClientDir:    cfg.ClientDir,
		KBDir:        cfg.KBDir,
		SessionDir:   cfg.SessionDir,
		Encoding:     cfg.Encoding,
		StagingClean: true,
		KBLoaded:     k != nil,
		KBEmbedded:   k != nil && k.Embedded(),
		ClientLoaded: ps != nil,
	}
	if ps != nil {
		info.NPKCount, info.IMGCount = ps.Count()
	}
	if ws != nil {
		info.Encoding = ws.Encoding()
		info.FileCount = ws.FileCount()
		info.ReadOnly = ws.Archive().ReadOnly()
		info.StringCount = ws.StringTable().Count()
		info.StrViewFiles = ws.StringView().FileCount()
		st := ws.Status()
		info.StagingClean = st.Clean
		info.StagedFiles = len(st.Files)
		if withIndex {
			if idx, err := ws.Index(); err == nil {
				info.RegistryCount = len(idx.Registries())
				info.Categories = idx.CategoryCounts()
			}
		}
	}
	return info
}

func (s *Service) GetItemDetail(virtualPath string) (domain.ItemDetail, error) {
	ws, err := s.Workspace()
	if err != nil {
		return domain.ItemDetail{}, err
	}
	norm := pvf.NormalizePath(virtualPath)
	raw, err := ws.ReadFile(norm)
	if err != nil {
		return domain.ItemDetail{}, err
	}

	summary := domain.ItemSummary{
		Path:     norm,
		Category: domain.CategoryFromPath(norm, ""),
	}
	var idx *index.Index
	if i, ierr := ws.Index(); ierr == nil {
		idx = i
		if found, ok := idx.LookupByPath(norm); ok {
			summary = *found
		}
	}

	detail := domain.ParseItemDetail(summary, raw, ws.StringTable(), ws.StringView())
	if idx != nil && len(detail.PackageItems) > 0 {
		for i := range detail.PackageItems {
			matches := idx.LookupByCode(detail.PackageItems[i].ItemCode, "")
			if len(matches) > 0 {
				detail.PackageItems[i].Name = matches[0].Name
			}
		}
	}
	return detail, nil
}

func (s *Service) GetIcon(iconPath string, frameIndex int) (*image.NRGBA, npk.FrameInfo, error) {
	ps, err := s.Packs()
	if err != nil {
		return nil, npk.FrameInfo{}, err
	}
	return ps.GetIcon(iconPath, frameIndex)
}

func (s *Service) GetIconPNG(iconPath string, frameIndex int) ([]byte, npk.FrameInfo, error) {
	ps, err := s.Packs()
	if err != nil {
		return nil, npk.FrameInfo{}, err
	}
	return ps.GetIconPNG(iconPath, frameIndex)
}

func (s *Service) Store() *pvfpkg.Store {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.store == nil {
		s.store = pvfpkg.NewStore(DefaultStoreCacheDir())
	}
	return s.store
}

func (s *Service) SetStore(st *pvfpkg.Store) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store = st
}

func (s *Service) PackageSources() []pvfpkg.SourceConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]pvfpkg.SourceConfig, len(s.cfg.PackageSources))
	copy(out, s.cfg.PackageSources)
	return out
}

func (s *Service) SetPackageSources(sources []pvfpkg.SourceConfig) error {
	s.mu.Lock()
	cp := make([]pvfpkg.SourceConfig, len(sources))
	copy(cp, sources)
	s.cfg.PackageSources = cp
	s.mu.Unlock()
	return s.SaveConfig()
}
