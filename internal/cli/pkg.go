package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"pvfforge/internal/app"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/pvfpkg"
	"pvfforge/internal/workspace"
)

func pkgCommands() []command {
	return []command{
		{
			name:      "pkg inspect",
			args:      "<package.pvfpkg.zip>",
			short:     "Inspect and verify a .pvfpkg.zip asset package",
			noSession: true,
			setup: func(*flag.FlagSet) func(*env, []string) error {
				return func(e *env, args []string) error {
					p, err := exactly(args, "a package path")
					if err != nil {
						return err
					}
					return show(e, printPkgInspect)(pvfpkg.Inspect(p))
				}
			},
		},
		{
			name:  "pkg export",
			args:  "<item...> --out <file.pvfpkg.zip>",
			short: "Export one or more items/APCs/giftboxes and their dependencies to a .pvfpkg.zip package",
			setup: setupPkgExport,
		},
		{
			name:  "pkg import",
			args:  "<package.pvfpkg.zip>",
			short: "Import a .pvfpkg.zip package into staging with automatic ID remapping",
			setup: setupPkgImport,
		},
		{
			name:      "pkg index",
			args:      "<dir> [--out index.json]",
			short:     "Scan a directory of .pvfpkg.zip files and generate a store index.json",
			noSession: true,
			setup:     setupPkgIndex,
		},
		{
			name:      "pkg source",
			args:      "(list | add <url-or-dir> [--name <label>] | remove <url-or-dir>)",
			short:     "List, add or remove configured package store subscription sources",
			noSession: true,
			setup:     setupPkgSource,
		},
		{
			name:      "pkg search",
			args:      "[query]",
			short:     "Search packages across configured store sources",
			noSession: true,
			setup:     setupPkgSearch,
		},
		{
			name:  "pkg install",
			args:  "<package-id>",
			short: "Download, verify and smart-import a package from configured store sources",
			setup: setupPkgInstall,
		},
		{
			name:      "pkg scan-loose",
			args:      "<dir-or-zip>",
			short:     "Scan an unstructured community folder or .zip and report scripts, .lst snippets, readme docs and ambiguities",
			noSession: true,
			setup:     setupPkgScanLoose,
		},
		{
			name:      "pkg pack-loose",
			args:      "<dir-or-zip> --out <file.pvfpkg.zip>",
			short:     "Convert an unstructured community folder or .zip into a standard .pvfpkg.zip package",
			noSession: true,
			setup:     setupPkgPackLoose,
		},
	}
}

func setupPkgExport(fs *flag.FlagSet) func(*env, []string) error {
	var (
		r           ops.PkgExportRequest
		noCodeDeps  bool
		textPatches string
	)
	fs.StringVar(&r.OutPath, "out", "", "output .pvfpkg.zip `file` (required)")
	fs.StringVar(&r.Registry, "registry", "", "registry `key` for ambiguous numeric codes")
	fs.Var(listFlag{&r.ExtraFiles}, "extra", "additional PVF `path` to include (repeatable)")
	fs.StringVar(&r.ID, "id", "", "package slug `id`")
	fs.StringVar(&r.Name, "name", "", "display `name`")
	fs.StringVar(&r.Version, "version", "", "`version` (default 1.0.0)")
	fs.StringVar(&r.Category, "category", "", "`category` (equipment|set|apc|giftbox|stackable|monster|skill|script)")
	fs.StringVar(&r.Author, "author", "", "`author` name")
	fs.StringVar(&r.Description, "desc", "", "short `description`")
	fs.Var(listFlag{&r.Tags}, "tag", "searchable `tag` (repeatable)")
	fs.BoolVar(&noCodeDeps, "no-code-deps", false, "do not follow typed code dependencies (giftbox contents, appendages, APCs, set pieces)")
	fs.IntVar(&r.MaxDepth, "depth", 0, "maximum dependency traversal `depth` (default 4)")
	fs.BoolVar(&r.BundleClientAssets, "bundle-client", false, "bundle referenced client .img assets from --client")
	fs.StringVar(&textPatches, "text-patches-json", "", "declarative text patches as `json`")
	return func(e *env, args []string) error {
		if len(args) == 0 && len(r.ExtraFiles) == 0 && textPatches == "" {
			return usagef("give at least one item path or code (or --extra / --text-patches-json)")
		}
		if r.OutPath == "" {
			return usagef("--out is required")
		}
		for _, a := range args {
			r.Items = append(r.Items, ops.ItemRef(a))
		}
		if noCodeDeps {
			f := false
			r.IncludeCodeDeps = &f
		}
		if textPatches != "" {
			var err error
			if r.TextPatches, err = jsonList[pvfpkg.TextPatchSpec](e, "text-patches-json", textPatches); err != nil {
				return err
			}
		}
		return show(e, printPkgExport)(e.ses.PkgExport(r))
	}
}

func setupPkgImport(fs *flag.FlagSet) func(*env, []string) error {
	var (
		r               ops.PkgImportRequest
		overrides       []string
		skipTextPatches bool
	)
	bindImportFlags(fs, &r, &overrides, &skipTextPatches)
	return func(e *env, args []string) error {
		p, err := exactly(args, "a package path")
		if err != nil {
			return err
		}
		r.PackagePath = p
		if err := finalizeImportFlags(&r, overrides, skipTextPatches); err != nil {
			return err
		}
		return show(e, printPkgImport)(e.ses.PkgImport(r))
	}
}

func bindImportFlags(fs *flag.FlagSet, r *ops.PkgImportRequest, overrides *[]string, skipTextPatches *bool) {
	fs.StringVar(&r.ConflictPolicy, "on-conflict", "remap", "collision policy: remap|overwrite|fail")
	fs.BoolVar(&r.OverwriteExisting, "overwrite", false, "overwrite existing PVF files with the same path")
	fs.Var(listFlag{overrides}, "code", "pin entry code as `target=newCode` (repeatable; target is virtual path or registry:oldCode)")
	fs.BoolVar(skipTextPatches, "skip-text-patches", false, "do not apply manifest text_patches (such as sqr/loadstate.nut hooks)")
	fs.BoolVar(&r.AutoConvertZH, "convert-zh", false, "automatically convert unencodable Simplified/Traditional Chinese characters to fit the target PVF encoding")
	fs.StringVar(&r.ClientPatchOut, "client-patch-out", "", "write bundled client .img assets to an isolated patch `file.npk`")
	noteFlag(fs, &r.Note)
	dryRunFlag(fs, &r.DryRun)
}

func finalizeImportFlags(r *ops.PkgImportRequest, overrides []string, skipTextPatches bool) error {
	for _, spec := range overrides {
		target, codeStr, ok := strings.Cut(spec, "=")
		if !ok || strings.TrimSpace(target) == "" {
			return usagef("invalid --code %q (expected target=newCode)", spec)
		}
		n, err := strconv.ParseInt(strings.TrimSpace(codeStr), 10, 32)
		if err != nil {
			return usagef("invalid --code %q: code must be a 32-bit integer", spec)
		}
		r.CodeOverrides = append(r.CodeOverrides, ops.CodeOverride{
			Target: strings.TrimSpace(target),
			Code:   int32(n),
		})
	}
	if skipTextPatches {
		f := false
		r.ApplyTextPatches = &f
	}
	return nil
}

func setupPkgIndex(fs *flag.FlagSet) func(*env, []string) error {
	outPath := fs.String("out", "", "output index.json `file` (default <dir>/index.json)")
	name := fs.String("name", "", "store source `name`")
	desc := fs.String("desc", "", "store source `description`")
	baseURL := fs.String("base-url", "", "optional download base `url` prepended to relative paths")
	return func(e *env, args []string) error {
		dir, err := exactly(args, "a directory containing .pvfpkg.zip files")
		if err != nil {
			return err
		}
		idx, err := pvfpkg.BuildRegistryIndex(dir, *name, *desc, *baseURL)
		if err != nil {
			return err
		}
		dest := strings.TrimSpace(*outPath)
		if dest == "" {
			dest = filepath.Join(dir, "index.json")
		}
		if err := pvfpkg.WriteRegistryIndex(dest, idx); err != nil {
			return err
		}
		res := struct {
			OutputPath string                `json:"output_path"`
			Index      *pvfpkg.RegistryIndex `json:"index"`
		}{dest, idx}
		return e.emit(res, func(w io.Writer) {
			field(w, "Written", "%s", dest)
			field(w, "Source", "%s (%d packages)", idx.Name, len(idx.Packages))
			for _, p := range idx.Packages {
				fmt.Fprintf(w, "  %-10s %-20s v%-8s %s\n", p.Category, p.ID, p.Version, p.Name)
			}
		})
	}
}

func (e *env) configPath() string {
	if e.config != "" {
		return e.config
	}
	return app.DefaultConfigPath()
}

func setupPkgSource(fs *flag.FlagSet) func(*env, []string) error {
	name := fs.String("name", "", "display `name` for this source (with add)")
	return func(e *env, args []string) error {
		if len(args) == 0 {
			return usagef("expected subaction: list, add or remove")
		}
		switch strings.ToLower(args[0]) {
		case "list", "ls":
			return pkgSourceList(e, args[1:])
		case "add":
			return pkgSourceAdd(e, args[1:], *name)
		case "remove", "rm", "delete":
			return pkgSourceRemove(e, args[1:])
		default:
			return usagef("unknown pkg source action %q (expected list, add or remove)", args[0])
		}
	}
}

func pkgSourceList(e *env, args []string) error {
	if err := none(args); err != nil {
		return err
	}
	cfg := app.LoadConfig(e.configPath())
	return e.emit(cfg.PackageSources, func(w io.Writer) {
		if len(cfg.PackageSources) == 0 {
			fmt.Fprintln(w, "no package sources configured")
			return
		}
		for _, s := range cfg.PackageSources {
			state := "enabled"
			if !s.Enabled {
				state = "disabled"
			}
			fmt.Fprintf(w, "[%-8s] %-20s %s\n", state, s.Name, s.URL)
		}
	})
}

func pkgSourceAdd(e *env, args []string, name string) error {
	rawURL, err := exactly(args, "a source URL or local directory")
	if err != nil {
		return err
	}
	norm, err := pvfpkg.NormalizeSource(pvfpkg.SourceConfig{Name: name, URL: rawURL, Enabled: true})
	if err != nil {
		return err
	}
	cfgPath := e.configPath()
	cfg := app.LoadConfig(cfgPath)
	updated := false
	for i := range cfg.PackageSources {
		if strings.EqualFold(cfg.PackageSources[i].URL, norm.URL) {
			cfg.PackageSources[i] = norm
			updated = true
			break
		}
	}
	if !updated {
		cfg.PackageSources = append(cfg.PackageSources, norm)
	}
	if err := app.SaveConfig(cfgPath, cfg); err != nil {
		return err
	}
	return e.emit(norm, func(w io.Writer) {
		fmt.Fprintf(w, "added source %q -> %s\n", norm.Name, norm.URL)
	})
}

func pkgSourceRemove(e *env, args []string) error {
	rawURL, err := exactly(args, "a source URL or local directory")
	if err != nil {
		return err
	}
	norm, _ := pvfpkg.NormalizeSource(pvfpkg.SourceConfig{URL: rawURL})
	cfgPath := e.configPath()
	cfg := app.LoadConfig(cfgPath)
	before := len(cfg.PackageSources)
	cfg.PackageSources = slices.DeleteFunc(cfg.PackageSources, func(s pvfpkg.SourceConfig) bool {
		return strings.EqualFold(s.URL, rawURL) || strings.EqualFold(s.URL, norm.URL) || strings.EqualFold(s.Name, rawURL)
	})
	if len(cfg.PackageSources) == before {
		return fmt.Errorf("source %q not found", rawURL)
	}
	if err := app.SaveConfig(cfgPath, cfg); err != nil {
		return err
	}
	return e.emit(map[string]string{"removed": rawURL}, func(w io.Writer) {
		fmt.Fprintf(w, "removed source %q\n", rawURL)
	})
}

func loadStoreItems(ctx context.Context, cfg app.Config, extraSource string) ([]pvfpkg.CatalogItem, []string, error) {
	var sources []pvfpkg.SourceConfig
	if strings.TrimSpace(extraSource) != "" {
		norm, err := pvfpkg.NormalizeSource(pvfpkg.SourceConfig{URL: extraSource, Enabled: true})
		if err != nil {
			return nil, nil, err
		}
		sources = []pvfpkg.SourceConfig{norm}
	} else {
		for _, s := range cfg.PackageSources {
			if s.Enabled {
				sources = append(sources, s)
			}
		}
	}
	if len(sources) == 0 {
		return nil, nil, errors.New("no enabled package sources; add one with 'pvfforge pkg source add <url-or-dir>' or pass --source")
	}
	st := pvfpkg.NewStore(app.DefaultStoreCacheDir())
	var items []pvfpkg.CatalogItem
	var warnings []string
	for _, s := range sources {
		loaded, err := st.FetchSource(ctx, s)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", s.Name, err))
			continue
		}
		items = append(items, loaded.Items...)
	}
	return items, warnings, nil
}

func setupPkgSearch(fs *flag.FlagSet) func(*env, []string) error {
	category := fs.String("category", "", "filter by `category`")
	source := fs.String("source", "", "search a specific source `url-or-dir` instead of configured sources")
	return func(e *env, args []string) error {
		query := strings.Join(args, " ")
		cfg := app.LoadConfig(e.configPath())
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		items, warnings, err := loadStoreItems(ctx, cfg, *source)
		if err != nil {
			return err
		}
		hits := pvfpkg.FilterCatalog(items, query, *category)
		res := struct {
			Total    int                  `json:"total"`
			Items    []pvfpkg.CatalogItem `json:"items"`
			Warnings []string             `json:"warnings,omitempty"`
		}{len(hits), hits, warnings}
		return e.emit(res, func(w io.Writer) {
			if len(hits) == 0 {
				fmt.Fprintln(w, "no matching packages")
			}
			for _, it := range hits {
				fmt.Fprintf(w, "%-10s %-22s v%-8s %s", it.Category, it.ID, it.Version, it.Name)
				if it.Author != "" {
					fmt.Fprintf(w, "  (%s)", it.Author)
				}
				fmt.Fprintf(w, "  [%s]\n", it.SourceName)
			}
			for _, warn := range warnings {
				fmt.Fprintf(w, "warning: %s\n", warn)
			}
		})
	}
}

func setupPkgInstall(fs *flag.FlagSet) func(*env, []string) error {
	var (
		r               ops.PkgImportRequest
		overrides       []string
		skipTextPatches bool
		source          string
	)
	fs.StringVar(&source, "source", "", "install from a specific source `url-or-dir`")
	bindImportFlags(fs, &r, &overrides, &skipTextPatches)
	return func(e *env, args []string) error {
		pkgID, err := exactly(args, "a package id")
		if err != nil {
			return err
		}
		if err := finalizeImportFlags(&r, overrides, skipTextPatches); err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		items, _, err := loadStoreItems(ctx, e.ses.Config(), source)
		if err != nil {
			return err
		}
		var matched *pvfpkg.CatalogItem
		for i := range items {
			if strings.EqualFold(items[i].ID, pkgID) {
				cp := items[i]
				matched = &cp
				break
			}
		}
		if matched == nil {
			return fmt.Errorf("package %q not found in configured store sources", pkgID)
		}
		st := pvfpkg.NewStore(app.DefaultStoreCacheDir())
		localPath, err := st.ResolvePackage(ctx, *matched)
		if err != nil {
			return err
		}
		r.PackagePath = localPath
		return show(e, printPkgImport)(e.ses.PkgImport(r))
	}
}

func setupPkgScanLoose(fs *flag.FlagSet) func(*env, []string) error {
	return func(e *env, args []string) error {
		p, err := exactly(args, "a loose folder or .zip path")
		if err != nil {
			return err
		}
		return show(e, printLooseScan)(pvfpkg.ScanLoose(p))
	}
}

func setupPkgPackLoose(fs *flag.FlagSet) func(*env, []string) error {
	var (
		r           pvfpkg.PackLooseRequest
		noUnpackNPK bool
		keepComm    bool
		overrides   string
		entriesJSON string
		patchesJSON string
	)
	fs.StringVar(&r.OutPath, "out", "", "output .pvfpkg.zip `file` (required)")
	fs.StringVar(&r.ID, "id", "", "package slug `id`")
	fs.StringVar(&r.Name, "name", "", "display `name`")
	fs.StringVar(&r.Version, "version", "", "`version`")
	fs.StringVar(&r.Category, "category", "", "`category`")
	fs.StringVar(&r.Author, "author", "", "`author`")
	fs.StringVar(&r.Description, "desc", "", "`description`")
	fs.BoolVar(&noUnpackNPK, "no-unpack-npk", false, "do not extract .img files from bundled .npk archives")
	fs.BoolVar(&keepComm, "keep-comments", false, "do not strip // line comments from PVF scripts")
	fs.StringVar(&overrides, "overrides-json", "", "file path overrides as `json`")
	fs.StringVar(&entriesJSON, "entries-json", "", "explicit registry entries as `json`")
	fs.StringVar(&patchesJSON, "text-patches-json", "", "declarative text patches as `json`")
	return func(e *env, args []string) error {
		p, err := exactly(args, "a loose folder or .zip path")
		if err != nil {
			return err
		}
		if r.OutPath == "" {
			return usagef("--out is required")
		}
		r.InputPath = p
		if noUnpackNPK {
			f := false
			r.UnpackNPK = &f
		}
		if keepComm {
			f := false
			r.StripComments = &f
		}
		if overrides != "" {
			if r.FileOverrides, err = jsonList[pvfpkg.LooseFileOverride](e, "overrides-json", overrides); err != nil {
				return err
			}
		}
		if entriesJSON != "" {
			if r.Entries, err = jsonList[pvfpkg.EntrySpec](e, "entries-json", entriesJSON); err != nil {
				return err
			}
		}
		if patchesJSON != "" {
			if r.TextPatches, err = jsonList[pvfpkg.TextPatchSpec](e, "text-patches-json", patchesJSON); err != nil {
				return err
			}
		}
		return show(e, printPackLoose)(pvfpkg.PackLoose(r))
	}
}

func printLooseScan(w io.Writer, s *pvfpkg.LooseScanReport) {
	field(w, "Input", "%s", s.InputPath)
	field(w, "Summary", "%d PVF files, %d .lst snippets, %d docs, %d client assets",
		len(s.PVFFiles), len(s.LstSnippets), len(s.Docs), len(s.ClientAssets))
	if len(s.PVFFiles) > 0 {
		fmt.Fprintf(w, "\nPVF files (%d):\n", len(s.PVFFiles))
		for _, f := range s.PVFFiles {
			conf := "confident"
			if !f.PathConfident {
				conf = "inferred"
			}
			code := ""
			if f.SuggestedCode > 0 {
				code = fmt.Sprintf(" code=%d", f.SuggestedCode)
			}
			fmt.Fprintf(w, "  [%s] %s -> %s%s\n", conf, f.SourcePath, f.SuggestedPath, code)
		}
	}
	if len(s.Docs) > 0 {
		fmt.Fprintf(w, "\nDocs (%d):\n", len(s.Docs))
		for _, d := range s.Docs {
			fmt.Fprintf(w, "  %s (%s): %s\n", d.SourcePath, d.Encoding, oneLine(d.Content, 120))
		}
	}
	for _, amb := range s.Ambiguities {
		fmt.Fprintf(w, "ambiguity: %s\n", amb)
	}
}

func printPackLoose(w io.Writer, r *pvfpkg.PackLooseResult) {
	field(w, "Written", "%s (%d bytes)", r.OutPath, r.ArchiveSize)
	field(w, "Package", "%s (%s) v%s [%s]", r.Manifest.Name, r.Manifest.ID, r.Manifest.Version, r.Manifest.Category)
	field(w, "Contents", "%d PVF files, %d entries, %d text patches, %d client assets",
		len(r.Manifest.Files), len(r.Manifest.Entries), len(r.Manifest.TextPatches), len(r.Manifest.ClientAssets))
	for _, warn := range r.Warnings {
		fmt.Fprintf(w, "warning: %s\n", warn)
	}
}

func printPkgInspect(w io.Writer, s *pvfpkg.InspectSummary) {
	m := s.Manifest
	field(w, "Package", "%s (%s) v%s", m.Name, m.ID, m.Version)
	field(w, "Category", "%s", m.Category)
	field(w, "Author", "%s", m.Author)
	field(w, "Description", "%s", m.Description)
	field(w, "Source Enc", "%s", m.SourceEncoding)
	field(w, "Contents", "%d PVF files, %d entries, %d text patches, %d client assets (%d bytes)",
		s.PVFFileCount, s.EntryCount, s.TextPatchCount, s.ClientAssetCount, s.ArchiveSize)
	if len(m.Entries) > 0 {
		fmt.Fprintf(w, "\nEntries (%d):\n", len(m.Entries))
		for _, e := range m.Entries {
			label := e.Path
			if e.Name != "" {
				label += " (" + e.Name + ")"
			}
			fmt.Fprintf(w, "  %-14s %8d  %s\n", e.Registry, e.Code, label)
		}
	}
	if len(m.TextPatches) > 0 {
		fmt.Fprintf(w, "\nText patches (%d):\n", len(m.TextPatches))
		for _, tp := range m.TextPatches {
			fmt.Fprintf(w, "  [%s] %s\n", tp.Mode, tp.Path)
		}
	}
	block(w, "Required client images", m.RequiredClientImages)
	block(w, "Required client sounds", m.RequiredClientSounds)
	for _, warn := range s.Warnings {
		fmt.Fprintf(w, "warning: %s\n", warn)
	}
}

func printPkgExport(w io.Writer, r *workspace.ExportPackageResult) {
	m := r.Manifest
	field(w, "Written", "%s (%d bytes)", r.OutPath, r.ArchiveSize)
	field(w, "Package", "%s (%s) v%s [%s]", m.Name, m.ID, m.Version, m.Category)
	field(w, "Contents", "%d PVF files, %d entries, %d text patches, %d client assets",
		len(m.Files), len(m.Entries), len(m.TextPatches), len(m.ClientAssets))
	if len(m.Entries) > 0 {
		fmt.Fprintf(w, "\nEntries (%d):\n", len(m.Entries))
		for _, e := range m.Entries {
			fmt.Fprintf(w, "  %-14s %8d  %s\n", e.Registry, e.Code, e.Path)
		}
	}
	block(w, "Missing PVF files", r.MissingFiles)
	block(w, "Missing client images", r.MissingClientImages)
	for _, warn := range r.Warnings {
		fmt.Fprintf(w, "warning: %s\n", warn)
	}
}

func printPkgImport(w io.Writer, r *workspace.ImportPackageResult) {
	prefix := "Imported"
	if r.DryRun {
		prefix = "Dry-run"
	}
	field(w, prefix, "%s (%s) v%s", r.PackageName, r.PackageID, r.Version)
	field(w, "Operation", "%s", r.OpID)
	field(w, "Summary", "%d written, %d skipped, %d entries, %d rewritten refs, %d text patches",
		len(r.FilesWritten), len(r.FilesSkipped), len(r.Entries), len(r.RewrittenRefs), len(r.TextPatchesApplied))
	if r.ClientPatchWritten != "" {
		field(w, "Client Patch", "%s", r.ClientPatchWritten)
	}
	if r.ConvertedZHCount > 0 {
		field(w, "ZH Converted", "%d rune(s) adapted to target encoding", r.ConvertedZHCount)
	}
	if len(r.Entries) > 0 {
		fmt.Fprintf(w, "\nEntries (%d):\n", len(r.Entries))
		for _, e := range r.Entries {
			codeInfo := fmt.Sprintf("%d", e.NewCode)
			if e.CodeRemapped {
				codeInfo = fmt.Sprintf("%d -> %d", e.OldCode, e.NewCode)
			}
			pathInfo := e.NewPath
			if e.PathRemapped {
				pathInfo = fmt.Sprintf("%s -> %s", e.OldPath, e.NewPath)
			}
			fmt.Fprintf(w, "  %-14s %-18s %s\n", e.Registry, codeInfo, pathInfo)
		}
	}
	if len(r.RewrittenRefs) > 0 {
		fmt.Fprintf(w, "\nRewritten references (%d):\n", len(r.RewrittenRefs))
		for _, rw := range r.RewrittenRefs {
			fmt.Fprintf(w, "  %s %s (%s): %s -> %s\n", rw.SourcePath, rw.Section, rw.Kind, rw.OldValue, rw.NewValue)
		}
	}
	if len(r.MissingExternalRefs) > 0 {
		fmt.Fprintf(w, "\nMissing external references (%d):\n", len(r.MissingExternalRefs))
		for _, m := range r.MissingExternalRefs {
			fmt.Fprintf(w, "  %s %s: code %d not found in [%s]\n", m.SourcePath, m.Section, m.Code, strings.Join(m.Registries, ", "))
		}
	}
	block(w, "Client images", r.ClientImages)
	block(w, "Client sounds", r.ClientSounds)
	for _, warn := range r.Warnings {
		fmt.Fprintf(w, "warning: %s\n", warn)
	}
	if r.DryRun && len(r.Diffs) > 0 {
		fmt.Fprintln(w)
		printDiffs(w, r.Diffs)
	}
}
