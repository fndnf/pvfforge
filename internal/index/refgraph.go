package index

import (
	"path"
	"runtime"
	"sort"
	"strings"
	"sync"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
)

type RefEdge struct {
	SourcePath     string          `json:"source_path"`
	SourceName     string          `json:"source_name,omitempty"`
	SourceCategory domain.Category `json:"source_category"`
	TargetPath     string          `json:"target_path"`
	TargetName     string          `json:"target_name,omitempty"`
	TargetCategory domain.Category `json:"target_category"`
	Via            string          `json:"via"`
	Code           int32           `json:"code,omitempty"`
	Registry       string          `json:"registry,omitempty"`
	Kind           string          `json:"kind"`
}

type UnresolvedRef struct {
	Via      string `json:"via"`
	Code     int32  `json:"code"`
	Registry string `json:"registry,omitempty"`
	Note     string `json:"note,omitempty"`
}

type RefGraph struct {
	incoming   map[string][]RefEdge
	outgoing   map[string][]RefEdge
	unresolved map[string][]UnresolvedRef
}

func IsSharedAssetPath(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".apd", ".obj", ".act", ".atk", ".ani":
		return true
	}
	return false
}

func (g *RefGraph) Incoming(targetPath string) []RefEdge {
	if g == nil {
		return nil
	}
	return g.incoming[pvf.NormalizePath(targetPath)]
}

func (g *RefGraph) IncomingFileCount(targetPath string) int {
	edges := g.Incoming(targetPath)
	if len(edges) == 0 {
		return 0
	}
	seen := make(map[string]struct{}, len(edges))
	for _, e := range edges {
		seen[e.SourcePath] = struct{}{}
	}
	return len(seen)
}

func (g *RefGraph) Outgoing(sourcePath string) ([]RefEdge, []UnresolvedRef) {
	if g == nil {
		return nil, nil
	}
	norm := pvf.NormalizePath(sourcePath)
	return g.outgoing[norm], g.unresolved[norm]
}

func (idx *Index) RefGraph() *RefGraph {
	idx.refGraphOnce.Do(func() {
		idx.refGraph = idx.buildRefGraph()
	})
	return idx.refGraph
}

type edgeRule struct {
	registries []string
	stride     int
	offset     int
	recordMiss bool
}

var typedCodeRules = map[string]edgeRule{
	"[appendage]":                          {registries: []string{"appendage"}, stride: 0, recordMiss: true},
	"[appendage index]":                    {registries: []string{"appendage"}, stride: 0, recordMiss: true},
	"[passive object]":                     {registries: []string{"passiveobject"}, stride: 1, recordMiss: true},
	"[passive object index]":               {registries: []string{"passiveobject"}, stride: 0, recordMiss: true},
	"[creature species]":                   {registries: []string{"creature"}, stride: 1, recordMiss: true},
	"[creature]":                           {registries: []string{"creature"}, stride: 1, recordMiss: true},
	"[need material]":                      {registries: []string{"stackable", "equipment"}, stride: 2, offset: 0},
	"[sell]":                               {registries: []string{"equipment", "stackable"}, stride: 0},
	"[sell item]":                          {registries: []string{"equipment", "stackable"}, stride: 0},
	"[one a day item]":                     {registries: []string{"equipment", "stackable"}, stride: 0},
	"[mileage item]":                       {registries: []string{"equipment", "stackable"}, stride: 2, offset: 0},
	"[package data]":                       {registries: []string{"equipment", "stackable"}, stride: 2, offset: 0},
	"[package data selection]":             {registries: []string{"equipment", "stackable"}, stride: 2, offset: 0},
	"[package data include usable period]": {registries: []string{"equipment", "stackable"}, stride: 3, offset: 0},
	"[random list]":                        {registries: []string{"equipment", "stackable"}, stride: 2, offset: 0},
	"[pre required quest]":                 {registries: []string{"quest"}, stride: 0},
	"[monster reward item]":                {registries: []string{"stackable", "equipment"}, stride: 0},
	"[common champion drop item]":          {registries: []string{"equipment", "stackable"}, stride: 2, offset: 0},
	"[super champion drop item]":           {registries: []string{"equipment", "stackable"}, stride: 2, offset: 0},
	"[death tower item]":                   {registries: []string{"equipment", "stackable"}, stride: 2, offset: 0},
	"[world drop]":                         {registries: []string{"equipment", "stackable"}, stride: 0},
	"[independent drop]":                   {registries: []string{"equipment", "stackable"}, stride: 17, offset: 2},
	"[npc]":                                {registries: []string{"npc"}, stride: 1},
	"[summon monster]":                     {registries: []string{"monster"}, stride: 1},
}

func (idx *Index) buildRefGraph() *RefGraph {
	st := idx.provider.StringTable()

	regByKey := make(map[string]map[int32]string, len(idx.registries))
	for k, r := range idx.registries {
		regByKey[k] = r.ByCode
	}

	resolveCode := func(code int32, regs []string) (targetPath, regKey string, ok bool) {
		if code <= 0 {
			return "", "", false
		}
		for _, k := range regs {
			if m, exists := regByKey[k]; exists {
				if p, found := m[code]; found {
					return p, k, true
				}
			}
		}
		return "", "", false
	}

	candidates := make([]string, 0, len(idx.allPaths))
	for _, p := range idx.allPaths {
		if p == "stringtable.bin" || p == "n_string.lst" || strings.HasSuffix(p, ".lst") {
			continue
		}
		candidates = append(candidates, p)
	}

	type fileResult struct {
		source     string
		edges      []RefEdge
		unresolved []UnresolvedRef
	}

	workers := runtime.NumCPU()
	if workers < 2 {
		workers = 2
	}
	jobs := make(chan string, 256)
	results := make(chan fileResult, 256)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				raw, err := idx.provider.ReadFile(p)
				if err != nil || !pvf.IsBinaryScript(raw) {
					continue
				}
				tokens, err := pvf.DecodeTokens(raw)
				if err != nil || len(tokens) == 0 {
					continue
				}
				edges, unres := idx.extractTypedEdges(p, tokens, st, resolveCode)
				if len(edges) > 0 || len(unres) > 0 {
					results <- fileResult{source: p, edges: edges, unresolved: unres}
				}
			}
		}()
	}

	go func() {
		for _, p := range candidates {
			jobs <- p
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	g := &RefGraph{
		incoming:   make(map[string][]RefEdge),
		outgoing:   make(map[string][]RefEdge),
		unresolved: make(map[string][]UnresolvedRef),
	}
	for r := range results {
		if len(r.edges) > 0 {
			g.outgoing[r.source] = r.edges
			for _, e := range r.edges {
				g.incoming[e.TargetPath] = append(g.incoming[e.TargetPath], e)
			}
		}
		if len(r.unresolved) > 0 {
			g.unresolved[r.source] = r.unresolved
		}
	}

	for k, list := range g.incoming {
		sort.Slice(list, func(i, j int) bool {
			if list[i].SourcePath != list[j].SourcePath {
				return list[i].SourcePath < list[j].SourcePath
			}
			if list[i].Via != list[j].Via {
				return list[i].Via < list[j].Via
			}
			return list[i].Code < list[j].Code
		})
		g.incoming[k] = list
	}
	return g
}

func (idx *Index) extractTypedEdges(
	sourcePath string,
	tokens []pvf.Token,
	st *pvf.StringTable,
	resolveCode func(int32, []string) (string, string, bool),
) ([]RefEdge, []UnresolvedRef) {
	dir := path.Dir(sourcePath)
	srcCat := domain.CategoryFromPath(sourcePath, "")
	srcName := ""
	if it, ok := idx.byPath[sourcePath]; ok {
		srcCat = it.Category
		srcName = it.Name
	}

	type edgeKey struct {
		target string
		via    string
		code   int32
	}
	seenEdge := make(map[edgeKey]struct{})
	seenMiss := make(map[UnresolvedRef]struct{})
	var edges []RefEdge
	var unres []UnresolvedRef

	addEdge := func(target, via, reg, kind string, code int32) {
		if target == "" || target == sourcePath {
			return
		}
		k := edgeKey{target: target, via: via, code: code}
		if _, dup := seenEdge[k]; dup {
			return
		}
		seenEdge[k] = struct{}{}
		tCat := domain.CategoryFromPath(target, "")
		tName := ""
		if it, ok := idx.byPath[target]; ok {
			tCat = it.Category
			tName = it.Name
		}
		edges = append(edges, RefEdge{
			SourcePath:     sourcePath,
			SourceName:     srcName,
			SourceCategory: srcCat,
			TargetPath:     target,
			TargetName:     tName,
			TargetCategory: tCat,
			Via:            via,
			Code:           code,
			Registry:       reg,
			Kind:           kind,
		})
	}

	var secStack []string
	currentSec := ""
	currentLower := ""
	secIntIdx := 0

	formatVia := func() string {
		if currentSec == "" {
			return ""
		}
		if len(secStack) >= 2 {
			parent := secStack[len(secStack)-2]
			if strings.EqualFold(parent, "[then]") || strings.EqualFold(parent, "[if]") || strings.EqualFold(parent, "[multiple then]") {
				return parent + "/" + currentSec
			}
		}
		return currentSec
	}

	for _, tok := range tokens {
		if tok.Type == pvf.TokenSection {
			name, ok := st.Get(int(tok.Value))
			if !ok {
				continue
			}
			if strings.HasPrefix(name, "[/") {
				open := "[" + name[2:]
				for i := len(secStack) - 1; i >= 0; i-- {
					if strings.EqualFold(secStack[i], open) {
						secStack = secStack[:i]
						break
					}
				}
				if len(secStack) > 0 {
					currentSec = secStack[len(secStack)-1]
					currentLower = strings.ToLower(currentSec)
				} else {
					currentSec = ""
					currentLower = ""
				}
				secIntIdx = 0
				continue
			}
			secStack = append(secStack, name)
			if len(secStack) > 16 {
				secStack = secStack[len(secStack)-16:]
			}
			currentSec = name
			currentLower = strings.ToLower(name)
			secIntIdx = 0
			continue
		}

		if tok.Type == pvf.TokenString {
			s, ok := st.Get(int(tok.Value))
			if !ok || s == "" {
				continue
			}
			norm := pvf.NormalizePath(s)
			if isTrackedScriptAssetExt(path.Ext(norm)) {
				resolved := resolveRelativeOrRoot(idx.provider, dir, norm)
				if idx.provider.Has(resolved) {
					via := formatVia()
					if via == "" {
						via = "(root)"
					}
					addEdge(resolved, via, "", "path", 0)
				}
			}
			continue
		}

		if tok.Type == pvf.TokenInt || tok.Type == pvf.TokenIntEx {
			rule, hasRule := typedCodeRules[currentLower]
			if !hasRule {
				continue
			}
			idxInSec := secIntIdx
			secIntIdx++

			match := false
			switch rule.stride {
			case 0:
				match = true
			case 1:
				match = idxInSec == 0
			default:
				match = idxInSec%rule.stride == rule.offset
			}
			if !match {
				continue
			}

			code := tok.Int32()
			if code <= 0 {
				continue
			}
			if target, regKey, ok := resolveCode(code, rule.registries); ok {
				addEdge(target, formatVia(), regKey, "code", code)
			} else if rule.recordMiss {
				u := UnresolvedRef{
					Via:      formatVia(),
					Code:     code,
					Registry: strings.Join(rule.registries, ","),
					Note:     "unregistered code (may be engine built-in or missing)",
				}
				if _, dup := seenMiss[u]; !dup {
					seenMiss[u] = struct{}{}
					unres = append(unres, u)
				}
			}
		}
	}

	return edges, unres
}

func isTrackedScriptAssetExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".apd", ".obj", ".act", ".atk", ".ani", ".equ", ".stk", ".skl", ".mob", ".npc", ".map", ".dgn", ".cre", ".ptl", ".lay", ".als", ".shp", ".etc", ".qst", ".chr", ".nut":
		return true
	}
	return false
}
