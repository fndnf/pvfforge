package ops

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

type TraceRequest struct {
	Item     ItemRef `json:"item" req:"true" doc:"Virtual path or numeric code, e.g. equipment/weapon/sword.equ or 10018."`
	Registry string  `json:"registry,omitempty" doc:"Optional registry key if a numeric code is ambiguous."`
}

type TraceTarget struct {
	Path      string          `json:"path"`
	Code      int32           `json:"code,omitempty"`
	Registry  string          `json:"registry,omitempty"`
	Name      string          `json:"name,omitempty"`
	Category  domain.Category `json:"category"`
	Shared    bool            `json:"shared,omitempty"`
	IncomingN int             `json:"incoming_refs,omitempty"`
}

type TraceLayer struct {
	Via      string `json:"via"`
	Code     int32  `json:"code,omitempty"`
	Registry string `json:"registry,omitempty"`
	Path     string `json:"path"`
	Name     string `json:"name,omitempty"`
	Refs     int    `json:"refs"`
	Shared   bool   `json:"shared,omitempty"`
}

type TraceIncoming struct {
	Total   int              `json:"total"`
	ByKind  map[string]int   `json:"by_kind,omitempty"`
	Samples []TraceRefSample `json:"samples,omitempty"`
}

type TraceRefSample struct {
	Path string `json:"path"`
	Name string `json:"name,omitempty"`
	Via  string `json:"via,omitempty"`
}

type TraceSibling struct {
	Kind       string `json:"kind"`
	Path       string `json:"path,omitempty"`
	Name       string `json:"name,omitempty"`
	Confidence string `json:"confidence"`
	Note       string `json:"note,omitempty"`
}

type TraceEditAdvice struct {
	Goal   string `json:"goal"`
	Path   string `json:"path"`
	Action string `json:"action"`
	Reason string `json:"reason,omitempty"`
}

type TraceCoverage struct {
	NutLiterals string `json:"nut_literals"`
	Truncated   bool   `json:"truncated"`
}

type TraceResult struct {
	Target            TraceTarget                      `json:"target"`
	Layers            []TraceLayer                     `json:"layers,omitempty"`
	Incoming          TraceIncoming                    `json:"incoming"`
	Siblings          []TraceSibling                   `json:"siblings,omitempty"`
	DuplicateSections []workspace.DuplicateSectionInfo `json:"duplicate_sections,omitempty"`
	Unresolved        []index.UnresolvedRef            `json:"unresolved,omitempty"`
	EditHere          []TraceEditAdvice                `json:"edit_here,omitempty"`
	Coverage          TraceCoverage                    `json:"coverage"`
}

func (s *Session) Trace(req TraceRequest) (*TraceResult, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	resolved, err := primary(ws).resolve(req.Item, req.Registry, "")
	if err != nil {
		return nil, err
	}
	idx, err := ws.Index()
	if err != nil {
		return nil, err
	}
	g := idx.RefGraph()
	p := resolved.path

	target := TraceTarget{
		Path:     p,
		Category: domain.CategoryFromPath(p, ""),
	}
	if it, ok := idx.LookupByPath(p); ok {
		target.Code = it.Code
		target.Registry = it.Registry
		target.Name = it.Name
		target.Category = it.Category
	}

	inEdges := g.Incoming(p)
	inCount := g.IncomingFileCount(p)
	target.IncomingN = inCount
	target.Shared = index.IsSharedAssetPath(p) && inCount >= 2

	outEdges, unresolved := g.Outgoing(p)
	layers := make([]TraceLayer, 0, len(outEdges))
	for _, e := range outEdges {
		rc := g.IncomingFileCount(e.TargetPath)
		layers = append(layers, TraceLayer{
			Via:      e.Via,
			Code:     e.Code,
			Registry: e.Registry,
			Path:     e.TargetPath,
			Name:     e.TargetName,
			Refs:     rc,
			Shared:   index.IsSharedAssetPath(e.TargetPath) && rc >= 2,
		})
	}

	incoming := summarizeIncoming(inEdges)
	siblings := findSiblings(ws, idx, p)

	var dupSecs []workspace.DuplicateSectionInfo
	if raw, err := ws.ReadFile(p); err == nil && pvf.IsBinaryScript(raw) {
		_, dupSecs = workspace.InspectScriptSections(raw, ws.StringTable(), ws.StringView())
	}

	var advice []TraceEditAdvice
	if target.Shared {
		advice = append(advice, TraceEditAdvice{
			Goal:   "modify this shared asset for ONE item only",
			Path:   p,
			Action: "fork_asset",
			Reason: fmt.Sprintf("referenced by %d files; editing in place alters all of them. Use pvf_fork_asset.", inCount),
		})
	}
	for _, l := range layers {
		if l.Shared {
			advice = append(advice, TraceEditAdvice{
				Goal:   fmt.Sprintf("modify effect/behavior from %s", l.Via),
				Path:   l.Path,
				Action: "fork_asset",
				Reason: fmt.Sprintf("%s is shared by %d files; use pvf_fork_asset(asset_path=%q, target_path=%q) instead of editing in place or duplicating the stat on the item body.", l.Path, l.Refs, l.Path, p),
			})
		} else if index.IsSharedAssetPath(l.Path) {
			advice = append(advice, TraceEditAdvice{
				Goal:   fmt.Sprintf("modify effect/behavior from %s", l.Via),
				Path:   l.Path,
				Action: "edit_here",
				Reason: fmt.Sprintf("%s is only referenced by %d file(s); check it before adding duplicate stats to %s.", l.Path, l.Refs, p),
			})
		}
	}
	for _, d := range dupSecs {
		if d.Behavior == "last_wins" {
			advice = append(advice, TraceEditAdvice{
				Goal:   fmt.Sprintf("edit %s", d.Section),
				Path:   p,
				Action: "collapse_duplicates",
				Reason: fmt.Sprintf("%s appears %d times (last wins); use pvf_stage_patch_fields with duplicates:\"collapse\".", d.Section, d.Count),
			})
		}
	}
	for _, sib := range siblings {
		if sib.Kind == "ex_skill" || sib.Kind == "same_basename" || sib.Kind == "r_variant" {
			advice = append(advice, TraceEditAdvice{
				Goal:   "check sibling variant",
				Path:   sib.Path,
				Action: "sync_sibling",
				Reason: sib.Note,
			})
		}
	}

	res := &TraceResult{
		Target:            target,
		Layers:            layers,
		Incoming:          incoming,
		Siblings:          siblings,
		DuplicateSections: dupSecs,
		Unresolved:        unresolved,
		EditHere:          advice,
		Coverage:          TraceCoverage{NutLiterals: "not_resolved", Truncated: false},
	}
	if len(res.Layers) > 30 {
		res.Layers = res.Layers[:30]
		res.Coverage.Truncated = true
	}
	if len(res.Unresolved) > 20 {
		res.Unresolved = res.Unresolved[:20]
		res.Coverage.Truncated = true
	}
	return res, nil
}

func summarizeIncoming(edges []index.RefEdge) TraceIncoming {
	if len(edges) == 0 {
		return TraceIncoming{}
	}
	byKind := make(map[string]int)
	seen := make(map[string]bool)
	var samples []TraceRefSample
	for _, e := range edges {
		if seen[e.SourcePath] {
			continue
		}
		seen[e.SourcePath] = true
		kind := incomingKind(e.SourcePath, e.Via)
		byKind[kind]++
		if len(samples) < 8 {
			samples = append(samples, TraceRefSample{Path: e.SourcePath, Name: e.SourceName, Via: e.Via})
		}
	}
	return TraceIncoming{Total: len(seen), ByKind: byKind, Samples: samples}
}

func incomingKind(sourcePath, via string) string {
	ext := strings.ToLower(path.Ext(sourcePath))
	lowVia := strings.ToLower(via)
	switch {
	case ext == ".shp" || strings.Contains(lowVia, "sell") || strings.Contains(lowVia, "mileage"):
		return "shop"
	case strings.Contains(sourcePath, "drop") || strings.Contains(lowVia, "drop"):
		return "drop"
	case ext == ".qst":
		return "quest"
	case strings.Contains(sourcePath, "partset"):
		return "set"
	case ext == ".stk" && (strings.Contains(lowVia, "package") || strings.Contains(lowVia, "random") || strings.Contains(lowVia, "booster")):
		return "giftbox"
	case ext == ".equ":
		return "equipment"
	case ext == ".skl":
		return "skill"
	case ext == ".mob":
		return "monster"
	default:
		return "other"
	}
}

func findSiblings(ws *workspace.Workspace, idx *index.Index, p string) []TraceSibling {
	var out []TraceSibling
	ext := strings.ToLower(path.Ext(p))
	dir := path.Dir(p)
	base := path.Base(p)
	stem := strings.TrimSuffix(base, ext)

	if ext == ".skl" {
		if strings.HasSuffix(stem, "ex") {
			mainPath := path.Join(dir, strings.TrimSuffix(stem, "ex")+ext)
			if ws.Has(mainPath) {
				out = append(out, TraceSibling{Kind: "ex_skill", Path: mainPath, Name: lookupName(idx, mainPath), Confidence: "name", Note: "main skill corresponding to this EX skill"})
			}
		} else {
			exPath := path.Join(dir, stem+"ex"+ext)
			if ws.Has(exPath) {
				out = append(out, TraceSibling{Kind: "ex_skill", Path: exPath, Name: lookupName(idx, exPath), Confidence: "name", Note: "EX/TP enhancement skill; sync [level info] if modifying main skill"})
			}
		}
	}

	if strings.HasPrefix(base, "(r)") {
		alt := path.Join(dir, strings.TrimPrefix(base, "(r)"))
		if ws.Has(alt) {
			out = append(out, TraceSibling{Kind: "r_variant", Path: alt, Name: lookupName(idx, alt), Confidence: "exact", Note: "non-(r) sibling exists; confirm which file is active in-game"})
		}
	} else {
		alt := path.Join(dir, "(r)"+base)
		if ws.Has(alt) {
			out = append(out, TraceSibling{Kind: "r_variant", Path: alt, Name: lookupName(idx, alt), Confidence: "exact", Note: "(r) sibling exists; confirm which file is active in-game"})
		}
	}

	if ext == ".equ" || ext == ".stk" {
		var same []string
		for _, e := range ws.Entries() {
			if e.Path != p && strings.EqualFold(path.Base(e.Path), base) {
				same = append(same, e.Path)
			}
		}
		sort.Strings(same)
		for _, sp := range same[:min(len(same), 5)] {
			out = append(out, TraceSibling{Kind: "same_basename", Path: sp, Name: lookupName(idx, sp), Confidence: "name", Note: "same filename in another directory (may be an upgraded/event copy)"})
		}
	}

	if raw, err := ws.ReadFile(p); err == nil && pvf.IsBinaryScript(raw) {
		txt, _, err := ws.ReadText(p)
		if err == nil {
			low := strings.ToLower(txt)
			for _, pair := range [][2]string{{"[gunner]", "[at gunner]"}, {"[fighter]", "[at fighter]"}, {"[mage]", "[at mage]"}} {
				if strings.Contains(low, pair[0]) && strings.Contains(low, pair[1]) {
					out = append(out, TraceSibling{
						Kind:       "dual_gender_tag",
						Path:       p,
						Confidence: "section",
						Note:       fmt.Sprintf("file contains both %s and %s sections; update both if change applies to both genders", pair[0], pair[1]),
					})
				}
			}
		}
	}
	return out
}

func lookupName(idx *index.Index, p string) string {
	if it, ok := idx.LookupByPath(p); ok {
		return it.Name
	}
	return ""
}
