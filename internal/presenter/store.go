package presenter

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"pvfforge/internal/npk"
	"pvfforge/internal/pvfpkg"
	"pvfforge/internal/workspace"
)

// StoreCatalogView aggregates all enabled subscription sources and any fetch errors.
type StoreCatalogView struct {
	Sources []pvfpkg.LoadedSource
	Items   []pvfpkg.CatalogItem
	Errors  []string
}

func (p *Presenter) PackageSources() []pvfpkg.SourceConfig {
	return p.svc.PackageSources()
}

func (p *Presenter) AddPackageSource(name, rawURL string) error {
	norm, err := pvfpkg.NormalizeSource(pvfpkg.SourceConfig{
		Name:    name,
		URL:     rawURL,
		Enabled: true,
	})
	if err != nil {
		return err
	}
	sources := p.svc.PackageSources()
	for i := range sources {
		if strings.EqualFold(sources[i].URL, norm.URL) {
			sources[i].Name = norm.Name
			sources[i].Enabled = true
			return p.svc.SetPackageSources(sources)
		}
	}
	sources = append(sources, norm)
	return p.svc.SetPackageSources(sources)
}

func (p *Presenter) RemovePackageSource(rawURL string) error {
	sources := p.svc.PackageSources()
	filtered := make([]pvfpkg.SourceConfig, 0, len(sources))
	for _, s := range sources {
		if !strings.EqualFold(s.URL, rawURL) {
			filtered = append(filtered, s)
		}
	}
	return p.svc.SetPackageSources(filtered)
}

func (p *Presenter) TogglePackageSource(rawURL string, enabled bool) error {
	sources := p.svc.PackageSources()
	for i := range sources {
		if strings.EqualFold(sources[i].URL, rawURL) {
			sources[i].Enabled = enabled
		}
	}
	return p.svc.SetPackageSources(sources)
}

func (p *Presenter) RefreshStoreCatalog(ctx context.Context) (*StoreCatalogView, error) {
	sources := p.svc.PackageSources()
	st := p.svc.Store()
	view := &StoreCatalogView{}
	if len(sources) == 0 {
		return view, nil
	}

	results := make([]pvfpkg.LoadedSource, len(sources))
	var wg sync.WaitGroup
	for i, src := range sources {
		if !src.Enabled {
			results[i] = pvfpkg.LoadedSource{Source: src}
			continue
		}
		wg.Add(1)
		go func(idx int, s pvfpkg.SourceConfig) {
			defer wg.Done()
			loaded, err := st.FetchSource(ctx, s)
			if err != nil {
				results[idx] = pvfpkg.LoadedSource{Source: s, Error: err.Error()}
				return
			}
			results[idx] = *loaded
		}(i, src)
	}
	wg.Wait()

	for _, r := range results {
		if !r.Source.Enabled {
			continue
		}
		view.Sources = append(view.Sources, r)
		if r.Error != "" {
			view.Errors = append(view.Errors, fmt.Sprintf("%s: %s", r.Source.Name, r.Error))
			continue
		}
		view.Items = append(view.Items, r.Items...)
	}

	slices.SortFunc(view.Items, func(a, b pvfpkg.CatalogItem) int {
		if c := strings.Compare(a.Category, b.Category); c != 0 {
			return c
		}
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return view, nil
}

func (p *Presenter) InspectLocalPackage(pkgPath string) (*pvfpkg.InspectSummary, error) {
	return pvfpkg.Inspect(pkgPath)
}

// PackLooseToTemp converts an unstructured community folder or .zip into a
// temporary verified .pvfpkg.zip inside the store cache so the GUI can preview
// and import it through the standard pipeline.
func (p *Presenter) PackLooseToTemp(inputPath string) (string, *pvfpkg.InspectSummary, []string, error) {
	st := p.svc.Store()
	outDir := st.CacheDir
	if outDir == "" {
		outDir = "."
	}
	outPath := outDir + "/loose/" + pvfpkg.SanitizeID(inputPath) + ".pvfpkg.zip"
	packed, err := pvfpkg.PackLoose(pvfpkg.PackLooseRequest{
		InputPath: inputPath,
		OutPath:   outPath,
	})
	if err != nil {
		return "", nil, nil, err
	}
	sum, err := pvfpkg.Inspect(packed.OutPath)
	if err != nil {
		return "", nil, nil, err
	}
	return packed.OutPath, sum, packed.Warnings, nil
}

func (p *Presenter) ResolveAndInspectPackage(ctx context.Context, item pvfpkg.CatalogItem) (string, *pvfpkg.InspectSummary, error) {
	localPath, err := p.svc.Store().ResolvePackage(ctx, item)
	if err != nil {
		return "", nil, err
	}
	sum, err := pvfpkg.Inspect(localPath)
	if err != nil {
		return "", nil, err
	}
	return localPath, sum, nil
}

func (p *Presenter) PreviewPackageImport(req workspace.ImportPackageRequest) (*workspace.ImportPackageResult, error) {
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	req.DryRun = true
	return ws.ImportPackage(req)
}

func (p *Presenter) CommitPackageImport(req workspace.ImportPackageRequest) (*workspace.ImportPackageResult, error) {
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	req.DryRun = false
	res, err := ws.ImportPackage(req)
	if err != nil {
		return nil, err
	}
	p.resetIndex()
	return res, nil
}

func (p *Presenter) ExportPackage(req workspace.ExportPackageRequest) (*workspace.ExportPackageResult, error) {
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	if req.BundleClientAssets && req.ClientPacks == nil {
		if packs, perr := p.svc.Packs(); perr == nil {
			req.ClientPacks = packs
		}
	}
	return ws.ExportPackage(req)
}

// ResolvePackageRoots resolves user-entered paths or numeric codes into PVF virtual paths.
func (p *Presenter) ResolvePackageRoots(inputs []string) ([]string, error) {
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	idx, err := ws.Index()
	if err != nil {
		return nil, err
	}
	var roots []string
	for _, raw := range inputs {
		tok := strings.TrimSpace(raw)
		if tok == "" {
			continue
		}
		if ws.Has(tok) {
			roots = append(roots, tok)
			continue
		}
		// Try numeric code lookup.
		var code int32
		if _, err := fmt.Sscanf(tok, "%d", &code); err == nil && fmt.Sprint(code) == tok {
			matches := idx.LookupByCode(code, "")
			if len(matches) == 0 {
				return nil, fmt.Errorf("未找到代码 %d 对应的文件", code)
			}
			roots = append(roots, matches[0].Path)
			continue
		}
		return nil, fmt.Errorf("当前 PVF 中不存在路径 %q", tok)
	}
	if len(roots) == 0 {
		return nil, fmt.Errorf("请至少填写一个物品路径或代码")
	}
	return roots, nil
}

// ClientPacksLoaded reports whether a client ImagePacks2 directory is loaded.
func (p *Presenter) ClientPacksLoaded() (*npk.PackSet, bool) {
	ps, err := p.svc.Packs()
	return ps, err == nil && ps != nil
}
