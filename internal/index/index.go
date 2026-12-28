package index

import (
	"path"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
)

type Registry struct {
	Key     string           `json:"key"`
	LstPath string           `json:"lst_path"`
	Entries []pvf.LstEntry   `json:"-"`
	ByCode  map[int32]string `json:"-"`
	Count   int              `json:"count"`
}

type Index struct {
	provider     FileProvider
	registries   map[string]*Registry
	items        []domain.ItemSummary
	byPath       map[string]*domain.ItemSummary
	byCode       map[int32][]*domain.ItemSummary
	byCategory   map[domain.Category][]*domain.ItemSummary
	allPaths     []string
	folded       map[*domain.ItemSummary]foldedText
	refGraphOnce sync.Once
	refGraph     *RefGraph
}

type foldedText struct {
	name, name2, equipType, path string
}

type BuildOptions struct {
	SkipMetadata bool

	Categories []domain.Category
}

func Build(provider FileProvider, opts BuildOptions) (*Index, error) {
	entries := provider.Entries()
	allPaths := make([]string, 0, len(entries))
	entrySet := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		allPaths = append(allPaths, e.Path)
		entrySet[e.Path] = struct{}{}
	}
	sort.Strings(allPaths)

	idx := &Index{
		provider:   provider,
		registries: make(map[string]*Registry),
		byPath:     make(map[string]*domain.ItemSummary),
		byCode:     make(map[int32][]*domain.ItemSummary),
		byCategory: make(map[domain.Category][]*domain.ItemSummary),
		allPaths:   allPaths,
	}

	lstFiles := discoverRegistries(allPaths, provider)
	catFilter := make(map[domain.Category]struct{}, len(opts.Categories))
	for _, c := range opts.Categories {
		catFilter[c] = struct{}{}
	}

	st := provider.StringTable()
	sv := provider.StringView()
	enc := provider.Encoding()

	var rawItems []domain.ItemSummary
	for _, rf := range lstFiles {
		data, err := provider.ReadFile(rf.lstPath)
		if err != nil || len(data) == 0 {
			continue
		}
		parsed, err := pvf.ParseLst(data, rf.lstPath, st, enc)
		if err != nil {
			continue
		}
		reg := &Registry{
			Key:     rf.key,
			LstPath: rf.lstPath,
			Entries: parsed,
			ByCode:  make(map[int32]string, len(parsed)),
			Count:   len(parsed),
		}
		idx.registries[rf.key] = reg
		cat := domain.CategoryFromPath(rf.lstPath, rf.key)
		for _, le := range parsed {
			reg.ByCode[le.Code] = le.FullPath
			rawItems = append(rawItems, domain.ItemSummary{
				Code:     le.Code,
				Registry: rf.key,
				Category: cat,
				Path:     le.FullPath,
			})
		}
	}

	for _, p := range allPaths {
		if strings.HasSuffix(p, ".shp") {
			rawItems = append(rawItems, domain.ItemSummary{
				Code:     0,
				Registry: "shop",
				Category: domain.CategoryShop,
				Path:     p,
				Name:     path.Base(p),
			})
		}
	}

	if !opts.SkipMetadata && len(rawItems) > 0 {
		workers := runtime.NumCPU()
		if workers < 2 {
			workers = 2
		}
		jobs := make(chan int, 256)
		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					it := &rawItems[i]
					if len(catFilter) > 0 {
						if _, want := catFilter[it.Category]; !want {
							continue
						}
					}
					if _, exists := entrySet[it.Path]; !exists {
						continue
					}
					raw, err := provider.ReadFile(it.Path)
					if err != nil || len(raw) == 0 {
						continue
					}
					*it = domain.ExtractSummary(*it, raw, st, sv)
				}
			}()
		}
		for i := range rawItems {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
	}

	idx.items = rawItems
	idx.folded = make(map[*domain.ItemSummary]foldedText, len(idx.items))
	for i := range idx.items {
		it := &idx.items[i]
		idx.folded[it] = foldedText{
			name:      NormalizeZH(it.Name),
			name2:     NormalizeZH(it.Name2),
			equipType: NormalizeZH(it.EquipType),
			path:      NormalizeZH(it.Path),
		}
		if _, exists := idx.byPath[it.Path]; !exists {
			idx.byPath[it.Path] = it
		}
		if it.Code != 0 {
			idx.byCode[it.Code] = append(idx.byCode[it.Code], it)
		}
		idx.byCategory[it.Category] = append(idx.byCategory[it.Category], it)
	}
	return idx, nil
}

type registryCandidate struct {
	key     string
	lstPath string
}

func discoverRegistries(allPaths []string, provider FileProvider) []registryCandidate {
	seen := make(map[string]struct{})
	var out []registryCandidate

	add := func(key, lstPath string) {
		lstPath = pvf.NormalizePath(lstPath)
		if _, dup := seen[lstPath]; dup {
			return
		}
		if !provider.Has(lstPath) {
			return
		}
		seen[lstPath] = struct{}{}
		out = append(out, registryCandidate{key: key, lstPath: lstPath})
	}

	for _, p := range allPaths {
		if !strings.HasSuffix(p, ".lst") {
			continue
		}
		dir := path.Dir(p)
		base := strings.TrimSuffix(path.Base(p), ".lst")
		if dir == base && !strings.Contains(dir, "/") {
			add(dir, p)
		}
	}

	add("quest", "n_quest/quest.lst")
	add("mission", "pvp_mission/mission.lst")
	add("independentdrop", "etc/independentdrop.lst")

	if data, err := provider.ReadFile("skill/skilllist.lst"); err == nil && len(data) > 0 {
		if entries, err := pvf.ParseLst(data, "skill/skilllist.lst", provider.StringTable(), provider.Encoding()); err == nil {
			for _, e := range entries {
				subKey := "skill/" + strings.TrimSuffix(path.Base(e.FullPath), ".lst")
				add(subKey, e.FullPath)
			}
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	return out
}

func (idx *Index) Registries() []*Registry {
	out := make([]*Registry, 0, len(idx.registries))
	for _, r := range idx.registries {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func (idx *Index) Registry(key string) (*Registry, bool) {
	r, ok := idx.registries[strings.ToLower(key)]
	return r, ok
}

func (idx *Index) AllPaths() []string { return idx.allPaths }

func (idx *Index) LookupByPath(p string) (*domain.ItemSummary, bool) {
	it, ok := idx.byPath[pvf.NormalizePath(p)]
	return it, ok
}

func (idx *Index) LookupByCode(code int32, category domain.Category) []domain.ItemSummary {
	matches := idx.byCode[code]
	out := make([]domain.ItemSummary, 0, len(matches))
	for _, it := range matches {
		if category != "" && it.Category != category {
			continue
		}
		out = append(out, *it)
	}
	return out
}

func (idx *Index) CategoryCounts() map[domain.Category]int {
	counts := make(map[domain.Category]int, len(idx.byCategory))
	for c, list := range idx.byCategory {
		counts[c] = len(list)
	}
	return counts
}

type SearchQuery struct {
	Query      string          `json:"query,omitempty"`
	Code       *int32          `json:"code,omitempty"`
	Category   domain.Category `json:"category,omitempty"`
	Registry   string          `json:"registry,omitempty"`
	PathPrefix string          `json:"path_prefix,omitempty"`
	Rarity     *int            `json:"rarity,omitempty"`
	MinLevel   *int            `json:"min_level,omitempty"`
	MaxLevel   *int            `json:"max_level,omitempty"`
	EquipType  string          `json:"equip_type,omitempty"`
	Tag        string          `json:"tag,omitempty"`
	TagValue   string          `json:"tag_value,omitempty"`
	Offset     int             `json:"offset,omitempty"`
	Limit      int             `json:"limit,omitempty"`
}

type SearchResult struct {
	Total int                  `json:"total"`
	Items []domain.ItemSummary `json:"items"`
}

func (idx *Index) candidates(q SearchQuery) []*domain.ItemSummary {
	if q.Code != nil {
		return idx.byCode[*q.Code]
	}
	if q.Category != "" {
		return idx.byCategory[q.Category]
	}
	all := make([]*domain.ItemSummary, len(idx.items))
	for i := range idx.items {
		all[i] = &idx.items[i]
	}
	return all
}

func (idx *Index) matcher(q SearchQuery) func(it *domain.ItemSummary) bool {
	query := strings.TrimSpace(q.Query)
	var queryCode *int32
	if query != "" {
		if n, err := strconv.ParseInt(query, 10, 32); err == nil {
			c := int32(n)
			queryCode = &c
		}
	}
	query = NormalizeZH(query)
	prefix := pvf.NormalizePath(q.PathPrefix)
	regFilter := strings.TrimSpace(q.Registry)
	eqTypeFilter := NormalizeZH(strings.TrimSpace(q.EquipType))
	tagFilter := strings.TrimSpace(q.Tag)
	tagValue := NormalizeZH(strings.TrimSpace(q.TagValue))

	return func(it *domain.ItemSummary) bool {
		if q.Category != "" && it.Category != q.Category {
			return false
		}
		if regFilter != "" && !strings.EqualFold(it.Registry, regFilter) {
			return false
		}
		if prefix != "" && !strings.HasPrefix(it.Path, prefix) {
			return false
		}
		if q.Rarity != nil && it.Rarity != *q.Rarity {
			return false
		}
		if q.MinLevel != nil && it.MinLevel < *q.MinLevel {
			return false
		}
		if q.MaxLevel != nil && it.MinLevel > *q.MaxLevel {
			return false
		}
		if eqTypeFilter != "" || query != "" {
			text := idx.folded[it]
			if eqTypeFilter != "" && !strings.Contains(text.equipType, eqTypeFilter) {
				return false
			}
			if query != "" && !(queryCode != nil && it.Code == *queryCode) &&
				!strings.Contains(text.name, query) && !strings.Contains(text.name2, query) &&
				!strings.Contains(text.equipType, query) && !strings.Contains(text.path, query) {
				return false
			}
		}
		return tagFilter == "" || idx.matchesSectionTag(it.Path, tagFilter, tagValue)
	}
}

func (idx *Index) Search(q SearchQuery) SearchResult {
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}

	match := idx.matcher(q)
	var matched []domain.ItemSummary
	for _, it := range idx.candidates(q) {
		if match(it) {
			matched = append(matched, *it)
		}
	}

	total := len(matched)
	if q.Offset >= total {
		return SearchResult{Total: total, Items: nil}
	}
	end := min(total, q.Offset+limit)
	return SearchResult{
		Total: total,
		Items: matched[q.Offset:end],
	}
}

func (idx *Index) FindItemPosition(q SearchQuery, targetPath string) (int, bool) {
	norm := pvf.NormalizePath(targetPath)
	if norm == "" {
		return -1, false
	}
	match := idx.matcher(q)
	pos := 0
	for _, it := range idx.candidates(q) {
		if !match(it) {
			continue
		}
		if it.Path == norm {
			return pos, true
		}
		pos++
	}
	return -1, false
}

func (idx *Index) matchesSectionTag(filePath, tag, foldedValue string) bool {
	raw, err := idx.provider.ReadFile(filePath)
	if err != nil || !pvf.IsBinaryScript(raw) {
		return false
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return false
	}
	st := idx.provider.StringTable()
	sv := idx.provider.StringView()
	secs := pvf.ParseSections(tokens, st)
	for _, sec := range secs {
		if !strings.EqualFold(sec.Name, tag) {
			continue
		}
		if foldedValue == "" {
			return true
		}
		decompiled := NormalizeZH(pvf.DecompileTokens(sec.Values, st, sv))
		if strings.Contains(decompiled, foldedValue) {
			return true
		}
	}
	return false
}

func (idx *Index) SearchPaths(prefix, query string, offset, limit int) (int, []string) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	normPrefix := pvf.NormalizePath(prefix)
	folded := NormalizeZH(strings.TrimSpace(query))

	var matched []string
	for _, p := range idx.allPaths {
		if normPrefix != "" && !strings.HasPrefix(p, normPrefix) {
			continue
		}
		if folded != "" && !strings.Contains(NormalizeZH(p), folded) {
			continue
		}
		matched = append(matched, p)
	}
	total := len(matched)
	if offset >= total {
		return total, nil
	}
	return total, matched[offset:min(total, offset+limit)]
}
