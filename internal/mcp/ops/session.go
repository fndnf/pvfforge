package ops

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pvfforge/internal/app"
	"pvfforge/internal/index"
	"pvfforge/internal/kb"
	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

type Session struct {
	SkipRef bool

	StrictGuards bool

	svc    *app.Service
	refErr error
	stamp  string
}

func NewSession(cfg app.Config, cfgPath string) *Session {
	return &Session{svc: app.New(cfg, cfgPath)}
}

func NewSessionFromService(svc *app.Service) *Session {
	return &Session{svc: svc}
}

func (s *Session) Close() error { return s.svc.Close() }

func (s *Session) Config() app.Config { return s.svc.Config() }

func (s *Session) Workspace() (*workspace.Workspace, error) {
	if ws, err := s.svc.Workspace(); err == nil {
		if stamp := manifestStamp(ws); stamp != s.stamp {
			if err := ws.Reload(); err != nil {
				return nil, fmt.Errorf("the staging session changed on disk and could not be reloaded; reopen the PVF: %w", err)
			}
			s.stamp = stamp
		}
		return ws, nil
	}
	cfg := s.svc.Config()
	if strings.TrimSpace(cfg.PVFPath) == "" {
		return nil, fmt.Errorf("%w; open one with the pvf_open tool, or pass --pvf / set PVFFORGE_PVF", app.ErrNoWorkspace)
	}
	ref := cfg.RefPVFPath
	if s.SkipRef {
		ref = ""
	}
	err := s.svc.OpenPVF(cfg.PVFPath, ref, cfg.SessionDir, cfg.Encoding)
	if err != nil && ref != "" {

		if s.svc.OpenPVF(cfg.PVFPath, "", cfg.SessionDir, cfg.Encoding) == nil {
			s.refErr, err = err, nil
		}
	}
	if err != nil {
		return nil, fmt.Errorf("open PVF %q: %w", cfg.PVFPath, err)
	}
	return s.opened()
}

func (s *Session) opened() (*workspace.Workspace, error) {
	ws, err := s.svc.Workspace()
	if err == nil {
		s.stamp = manifestStamp(ws)
	}
	return ws, err
}

func (s *Session) refWorkspace() (*workspace.Workspace, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	if ws.Ref() == nil {
		if s.refErr != nil {
			return nil, s.refErr
		}
		return nil, fmt.Errorf("%w; set ref_pvf_path with the pvf_open tool, or pass --ref / set PVFFORGE_REF_PVF", workspace.ErrNoReference)
	}
	return ws, nil
}

func (s *Session) KB() (*kb.KB, error) {
	if k, err := s.svc.KB(); err == nil {
		return k, nil
	}
	dir := s.svc.Config().KBDir
	if strings.TrimSpace(dir) != "" {
		if err := s.svc.OpenKB(dir); err != nil {
			return nil, err
		}
		return s.svc.KB()
	}
	if kb.HasEmbedded() {
		if err := s.svc.OpenEmbeddedKB(); err == nil {
			return s.svc.KB()
		}
	}
	return nil, fmt.Errorf("%w; set kb_dir with the pvf_open tool, or pass --kb / set PVFFORGE_KB_DIR", app.ErrNoKB)
}

func (s *Session) Packs() (*npk.PackSet, error) {
	if p, err := s.svc.Packs(); err == nil {
		return p, nil
	}
	dir := s.svc.Config().ClientDir
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("%w; set client_dir with the pvf_open tool, or pass --client / set PVFFORGE_CLIENT_DIR", app.ErrNoClient)
	}
	if err := s.svc.OpenClientDir(dir); err != nil {
		return nil, fmt.Errorf("open client directory: %w", err)
	}
	return s.svc.Packs()
}

func (s *Session) mutate(fn func(ws *workspace.Workspace) error) error {
	ws, err := s.Workspace()
	if err != nil {
		return err
	}
	if err = fn(ws); errors.Is(err, workspace.ErrSessionConflict) {
		if rerr := ws.Reload(); rerr != nil {
			return errors.Join(err, rerr)
		}
		err = fn(ws)
	}
	s.stamp = manifestStamp(ws)
	return err
}

func manifestStamp(ws *workspace.Workspace) string {
	fi, err := os.Stat(filepath.Join(ws.Dir(), "manifest.json"))
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d/%d", fi.ModTime().UnixNano(), fi.Size())
}

type OpenRequest struct {
	PVFPath    string  `json:"pvf_path,omitempty" doc:"Path of the primary Script.pvf on disk. It is only ever opened read-only; edits go to a staging session."`
	RefPVFPath *string `json:"ref_pvf_path,omitempty" doc:"Path of a second, read-only reference PVF for the pvf_ref_* tools. An empty string unmounts it."`
	ClientDir  string  `json:"client_dir,omitempty" doc:"Game client directory, or its ImagePacks2 folder, used to render icons."`
	KBDir      string  `json:"kb_dir,omitempty" doc:"Local knowledge base directory (containing data/kb.sqlite) used by the kb_* tools."`
	SessionDir string  `json:"session_dir,omitempty" doc:"Directory holding the staged edits. Defaults to a stable per-PVF directory, so earlier edits are restored."`
	Encoding   string  `json:"encoding,omitempty" enum:"auto,tw,cn,kr,jp,utf8" doc:"Text encoding of the PVF. Default auto; override only if names look garbled."`
}

func (s *Session) Open(req OpenRequest) (*InfoResult, error) {
	if req == (OpenRequest{}) {
		return nil, errors.New("nothing to open; give at least one of pvf_path, ref_pvf_path, client_dir, kb_dir, session_dir or encoding")
	}
	cfg := s.svc.Config()
	if req.PVFPath != "" || req.RefPVFPath != nil || req.SessionDir != "" || req.Encoding != "" {
		enc, session, ref := cfg.Encoding, cfg.SessionDir, cfg.RefPVFPath
		if req.PVFPath != "" && !samePath(req.PVFPath, cfg.PVFPath) {

			cfg.PVFPath, enc, session = req.PVFPath, pvf.EncodingAuto, ""
		}
		if cfg.PVFPath == "" {
			return nil, errors.New("pvf_path is required: no PVF is open yet")
		}
		if req.RefPVFPath != nil {
			ref = *req.RefPVFPath
		}
		if req.SessionDir != "" {
			session = req.SessionDir
		}
		if req.Encoding != "" {
			var err error
			if enc, err = pvf.ParseEncoding(req.Encoding); err != nil {
				return nil, err
			}
		}
		if err := s.svc.OpenPVF(cfg.PVFPath, ref, session, enc); err != nil {
			return nil, fmt.Errorf("open PVF %q: %w", cfg.PVFPath, err)
		}
		s.refErr = nil
		if _, err := s.opened(); err != nil {
			return nil, err
		}
	}
	if req.KBDir != "" {
		if err := s.svc.OpenKB(req.KBDir); err != nil {
			return nil, err
		}
	}
	if req.ClientDir != "" {
		if err := s.svc.OpenClientDir(req.ClientDir); err != nil {
			return nil, fmt.Errorf("open client directory: %w", err)
		}
	}
	return s.info(false), nil
}

func samePath(a, b string) bool {
	if a == b {
		return true
	}
	x, errX := os.Stat(a)
	y, errY := os.Stat(b)
	return errX == nil && errY == nil && os.SameFile(x, y)
}

type InfoResult struct {
	app.InfoSummary
	Format       pvf.ContainerFormat `json:"format,omitempty"`
	Registries   []*index.Registry   `json:"registries,omitempty"`
	Warnings     []string            `json:"warnings,omitempty"`
	WorkflowHint string              `json:"workflow_hint,omitempty"`
}

func (s *Session) Info() (*InfoResult, error) {
	var warnings []string
	cfg := s.svc.Config()
	if _, err := s.Workspace(); err != nil {
		if cfg.PVFPath != "" {
			return nil, err
		}
		warnings = append(warnings, err.Error())
	}
	if cfg.KBDir != "" {
		if k, err := s.KB(); err != nil {
			warnings = append(warnings, err.Error())
		} else if err := k.NutAPIError(); err != nil {
			warnings = append(warnings, err.Error())
		}
	}
	if cfg.ClientDir != "" {
		if _, err := s.Packs(); err != nil {
			warnings = append(warnings, err.Error())
		}
	}
	res := s.info(true)
	res.Warnings = append(warnings, res.Warnings...)
	return res, nil
}

func (s *Session) info(withIndex bool) *InfoResult {
	res := &InfoResult{
		InfoSummary:  s.svc.Info(withIndex),
		WorkflowHint: "Before editing: call pvf_guide(task) -> pvf_trace(item) -> read a real sample -> stage edits -> pvf_diff -> pvf_validate.",
	}
	if ws, err := s.svc.Workspace(); err == nil {
		res.Format = ws.Archive().Format()
		if withIndex {
			if idx, err := ws.Index(); err != nil {
				res.Warnings = append(res.Warnings, err.Error())
			} else {
				res.Registries = idx.Registries()
			}
		}
	}
	if s.refErr != nil {
		res.Warnings = append(res.Warnings, s.refErr.Error())
	}
	if p, err := s.svc.Packs(); err == nil {
		if w := p.Warnings(); len(w) > 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%d client archives could not be read, e.g. %v", len(w), w[0]))
		}
	}
	return res
}
