package slimming

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

const maxRefSamples = 5

type AssetRef struct {
	Path     string   `json:"path"`
	RefCount int      `json:"ref_count"`
	Samples  []string `json:"samples"`
}

func (r *AssetRef) add(count int, samples ...string) {
	r.RefCount += count
	for _, s := range samples {
		if i, dup := slices.BinarySearch(r.Samples, s); !dup && i < maxRefSamples {
			r.Samples = slices.Insert(r.Samples, i, s)
			r.Samples = r.Samples[:min(len(r.Samples), maxRefSamples)]
		}
	}
}

type ClientRefSet struct {
	Images map[string]*AssetRef `json:"images"`

	Sounds map[string]*AssetRef `json:"sounds"`

	DynamicPrefixes []string `json:"dynamic_prefixes,omitempty"`

	FilesScanned int           `json:"files_scanned"`
	Warnings     []string      `json:"warnings,omitempty"`
	Duration     time.Duration `json:"duration_ns"`
}

var assetExts = []string{".img", ".ogg", ".wav"}

type refCollector struct {
	enc     pvf.Encoding
	strs    map[uint32]string
	images  map[string]*AssetRef
	sounds  map[string]*AssetRef
	dynamic map[string]bool
	seen    map[string]bool
}

func ExtractPVFClientRefs(ws *workspace.Workspace) (*ClientRefSet, error) {
	if ws == nil {
		return nil, errors.New("workspace is required")
	}
	start := time.Now()
	st := ws.StringTable()
	strs := make(map[uint32]string)
	for i := range st.Count() {
		if s, _ := st.Get(i); len(s) > 4 && containsAsset(s) {
			strs[uint32(i)] = s
		}
	}

	entries := ws.Entries()
	var collectors []*refCollector
	warnings := scanFiles(ws, entries, func() func(int, []byte) {
		c := &refCollector{
			enc: ws.Encoding(), strs: strs, images: map[string]*AssetRef{}, sounds: map[string]*AssetRef{},
			dynamic: map[string]bool{}, seen: map[string]bool{},
		}
		collectors = append(collectors, c)
		return func(i int, raw []byte) { c.visit(entries[i].Path, raw) }
	})

	out := &ClientRefSet{
		Images: map[string]*AssetRef{}, Sounds: map[string]*AssetRef{}, FilesScanned: len(entries), Warnings: warnings,
	}
	slices.Sort(out.Warnings)
	merge := func(dst, src map[string]*AssetRef) {
		for k, r := range src {
			if d := dst[k]; d != nil {
				d.add(r.RefCount, r.Samples...)
			} else {
				dst[k] = r
			}
		}
	}
	dynamic := map[string]bool{}
	for _, c := range collectors {
		merge(out.Images, c.images)
		merge(out.Sounds, c.sounds)
		for p := range c.dynamic {
			dynamic[p] = true
		}
	}
	out.DynamicPrefixes = sortedKeys(dynamic)
	out.Duration = time.Since(start)
	return out, nil
}

func containsAsset(s string) bool {
	lower := strings.ToLower(s)
	return slices.ContainsFunc(assetExts, func(x string) bool { return strings.Contains(lower, x) })
}

func (c *refCollector) visit(src string, raw []byte) {
	clear(c.seen)
	if pvf.IsBinaryScript(raw) {
		eachStringToken(raw, func(_ pvf.ScriptType, idx uint32) {
			s, ok := c.strs[idx]
			if !ok {
				return
			}
			if x := strings.ToLower(path.Ext(strings.TrimSpace(s))); slices.Contains(assetExts, x) {
				c.add(src, s)
				return
			}
			findPaths([]byte(s), assetExts, func(p []byte) { c.add(src, string(p)) })
		})
		return
	}
	if strings.Contains(path.Base(src), ".ani") {
		if images, ok := parseANI(raw); ok {
			for _, p := range images {
				c.addANI(src, c.decode(p))
			}
			return
		}
	}
	findPaths(raw, assetExts, func(p []byte) { c.add(src, c.decode(p)) })
}

func (c *refCollector) decode(raw []byte) string {
	for _, b := range raw {
		if b >= 0x80 {
			s, _ := pvf.DecodeText(raw, c.enc)
			return s
		}
	}
	return string(raw)
}

func (c *refCollector) addANI(src, p string) {
	if strings.TrimSpace(p) != "%s" {
		if strings.HasSuffix(strings.ToLower(strings.TrimSpace(p)), ".img") {
			c.add(src, p)
		}
		return
	}

	if parts := strings.Split(src, "/"); len(parts) > 4 && parts[0] == "equipment" && parts[1] == "character" {
		base, slot := spriteRoot+"character/"+parts[2], strings.TrimPrefix(parts[3], "at_")
		c.dynamic[base+"/equipment/"+slot+"/"] = true
		c.dynamic[base+"/atequipment/"+slot+"/"] = true
		return
	}
	c.dynamic[spriteRoot+path.Dir(src)+"/"] = true
}

func (c *refCollector) add(src, p string) {
	p = npk.NormalizeImagePath(p)
	x := path.Ext(p)
	if name := path.Base(p); len(name) <= len(x) {
		return
	}
	set := c.sounds
	if x == ".img" {
		set, p = c.images, canonicalImage(p)
	}
	if c.seen[p] {
		return
	}
	c.seen[p] = true
	r := set[p]
	if r == nil {
		r = &AssetRef{Path: p}
		set[p] = r
	}
	r.add(1, src)
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

var (
	printfVerb = regexp.MustCompile(`%0?\d*[a-z]`)
	digitRun   = regexp.MustCompile(`\d+`)
)

type imagePattern struct {
	ref   *AssetRef
	re    *regexp.Regexp
	shape string
}

func imageShape(p string) string {
	if strings.ContainsAny(p, "0123456789") {
		p = digitRun.ReplaceAllString(p, "#")
	}
	for strings.Contains(p, "##") {
		p = strings.ReplaceAll(p, "##", "#")
	}
	return p
}

func newImagePattern(ref *AssetRef) imagePattern {
	var expr strings.Builder
	numeric, rest := true, ref.Path
	for {
		loc := printfVerb.FindStringIndex(rest)
		if loc == nil {
			break
		}
		expr.WriteString(regexp.QuoteMeta(rest[:loc[0]]))
		switch verb := rest[loc[0]:loc[1]]; verb[len(verb)-1] {
		case 'd', 'i', 'u':
			expr.WriteString(`\d{` + cmp.Or(strings.TrimLeft(verb[1:len(verb)-1], "0"), "1") + `,}`)
		default:
			expr.WriteString(`.*`)
			numeric = false
		}
		rest = rest[loc[1]:]
	}
	expr.WriteString(regexp.QuoteMeta(rest))
	p := imagePattern{ref: ref}
	re, err := regexp.Compile(`^` + expr.String() + `$`)
	if err != nil {
		re = regexp.MustCompile(`^` + strings.ReplaceAll(regexp.QuoteMeta(printfVerb.ReplaceAllString(ref.Path, "\x00")), "\x00", `.*`) + `$`)
		numeric = false
	}
	p.re = re
	if numeric {
		p.shape = imageShape(printfVerb.ReplaceAllString(ref.Path, "#"))
	}
	return p
}

var maskImage = regexp.MustCompile(`_mask\d*\.img$`)

func anyMaskBase(p string, ok func(string) bool) bool {
	for {
		if ok(p) {
			return true
		}
		loc := maskImage.FindStringIndex(p)
		if loc == nil {
			return false
		}
		p = p[:loc[0]] + ".img"
	}
}

var fallbackKeepPrefixes = []string{"interface/", "common/", "worldmap/", "character/common/", "item/", "map/", "logo/"}

type ClientAnalyzeOptions struct {
	WhitelistPath     string   `json:"whitelist_path,omitempty"`
	ExtraKeepPrefixes []string `json:"extra_keep_prefixes,omitempty"`
	ExtraKeepPatterns []string `json:"extra_keep_patterns,omitempty"`

	Refs *ClientRefSet `json:"-"`
}

type MissingImage struct {
	AssetRef
	Template bool `json:"template,omitempty"`
}

type ReclaimableImage struct {
	Path string `json:"path"`
	NPK  string `json:"npk"`
	Size int64  `json:"size"`
}

type ReclaimableNPK struct {
	NPK              string `json:"npk"`
	TotalIMGs        int    `json:"total_imgs"`
	KeptIMGs         int    `json:"kept_imgs"`
	RemovableIMGs    int    `json:"removable_imgs"`
	Size             int64  `json:"size"`
	SlimmedSize      int64  `json:"slimmed_size"`
	ReclaimableBytes int64  `json:"reclaimable_bytes"`
	Drop             bool   `json:"drop"`
}

type ClientHealthReport struct {
	Dir              string `json:"dir"`
	TotalClientNPKs  int    `json:"total_client_npks"`
	TotalClientIMGs  int    `json:"total_client_imgs"`
	TotalClientBytes int64  `json:"total_client_bytes"`

	ShadowedIMGs int `json:"shadowed_imgs"`

	PVFImageRefs     int `json:"pvf_image_refs"`
	PVFSoundRefs     int `json:"pvf_sound_refs"`
	ReferencedCount  int `json:"referenced_count"`
	WhitelistedCount int `json:"whitelisted_count"`
	WhitelistEntries int `json:"whitelist_entries"`

	MissingImages     []MissingImage     `json:"missing_images"`
	ReclaimableImages []ReclaimableImage `json:"reclaimable_images"`
	ReclaimableNPKs   []ReclaimableNPK   `json:"reclaimable_npks"`
	ReclaimableBytes  int64              `json:"reclaimable_bytes"`
	SlimmedBytes      int64              `json:"slimmed_bytes"`

	ReferencedImages []string `json:"-"`

	Warnings []string      `json:"warnings,omitempty"`
	Duration time.Duration `json:"duration_ns"`
}

func AnalyzeClient(ws *workspace.Workspace, packs *npk.PackSet, opts ClientAnalyzeOptions) (*ClientHealthReport, error) {
	if packs == nil {
		return nil, errors.New("client image packs are required")
	}
	start := time.Now()
	rep := &ClientHealthReport{
		Dir: packs.Dir(), MissingImages: []MissingImage{}, ReclaimableImages: []ReclaimableImage{}, ReclaimableNPKs: []ReclaimableNPK{},
	}
	keep := &ClientWhitelist{}
	if opts.WhitelistPath != "" {
		var err error
		if keep, err = LoadClientWhitelist(opts.WhitelistPath); err != nil {
			return nil, err
		}
	} else {
		for _, p := range fallbackKeepPrefixes {
			keep.addPrefix(p)
		}
		rep.Warnings = append(rep.Warnings, "no whitelist given: only built-in directories are protected, "+
			"images the client loads on its own may be listed as reclaimable")
	}
	for _, p := range opts.ExtraKeepPrefixes {
		keep.addPrefix(p)
	}
	for _, g := range opts.ExtraKeepPatterns {
		keep.addPattern(g)
	}
	rep.WhitelistEntries = keep.Len()

	type scanned struct {
		archives []npk.ArchiveInfo
		err      error
	}
	archivesCh := make(chan scanned, 1)
	go func() {
		a, err := packs.Archives()
		archivesCh <- scanned{a, err}
	}()
	refs := opts.Refs
	if refs == nil {
		var err error
		if refs, err = ExtractPVFClientRefs(ws); err != nil {
			return nil, err
		}
	}
	client := <-archivesCh
	if client.err != nil {
		return nil, client.err
	}
	rep.Warnings = append(rep.Warnings, refs.Warnings...)
	rep.PVFImageRefs, rep.PVFSoundRefs = len(refs.Images), len(refs.Sounds)

	paths := map[string]bool{}
	for _, a := range client.archives {
		for _, e := range a.Entries {
			if e.IsIMG {
				paths[canonicalImage(e.Name)] = false
			}
		}
	}
	rep.MissingImages = markReferenced(paths, refs)
	for p, used := range paths {
		if used {
			rep.ReferencedImages = append(rep.ReferencedImages, p)
		}
	}
	slices.Sort(rep.ReferencedImages)

	whitelisted := func(p string) bool { return anyMaskBase(p, keep.contains) }
	isImage := func(p string) bool { _, ok := paths[p]; return ok }
	for _, a := range client.archives {
		rep.TotalClientNPKs++
		rep.TotalClientBytes += a.Size
		if a.Err != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s cannot be read and is left alone: %v", filepath.Base(a.Path), a.Err))
			continue
		}
		n := ReclaimableNPK{NPK: filepath.Base(a.Path), Size: a.Size}
		var kept []npk.NPKEntry
		for _, e := range a.Entries {
			if !e.IsIMG {

				if p := canonicalImage(e.Name); !isImage(p) || paths[p] || whitelisted(p) {
					kept = append(kept, e.NPKEntry)
				}
				continue
			}
			n.TotalIMGs++
			if !e.Effective {
				rep.ShadowedIMGs++
			}
			p := canonicalImage(e.Name)
			switch {
			case paths[p]:
				rep.ReferencedCount++
			case whitelisted(p):
				rep.WhitelistedCount++
			default:
				n.RemovableIMGs++
				rep.ReclaimableImages = append(rep.ReclaimableImages, ReclaimableImage{Path: p, NPK: n.NPK, Size: e.Size})
				continue
			}
			n.KeptIMGs++
			kept = append(kept, e.NPKEntry)
		}
		rep.TotalClientIMGs += n.TotalIMGs
		if n.RemovableIMGs == 0 {
			continue
		}
		if n.Drop = n.KeptIMGs == 0; !n.Drop {
			n.SlimmedSize = npk.PackedSize(kept, func(string) int64 { return a.Size })
		}
		n.ReclaimableBytes = n.Size - n.SlimmedSize
		rep.ReclaimableBytes += n.ReclaimableBytes
		rep.ReclaimableNPKs = append(rep.ReclaimableNPKs, n)
	}
	rep.SlimmedBytes = rep.TotalClientBytes - rep.ReclaimableBytes
	slices.SortStableFunc(rep.ReclaimableNPKs, func(a, b ReclaimableNPK) int {
		return cmp.Compare(b.ReclaimableBytes, a.ReclaimableBytes)
	})
	rep.Duration = time.Since(start)
	return rep, nil
}

func markReferenced(paths map[string]bool, refs *ClientRefSet) []MissingImage {
	missing := []MissingImage{}
	shapes := map[string][]imagePattern{}
	var patterns []imagePattern
	for _, r := range refs.Images {
		if strings.Contains(r.Path, "%") {
			p := newImagePattern(r)
			patterns = append(patterns, p)
			shapes[p.shape] = append(shapes[p.shape], p)
		} else if _, ok := paths[r.Path]; ok {
			paths[r.Path] = true
		} else {
			missing = append(missing, MissingImage{AssetRef: *r})
		}
	}
	matched := map[*AssetRef]bool{}
	for p := range paths {
		for _, group := range [][]imagePattern{shapes[imageShape(p)], shapes[""]} {
			for _, pat := range group {
				if pat.re.MatchString(p) {
					paths[p] = true
					matched[pat.ref] = true
				}
			}
		}
		if slices.ContainsFunc(refs.DynamicPrefixes, func(d string) bool { return strings.HasPrefix(p, d) }) {
			paths[p] = true
		}
	}
	for _, pat := range patterns {
		if !matched[pat.ref] {
			missing = append(missing, MissingImage{AssetRef: *pat.ref, Template: true})
		}
	}
	for p, used := range paths {
		if !used && strings.Contains(p, "_mask") {
			paths[p] = anyMaskBase(p, func(b string) bool { return paths[b] })
		}
	}
	slices.SortFunc(missing, func(a, b MissingImage) int {
		if a.Template != b.Template {
			if b.Template {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(b.RefCount, a.RefCount), strings.Compare(a.Path, b.Path))
	})
	return missing
}

type ExportMode string

const (
	ExportSlim  ExportMode = "slim"
	ExportPatch ExportMode = "patch"
)

const (
	defaultPatchName  = "!pvfforge_patch"
	defaultPatchBytes = 512 << 20
)

type ClientExportRequest struct {
	Mode ExportMode `json:"mode"`

	OutputDir string `json:"output_dir"`
	DryRun    bool   `json:"dry_run,omitempty"`

	KeepImages []string `json:"keep_images,omitempty"`

	Images []string `json:"images,omitempty"`

	PatchName string `json:"patch_name,omitempty"`

	MaxPatchBytes int64 `json:"max_patch_bytes,omitempty"`
}

type ClientExportResult struct {
	Mode      ExportMode `json:"mode"`
	DryRun    bool       `json:"dry_run"`
	OutputDir string     `json:"output_dir"`

	Files        int   `json:"files"`
	Images       int   `json:"images"`
	SourceBytes  int64 `json:"source_bytes"`
	OutputBytes  int64 `json:"output_bytes"`
	SavedBytes   int64 `json:"saved_bytes"`
	CopiedNPKs   int   `json:"copied_npks"`
	RepackedNPKs int   `json:"repacked_npks"`
	DroppedNPKs  int   `json:"dropped_npks"`

	OutputFiles []string      `json:"output_files,omitempty"`
	NotFound    []string      `json:"not_found,omitempty"`
	Warnings    []string      `json:"warnings,omitempty"`
	Duration    time.Duration `json:"duration_ns"`
}

func ExportClientSlim(packs *npk.PackSet, report *ClientHealthReport, req ClientExportRequest) (*ClientExportResult, error) {
	if packs == nil {
		return nil, errors.New("client image packs are required")
	}
	start := time.Now()
	out, err := checkOutputDir(packs.Dir(), req.OutputDir)
	if err != nil {
		return nil, err
	}
	if report != nil && report.Dir != packs.Dir() {
		return nil, fmt.Errorf("the report describes %s, not %s", report.Dir, packs.Dir())
	}
	archives, err := packs.Archives()
	if err != nil {
		return nil, err
	}
	res := &ClientExportResult{Mode: req.Mode, DryRun: req.DryRun, OutputDir: out}
	for _, a := range archives {
		res.SourceBytes += a.Size
	}
	switch req.Mode {
	case ExportSlim:
		err = exportSlim(packs.Dir(), archives, report, req, res)
	case ExportPatch:
		err = exportPatch(packs, archives, report, req, res)
	default:
		err = fmt.Errorf("unknown export mode %q (expected slim or patch)", req.Mode)
	}
	res.Duration = time.Since(start)
	return res, err
}

func checkOutputDir(srcDir, outDir string) (string, error) {
	if strings.TrimSpace(outDir) == "" {
		return "", errors.New("output directory is required")
	}
	out, err := filepath.Abs(outDir)
	if err != nil {
		return "", err
	}
	src, err := os.Stat(srcDir)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(out); err == nil && !st.IsDir() {
		return "", fmt.Errorf("output path %s is not a directory", out)
	}
	existing := out
	for {
		if r, err := filepath.EvalSymlinks(existing); err == nil {
			existing = r
			break
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			break
		}
		existing = parent
	}
	for d := existing; ; d = filepath.Dir(d) {
		if st, err := os.Stat(d); err == nil && os.SameFile(st, src) {
			return "", fmt.Errorf("output directory %s is inside the source ImagePacks2 directory %s; choose another one", out, srcDir)
		}
		if filepath.Dir(d) == d {
			return out, nil
		}
	}
}

func isNPKFile(name string) bool { return strings.EqualFold(filepath.Ext(name), ".npk") }

func exportSlim(srcDir string, archives []npk.ArchiveInfo, report *ClientHealthReport, req ClientExportRequest, res *ClientExportResult) error {
	if report == nil {
		return errors.New("a client report is required to know which images can go")
	}
	if existing, err := os.ReadDir(res.OutputDir); err == nil {
		for _, e := range existing {
			if isNPKFile(e.Name()) {
				return fmt.Errorf("output directory %s already contains NPK files such as %s; choose an empty one", res.OutputDir, e.Name())
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if rest, err := os.ReadDir(srcDir); err == nil {
		for _, e := range rest {
			if n := e.Name(); (e.IsDir() || !isNPKFile(n)) && !strings.HasPrefix(n, ".") {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s is not an NPK file and was not copied", n))
			}
		}
	}

	remove := make(map[string]bool, len(report.ReclaimableImages))
	for _, r := range report.ReclaimableImages {
		remove[canonicalImage(r.Path)] = true
	}
	for _, p := range req.KeepImages {
		delete(remove, canonicalImage(p))
	}

	keep := func(name string) bool { return !remove[canonicalImage(name)] }

	type job struct {
		src, dst string
		repack   bool
		size     int64
	}
	var jobs []job
	for _, a := range archives {
		j := job{src: a.Path, dst: filepath.Join(res.OutputDir, filepath.Base(a.Path)), size: a.Size}
		images, keptImages := 0, 0
		var kept []npk.NPKEntry
		for _, e := range a.Entries {
			if e.IsIMG {
				images++
			}
			if !keep(e.Name) {
				continue
			}
			if e.IsIMG {
				keptImages++
			}
			kept = append(kept, e.NPKEntry)
		}
		res.Images += keptImages
		switch {
		case a.Err != nil || keptImages == images:
			res.CopiedNPKs++
		case keptImages == 0:
			res.DroppedNPKs++
			continue
		default:
			j.repack, j.size = true, npk.PackedSize(kept, func(string) int64 { return a.Size })
			res.RepackedNPKs++
		}
		res.OutputBytes += j.size
		jobs = append(jobs, j)
	}
	res.Files = len(jobs)
	res.SavedBytes = res.SourceBytes - res.OutputBytes
	if req.DryRun {
		return nil
	}
	if err := os.MkdirAll(res.OutputDir, 0o755); err != nil {
		return err
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	queue := make(chan job)
	for range min(4, runtime.NumCPU()) {
		wg.Go(func() {
			for j := range queue {
				mu.Lock()
				failed := firstErr != nil
				mu.Unlock()
				if failed {
					continue
				}
				var err error
				if j.repack {
					_, err = npk.RepackNPK(j.src, j.dst, keep)
				} else {
					err = copyFile(j.src, j.dst)
				}
				if err != nil {
					mu.Lock()
					firstErr = cmp.Or(firstErr, fmt.Errorf("write %s: %w", j.dst, err))
					mu.Unlock()
				}
			}
		})
	}
	for _, j := range jobs {
		queue <- j
	}
	close(queue)
	wg.Wait()
	return firstErr
}

func copyFile(src, dst string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".pvfforge-copy-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.ReadFrom(in); err != nil {
		return err
	}
	if err := tmp.Chmod(0o644); err != nil && runtime.GOOS != "windows" {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

func exportPatch(packs *npk.PackSet, archives []npk.ArchiveInfo, report *ClientHealthReport, req ClientExportRequest, res *ClientExportResult) error {
	name := cmp.Or(req.PatchName, defaultPatchName)
	if isNPKFile(name) {
		name = strings.TrimSuffix(name, filepath.Ext(name))
	}
	if strings.TrimSpace(name) == "" || strings.ContainsAny(name, `/\:*?"<>|`) {
		return fmt.Errorf("invalid patch name %q", req.PatchName)
	}
	images := req.Images
	if len(images) == 0 {
		if report == nil || len(report.ReferencedImages) == 0 {
			return errors.New("no images selected and the report lists no images referenced by the PVF")
		}
		images = report.ReferencedImages
	}
	limit := req.MaxPatchBytes
	if limit <= 0 {
		limit = defaultPatchBytes
	}
	limit = min(limit, 2<<30-1)

	sizes := make(map[string]int64, len(archives))
	for _, a := range archives {
		sizes[a.Path] = a.Size
	}
	size := func(p string) int64 { return sizes[p] }
	var selected []npk.NPKEntry
	seen := map[string]bool{}
	for _, p := range images {
		p = canonicalImage(p)
		if seen[p] {
			continue
		}
		seen[p] = true
		if e, ok := packs.Entry(p); ok {
			selected = append(selected, e)
		} else {
			res.NotFound = append(res.NotFound, p)
		}
	}
	if len(selected) == 0 {
		return errors.New("the client has none of the selected images")
	}

	slices.SortFunc(selected, func(a, b npk.NPKEntry) int {
		return cmp.Or(strings.Compare(a.NPKPath, b.NPKPath), cmp.Compare(a.Offset, b.Offset), cmp.Compare(a.Index, b.Index))
	})
	res.Images = len(selected)

	overhead := npk.PackedSize(nil, size)
	perEntry := npk.PackedSize([]npk.NPKEntry{{}}, size) - overhead
	var parts [][]npk.NPKEntry
	first, total := 0, overhead
	for i, e := range selected {
		need := perEntry + max(0, min(e.Size, size(e.NPKPath)-e.Offset))
		if i > first && total+need > limit {
			parts = append(parts, selected[first:i])
			first, total = i, overhead
		}
		total += need
	}
	parts = append(parts, selected[first:])
	for i, part := range parts {
		file := name + ".NPK"
		if i > 0 {
			file = fmt.Sprintf("%s_%d.NPK", name, i+1)
		}
		file = filepath.Join(res.OutputDir, file)
		if _, err := os.Stat(file); err == nil {
			return fmt.Errorf("%s already exists; choose another patch name or directory", file)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		res.OutputFiles = append(res.OutputFiles, file)
		res.OutputBytes += npk.PackedSize(part, size)
	}
	res.Files = len(parts)
	if req.DryRun {
		return nil
	}
	for i, part := range parts {
		if err := npk.ExtractNPK(res.OutputFiles[i], part); err != nil {
			return fmt.Errorf("write %s: %w", res.OutputFiles[i], err)
		}
	}
	return nil
}
