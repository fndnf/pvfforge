package ops

import (
	"errors"
	"fmt"
	"strings"

	"pvfforge/internal/npk"
	"pvfforge/internal/pvfpkg"
	"pvfforge/internal/workspace"
)

type PkgInspectRequest struct {
	PackagePath string `json:"package_path" req:"true" doc:"Path to a .pvfpkg.zip file."`
}

func (s *Session) PkgInspect(req PkgInspectRequest) (*pvfpkg.InspectSummary, error) {
	if strings.TrimSpace(req.PackagePath) == "" {
		return nil, errors.New("package_path is required")
	}
	return pvfpkg.Inspect(req.PackagePath)
}

type PkgExportRequest struct {
	Items              []ItemRef              `json:"items" req:"true" doc:"Virtual paths or numeric codes to package."`
	OutPath            string                 `json:"out_path" req:"true" doc:"Output .pvfpkg.zip path."`
	Registry           string                 `json:"registry,omitempty" doc:"Registry key for ambiguous codes."`
	ExtraFiles         []string               `json:"extra_files,omitempty" doc:"Extra PVF paths to include."`
	TextPatches        []pvfpkg.TextPatchSpec `json:"text_patches,omitempty" doc:"Declarative text patches (e.g. sqr/loadstate.nut)."`
	ID                 string                 `json:"id,omitempty" doc:"Package slug ID."`
	Name               string                 `json:"name,omitempty" doc:"Display name."`
	Version            string                 `json:"version,omitempty" doc:"Version (default 1.0.0)."`
	Category           string                 `json:"category,omitempty" doc:"Category (equipment|set|apc|giftbox|stackable|monster|skill|script)."`
	Author             string                 `json:"author,omitempty" doc:"Author name."`
	Description        string                 `json:"description,omitempty" doc:"Short description."`
	Tags               []string               `json:"tags,omitempty" doc:"Searchable tags."`
	IncludeCodeDeps    *bool                  `json:"include_code_deps,omitempty" doc:"Follow code deps like giftbox contents, appendages, APCs and sets (default true)."`
	MaxDepth           int                    `json:"max_depth,omitempty" doc:"Max dependency depth (default 4)."`
	BundleClientAssets bool                   `json:"bundle_client_assets,omitempty" doc:"Bundle referenced client .img assets."`
}

func (s *Session) PkgExport(req PkgExportRequest) (*workspace.ExportPackageResult, error) {
	if strings.TrimSpace(req.OutPath) == "" {
		return nil, errors.New("out_path is required")
	}
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	roots := make([]string, 0, len(req.Items))
	for _, ref := range req.Items {
		r, err := primary(ws).resolve(ref, req.Registry, "")
		if err != nil {
			return nil, fmt.Errorf("resolve %q: %w", ref, err)
		}
		roots = append(roots, r.path)
	}
	var packs *npk.PackSet
	if req.BundleClientAssets {
		if p, perr := s.Packs(); perr == nil {
			packs = p
		}
	}
	return ws.ExportPackage(workspace.ExportPackageRequest{
		Roots:              roots,
		ExtraFiles:         req.ExtraFiles,
		TextPatches:        req.TextPatches,
		OutPath:            req.OutPath,
		ID:                 req.ID,
		Name:               req.Name,
		Version:            req.Version,
		Category:           req.Category,
		Author:             req.Author,
		Description:        req.Description,
		Tags:               req.Tags,
		IncludeCodeDeps:    req.IncludeCodeDeps,
		MaxDepth:           req.MaxDepth,
		BundleClientAssets: req.BundleClientAssets,
		ClientPacks:        packs,
	})
}

type CodeOverride struct {
	Target string `json:"target" req:"true" doc:"Entry path or registry:oldCode."`
	Code   int32  `json:"code" req:"true" doc:"Target numeric code."`
}

type PkgImportRequest struct {
	PackagePath       string         `json:"package_path" req:"true" doc:"Path to a .pvfpkg.zip file."`
	ConflictPolicy    string         `json:"conflict_policy,omitempty" enum:"remap,overwrite,fail" doc:"Collision policy: remap (default), overwrite, or fail."`
	OverwriteExisting bool           `json:"overwrite_existing,omitempty" doc:"Overwrite existing files at the same path."`
	CodeOverrides     []CodeOverride `json:"code_overrides,omitempty" doc:"Pin target codes for package entries."`
	ApplyTextPatches  *bool          `json:"apply_text_patches,omitempty" doc:"Apply manifest text_patches (default true)."`
	AutoConvertZH     bool           `json:"auto_convert_zh,omitempty" doc:"Convert unencodable Simplified/Traditional runes for target encoding."`
	ClientPatchOut    string         `json:"client_patch_out,omitempty" doc:"Optional .npk path for bundled client .img assets."`
	Note              string         `json:"note,omitempty" doc:"Staging history note."`
	DryRun            bool           `json:"dry_run,omitempty" doc:"Preview remaps, rewritten refs, missing refs and diffs without staging."`
}

func (s *Session) PkgImport(req PkgImportRequest) (*workspace.ImportPackageResult, error) {
	if strings.TrimSpace(req.PackagePath) == "" {
		return nil, errors.New("package_path is required")
	}
	var overrides map[string]int32
	if len(req.CodeOverrides) > 0 {
		overrides = make(map[string]int32, len(req.CodeOverrides))
		for _, ov := range req.CodeOverrides {
			if strings.TrimSpace(ov.Target) == "" {
				return nil, errors.New("code_overrides target is required")
			}
			overrides[strings.TrimSpace(ov.Target)] = ov.Code
		}
	}
	wreq := workspace.ImportPackageRequest{
		PackagePath:       req.PackagePath,
		ConflictPolicy:    req.ConflictPolicy,
		OverwriteExisting: req.OverwriteExisting,
		CodeOverrides:     overrides,
		ApplyTextPatches:  req.ApplyTextPatches,
		AutoConvertZH:     req.AutoConvertZH,
		ClientPatchOut:    req.ClientPatchOut,
		Note:              req.Note,
		DryRun:            req.DryRun,
	}
	if req.DryRun {
		ws, err := s.Workspace()
		if err != nil {
			return nil, err
		}
		return ws.ImportPackage(wreq)
	}
	var res *workspace.ImportPackageResult
	err := s.mutate(func(ws *workspace.Workspace) error {
		var ierr error
		res, ierr = ws.ImportPackage(wreq)
		return ierr
	})
	return res, err
}

type PkgFromLooseRequest struct {
	InputPath     string                     `json:"input_path" req:"true" doc:"Loose folder or .zip path."`
	OutPath       string                     `json:"out_path,omitempty" doc:"If omitted, scans only and returns docs/paths/ambiguities. If set, packs into .pvfpkg.zip."`
	ID            string                     `json:"id,omitempty" doc:"Package slug ID."`
	Name          string                     `json:"name,omitempty" doc:"Display name."`
	Category      string                     `json:"category,omitempty" doc:"Category (equipment|set|apc|giftbox|stackable|monster|skill|script)."`
	Author        string                     `json:"author,omitempty" doc:"Author name."`
	FileOverrides []pvfpkg.LooseFileOverride `json:"file_overrides,omitempty" doc:"Remap or skip loose source files."`
	Entries       []pvfpkg.EntrySpec         `json:"entries,omitempty" doc:"Explicit registry/code/path entries."`
	TextPatches   []pvfpkg.TextPatchSpec     `json:"text_patches,omitempty" doc:"Declarative text patches (e.g. sqr/loadstate.nut)."`
}

type PkgFromLooseResult struct {
	Mode   string                  `json:"mode"` // "scan" or "pack"
	Scan   *pvfpkg.LooseScanReport `json:"scan,omitempty"`
	Packed *pvfpkg.PackLooseResult `json:"packed,omitempty"`
}

func (s *Session) PkgFromLoose(req PkgFromLooseRequest) (*PkgFromLooseResult, error) {
	if strings.TrimSpace(req.InputPath) == "" {
		return nil, errors.New("input_path is required")
	}
	if strings.TrimSpace(req.OutPath) == "" {
		scan, err := pvfpkg.ScanLoose(req.InputPath)
		if err != nil {
			return nil, err
		}
		return &PkgFromLooseResult{Mode: "scan", Scan: scan}, nil
	}
	packed, err := pvfpkg.PackLoose(pvfpkg.PackLooseRequest{
		InputPath:     req.InputPath,
		OutPath:       req.OutPath,
		ID:            req.ID,
		Name:          req.Name,
		Category:      req.Category,
		Author:        req.Author,
		FileOverrides: req.FileOverrides,
		Entries:       req.Entries,
		TextPatches:   req.TextPatches,
	})
	if err != nil {
		return nil, err
	}
	return &PkgFromLooseResult{Mode: "pack", Packed: packed}, nil
}
