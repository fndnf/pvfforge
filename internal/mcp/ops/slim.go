package ops

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"pvfforge/internal/pvf"
	"pvfforge/internal/slimming"
	"pvfforge/internal/workspace"
)

type PVFAnalyzeRequest struct {
	Tier          string   `json:"tier,omitempty" enum:"all,safe,review,protected" doc:"Which unreferenced files to list. safe: items, monsters etc. that no registry lists; review: may be loaded in ways a scan cannot see; protected: loaded by fixed name, never deleted; all (default): safe and review."`
	KeepPrefixes  []string `json:"keep_prefixes,omitempty" doc:"Additional path prefixes to protect."`
	KeepPaths     []string `json:"keep_paths,omitempty" doc:"Additional files to protect."`
	NoStringTable bool     `json:"no_string_table,omitempty" doc:"Skip counting unused strings."`
	Offset        int      `json:"offset,omitempty" doc:"Number of entries to skip, in the file list as well as in the registration list."`
	Limit         int      `json:"limit,omitempty" doc:"Maximum number of files and of registrations listed (default 100). The counts always cover everything."`
}

type PVFAnalysis struct {
	slimming.PVFHealthReport
	Tier             string `json:"tier"`
	OrphansTotal     int    `json:"orphans_total"`
	ZombiesTotal     int    `json:"zombies_total"`
	ZombiesRemovable int    `json:"zombies_removable"`
	Offset           int    `json:"offset"`
}

func (s *Session) AnalyzePVF(req PVFAnalyzeRequest) (*PVFAnalysis, error) {
	tier := strings.ToLower(strings.TrimSpace(req.Tier))
	if tier == "" {
		tier = "all"
	}
	if !slices.Contains([]string{"all", "safe", "review", "protected"}, tier) {
		return nil, fmt.Errorf("unknown tier %q (expected safe, review, protected or all)", req.Tier)
	}
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	idx, idxErr := ws.Index()
	checkStrings := !req.NoStringTable
	rep, err := slimming.AnalyzePVF(ws, idx, slimming.PVFAnalyzeOptions{
		ExtraKeepPrefixes: req.KeepPrefixes, ExtraKeepPaths: req.KeepPaths, CheckStringTable: &checkStrings,
	})
	if err != nil {
		return nil, err
	}
	res := &PVFAnalysis{PVFHealthReport: *rep, Tier: tier, ZombiesTotal: len(rep.ZombieLstEntries), Offset: max(req.Offset, 0)}
	if idxErr != nil {
		res.Warnings = append(res.Warnings, idxErr.Error())
	}
	for _, z := range rep.ZombieLstEntries {
		if z.Locked == "" {
			res.ZombiesRemovable++
		}
	}
	orphans := rep.Orphans
	switch tier {
	case "protected":
		if orphans, err = protectedOrphans(ws, rep); err != nil {
			return nil, err
		}
	case "safe", "review":
		orphans = slices.DeleteFunc(slices.Clone(orphans), func(o slimming.OrphanFile) bool { return string(o.Tier) != tier })
	}
	res.OrphansTotal = len(orphans)
	res.Orphans = pageOf(orphans, req.Offset, req.Limit)
	res.ZombieLstEntries = pageOf(rep.ZombieLstEntries, req.Offset, req.Limit)
	return res, nil
}

func protectedOrphans(ws *workspace.Workspace, rep *slimming.PVFHealthReport) ([]slimming.OrphanFile, error) {
	const stringTable = "stringtable.bin"
	listed := map[string]bool{stringTable: true}
	for _, o := range rep.Orphans {
		listed[o.Path] = true
	}
	entries := map[string]*pvf.Entry{}
	var rest []string
	for _, e := range ws.Entries() {
		entries[e.Path] = e
		if !listed[e.Path] {
			rest = append(rest, e.Path)
		}
	}
	if len(rest) == 0 {
		return nil, nil
	}

	dry, err := slimming.ApplyPVFSlim(ws, slimming.PVFSlimRequest{Orphans: rest, ForceProtected: true, DryRun: true})
	if err != nil {
		return nil, err
	}
	var out []slimming.OrphanFile
	unreferenced := dry.Deleted
	if entries[stringTable] != nil {
		unreferenced = append(unreferenced, stringTable)
		slices.Sort(unreferenced)
	}
	for _, p := range unreferenced {
		e := entries[p]
		out = append(out, slimming.OrphanFile{Path: p, Tier: slimming.TierProtected, Size: e.DataLen, Packed: int64(e.BlockLen() + len(e.NameBytes) + 20)})
	}
	return out, nil
}

func pageOf[T any](list []T, offset, limit int) []T {
	list = list[min(max(offset, 0), len(list)):]
	if limit > 0 {
		list = list[:min(len(list), limit)]
	}
	return append([]T{}, list...)
}

type PVFSlimRequest struct {
	Orphans            []string          `json:"orphans,omitempty" doc:"Unreferenced files to delete, by path as listed by pvf_analyze_pvf."`
	Zombies            []slimming.LstRef `json:"zombies,omitempty" doc:"Registrations of missing files to remove, as listed by pvf_analyze_pvf."`
	IncludeSafeOrphans bool              `json:"include_safe_orphans,omitempty" doc:"Also delete every file of the safe tier."`
	IncludeZombies     bool              `json:"include_zombies,omitempty" doc:"Also remove every registration of a missing file that is not locked."`
	KeepPrefixes       []string          `json:"keep_prefixes,omitempty" doc:"Additional path prefixes to protect; use the same as for the analysis."`
	KeepPaths          []string          `json:"keep_paths,omitempty" doc:"Additional files to protect."`
	Note               string            `json:"note,omitempty" doc:"Reason for the edit, kept in the history."`
	DryRun             bool              `json:"dry_run,omitempty" doc:"Report what would be removed without staging anything. Do this first."`
}

type PVFSlimResult struct {
	slimming.PVFSlimResult
	DeletedCount        int `json:"deleted_count"`
	ZombiesRemovedCount int `json:"zombies_removed_count"`
	SkippedCount        int `json:"skipped_count"`
	StagedFiles         int `json:"staged_files"`
}

func (s *Session) SlimPVF(req PVFSlimRequest) (*PVFSlimResult, error) {
	if len(req.Orphans) == 0 && len(req.Zombies) == 0 && !req.IncludeSafeOrphans && !req.IncludeZombies {
		return nil, errors.New("nothing selected; list orphans or zombies, or set include_safe_orphans or include_zombies")
	}
	var res *PVFSlimResult
	err := s.mutate(func(ws *workspace.Workspace) error {
		in := slimming.PVFSlimRequest{
			Orphans: slices.Clone(req.Orphans), Zombies: slices.Clone(req.Zombies),
			ExtraKeepPrefixes: req.KeepPrefixes, ExtraKeepPaths: req.KeepPaths, Note: req.Note, DryRun: req.DryRun,
		}
		if req.IncludeSafeOrphans || req.IncludeZombies {
			checkStrings := false
			rep, err := slimming.AnalyzePVF(ws, nil, slimming.PVFAnalyzeOptions{
				ExtraKeepPrefixes: req.KeepPrefixes, ExtraKeepPaths: req.KeepPaths, CheckStringTable: &checkStrings,
			})
			if err != nil {
				return err
			}
			for _, o := range rep.Orphans {
				if req.IncludeSafeOrphans && o.Tier == slimming.TierSafe {
					in.Orphans = append(in.Orphans, o.Path)
				}
			}
			for _, z := range rep.ZombieLstEntries {
				if req.IncludeZombies && z.Locked == "" {
					in.Zombies = append(in.Zombies, slimming.LstRef{LstPath: z.LstPath, Code: z.Code})
				}
			}
		}
		out := &slimming.PVFSlimResult{DryRun: req.DryRun, Deleted: []string{}, ZombiesRemoved: []slimming.LstRef{}}
		var err error
		if len(in.Orphans)+len(in.Zombies) > 0 {
			out, err = slimming.ApplyPVFSlim(ws, in)
		}
		if out != nil {
			res = &PVFSlimResult{
				PVFSlimResult: *out, DeletedCount: len(out.Deleted), ZombiesRemovedCount: len(out.ZombiesRemoved),
				SkippedCount: len(out.Skipped), StagedFiles: len(ws.Status().Files),
			}
		}
		return err
	})
	return res, err
}

type ClientAnalyzeRequest struct {
	WhitelistPath string   `json:"whitelist_path,omitempty" doc:"Text file on disk listing images to keep, one IMG path, directory/ or * pattern per line. Without it only built-in directories such as interface/ are protected."`
	KeepPrefixes  []string `json:"keep_prefixes,omitempty" doc:"Additional image directories or path prefixes to keep, e.g. character/swordman/."`
	MissingOnly   bool     `json:"missing_only,omitempty" doc:"Only list the images the PVF uses but the client lacks."`
	Offset        int      `json:"offset,omitempty" doc:"Number of entries to skip in every list."`
	Limit         int      `json:"limit,omitempty" doc:"Maximum number of entries per list (default 100). The counts always cover everything."`
}

type ClientAnalysis struct {
	slimming.ClientHealthReport
	MissingTotal         int `json:"missing_images_total"`
	MissingTemplates     int `json:"missing_templates"`
	ReclaimableIMGsTotal int `json:"reclaimable_images_total"`
	ReclaimableNPKsTotal int `json:"reclaimable_npks_total"`
	Offset               int `json:"offset"`

	ReclaimableImages []slimming.ReclaimableImage `json:"reclaimable_images,omitempty"`
	ReclaimableNPKs   []slimming.ReclaimableNPK   `json:"reclaimable_npks,omitempty"`
}

func (s *Session) clientReport(whitelist string, keepPrefixes []string) (*slimming.ClientHealthReport, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	packs, err := s.Packs()
	if err != nil {
		return nil, err
	}
	return slimming.AnalyzeClient(ws, packs, slimming.ClientAnalyzeOptions{WhitelistPath: whitelist, ExtraKeepPrefixes: keepPrefixes})
}

func (s *Session) AnalyzeClient(req ClientAnalyzeRequest) (*ClientAnalysis, error) {
	rep, err := s.clientReport(req.WhitelistPath, req.KeepPrefixes)
	if err != nil {
		return nil, err
	}
	res := &ClientAnalysis{
		ClientHealthReport: *rep, MissingTotal: len(rep.MissingImages), ReclaimableIMGsTotal: len(rep.ReclaimableImages),
		ReclaimableNPKsTotal: len(rep.ReclaimableNPKs), Offset: max(req.Offset, 0),
	}
	for _, m := range rep.MissingImages {
		if m.Template {
			res.MissingTemplates++
		}
	}
	res.MissingImages = pageOf(rep.MissingImages, req.Offset, req.Limit)
	if !req.MissingOnly {
		res.ReclaimableImages = pageOf(rep.ReclaimableImages, req.Offset, req.Limit)
		res.ReclaimableNPKs = pageOf(rep.ReclaimableNPKs, req.Offset, req.Limit)
	}
	return res, nil
}

type ClientExportRequest struct {
	OutputDir     string   `json:"output_dir" req:"true" doc:"Directory on disk that receives the NPK files. It must not be the client's ImagePacks2 or lie inside it; for slim it must not contain NPK files yet."`
	Mode          string   `json:"mode,omitempty" enum:"slim,patch" doc:"slim (default): a complete copy of ImagePacks2 without the reclaimable images. patch: new archives holding only the images the PVF uses."`
	WhitelistPath string   `json:"whitelist_path,omitempty" doc:"Text file on disk listing images to keep; use the same as for pvf_analyze_client."`
	KeepPrefixes  []string `json:"keep_prefixes,omitempty" doc:"Additional image directories or path prefixes to keep."`
	DryRun        bool     `json:"dry_run,omitempty" doc:"Compute the exact counts and sizes without writing anything. Do this first."`
}

func (s *Session) ExportClient(req ClientExportRequest) (*slimming.ClientExportResult, error) {
	mode := slimming.ExportMode(strings.ToLower(strings.TrimSpace(req.Mode)))
	switch {
	case strings.TrimSpace(req.OutputDir) == "":
		return nil, errors.New("output_dir is required")
	case mode == "":
		mode = slimming.ExportSlim
	case mode != slimming.ExportSlim && mode != slimming.ExportPatch:
		return nil, fmt.Errorf("unknown export mode %q (expected slim or patch)", req.Mode)
	}
	rep, err := s.clientReport(req.WhitelistPath, req.KeepPrefixes)
	if err != nil {
		return nil, err
	}
	packs, err := s.Packs()
	if err != nil {
		return nil, err
	}
	res, err := slimming.ExportClientSlim(packs, rep, slimming.ClientExportRequest{Mode: mode, OutputDir: req.OutputDir, DryRun: req.DryRun})
	if res != nil && mode == slimming.ExportSlim && req.WhitelistPath == "" {
		res.Warnings = append(res.Warnings, "no whitelist given: images the client loads on its own may be missing from the slimmed copy")
	}
	return res, err
}
