package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
	"pvfforge/internal/pvfpkg"
)

// ExportPackageRequest describes how to build and optionally write a .pvfpkg.zip package
// from one or more items/files in the current workspace.
type ExportPackageRequest struct {
	Roots              []string               `json:"roots"`
	ExtraFiles         []string               `json:"extra_files,omitempty"`
	TextPatches        []pvfpkg.TextPatchSpec `json:"text_patches,omitempty"`
	OutPath            string                 `json:"out_path,omitempty"`
	ID                 string                 `json:"id,omitempty"`
	Name               string                 `json:"name,omitempty"`
	Version            string                 `json:"version,omitempty"`
	Category           string                 `json:"category,omitempty"`
	Author             string                 `json:"author,omitempty"`
	Description        string                 `json:"description,omitempty"`
	Tags               []string               `json:"tags,omitempty"`
	IncludeCodeDeps    *bool                  `json:"include_code_deps,omitempty"`
	MaxDepth           int                    `json:"max_depth,omitempty"`
	BundleClientAssets bool                   `json:"bundle_client_assets,omitempty"`
	ClientPacks        *npk.PackSet           `json:"-"`
}

// ExportPackageResult summarizes a built/exported package.
type ExportPackageResult struct {
	OutPath              string          `json:"out_path,omitempty"`
	ArchiveSize          int64           `json:"archive_size,omitempty"`
	Manifest             pvfpkg.Manifest `json:"manifest"`
	MissingFiles         []string        `json:"missing_files,omitempty"`
	MissingClientImages  []string        `json:"missing_client_images,omitempty"`
	Warnings             []string        `json:"warnings,omitempty"`
	Package              *pvfpkg.Package `json:"-"`
}

// ExportPackage extracts the requested roots, their PVF dependencies (including
// typed code dependencies by default), registry entries and optional client IMG
// assets into a portable UTF-8 .pvfpkg.zip archive.
func (w *Workspace) ExportPackage(req ExportPackageRequest) (*ExportPackageResult, error) {
	w.opMu.RLock()
	defer w.opMu.RUnlock()

	if len(req.Roots) == 0 && len(req.ExtraFiles) == 0 && len(req.TextPatches) == 0 {
		return nil, errors.New("at least one root path, extra_file or text_patch is required")
	}

	idx, err := w.Index()
	if err != nil {
		return nil, err
	}

	roots := make([]string, 0, len(req.Roots))
	for _, r := range req.Roots {
		norm := pvf.NormalizePath(r)
		if norm == "" {
			continue
		}
		if !w.Has(norm) {
			return nil, fmt.Errorf("root path %q does not exist in workspace", norm)
		}
		if !slices.Contains(roots, norm) {
			roots = append(roots, norm)
		}
	}

	followCode := req.IncludeCodeDeps == nil || *req.IncludeCodeDeps
	maxDepth := req.MaxDepth
	if maxDepth <= 0 {
		maxDepth = 4
	}

	res := &ExportPackageResult{}
	fileSet := make(map[string]struct{})
	var clientImages, clientSounds []string

	if len(roots) > 0 {
		deps := idx.ExtractDependenciesMulti(roots, index.DependencyOptions{
			MaxDepth:       maxDepth,
			FollowCodeRefs: followCode,
		})
		for _, p := range deps.PVFFiles {
			fileSet[p] = struct{}{}
		}
		clientImages = append(clientImages, deps.ClientImages...)
		clientSounds = append(clientSounds, deps.ClientSounds...)
		res.MissingFiles = deps.MissingFiles
		if len(deps.MissingFiles) > 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%d referenced PVF file(s) were missing in source workspace", len(deps.MissingFiles)))
		}
	}

	for _, ef := range req.ExtraFiles {
		norm := pvf.NormalizePath(ef)
		if norm == "" {
			continue
		}
		if !w.Has(norm) {
			return nil, fmt.Errorf("extra file %q does not exist in workspace", norm)
		}
		fileSet[norm] = struct{}{}
	}

	var allPaths []string
	for p := range fileSet {
		if p == stringTablePath || p == stringListPath || strings.HasSuffix(p, ".lst") {
			res.Warnings = append(res.Warnings, fmt.Sprintf("skipped system/registry file %q (registrations are recorded in manifest entries)", p))
			continue
		}
		allPaths = append(allPaths, p)
	}
	sort.Strings(allPaths)

	pkg := &pvfpkg.Package{
		Manifest: pvfpkg.Manifest{
			FormatVersion:        pvfpkg.FormatVersion,
			ID:                   strings.TrimSpace(req.ID),
			Name:                 strings.TrimSpace(req.Name),
			Version:              strings.TrimSpace(req.Version),
			Category:             strings.TrimSpace(req.Category),
			Author:               strings.TrimSpace(req.Author),
			Description:          strings.TrimSpace(req.Description),
			Tags:                 slices.Clone(req.Tags),
			SourceEncoding:       string(w.Encoding()),
			CreatedAt:            time.Now().UTC(),
			Roots:                roots,
			TextPatches:          slices.Clone(req.TextPatches),
			RequiredClientImages: clientImages,
			RequiredClientSounds: clientSounds,
		},
		Files:        make(map[string][]byte, len(allPaths)),
		ClientAssets: make(map[string][]byte),
	}

	st := w.StringTable()
	sv := w.StringView()
	enc := w.Encoding()

	for _, p := range allPaths {
		raw, err := w.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", p, err)
		}

		var (
			format  pvfpkg.FileFormat
			payload []byte
		)
		switch {
		case pvf.IsBinaryScript(raw):
			text, warn, err := exportBinaryScript(p, raw, st, sv)
			if err != nil {
				return nil, fmt.Errorf("decompile %q: %w", p, err)
			}
			if warn != "" {
				res.Warnings = append(res.Warnings, warn)
			}
			format = pvfpkg.FormatScript
			payload = []byte(text)

		case !isBinaryAsset(raw) && isKnownTextFile(p):
			textEnc, clean := pvf.DetectTextEncoding(raw, enc)
			if clean {
				decoded, err := pvf.DecodeText(raw, textEnc)
				if err != nil {
					return nil, fmt.Errorf("decode text %q: %w", p, err)
				}
				format = pvfpkg.FormatText
				payload = []byte(decoded)
			} else {
				format = pvfpkg.FormatBinary
				payload = append([]byte(nil), raw...)
			}

		default:
			format = pvfpkg.FormatBinary
			payload = append([]byte(nil), raw...)
		}

		pkg.Files[p] = payload
		pkg.Manifest.Files = append(pkg.Manifest.Files, pvfpkg.FileSpec{
			Path:   p,
			Format: format,
		})

		if it, ok := idx.LookupByPath(p); ok && it.Registry != "" && it.Registry != "shop" {
			lstPath := ""
			if reg, ok := idx.Registry(it.Registry); ok {
				lstPath = reg.LstPath
			}
			pkg.Manifest.Entries = append(pkg.Manifest.Entries, pvfpkg.EntrySpec{
				Registry: it.Registry,
				LstPath:  lstPath,
				Code:     it.Code,
				Path:     p,
				Name:     it.Name,
				Category: string(it.Category),
			})
		}
	}

	// Infer friendly defaults from primary root when omitted.
	if pkg.Manifest.Name == "" {
		pkg.Manifest.Name = inferPackageName(idx, roots, allPaths)
	}
	if pkg.Manifest.ID == "" {
		seed := pkg.Manifest.Name
		if len(roots) > 0 {
			base := strings.TrimSuffix(path.Base(roots[0]), path.Ext(roots[0]))
			if base != "" {
				seed = base
			}
		}
		pkg.Manifest.ID = pvfpkg.SanitizeID(seed)
	}
	if pkg.Manifest.Category == "" {
		pkg.Manifest.Category = inferPackageCategory(idx, roots, pkg.Manifest.Files, pkg.Files)
	}
	if pkg.Manifest.Version == "" {
		pkg.Manifest.Version = "1.0.0"
	}

	if req.BundleClientAssets {
		if req.ClientPacks == nil {
			res.Warnings = append(res.Warnings, "bundle_client_assets requested, but no client ImagePacks2 directory is loaded")
		} else {
			seenClient := make(map[string]bool)
			for _, imgPath := range clientImages {
				entry, ok := req.ClientPacks.Entry(imgPath)
				if !ok {
					res.MissingClientImages = append(res.MissingClientImages, imgPath)
					continue
				}
				key := pvf.NormalizePath(entry.Name)
				if seenClient[key] {
					continue
				}
				seenClient[key] = true
				data, err := npk.ReadNPKEntryData(entry)
				if err != nil {
					res.Warnings = append(res.Warnings, fmt.Sprintf("failed to extract client image %q: %v", imgPath, err))
					continue
				}
				pkg.ClientAssets[key] = data
				pkg.Manifest.ClientAssets = append(pkg.Manifest.ClientAssets, pvfpkg.ClientAssetSpec{
					Path: key,
					Kind: pvfpkg.InferClientAssetKind(key),
				})
			}
			if len(res.MissingClientImages) > 0 {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%d referenced client image(s) were not found in client NPKs", len(res.MissingClientImages)))
			}
		}
	}

	rawZip, err := pvfpkg.WriteZipBytes(pkg)
	if err != nil {
		return nil, err
	}
	// Reload once from serialized bytes so Manifest checksums/sizes/order are canonical.
	canonical, err := pvfpkg.ReadZipBytes(rawZip)
	if err != nil {
		return nil, err
	}

	res.Package = canonical
	res.Manifest = canonical.Manifest
	res.ArchiveSize = int64(len(rawZip))

	if strings.TrimSpace(req.OutPath) != "" {
		if err := pvfpkg.WriteZip(req.OutPath, canonical); err != nil {
			return nil, fmt.Errorf("write package %q: %w", req.OutPath, err)
		}
		res.OutPath = req.OutPath
	}

	return res, nil
}

// exportBinaryScript decompiles a binary script into portable UTF-8 text,
// inlining resolved <idx::key> string links as plain string tokens so the
// exported script does not break in target PVFs with different .str tables.
func exportBinaryScript(filePath string, raw []byte, st *pvf.StringTable, sv *pvf.StringView) (string, string, error) {
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return "", "", err
	}
	local := pvf.NewStringTable(pvf.EncodingUTF8)
	out := make([]pvf.Token, 0, len(tokens))
	internLocal := func(s string) uint32 {
		n, _ := local.Intern(strings.ToValidUTF8(s, "\ufffd"))
		return uint32(n)
	}
	unresolvedLinks := 0
	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		if t.Type == pvf.TokenStringLinkIndex && i+1 < len(tokens) && tokens[i+1].Type == pvf.TokenStringLink {
			key, _ := st.Get(int(tokens[i+1].Value))
			if resolved, ok := sv.Lookup(int(t.Int32()), key); ok {
				out = append(out, pvf.Token{Type: pvf.TokenString, Value: internLocal(resolved)})
				i++
				continue
			}
			unresolvedLinks++
		}
		if hasStringIndex(t.Type) {
			s, ok := st.Get(int(t.Value))
			if !ok && t.Value == pvf.NkpiEmptyString {
				s, ok = "", true
			}
			if !ok {
				return "", "", fmt.Errorf("string index %d out of range", t.Value)
			}
			t.Value = internLocal(s)
		}
		out = append(out, t)
	}
	var warn string
	if unresolvedLinks > 0 {
		warn = fmt.Sprintf("%q has %d unresolved localized string link(s) preserved verbatim", filePath, unresolvedLinks)
	}
	return pvf.DecompileTokens(out, local, sv), warn, nil
}

func inferPackageName(idx *index.Index, roots, allPaths []string) string {
	for _, r := range roots {
		if it, ok := idx.LookupByPath(r); ok && strings.TrimSpace(it.Name) != "" {
			return it.Name
		}
	}
	if len(roots) > 0 {
		return path.Base(roots[0])
	}
	if len(allPaths) > 0 {
		return path.Base(allPaths[0])
	}
	return "PVF Package"
}

func inferPackageCategory(idx *index.Index, roots []string, files []pvfpkg.FileSpec, payloads map[string][]byte) string {
	if len(roots) == 0 {
		for _, f := range files {
			if strings.HasSuffix(f.Path, ".nut") {
				return "script"
			}
		}
		return "mixed"
	}
	first := roots[0]
	ext := strings.ToLower(path.Ext(first))
	if ext == ".aic" {
		return "apc"
	}
	if ext == ".stk" {
		txt := strings.ToLower(string(payloads[first]))
		if strings.Contains(txt, "[package data") || strings.Contains(txt, "[random list]") {
			return "giftbox"
		}
		if strings.Contains(txt, "[summon apc]") || strings.Contains(txt, "[ai character]") {
			return "apc"
		}
		return "stackable"
	}
	if ext == ".equ" {
		txt := strings.ToLower(string(payloads[first]))
		if strings.Contains(txt, "[set item]") || strings.Contains(txt, "[set item master]") || strings.Contains(txt, "[part set index]") {
			return "set"
		}
		return "equipment"
	}
	if it, ok := idx.LookupByPath(first); ok && it.Category != "" {
		return string(it.Category)
	}
	return string(domain.CategoryFromPath(first, ""))
}

// ImportPackageRequest configures importing a .pvfpkg.zip archive into the workspace.
type ImportPackageRequest struct {
	PackagePath       string           `json:"package_path,omitempty"`
	Package           *pvfpkg.Package  `json:"-"`
	ConflictPolicy    string           `json:"conflict_policy,omitempty"` // "remap" (default), "overwrite", "fail"
	OverwriteExisting bool             `json:"overwrite_existing,omitempty"`
	CodeOverrides     map[string]int32 `json:"code_overrides,omitempty"` // key: virtual path or "registry:oldCode"
	ApplyTextPatches  *bool            `json:"apply_text_patches,omitempty"`
	AutoConvertZH     bool             `json:"auto_convert_zh,omitempty"` // convert unencodable Simplified/Traditional runes to fit target encoding
	ClientPatchOut    string           `json:"client_patch_out,omitempty"` // optional output .npk path for bundled .img assets
	Note              string           `json:"note,omitempty"`
	DryRun            bool             `json:"dry_run,omitempty"`
}

// ImportedEntry describes one registered .lst entry imported from a package.
type ImportedEntry struct {
	Registry     string `json:"registry"`
	LstPath      string `json:"lst_path"`
	OldCode      int32  `json:"old_code"`
	NewCode      int32  `json:"new_code"`
	CodeRemapped bool   `json:"code_remapped,omitempty"`
	OldPath      string `json:"old_path"`
	NewPath      string `json:"new_path"`
	PathRemapped bool   `json:"path_remapped,omitempty"`
	Name         string `json:"name,omitempty"`
}

// RewrittenRef records one intra-package reference updated because a target's
// code or path was remapped during import.
type RewrittenRef struct {
	SourcePath string `json:"source_path"`
	Section    string `json:"section,omitempty"`
	Kind       string `json:"kind"` // "code" or "path"
	Registry   string `json:"registry,omitempty"`
	OldValue   string `json:"old_value"`
	NewValue   string `json:"new_value"`
}

// MissingExternalRef reports a code referenced by the package that neither
// belongs to the package nor exists in the target PVF.
type MissingExternalRef struct {
	SourcePath string   `json:"source_path"`
	Section    string   `json:"section"`
	Code       int32    `json:"code"`
	Registries []string `json:"registries"`
}

// ImportPackageResult summarizes a dry-run or committed package import.
type ImportPackageResult struct {
	PackageID           string               `json:"package_id"`
	PackageName         string               `json:"package_name"`
	Version             string               `json:"version,omitempty"`
	DryRun              bool                 `json:"dry_run"`
	OpID                string               `json:"op_id,omitempty"`
	Entries             []ImportedEntry      `json:"entries,omitempty"`
	FilesWritten        []string             `json:"files_written,omitempty"`
	FilesSkipped        []string             `json:"files_skipped,omitempty"`
	TextPatchesApplied  []string             `json:"text_patches_applied,omitempty"`
	RewrittenRefs       []RewrittenRef       `json:"rewritten_refs,omitempty"`
	MissingExternalRefs []MissingExternalRef `json:"missing_external_refs,omitempty"`
	ClientImages        []string             `json:"client_images,omitempty"`
	ClientSounds        []string             `json:"client_sounds,omitempty"`
	ClientPatchWritten  string               `json:"client_patch_written,omitempty"`
	ConvertedZHCount    int                  `json:"converted_zh_count,omitempty"`
	Warnings            []string             `json:"warnings,omitempty"`
	Diffs               []FileDiff           `json:"diffs,omitempty"`
}

// ImportPackage validates, compiles, smart-remaps IDs/paths and cross-references,
// applies declarative text patches, and stages the entire package as a single
// atomic, rollback-able transaction.
func (w *Workspace) ImportPackage(req ImportPackageRequest) (*ImportPackageResult, error) {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	if w.isNkpi() {
		return nil, fmt.Errorf("%w：不能导入资源包", pvf.ErrNkpiLimit)
	}

	pkg := req.Package
	if pkg == nil {
		if strings.TrimSpace(req.PackagePath) == "" {
			return nil, errors.New("package_path is required")
		}
		var err error
		if pkg, err = pvfpkg.ReadZip(req.PackagePath); err != nil {
			return nil, fmt.Errorf("read package %q: %w", req.PackagePath, err)
		}
	} else if err := pkg.Manifest.Validate(); err != nil {
		return nil, fmt.Errorf("invalid package manifest: %w", err)
	}

	policy := strings.ToLower(strings.TrimSpace(req.ConflictPolicy))
	if policy == "" {
		policy = "remap"
	}
	switch policy {
	case "remap", "overwrite", "fail":
	default:
		return nil, fmt.Errorf("unsupported conflict_policy %q (expected remap, overwrite or fail)", req.ConflictPolicy)
	}

	primaryIdx, err := w.registryIndex()
	if err != nil {
		return nil, err
	}

	tx := w.begin()
	res := &ImportPackageResult{
		PackageID:    pkg.Manifest.ID,
		PackageName:  pkg.Manifest.Name,
		Version:      pkg.Manifest.Version,
		DryRun:       req.DryRun,
		ClientImages: slices.Clone(pkg.Manifest.RequiredClientImages),
		ClientSounds: slices.Clone(pkg.Manifest.RequiredClientSounds),
	}

	// Open all needed .lst registries and track used code sets across this transaction.
	lstDocs := make(map[string]*lstDoc)
	usedByLst := make(map[string]map[int32]bool)

	openLstTracked := func(lstPath string) (*lstDoc, map[int32]bool, error) {
		if d, ok := lstDocs[lstPath]; ok {
			return d, usedByLst[lstPath], nil
		}
		d, err := tx.openLst(lstPath)
		if err != nil {
			return nil, nil, err
		}
		own, shared, _ := tx.usedCodes(d)
		used := make(map[int32]bool, len(own)+len(shared))
		for c := range own {
			used[c] = true
		}
		for c := range shared {
			used[c] = true
		}
		lstDocs[lstPath] = d
		usedByLst[lstPath] = used
		return d, used, nil
	}

	markCodeUsed := func(lstPath string, code int32) {
		if u, ok := usedByLst[lstPath]; ok {
			u[code] = true
		}
		if shared := sharedIDRegistry(lstPath); shared != "" {
			if u, ok := usedByLst[shared]; ok {
				u[code] = true
			}
		}
	}

	// Phase 1: Plan registry codes and target paths for all registered entries.
	codeRemap := make(map[string]map[int32]int32) // registry -> oldCode -> newCode
	pkgCodes := make(map[string]map[int32]bool)   // registry -> set of oldCode in pkg
	pathRemap := make(map[string]string)          // oldPath -> newPath (only when changed)
	entryByOldPath := make(map[string]*ImportedEntry, len(pkg.Manifest.Entries))
	plannedPaths := make(map[string]bool)

	for _, e := range pkg.Manifest.Entries {
		lstPath, err := tx.resolveRegistry(e.Registry, e.LstPath)
		if err != nil {
			return nil, fmt.Errorf("entry %q (registry %q): %w", e.Path, e.Registry, err)
		}
		d, used, err := openLstTracked(lstPath)
		if err != nil {
			return nil, err
		}
		// Ensure shared equipment/stackable registry is also tracked if it exists.
		if shared := sharedIDRegistry(lstPath); shared != "" && tx.has(shared) {
			if _, _, err := openLstTracked(shared); err != nil {
				return nil, err
			}
		}

		if pkgCodes[e.Registry] == nil {
			pkgCodes[e.Registry] = make(map[int32]bool)
		}
		pkgCodes[e.Registry][e.Code] = true

		// Check explicit code override first.
		var override *int32
		if c, ok := req.CodeOverrides[e.Path]; ok {
			override = &c
		} else if c, ok := req.CodeOverrides[fmt.Sprintf("%s:%d", e.Registry, e.Code)]; ok {
			override = &c
		}

		newCode := e.Code
		if override != nil {
			if *override < 0 {
				return nil, fmt.Errorf("invalid code override %d for %q", *override, e.Path)
			}
			newCode = *override
			if used[newCode] && policy != "overwrite" {
				if curRel, ok := d.lookup(newCode); !ok || d.fullPath(curRel) != e.Path {
					free, _ := freeCode(used, newCode+1)
					return nil, fmt.Errorf("override code %d for %q is already in use in %q (next free: %d)", newCode, e.Path, lstPath, free)
				}
			}
		} else if used[e.Code] {
			curRel, inSameLst := d.lookup(e.Code)
			sameTarget := inSameLst && d.fullPath(curRel) == e.Path
			switch policy {
			case "fail":
				return nil, fmt.Errorf("code %d in %q is already in use (required by %q); use conflict_policy=\"remap\" or pass code_overrides", e.Code, lstPath, e.Path)
			case "overwrite":
				if !sameTarget {
					res.Warnings = append(res.Warnings, fmt.Sprintf("code %d in %q overwritten for %q", e.Code, lstPath, e.Path))
				}
				newCode = e.Code
			case "remap":
				if sameTarget && req.OverwriteExisting {
					newCode = e.Code
				} else {
					var ferr error
					newCode, ferr = freeCode(used, e.Code+1)
					if ferr != nil {
						return nil, fmt.Errorf("allocate free code in %q for %q: %w", lstPath, e.Path, ferr)
					}
				}
			}
		}
		markCodeUsed(lstPath, newCode)

		// Plan destination path (must stay inside the .lst directory).
		newPath, err := w.checkPath(e.Path)
		if err != nil {
			return nil, fmt.Errorf("entry path %q: %w", e.Path, err)
		}
		pathTaken := (tx.has(newPath) || plannedPaths[newPath])
		if pathTaken {
			if policy == "overwrite" || req.OverwriteExisting {
				res.Warnings = append(res.Warnings, fmt.Sprintf("existing file %q will be overwritten", newPath))
			} else if policy == "fail" {
				return nil, fmt.Errorf("file %q already exists in target PVF", newPath)
			} else {
				// Disambiguate inside the same directory so .lst relative path remains valid.
				ext := path.Ext(newPath)
				stem := strings.TrimSuffix(newPath, ext)
				cand := fmt.Sprintf("%s_pkg_%d%s", stem, newCode, ext)
				for i := 2; tx.has(cand) || plannedPaths[cand]; i++ {
					cand = fmt.Sprintf("%s_pkg_%d_%d%s", stem, newCode, i, ext)
				}
				if _, err := w.checkPath(cand); err != nil {
					return nil, err
				}
				pathRemap[e.Path] = cand
				newPath = cand
			}
		}
		plannedPaths[newPath] = true

		if codeRemap[e.Registry] == nil {
			codeRemap[e.Registry] = make(map[int32]int32)
		}
		codeRemap[e.Registry][e.Code] = newCode

		imp := ImportedEntry{
			Registry:     e.Registry,
			LstPath:      lstPath,
			OldCode:      e.Code,
			NewCode:      newCode,
			CodeRemapped: newCode != e.Code,
			OldPath:      e.Path,
			NewPath:      newPath,
			PathRemapped: newPath != e.Path,
			Name:         e.Name,
		}
		res.Entries = append(res.Entries, imp)
		entryByOldPath[e.Path] = &res.Entries[len(res.Entries)-1]
	}

	// Build registry lookup helper for external-reference checks.
	targetHasCode := func(code int32, regs []string) bool {
		for _, r := range regs {
			if reg, ok := primaryIdx.Registry(r); ok {
				if _, exists := reg.ByCode[code]; exists {
					return true
				}
			}
		}
		return false
	}

	// Phase 2: Compile, rewrite intra-package code/path references, and stage all PVF files.
	seenMissingExt := make(map[string]bool)
	for _, f := range pkg.Manifest.Files {
		rawPayload := pkg.Files[f.Path]
		dstPath := f.Path
		isRegistered := false
		if imp, ok := entryByOldPath[f.Path]; ok {
			dstPath = imp.NewPath
			isRegistered = true
		}

		dstPath, err := w.checkPath(dstPath)
		if err != nil {
			return nil, fmt.Errorf("file %q: %w", dstPath, err)
		}

		// Compile payload into target PVF representation.
		var compiled []byte
		switch f.Format {
		case pvfpkg.FormatScript:
			scriptText := string(rawPayload)
			if req.AutoConvertZH {
				var n int
				scriptText, n = adaptTextForEncoding(scriptText, tx.enc)
				res.ConvertedZHCount += n
			}
			// A binary animation refers to client images only, so there are no references to rewrite.
			if isANI(dstPath) && !tx.keepsScriptANI(dstPath) {
				if compiled, err = tx.compileANI(dstPath, scriptText); err != nil {
					return nil, err
				}
				break
			}
			tokens, err := tx.compilePackageScript(f.Path, scriptText)
			if err != nil {
				return nil, fmt.Errorf("compile %q: %w", f.Path, err)
			}
			rewrites, missingExt, err := tx.rewritePackageTokens(f.Path, dstPath, tokens, codeRemap, pkgCodes, pathRemap, targetHasCode)
			if err != nil {
				return nil, fmt.Errorf("rewrite references in %q: %w", f.Path, err)
			}
			res.RewrittenRefs = append(res.RewrittenRefs, rewrites...)
			for _, m := range missingExt {
				key := fmt.Sprintf("%s|%s|%d", m.SourcePath, m.Section, m.Code)
				if !seenMissingExt[key] {
					seenMissingExt[key] = true
					res.MissingExternalRefs = append(res.MissingExternalRefs, m)
				}
			}
			compiled = encodeScript(tokens, nil)

		case pvfpkg.FormatText:
			text := string(rawPayload)
			if req.AutoConvertZH {
				var n int
				text, n = adaptTextForEncoding(text, tx.enc)
				res.ConvertedZHCount += n
			}
			if err := checkEncodable(text, tx.enc); err != nil {
				return nil, fmt.Errorf("encode %q: %w", dstPath, err)
			}
			compiled, err = pvf.EncodeTextStrict(text, tx.enc)
			if err != nil {
				return nil, fmt.Errorf("encode %q: %w", dstPath, err)
			}

		case pvfpkg.FormatBinary:
			compiled = append([]byte(nil), rawPayload...)

		default:
			return nil, fmt.Errorf("file %q: unsupported format %q", f.Path, f.Format)
		}

		// For unregistered files that already exist in target PVF, follow conflict policy.
		if !isRegistered && tx.has(dstPath) {
			existing, _ := tx.read(dstPath)
			if bytes.Equal(existing, compiled) {
				res.FilesSkipped = append(res.FilesSkipped, dstPath)
				continue
			}
			switch {
			case policy == "overwrite" || req.OverwriteExisting:
				res.Warnings = append(res.Warnings, fmt.Sprintf("dependency %q already exists and will be overwritten", dstPath))
			case policy == "fail":
				return nil, fmt.Errorf("dependency %q already exists in target PVF with different content", dstPath)
			default:
				res.FilesSkipped = append(res.FilesSkipped, dstPath)
				res.Warnings = append(res.Warnings, fmt.Sprintf("dependency %q already exists in target PVF with different content; kept existing version", dstPath))
				continue
			}
		}

		tx.set(dstPath, txnFile{data: compiled, origin: compiled})
		res.FilesWritten = append(res.FilesWritten, dstPath)
	}

	if len(res.MissingExternalRefs) > 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%d external code reference(s) do not exist in the target PVF; review missing_external_refs", len(res.MissingExternalRefs)))
	}

	// Phase 3: Apply .lst registrations.
	for _, imp := range res.Entries {
		d := lstDocs[imp.LstPath]
		rel, err := lstRelPath(d.path, imp.NewPath)
		if err != nil {
			return nil, err
		}
		d.set(imp.NewCode, rel)
	}
	for _, lstPath := range sortedKeys(lstDocs) {
		if err := tx.saveLst(lstDocs[lstPath]); err != nil {
			return nil, err
		}
	}

	// Phase 4: Apply declarative text patches (e.g. sqr/loadstate.nut hooks).
	applyPatches := req.ApplyTextPatches == nil || *req.ApplyTextPatches
	if applyPatches && len(pkg.Manifest.TextPatches) > 0 {
		for _, tp := range pkg.Manifest.TextPatches {
			normPath, err := w.checkPath(tp.Path)
			if err != nil {
				return nil, fmt.Errorf("text_patch %q: %w", tp.Path, err)
			}
			if req.AutoConvertZH {
				var n int
				tp.Content, n = adaptTextForEncoding(tp.Content, tx.enc)
				res.ConvertedZHCount += n
			}
			if err := tx.applyPackageTextPatch(normPath, pkg.Manifest.ID, tp, res); err != nil {
				return nil, fmt.Errorf("text_patch %q: %w", normPath, err)
			}
			res.TextPatchesApplied = append(res.TextPatchesApplied, normPath)
		}
	}

	if req.DryRun {
		res.Diffs, err = tx.previewDiffs()
		return res, err
	}

	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = fmt.Sprintf("import package %s (%s)", pkg.Manifest.ID, pkg.Manifest.Name)
	}
	op, err := tx.commit(opImportPackage, note, "")
	if err != nil {
		return nil, err
	}
	if op != nil {
		res.OpID = op.ID
	}

	// Phase 5: Optionally write bundled client .img assets into an isolated patch NPK.
	if outNPK := strings.TrimSpace(req.ClientPatchOut); outNPK != "" {
		var npkEntries []npk.RawEntry
		for _, ca := range pkg.Manifest.ClientAssets {
			if ca.Kind != "img" {
				continue
			}
			imgPath := ca.Path
			if !strings.HasPrefix(imgPath, "sprite/") {
				imgPath = "sprite/" + imgPath
			}
			npkEntries = append(npkEntries, npk.RawEntry{
				Path: imgPath,
				Data: pkg.ClientAssets[ca.Path],
			})
		}
		if len(npkEntries) > 0 {
			if err := npk.WriteNPK(outNPK, npkEntries); err != nil {
				return nil, fmt.Errorf("write client patch NPK %q: %w", outNPK, err)
			}
			res.ClientPatchWritten = outNPK
		} else {
			res.Warnings = append(res.Warnings, "client_patch_out was set, but this package bundles no .img client assets")
		}
	}

	return res, nil
}

// compilePackageScript compiles a portable UTF-8 #PVF_File script into target
// workspace tokens, resolving any <idx::key`fallback`> string links whose key is
// absent in the target PVF's StringView into plain string tokens.
func (tx *txn) compilePackageScript(filePath, text string) ([]pvf.Token, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	text = fixExponentFloats(text)

	// Pre-resolve any <idx::key`resolved`> links that do not match the target StringView.
	text = resolveForeignStringLinks(text, tx.w.StringView())

	local := pvf.NewStringTable(pvf.EncodingUTF8)
	tokens, compileErrs := pvf.CompileToTokens(text, local, false)
	if len(compileErrs) > 0 {
		return nil, &ScriptError{Path: filePath, Errors: compileErrs}
	}
	var errs []pvf.CompileError
	for i, tok := range tokens {
		if !hasStringIndex(tok.Type) {
			continue
		}
		s, _ := local.Get(int(tok.Value))
		id, err := tx.intern(s)
		if err != nil {
			errs = append(errs, pvf.CompileError{Line: lineOf(text, s), Token: quoteShort(s), Message: err.Error()})
			continue
		}
		tokens[i].Value = id
	}
	if len(errs) > 0 {
		return nil, &ScriptError{Path: filePath, Errors: errs}
	}
	return tokens, nil
}

// resolveForeignStringLinks replaces <idx::key`resolved`> with `resolved` when
// target StringView does not resolve (idx, key) to the same text.
func resolveForeignStringLinks(text string, sv *pvf.StringView) string {
	if !strings.Contains(text, "::") {
		return text
	}
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); {
		if text[i] == '<' {
			end := strings.IndexByte(text[i+1:], '>')
			if end > 0 {
				inner := text[i+1 : i+1+end]
				if sep := strings.Index(inner, "::"); sep > 0 {
					if idxVal, err := strconv.ParseInt(inner[:sep], 10, 32); err == nil {
						rest := inner[sep+2:]
						if bt1 := strings.IndexByte(rest, '`'); bt1 >= 0 {
							if bt2 := strings.LastIndexByte(rest, '`'); bt2 > bt1 {
								key := rest[:bt1]
								resolved := rest[bt1+1 : bt2]
								if cur, ok := sv.Lookup(int(idxVal), key); !ok || cur != resolved {
									out.WriteByte('`')
									out.WriteString(resolved)
									out.WriteByte('`')
									i += end + 2
									continue
								}
							}
						}
					}
				}
			}
		}
		out.WriteByte(text[i])
		i++
	}
	return out.String()
}

func (tx *txn) rewritePackageTokens(
	oldSourcePath, dstSourcePath string,
	tokens []pvf.Token,
	codeRemap map[string]map[int32]int32,
	pkgCodes map[string]map[int32]bool,
	pathRemap map[string]string,
	targetHasCode func(int32, []string) bool,
) ([]RewrittenRef, []MissingExternalRef, error) {
	var (
		rewrites   []RewrittenRef
		missingExt []MissingExternalRef
		secStack   []string
		curSec     string
		curLower   string
		secIntIdx  int
	)
	oldDir := path.Dir(oldSourcePath)
	dstDir := path.Dir(dstSourcePath)

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if tok.Type == pvf.TokenSection {
			name, ok := tx.str(tok.Value)
			if !ok {
				continue
			}
			if strings.HasPrefix(name, "[/") {
				open := "[" + name[2:]
				for j := len(secStack) - 1; j >= 0; j-- {
					if strings.EqualFold(secStack[j], open) {
						secStack = secStack[:j]
						break
					}
				}
				if len(secStack) > 0 {
					curSec = secStack[len(secStack)-1]
					curLower = strings.ToLower(curSec)
				} else {
					curSec, curLower = "", ""
				}
			} else {
				secStack = append(secStack, name)
				if len(secStack) > 16 {
					secStack = secStack[len(secStack)-16:]
				}
				curSec = name
				curLower = strings.ToLower(name)
			}
			secIntIdx = 0
			continue
		}

		if tok.Type == pvf.TokenInt || tok.Type == pvf.TokenIntEx {
			rule, hasRule := index.MatchCodeRefRule(curLower, oldSourcePath)
			if !hasRule {
				continue
			}
			idxInSec := secIntIdx
			secIntIdx++
			if !index.CodeRefMatches(rule, idxInSec) {
				continue
			}
			code := tok.Int32()
			if code <= 0 {
				continue
			}

			// First check whether this code belongs to an item inside the package.
			matchedPkg := false
			for _, reg := range rule.Registries {
				if pkgCodes[reg][code] {
					matchedPkg = true
					if newCode, ok := codeRemap[reg][code]; ok && newCode != code {
						tokens[i].Value = uint32(newCode)
						rewrites = append(rewrites, RewrittenRef{
							SourcePath: dstSourcePath,
							Section:    curSec,
							Kind:       "code",
							Registry:   reg,
							OldValue:   strconv.FormatInt(int64(code), 10),
							NewValue:   strconv.FormatInt(int64(newCode), 10),
						})
					}
					break
				}
			}
			if !matchedPkg && !targetHasCode(code, rule.Registries) {
				missingExt = append(missingExt, MissingExternalRef{
					SourcePath: dstSourcePath,
					Section:    curSec,
					Code:       code,
					Registries: slices.Clone(rule.Registries),
				})
			}
			continue
		}

		if tok.Type == pvf.TokenString && len(pathRemap) > 0 {
			s, ok := tx.str(tok.Value)
			if !ok || s == "" {
				continue
			}
			norm := pvf.NormalizePath(s)
			var oldTarget, newTarget string
			if mapped, ok := pathRemap[norm]; ok {
				oldTarget, newTarget = norm, mapped
			} else if oldDir != "" && oldDir != "." {
				if joined := pvf.NormalizePath(oldDir + "/" + norm); pathRemap[joined] != "" {
					oldTarget, newTarget = joined, pathRemap[joined]
				}
			}
			if newTarget == "" {
				continue
			}
			replacement := newTarget
			if !strings.Contains(norm, "/") || (strings.HasPrefix(newTarget, dstDir+"/") && norm != oldTarget) {
				if rel, ok := strings.CutPrefix(newTarget, dstDir+"/"); ok {
					replacement = rel
				}
			}
			id, err := tx.intern(replacement)
			if err != nil {
				return nil, nil, err
			}
			tokens[i].Value = id
			rewrites = append(rewrites, RewrittenRef{
				SourcePath: dstSourcePath,
				Section:    curSec,
				Kind:       "path",
				OldValue:   s,
				NewValue:   replacement,
			})
		}
	}
	return rewrites, missingExt, nil
}

func (tx *txn) applyPackageTextPatch(filePath, pkgID string, tp pvfpkg.TextPatchSpec, res *ImportPackageResult) error {
	var (
		original []byte
		existing string
		eol      = "\r\n"
	)
	if tx.has(filePath) {
		raw, err := tx.mustRead(filePath)
		if err != nil {
			return err
		}
		if pvf.IsBinaryScript(raw) || isBinaryAsset(raw) {
			return fmt.Errorf("%q is not a plain-text file", filePath)
		}
		original = raw
		enc, clean := pvf.DetectTextEncoding(raw, tx.enc)
		if !clean {
			return fmt.Errorf("cannot cleanly decode existing text file %q", filePath)
		}
		existing, err = pvf.DecodeText(raw, enc)
		if err != nil {
			return err
		}
		if crlf, lf := lineEndings(existing); lf > 0 && crlf == 0 {
			eol = "\n"
		}
	} else {
		res.Warnings = append(res.Warnings, fmt.Sprintf("text patch target %q did not exist in target PVF and will be created", filePath))
	}

	marker := strings.TrimSpace(tp.Marker)
	if marker == "" {
		marker = "pvfpkg:" + pkgID
	}
	prefix := "#"
	if strings.HasSuffix(filePath, ".nut") {
		prefix = "//"
	}
	beginLine := fmt.Sprintf("%s [begin %s]", prefix, marker)
	endLine := fmt.Sprintf("%s [end %s]", prefix, marker)
	body := strings.TrimRight(unifyNewlines(tp.Content), "\n")
	block := beginLine + "\n" + body + "\n" + endLine

	normExisting := unifyNewlines(existing)
	var updated string
	if startIdx := strings.Index(normExisting, beginLine); startIdx >= 0 {
		if endRel := strings.Index(normExisting[startIdx:], endLine); endRel >= 0 {
			endIdx := startIdx + endRel + len(endLine)
			updated = normExisting[:startIdx] + block + normExisting[endIdx:]
		} else {
			return fmt.Errorf("existing marker %q in %q has no matching end marker", beginLine, filePath)
		}
	} else if tp.Mode == "prepend" {
		if normExisting == "" {
			updated = block + "\n"
		} else {
			updated = block + "\n" + normExisting
		}
	} else {
		switch {
		case normExisting == "":
			updated = block + "\n"
		case strings.HasSuffix(normExisting, "\n"):
			updated = normExisting + block + "\n"
		default:
			updated = normExisting + "\n" + block + "\n"
		}
	}

	if eol == "\r\n" {
		updated = strings.ReplaceAll(updated, "\n", "\r\n")
	}
	data, err := tx.encodePlainText(filePath, updated, original)
	if err != nil {
		return err
	}
	tx.put(filePath, data)
	return nil
}

// forceBig5Traditional lists Simplified characters that technically exist in
// Big5 only as rare archaic Kangxi radicals (e.g. 无=radical 71, 礼=archaic 禮)
// or HKSCS extensions, so AutoConvertZH always converts them to standard
// Traditional Chinese for TW/Big5 PVFs.
const forceBig5Traditional = "无礼体万与气电书宝双号边点图团国学实对时来东龙灵圣铁银铜钻药蓝红绿剑战装备护击斩灭绝极强属伤职转觉币证纸阶级质传说远异门关阵渊狱宠饰铠裤链镯"

// isEncodableForTarget reports whether rune r encodes cleanly into the target
// legacy codepage. For EncodingTW (Big5 / Windows CP950), Hong Kong HKSCS
// extension bytes (lead byte < 0xA1) and archaic radical collisions are treated
// as requiring conversion when AutoConvertZH is enabled.
func isEncodableForTarget(r rune, enc pvf.Encoding) bool {
	raw, err := pvf.EncodeTextStrict(string(r), enc)
	if err != nil {
		return false
	}
	if enc == pvf.EncodingTW && len(raw) == 2 && raw[0] < 0xA1 {
		return false
	}
	return true
}

// adaptTextForEncoding converts runes that cannot be encoded cleanly in target
// enc (e.g. Simplified-only Han runes when importing into a Big5/TW PVF, or
// rare Traditional-only runes into GBK/CN), preserving all already-valid runes.
func adaptTextForEncoding(s string, enc pvf.Encoding) (string, int) {
	if enc != pvf.EncodingTW && enc != pvf.EncodingCN {
		return s, 0
	}
	var (
		b         strings.Builder
		converted int
	)
	for i, r := range s {
		if r < 0x80 {
			if converted > 0 {
				b.WriteRune(r)
			}
			continue
		}
		force := enc == pvf.EncodingTW && strings.ContainsRune(forceBig5Traditional, r)
		if !force && isEncodableForTarget(r, enc) {
			if converted > 0 {
				b.WriteRune(r)
			}
			continue
		}
		var repl rune
		var ok bool
		if enc == pvf.EncodingTW {
			repl, ok = index.SimplifiedToTraditionalRune(r)
		} else {
			repl, ok = index.TraditionalToSimplifiedRune(r)
		}
		if ok && isEncodableForTarget(repl, enc) {
			if converted == 0 {
				b.Grow(len(s))
				b.WriteString(s[:i])
			}
			b.WriteRune(repl)
			converted++
			continue
		}
		if converted > 0 {
			b.WriteRune(r)
		}
	}
	if converted == 0 {
		return s, 0
	}
	return b.String(), converted
}
