package index

import (
	"fmt"
	"path"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
)

type ReferenceHit struct {
	SourcePath     string          `json:"source_path"`
	SourceName     string          `json:"source_name,omitempty"`
	SourceCategory domain.Category `json:"source_category"`
	Section        string          `json:"section,omitempty"`
	MatchKind      string          `json:"match_kind"`
	Snippet        string          `json:"snippet,omitempty"`
}

type RefSearchOptions struct {
	PathPrefix string
	Limit      int
	IncludeLst bool
}

func (idx *Index) FindReferences(target string, opts RefSearchOptions) []ReferenceHit {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 200
	}

	normTarget := pvf.NormalizePath(target)
	prefix := pvf.NormalizePath(opts.PathPrefix)

	if idx.provider.Has(normTarget) {
		edges := idx.RefGraph().Incoming(normTarget)
		hits := make([]ReferenceHit, 0, min(len(edges), limit))
		seen := make(map[string]struct{}, len(edges))
		for _, e := range edges {
			if prefix != "" && !strings.HasPrefix(e.SourcePath, prefix) {
				continue
			}
			if !opts.IncludeLst && strings.HasSuffix(e.SourcePath, ".lst") {
				continue
			}
			if _, dup := seen[e.SourcePath]; dup {
				continue
			}
			seen[e.SourcePath] = struct{}{}
			snippet := e.Via
			if e.Code != 0 {
				snippet = fmt.Sprintf("%s %d", e.Via, e.Code)
			}
			hits = append(hits, ReferenceHit{
				SourcePath:     e.SourcePath,
				SourceName:     e.SourceName,
				SourceCategory: e.SourceCategory,
				Section:        e.Via,
				MatchKind:      e.Kind,
				Snippet:        snippet,
			})
			if len(hits) >= limit {
				break
			}
		}
		if opts.IncludeLst {
			if it, ok := idx.byPath[normTarget]; ok {
				if reg, ok := idx.registries[it.Registry]; ok && (prefix == "" || strings.HasPrefix(reg.LstPath, prefix)) {
					hits = append(hits, ReferenceHit{
						SourcePath:     reg.LstPath,
						SourceCategory: domain.CategoryOther,
						MatchKind:      "lst",
						Snippet:        fmt.Sprintf("%d -> %s", it.Code, normTarget),
					})
				}
			}
		}
		return hits
	}

	var targetCode *int32
	if n, err := strconv.ParseInt(target, 10, 32); err == nil {
		c := int32(n)
		targetCode = &c
	}

	if targetCode != nil {
		if items := idx.byCode[*targetCode]; len(items) > 0 {
			g := idx.RefGraph()
			var hits []ReferenceHit
			seen := make(map[string]struct{})
			for _, it := range items {
				for _, e := range g.Incoming(it.Path) {
					if prefix != "" && !strings.HasPrefix(e.SourcePath, prefix) {
						continue
					}
					if _, dup := seen[e.SourcePath]; dup {
						continue
					}
					seen[e.SourcePath] = struct{}{}
					snippet := e.Via
					if e.Code != 0 {
						snippet = fmt.Sprintf("%s %d (%s)", e.Via, e.Code, it.Path)
					}
					hits = append(hits, ReferenceHit{
						SourcePath:     e.SourcePath,
						SourceName:     e.SourceName,
						SourceCategory: e.SourceCategory,
						Section:        e.Via,
						MatchKind:      e.Kind,
						Snippet:        snippet,
					})
					if len(hits) >= limit {
						return hits
					}
				}
				if opts.IncludeLst && len(hits) < limit {
					if reg, ok := idx.registries[it.Registry]; ok && (prefix == "" || strings.HasPrefix(reg.LstPath, prefix)) {
						if _, dup := seen[reg.LstPath]; !dup {
							seen[reg.LstPath] = struct{}{}
							hits = append(hits, ReferenceHit{
								SourcePath:     reg.LstPath,
								SourceCategory: domain.CategoryOther,
								MatchKind:      "lst",
								Snippet:        fmt.Sprintf("%d -> %s", it.Code, it.Path),
							})
							if len(hits) >= limit {
								return hits
							}
						}
					}
				}
			}

			for _, p := range idx.allPaths {
				if len(hits) >= limit {
					break
				}
				if prefix != "" && !strings.HasPrefix(p, prefix) {
					continue
				}
				if !strings.HasSuffix(p, ".nut") && !strings.HasSuffix(p, ".txt") && !strings.HasSuffix(p, ".str") {
					continue
				}
				if _, dup := seen[p]; dup {
					continue
				}
				raw, err := idx.provider.ReadFile(p)
				if err != nil || len(raw) == 0 || pvf.IsBinaryScript(raw) {
					continue
				}
				txt := idx.decodeText(raw)
				if pos := strings.Index(strings.ToLower(txt), strings.ToLower(target)); pos >= 0 {
					start := max(0, pos-40)
					end := min(len(txt), pos+len(target)+60)
					snippet := strings.TrimSpace(strings.ReplaceAll(txt[start:end], "\r\n", " "))
					seen[p] = struct{}{}
					hits = append(hits, idx.makeRefHit(p, "", "text", snippet))
				}
			}
			if len(hits) > 0 {
				sort.Slice(hits, func(i, j int) bool { return hits[i].SourcePath < hits[j].SourcePath })
				return hits
			}
		}
	}

	targetLower := strings.ToLower(target)

	if targetCode == nil {
		if it, ok := idx.byPath[normTarget]; ok && it.Code != 0 {
			c := it.Code
			targetCode = &c
		}
	}

	st := idx.provider.StringTable()
	sv := idx.provider.StringView()
	matchingStrIDs := make(map[uint32]string)
	if targetCode == nil || strings.ContainsAny(target, "/.\\") {
		stCount := st.Count()
		for i := 0; i < stCount; i++ {
			s, ok := st.Get(i)
			if !ok || s == "" {
				continue
			}
			sl := strings.ToLower(strings.ReplaceAll(s, "\\", "/"))
			if sl == normTarget || strings.Contains(sl, targetLower) {
				matchingStrIDs[uint32(i)] = s
			}
		}
	} else {

		for _, it := range idx.byCode[*targetCode] {
			base := path.Base(it.Path)
			stCount := st.Count()
			for i := 0; i < stCount; i++ {
				s, ok := st.Get(i)
				if !ok {
					continue
				}
				sl := strings.ToLower(strings.ReplaceAll(s, "\\", "/"))
				if strings.HasSuffix(sl, base) && (sl == it.Path || strings.HasSuffix(it.Path, sl)) {
					matchingStrIDs[uint32(i)] = s
				}
			}
		}
	}

	prefix = pvf.NormalizePath(opts.PathPrefix)
	candidates := make([]string, 0, len(idx.allPaths))
	for _, p := range idx.allPaths {
		if p == "stringtable.bin" || p == "n_string.lst" {
			continue
		}
		if prefix != "" && !strings.HasPrefix(p, prefix) {
			continue
		}
		if !opts.IncludeLst && strings.HasSuffix(p, ".lst") {
			continue
		}
		if p == normTarget {
			continue
		}
		candidates = append(candidates, p)
	}

	sort.Slice(candidates, func(i, j int) bool {
		pi, pj := refScanPriority(candidates[i]), refScanPriority(candidates[j])
		if pi != pj {
			return pi < pj
		}
		return candidates[i] < candidates[j]
	})

	workers := runtime.NumCPU()
	if workers < 2 {
		workers = 2
	}

	var (
		mu   sync.Mutex
		hits []ReferenceHit
		done = make(chan struct{})
		once sync.Once
	)
	jobs := make(chan string, 256)
	var wg sync.WaitGroup

	addHit := func(h ReferenceHit) bool {
		mu.Lock()
		defer mu.Unlock()
		if len(hits) >= limit {
			once.Do(func() { close(done) })
			return false
		}
		hits = append(hits, h)
		if len(hits) >= limit {
			once.Do(func() { close(done) })
		}
		return true
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				select {
				case <-done:
					return
				default:
				}
				raw, err := idx.provider.ReadFile(p)
				if err != nil || len(raw) == 0 {
					continue
				}
				if pvf.IsBinaryScript(raw) {
					tokens, err := pvf.DecodeTokens(raw)
					if err != nil {
						continue
					}
					currentSec := ""
					for ti, tok := range tokens {
						if tok.Type == pvf.TokenSection {
							if name, ok := st.Get(int(tok.Value)); ok {
								currentSec = name
							}
							continue
						}
						if targetCode != nil && tok.Type == pvf.TokenInt && tok.Int32() == *targetCode {

							if isLikelySelfOrMetaSection(currentSec) && *targetCode < 1000 {
								continue
							}
							snippet := tokenContextSnippet(tokens, ti, st, sv)
							if !addHit(idx.makeRefHit(p, currentSec, "code", snippet)) {
								return
							}
							break
						}
						if (tok.Type == pvf.TokenString || tok.Type == pvf.TokenStringLink) && len(matchingStrIDs) > 0 {
							if matchedStr, ok := matchingStrIDs[tok.Value]; ok {
								if !addHit(idx.makeRefHit(p, currentSec, "string", matchedStr)) {
									return
								}
								break
							}
						}
					}
				} else if strings.HasSuffix(p, ".nut") || strings.HasSuffix(p, ".txt") || strings.HasSuffix(p, ".str") {
					txt := idx.decodeText(raw)
					low := strings.ToLower(txt)
					if pos := strings.Index(low, targetLower); pos >= 0 {
						start := max(0, pos-40)
						end := min(len(txt), pos+len(target)+60)
						snippet := strings.TrimSpace(strings.ReplaceAll(txt[start:end], "\r\n", " "))
						if !addHit(idx.makeRefHit(p, "", "text", snippet)) {
							return
						}
					}
				}
			}
		}()
	}

	for _, p := range candidates {
		select {
		case <-done:
			break
		case jobs <- p:
		}
	}
	close(jobs)
	wg.Wait()

	sort.Slice(hits, func(i, j int) bool {
		return hits[i].SourcePath < hits[j].SourcePath
	})
	return hits
}

func (idx *Index) makeRefHit(sourcePath, section, kind, snippet string) ReferenceHit {
	cat := domain.CategoryFromPath(sourcePath, "")
	name := ""
	if it, ok := idx.byPath[sourcePath]; ok {
		cat = it.Category
		name = it.Name
	}
	return ReferenceHit{
		SourcePath:     sourcePath,
		SourceName:     name,
		SourceCategory: cat,
		Section:        section,
		MatchKind:      kind,
		Snippet:        snippet,
	}
}

func refScanPriority(p string) int {
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".shp", ".etc", ".qst", ".stk", ".dgn", ".mob", ".npc", ".equ", ".skl", ".nut":
		return 0
	case ".map", ".obj", ".cre", ".lst":
		return 1
	case ".ani", ".als", ".act", ".atk", ".lay", ".ptl":
		return 3
	default:
		return 2
	}
}

func isLikelySelfOrMetaSection(sec string) bool {
	switch strings.ToLower(sec) {
	case "[grade]", "[rarity]", "[minimum level]", "[level]", "[price]", "[repair price]", "[value]",
		"[weight]", "[durability]", "[sub type]", "[cool time]", "[physical attack]", "[magical attack]",
		"[physical defense]", "[magical defense]", "[hp max]", "[mp max]":
		return true
	}
	return false
}

func tokenContextSnippet(tokens []pvf.Token, center int, st *pvf.StringTable, sv *pvf.StringView) string {
	start := max(0, center-2)
	end := min(len(tokens), center+4)
	var parts []string
	for i := start; i < end; i++ {
		tok := tokens[i]
		switch tok.Type {
		case pvf.TokenInt, pvf.TokenIntEx:
			parts = append(parts, strconv.FormatInt(int64(tok.Int32()), 10))
		case pvf.TokenFloat:
			parts = append(parts, pvf.FormatFloat(tok.Float32()))
		case pvf.TokenSection, pvf.TokenString:
			if s, ok := st.Get(int(tok.Value)); ok {
				parts = append(parts, s)
			}
		case pvf.TokenStringLinkIndex:
			if i+1 < len(tokens) && tokens[i+1].Type == pvf.TokenStringLink {
				k, _ := st.Get(int(tokens[i+1].Value))
				if v, ok := sv.Lookup(int(tok.Int32()), k); ok {
					parts = append(parts, v)
				} else {
					parts = append(parts, k)
				}
				i++
			}
		}
	}
	return strings.Join(parts, " ")
}

type DependencyGraph struct {
	RootPath      string   `json:"root_path"`
	PVFFiles      []string `json:"pvf_files"`
	ClientImages  []string `json:"client_images"`
	ClientSounds  []string `json:"client_sounds"`
	MissingFiles  []string `json:"missing_files,omitempty"`
	RegistryNotes []string `json:"registry_notes,omitempty"`
}

type DependencyOptions struct {
	MaxDepth       int
	FollowCodeRefs bool
}

func (idx *Index) ExtractDependencies(rootPath string, maxDepth int) DependencyGraph {
	return idx.ExtractDependenciesMulti([]string{rootPath}, DependencyOptions{MaxDepth: maxDepth})
}

func (idx *Index) ExtractDependenciesMulti(rootPaths []string, opts DependencyOptions) DependencyGraph {
	maxDepth := opts.MaxDepth
	if maxDepth <= 0 {
		maxDepth = 4
	}
	var root string
	if len(rootPaths) > 0 {
		root = pvf.NormalizePath(rootPaths[0])
	}
	g := DependencyGraph{RootPath: root}

	visited := make(map[string]bool)
	pvfSet := make(map[string]struct{})
	imgSet := make(map[string]struct{})
	sndSet := make(map[string]struct{})
	missingSet := make(map[string]struct{})

	type queueItem struct {
		path  string
		depth int
	}
	queue := make([]queueItem, 0, len(rootPaths))
	for _, rp := range rootPaths {
		norm := pvf.NormalizePath(rp)
		if norm != "" {
			queue = append(queue, queueItem{path: norm, depth: 0})
		}
	}
	st := idx.provider.StringTable()

	resolveCode := func(code int32, regs []string) (string, bool) {
		if code <= 0 {
			return "", false
		}
		for _, k := range regs {
			if reg, ok := idx.registries[k]; ok {
				if p, found := reg.ByCode[code]; found {
					return p, true
				}
			}
		}
		return "", false
	}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if visited[cur.path] {
			continue
		}
		visited[cur.path] = true

		if !idx.provider.Has(cur.path) {
			missingSet[cur.path] = struct{}{}
			continue
		}
		pvfSet[cur.path] = struct{}{}
		if it, ok := idx.byPath[cur.path]; ok && it.Code != 0 {
			g.RegistryNotes = append(g.RegistryNotes, fmt.Sprintf("%s: %d -> %s", it.Registry, it.Code, it.Path))
		}
		if cur.depth >= maxDepth {
			continue
		}

		raw, err := idx.provider.ReadFile(cur.path)
		if err != nil || !pvf.IsBinaryScript(raw) {
			continue
		}
		tokens, err := pvf.DecodeTokens(raw)
		if err != nil {
			continue
		}
		dir := path.Dir(cur.path)
		var secStack []string
		currentLower := ""
		secIntIdx := 0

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
						currentLower = strings.ToLower(secStack[len(secStack)-1])
					} else {
						currentLower = ""
					}
				} else {
					secStack = append(secStack, name)
					if len(secStack) > 16 {
						secStack = secStack[len(secStack)-16:]
					}
					currentLower = strings.ToLower(name)
				}
				secIntIdx = 0
				continue
			}

			if tok.Type == pvf.TokenString {
				s, ok := st.Get(int(tok.Value))
				if !ok || s == "" {
					continue
				}
				norm := pvf.NormalizePath(s)
				ext := strings.ToLower(path.Ext(norm))
				switch ext {
				case ".img", ".npk", ".dds", ".png", ".tga":
					imgSet[norm] = struct{}{}
				case ".ogg", ".wav", ".mp3":
					sndSet[norm] = struct{}{}
				case ".ani", ".atk", ".act", ".obj", ".apd", ".equ", ".stk", ".skl", ".mob", ".npc", ".nut", ".als", ".lay", ".ptl", ".chr", ".etc", ".shp", ".map", ".dgn", ".aic", ".ai", ".key", ".cre":
					resolved := resolveRelativeOrRoot(idx.provider, dir, norm)
					if !visited[resolved] {
						queue = append(queue, queueItem{path: resolved, depth: cur.depth + 1})
					}
				}
				continue
			}

			if opts.FollowCodeRefs && (tok.Type == pvf.TokenInt || tok.Type == pvf.TokenIntEx) {
				rule, hasRule := MatchCodeRefRule(currentLower, cur.path)
				if !hasRule {
					continue
				}
				idxInSec := secIntIdx
				secIntIdx++
				if !CodeRefMatches(rule, idxInSec) {
					continue
				}
				if target, ok := resolveCode(tok.Int32(), rule.Registries); ok && !visited[target] {
					queue = append(queue, queueItem{path: target, depth: cur.depth + 1})
				}
			}
		}
	}

	g.PVFFiles = sortedKeys(pvfSet)
	g.ClientImages = sortedKeys(imgSet)
	g.ClientSounds = sortedKeys(sndSet)
	g.MissingFiles = sortedKeys(missingSet)
	sort.Strings(g.RegistryNotes)
	return g
}

var extSubdirs = map[string][]string{
	".ai":  {"ai", "aai"},
	".key": {"key"},
	".ani": {"animation"},
	".act": {"action"},
	".atk": {"attackinfo"},
	".ptl": {"particle"},
}

func resolveRelativeOrRoot(p FileProvider, dir, candidate string) string {
	if p.Has(candidate) {
		return candidate
	}
	if dir != "" && dir != "." {
		joined := pvf.NormalizePath(dir + "/" + candidate)
		if p.Has(joined) {
			return joined
		}
		if subdirs := extSubdirs[strings.ToLower(path.Ext(candidate))]; len(subdirs) > 0 && !strings.Contains(candidate, "/") {
			for _, sub := range subdirs {
				subJoined := pvf.NormalizePath(dir + "/" + sub + "/" + candidate)
				if p.Has(subJoined) {
					return subJoined
				}
			}
		}
	}

	if slash := strings.IndexByte(dir, '/'); slash > 0 {
		topJoined := pvf.NormalizePath(dir[:slash] + "/" + candidate)
		if p.Has(topJoined) {
			return topJoined
		}
	}
	return candidate
}

func sortedKeys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (idx *Index) decodeText(raw []byte) string {
	enc, _ := pvf.DetectTextEncoding(raw, idx.provider.Encoding())
	txt, _ := pvf.DecodeText(raw, enc)
	return txt
}
