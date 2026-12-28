package ops

import (
	"errors"
	"sort"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/kb"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

type LookupCodesRequest struct {
	Code      *int32  `json:"code,omitempty" doc:"Single numeric code to look up."`
	Codes     []int32 `json:"codes,omitempty" doc:"Batch list of numeric codes to look up (up to 200)."`
	From      *int32  `json:"from,omitempty" doc:"Start of a closed code range [from, to] to check for occupied/free slots."`
	To        *int32  `json:"to,omitempty" doc:"End of a closed code range [from, to] (max span 5000)."`
	Registry  string  `json:"registry,omitempty" doc:"Registry key for free-code allocation or filtering (e.g. equipment, stackable, appendage). For equipment/stackable, both shared registries are checked."`
	FindFree  int     `json:"find_free,omitempty" doc:"Find this many free codes starting at start_code (default 0; max 100)."`
	StartCode int32   `json:"start_code,omitempty" doc:"Starting code for find_free (default: after highest code in registry)."`
}

type CodeEntry struct {
	Code        int32                `json:"code"`
	Occupied    bool                 `json:"occupied"`
	SharedClash bool                 `json:"shared_clash,omitempty"`
	Matches     []domain.ItemSummary `json:"matches,omitempty"`
}

type LookupCodesResult struct {
	Registry      string      `json:"registry,omitempty"`
	SharedChecked string      `json:"shared_checked,omitempty"`
	Entries       []CodeEntry `json:"entries,omitempty"`
	OccupiedCount int         `json:"occupied_count,omitempty"`
	FreeCodes     []int32     `json:"free_codes,omitempty"`
}

func (s *Session) LookupCodes(req LookupCodesRequest) (*LookupCodesResult, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	idx, err := ws.Index()
	if err != nil {
		return nil, err
	}

	regKey := strings.ToLower(strings.TrimSpace(req.Registry))
	sharedKey := ""
	switch regKey {
	case "equipment":
		sharedKey = "stackable"
	case "stackable":
		sharedKey = "equipment"
	}

	res := &LookupCodesResult{Registry: regKey, SharedChecked: sharedKey}

	var queryCodes []int32
	if req.Code != nil {
		queryCodes = append(queryCodes, *req.Code)
	}
	if len(req.Codes) > 0 {
		if len(req.Codes) > 200 {
			return nil, errors.New("codes supports at most 200 entries per call; use from/to for ranges")
		}
		queryCodes = append(queryCodes, req.Codes...)
	}

	if req.From != nil || req.To != nil {
		if req.From == nil || req.To == nil || *req.To < *req.From {
			return nil, errors.New("from and to must both be set with to >= from")
		}
		if int64(*req.To)-int64(*req.From) > 5000 {
			return nil, errors.New("range [from, to] must span at most 5000 codes")
		}
		occupied := 0
		var free []int32
		for c := *req.From; c <= *req.To; c++ {
			matches := filterRegistryMatches(idx.LookupByCode(c, ""), regKey, sharedKey)
			if len(matches) > 0 {
				occupied++
				if len(res.Entries) < 200 {
					res.Entries = append(res.Entries, CodeEntry{
						Code:        c,
						Occupied:    true,
						SharedClash: hasSharedClash(matches, regKey, sharedKey),
						Matches:     matches,
					})
				}
			} else if len(free) < 100 {
				free = append(free, c)
			}
		}
		res.OccupiedCount = occupied
		res.FreeCodes = free
	}

	if len(queryCodes) > 0 {
		seen := make(map[int32]bool, len(queryCodes))
		for _, c := range queryCodes {
			if seen[c] {
				continue
			}
			seen[c] = true
			matches := filterRegistryMatches(idx.LookupByCode(c, ""), regKey, sharedKey)
			if len(matches) > 0 {
				res.OccupiedCount++
			}
			res.Entries = append(res.Entries, CodeEntry{
				Code:        c,
				Occupied:    len(matches) > 0,
				SharedClash: hasSharedClash(matches, regKey, sharedKey),
				Matches:     matches,
			})
		}
	}

	if req.FindFree > 0 {
		if regKey == "" {
			return nil, errors.New("find_free requires registry (e.g. equipment, stackable, appendage)")
		}
		want := min(req.FindFree, 100)
		used := make(map[int32]bool)
		var highest int32
		for _, key := range []string{regKey, sharedKey} {
			if key == "" {
				continue
			}
			if r, ok := idx.Registry(key); ok {
				for code := range r.ByCode {
					used[code] = true
					if code > highest {
						highest = code
					}
				}
			}
		}
		start := req.StartCode
		if start <= 0 {
			start = highest + 1
		}
		var free []int32
		for c := int64(start); len(free) < want && c <= 2147483647; c++ {
			if !used[int32(c)] {
				free = append(free, int32(c))
			}
		}
		res.FreeCodes = free
	}

	if len(queryCodes) == 0 && req.From == nil && req.FindFree == 0 {
		return nil, errors.New("give code, codes, from/to, or find_free")
	}
	return res, nil
}

func filterRegistryMatches(all []domain.ItemSummary, regKey, sharedKey string) []domain.ItemSummary {
	if regKey == "" {
		return all
	}
	var out []domain.ItemSummary
	for _, it := range all {
		rk := strings.ToLower(it.Registry)
		if rk == regKey || (sharedKey != "" && rk == sharedKey) {
			out = append(out, it)
		}
	}
	return out
}

func hasSharedClash(matches []domain.ItemSummary, regKey, sharedKey string) bool {
	if sharedKey == "" {
		return false
	}
	for _, it := range matches {
		if strings.EqualFold(it.Registry, sharedKey) {
			return true
		}
	}
	return false
}

type TagInfoRequest struct {
	Tag   string `json:"tag" req:"true" doc:"PVF tag or Chinese keyword, e.g. [minimum level], [need material], or 冷却时间."`
	Ext   string `json:"ext,omitempty" doc:"Optional file extension to sample in the current PVF, e.g. .equ, .stk, .skl, .qst."`
	Limit int    `json:"limit,omitempty" doc:"Maximum dictionary hits to return (default 5)."`
}

type TagInfoResult struct {
	Tag        string                `json:"tag"`
	Observed   *workspace.TagProfile `json:"observed,omitempty"`
	Documented []kb.SearchHit        `json:"documented,omitempty"`
	Status     string                `json:"status"`
	Note       string                `json:"note,omitempty"`
}

func (s *Session) TagInfo(req TagInfoRequest) (*TagInfoResult, error) {
	tag := strings.TrimSpace(req.Tag)
	if tag == "" {
		return nil, errors.New("tag is required")
	}
	res := &TagInfoResult{Tag: tag}

	if ws, err := s.Workspace(); err == nil && isLikelyTagName(tag) {
		prof := ws.SampleTagProfile(tag, req.Ext)
		if prof.FileCount > 0 || prof.SampledFiles > 0 {
			res.Observed = &prof
		}
	}

	if k, err := s.KB(); err == nil {
		limit := req.Limit
		if limit <= 0 {
			limit = 5
		}
		if hits, err := k.LookupFieldHelp(tag, limit); err == nil && len(hits) > 0 {
			res.Documented = hits
		}
	}

	hasObs := res.Observed != nil && res.Observed.FileCount > 0
	hasDoc := len(res.Documented) > 0
	switch {
	case hasObs && hasDoc:
		res.Status = "documented"
		res.Note = "Verified in current PVF and documented in KB (community annotations: always trust observed PVF samples if they conflict)."
	case hasObs && !hasDoc:
		res.Status = "observed_only_unresolved"
		res.Note = "Observed in current PVF but not found in KB dictionary; treat meaning as unconfirmed and do not guess from the English name."
	case !hasObs && hasDoc:
		res.Status = "documented_only"
		res.Note = "Found in KB dictionary; verify real usage in target PVF samples before writing."
	default:
		res.Status = "not_found"
		res.Note = "Not found in sampled PVF files or KB dictionary."
	}
	return res, nil
}

func isLikelyTagName(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	for _, r := range s {
		if r > 127 {
			return false
		}
	}
	return true
}

type ForkAssetRequest struct {
	AssetPath  string                 `json:"asset_path" req:"true" doc:"Virtual path of the shared asset to fork (.apd, .obj, .act, .atk, .ani)."`
	TargetPath string                 `json:"target_path" req:"true" doc:"Virtual path of the single item/skill/monster that should be repointed to the forked copy."`
	NewPath    string                 `json:"new_path,omitempty" doc:"Virtual path for the forked asset. Default: <stem>_fork_<code><ext>."`
	NewCode    *int32                 `json:"new_code,omitempty" doc:"Explicit registry code for the forked asset. Default: next free code."`
	Patches    []workspace.FieldPatch `json:"patches,omitempty" doc:"Optional field patches to apply to the forked copy in the same atomic operation."`
	Note       string                 `json:"note,omitempty" doc:"Reason for the fork, kept in history."`
	DryRun     bool                   `json:"dry_run,omitempty" doc:"Preview diffs without staging."`
}

func (s *Session) ForkAsset(req ForkAssetRequest) (res *workspace.ForkAssetResult, err error) {
	err = s.mutate(func(ws *workspace.Workspace) (err error) {
		res, err = ws.ForkAsset(workspace.ForkAssetRequest{
			AssetPath:  req.AssetPath,
			TargetPath: req.TargetPath,
			NewPath:    req.NewPath,
			NewCode:    req.NewCode,
			Patches:    req.Patches,
			Note:       req.Note,
			DryRun:     req.DryRun,
		})
		return err
	})
	return res, err
}

type ReadSignals struct {
	DuplicateSections []workspace.DuplicateSectionInfo `json:"duplicate_sections,omitempty"`
	SharedRefCount    int                              `json:"shared_ref_count,omitempty"`
	SharedRefs        []TraceRefSample                 `json:"shared_refs,omitempty"`
	LinkedAssets      []TraceLayer                     `json:"linked_assets,omitempty"`
	SiblingVariants   []TraceSibling                   `json:"sibling_variants,omitempty"`
	Coverage          *TraceCoverage                   `json:"coverage,omitempty"`
}

func (rs *ReadSignals) isEmpty() bool {
	return len(rs.DuplicateSections) == 0 && rs.SharedRefCount == 0 && len(rs.LinkedAssets) == 0 && len(rs.SiblingVariants) == 0
}

func buildReadSignals(ws *workspace.Workspace, p string, raw []byte) *ReadSignals {
	sig := &ReadSignals{}
	if pvf.IsBinaryScript(raw) {
		_, sig.DuplicateSections = workspace.InspectScriptSections(raw, ws.StringTable(), ws.StringView())
	}
	if idx, err := ws.Index(); err == nil {
		g := idx.RefGraph()
		if refCount := g.IncomingFileCount(p); refCount >= 2 && isSharedAsset(p) {
			sig.SharedRefCount = refCount
			for _, e := range g.Incoming(p) {
				if len(sig.SharedRefs) >= 5 {
					break
				}
				sig.SharedRefs = append(sig.SharedRefs, TraceRefSample{Path: e.SourcePath, Name: e.SourceName, Via: e.Via})
			}
		}
		outEdges, _ := g.Outgoing(p)
		for _, e := range outEdges {
			if !isSharedAsset(e.TargetPath) {
				continue
			}
			rc := g.IncomingFileCount(e.TargetPath)
			sig.LinkedAssets = append(sig.LinkedAssets, TraceLayer{
				Via: e.Via, Code: e.Code, Registry: e.Registry, Path: e.TargetPath, Name: e.TargetName, Refs: rc, Shared: rc >= 2,
			})
			if len(sig.LinkedAssets) >= 5 {
				break
			}
		}
		sibs := findSiblings(ws, idx, p)
		if len(sibs) > 5 {
			sibs = sibs[:5]
		}
		sig.SiblingVariants = sibs
	}
	if sig.isEmpty() {
		return nil
	}
	sort.Slice(sig.DuplicateSections, func(i, j int) bool {
		return sig.DuplicateSections[i].Section < sig.DuplicateSections[j].Section
	})
	sig.Coverage = &TraceCoverage{NutLiterals: "not_resolved"}
	return sig
}

func isSharedAsset(p string) bool {
	return index.IsSharedAssetPath(p)
}
