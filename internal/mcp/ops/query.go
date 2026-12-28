package ops

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/kb"
	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

type ListRequest struct {
	Prefix string `json:"prefix,omitempty" doc:"Only paths starting with this, e.g. equipment/character/swordman/"`
	Query  string `json:"query,omitempty" doc:"Only paths containing this text, e.g. .shp"`
	Limit  int    `json:"limit,omitempty" doc:"Maximum number of paths (default 100)."`
	Offset int    `json:"offset,omitempty" doc:"Number of matches to skip."`
}

type ListResult struct {
	Total  int      `json:"total"`
	Offset int      `json:"offset"`
	Paths  []string `json:"paths"`
}

func (s *Session) List(req ListRequest) (*ListResult, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	prefix, query := pvf.NormalizePath(req.Prefix), strings.ToLower(strings.TrimSpace(req.Query))
	var all []string
	for _, e := range ws.Entries() {
		if strings.HasPrefix(e.Path, prefix) && strings.Contains(e.Path, query) {
			all = append(all, e.Path)
		}
	}
	slices.Sort(all)
	if req.Limit <= 0 {
		req.Limit = 100
	}
	start := min(max(req.Offset, 0), len(all))
	return &ListResult{Total: len(all), Offset: start, Paths: append([]string{}, all[start:min(len(all), start+req.Limit)]...)}, nil
}

type ReadRequest struct {
	Path      string `json:"path" req:"true" doc:"Virtual path of the file."`
	Source    string `json:"source,omitempty" enum:"primary,ref" doc:"Which PVF to read from: primary (default, includes staged edits) or ref (read-only reference PVF)."`
	View      string `json:"view,omitempty" enum:"text,outline,structured" doc:"text (default): decompiled script/plain text; outline: compact top-level section list; structured: named JSON fields for shops/drops/quests/gift boxes/skills."`
	StartLine int    `json:"start_line,omitempty" doc:"First line to return when view=text, counted from 1."`
	MaxLines  int    `json:"max_lines,omitempty" doc:"Maximum number of lines when view=text (default 2000)."`
	Kind      string `json:"kind,omitempty" enum:"gift_box,shop,cerashop,independent_drop,drop_list,world_drop,monster_drop,hellparty,quest,dungeon,town,map,skill" doc:"Optional parser kind when view=structured (auto-detected if omitted)."`
	Select    string `json:"select,omitempty" doc:"Dot path into structured data when view=structured, e.g. entries.12."`
	Offset    int    `json:"offset,omitempty" doc:"Elements to skip in structured lists when view=structured."`
	Limit     int    `json:"limit,omitempty" doc:"Maximum elements per list when view=structured (default 50)."`
}

type ReadResult struct {
	Path       string `json:"path"`
	Source     string `json:"source,omitempty"`
	View       string `json:"view,omitempty"`
	IsScript   bool   `json:"is_script"`
	TotalLines int    `json:"total_lines,omitempty"`
	StartLine  int    `json:"start_line,omitempty"`
	Partial    bool   `json:"partial,omitempty"`

	BinaryANI  bool                       `json:"binary_ani,omitempty"`
	Note       string                     `json:"note,omitempty"`
	Text       string                     `json:"text,omitempty"`
	Outline    []workspace.SectionSummary `json:"outline,omitempty"`
	Structured *StructuredResult          `json:"structured,omitempty"`
	Signals    *ReadSignals               `json:"signals,omitempty"`
}

func newReadResult(p, text string, isScript bool, req ReadRequest) *ReadResult {
	lines := strings.SplitAfter(text, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	from := min(max(req.StartLine-1, 0), len(lines))
	to := len(lines)
	if req.MaxLines > 0 {
		to = min(to, from+req.MaxLines)
	}
	return &ReadResult{
		Path: pvf.NormalizePath(p), IsScript: isScript, TotalLines: len(lines), StartLine: from + 1,
		Partial: from > 0 || to < len(lines), Text: strings.Join(lines[from:to], ""),
	}
}

func (s *Session) Read(req ReadRequest) (*ReadResult, error) {
	src := strings.ToLower(strings.TrimSpace(req.Source))
	if src == "ref" {
		return s.RefRead(req)
	}
	if src != "" && src != "primary" {
		return nil, fmt.Errorf("unknown source %q (expected primary or ref)", req.Source)
	}

	view := strings.ToLower(strings.TrimSpace(req.View))
	if view == "structured" {
		ws, err := s.Workspace()
		if err != nil {
			return nil, err
		}
		sr, err := s.Structured(StructuredRequest{
			Path: req.Path, Kind: req.Kind, Select: req.Select, Offset: req.Offset, Limit: req.Limit,
		})
		if err != nil {
			return nil, err
		}
		norm := pvf.NormalizePath(req.Path)
		raw, _ := ws.ReadFile(norm)
		return &ReadResult{
			Path: norm, View: "structured", IsScript: pvf.IsBinaryScript(raw),
			Structured: sr, Signals: buildReadSignals(ws, norm, raw),
		}, nil
	}

	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	norm := pvf.NormalizePath(req.Path)
	if !ws.Has(norm) {
		return nil, notFound(norm, "PVF")
	}
	raw, err := ws.ReadFile(norm)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", norm, err)
	}
	if view == "outline" {
		if !pvf.IsBinaryScript(raw) {
			return nil, fmt.Errorf("%q is not a binary script; use view=\"text\"", norm)
		}
		outline, _ := workspace.InspectScriptSections(raw, ws.StringTable(), ws.StringView())
		return &ReadResult{
			Path: norm, View: "outline", IsScript: true,
			Outline: outline, Signals: buildReadSignals(ws, norm, raw),
		}, nil
	}
	if view != "" && view != "text" {
		return nil, fmt.Errorf("unknown view %q (expected text, outline or structured)", req.View)
	}
	if res, err := readBinaryANI(raw, ws.Encoding(), req); res != nil || err != nil {
		return res, err
	}
	text, isScript, err := ws.ReadText(norm)
	if err != nil {
		return nil, err
	}
	res := newReadResult(norm, text, isScript, req)
	res.Signals = buildReadSignals(ws, norm, raw)
	return res, nil
}

type ItemRequest struct {
	Item     ItemRef `json:"item" req:"true" doc:"Virtual path or numeric code, e.g. equipment/weapon/sword.equ or 10018."`
	Registry string  `json:"registry,omitempty" doc:"Registry the code belongs to (equipment, stackable, quest, monster, ...), if the code alone is ambiguous."`
}

type ItemResult struct {
	domain.ItemDetail
	RarityName string `json:"rarity_name,omitempty"`

	OtherMatches []domain.ItemSummary `json:"other_matches,omitempty"`
}

func (s *Session) Item(req ItemRequest) (*ItemResult, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	r, err := primary(ws).resolve(req.Item, req.Registry, "")
	if err != nil {
		return nil, err
	}
	raw, err := ws.ReadFile(r.path)
	if err != nil {
		return nil, err
	}
	if !pvf.IsBinaryScript(raw) {
		return nil, fmt.Errorf("%q is not a binary script and has no item fields; read it as text instead", r.path)
	}
	detail, err := s.svc.GetItemDetail(r.path)
	if err != nil {
		return nil, err
	}
	res := &ItemResult{ItemDetail: detail, OtherMatches: r.others}
	if c := detail.Summary.Category; c == domain.CategoryEquipment || c == domain.CategoryStackable {
		res.RarityName = domain.RarityMeta(detail.Summary.Rarity).Name
	}
	return res, nil
}

type SearchRequest struct {
	Source     string `json:"source,omitempty" enum:"primary,ref" doc:"Which PVF to search: primary (default, includes staged edits) or ref (reference PVF)."`
	Query      string `json:"query,omitempty" doc:"Text contained in the name, name2 or path, or an exact numeric code. Names use the script of the PVF (often Traditional Chinese)."`
	Code       *int32 `json:"code,omitempty" doc:"Exact numeric code."`
	Category   string `json:"category,omitempty" enum:"equipment,stackable,skill,monster,npc,shop,quest,dungeon,map,creature,passiveobject,script,other" doc:"Business category."`
	Registry   string `json:"registry,omitempty" doc:"Exact registry key as listed by pvf_info, e.g. equipment or skill/swordmanskill."`
	PathPrefix string `json:"path_prefix,omitempty" doc:"Virtual path prefix, e.g. equipment/character/common/jacket/"`
	Rarity     *int   `json:"rarity,omitempty" doc:"Rarity code: 0 普通, 1 高级, 2 稀有, 3 神器, 4 史诗, 5 勇者, 6 传说, 7 神话."`
	MinLevel   *int   `json:"min_level,omitempty" doc:"Lowest required level."`
	MaxLevel   *int   `json:"max_level,omitempty" doc:"Highest required level."`
	EquipType  string `json:"equip_type,omitempty" doc:"Part of the equipment type tag, e.g. coat, ring, weapon."`
	Tag        string `json:"tag,omitempty" doc:"Only scripts containing this top-level section, e.g. [skill levelup]. Combine with other filters: every candidate is read."`
	TagValue   string `json:"tag_value,omitempty" doc:"Text the tag section must contain."`
	Offset     int    `json:"offset,omitempty" doc:"Number of matches to skip."`
	Limit      int    `json:"limit,omitempty" doc:"Maximum number of results (default 50, at most 500)."`
}

func (r SearchRequest) query() (index.SearchQuery, error) {
	cat, err := checkCategory(r.Category)
	if err != nil {
		return index.SearchQuery{}, err
	}
	if tag := strings.TrimSpace(r.Tag); tag != "" && !strings.HasPrefix(tag, "[") {
		r.Tag = "[" + tag + "]"
	}
	if r.TagValue != "" && strings.TrimSpace(r.Tag) == "" {
		return index.SearchQuery{}, errors.New("tag_value requires tag")
	}
	return index.SearchQuery{
		Query: r.Query, Code: r.Code, Category: cat, Registry: r.Registry, PathPrefix: r.PathPrefix,
		Rarity: r.Rarity, MinLevel: r.MinLevel, MaxLevel: r.MaxLevel, EquipType: r.EquipType,
		Tag: r.Tag, TagValue: r.TagValue, Offset: max(r.Offset, 0), Limit: max(r.Limit, 0),
	}, nil
}

func (s *Session) Search(req SearchRequest) (*index.SearchResult, error) {
	if strings.EqualFold(strings.TrimSpace(req.Source), "ref") {
		return s.RefSearch(req)
	}
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	return search(ws.Index, req)
}

func search(open func() (*index.Index, error), req SearchRequest) (*index.SearchResult, error) {
	q, err := req.query()
	if err != nil {
		return nil, err
	}
	idx, err := open()
	if err != nil {
		return nil, err
	}
	res := idx.Search(q)
	if res.Items == nil {
		res.Items = []domain.ItemSummary{}
	}
	return &res, nil
}

type LookupRequest struct {
	Code     int32  `json:"code" req:"true" doc:"Numeric code."`
	Category string `json:"category,omitempty" enum:"equipment,stackable,skill,monster,npc,shop,quest,dungeon,map,creature,passiveobject,script,other" doc:"Only this category."`
}

func (s *Session) Lookup(req LookupRequest) (*index.SearchResult, error) {
	cat, err := checkCategory(req.Category)
	if err != nil {
		return nil, err
	}
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	idx, err := ws.Index()
	if err != nil {
		return nil, err
	}
	items := idx.LookupByCode(req.Code, cat)
	return &index.SearchResult{Total: len(items), Items: items}, nil
}

type RefsRequest struct {
	Target     ItemRef `json:"target" req:"true" doc:"Numeric code or virtual path. A registered path also matches its code."`
	PathPrefix string  `json:"path_prefix,omitempty" doc:"Only search files below this prefix, e.g. etc/, n_quest/ or dungeon/."`
	Limit      int     `json:"limit,omitempty" doc:"Maximum number of files (default 200)."`
	IncludeLst bool    `json:"include_lst,omitempty" doc:"Also report .lst registries."`
}

type RefsResult struct {
	Target      string               `json:"target"`
	TargetItems []domain.ItemSummary `json:"target_items,omitempty"`
	Hits        []index.ReferenceHit `json:"hits"`
	Truncated   bool                 `json:"truncated"`
}

func (s *Session) Refs(req RefsRequest) (*RefsResult, error) {
	target := strings.TrimSpace(string(req.Target))
	if target == "" {
		return nil, errors.New("target is required")
	}
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	idx, err := ws.Index()
	if err != nil {
		return nil, err
	}
	res := &RefsResult{Target: target}
	if code, ok := req.Target.code(); ok {
		res.TargetItems = idx.LookupByCode(code, "")
	} else if it, ok := idx.LookupByPath(target); ok {
		res.TargetItems = []domain.ItemSummary{*it}
	}
	if req.Limit <= 0 {
		req.Limit = 200
	}

	res.Hits = idx.FindReferences(target, index.RefSearchOptions{PathPrefix: req.PathPrefix, Limit: req.Limit + 1, IncludeLst: req.IncludeLst})
	if len(res.Hits) > req.Limit {
		res.Hits, res.Truncated = res.Hits[:req.Limit], true
	}
	if res.Hits == nil {
		res.Hits = []index.ReferenceHit{}
	}
	return res, nil
}

type DepsRequest struct {
	Item  ItemRef `json:"item" req:"true" doc:"Virtual path or numeric code of the root file."`
	Depth int     `json:"depth,omitempty" doc:"Maximum recursion depth (default 4)."`
}

func (s *Session) Deps(req DepsRequest) (*index.DependencyGraph, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	r, err := primary(ws).resolve(req.Item, "", "")
	if err != nil {
		return nil, err
	}
	idx, err := ws.Index()
	if err != nil {
		return nil, err
	}
	g := idx.ExtractDependencies(r.path, req.Depth)
	return &g, nil
}

type RefDiffRequest struct {
	PathPrefix string `json:"path_prefix,omitempty" doc:"Only compare files below this prefix. Recommended: a full comparison reads every differing file."`
	Limit      int    `json:"limit,omitempty" doc:"Maximum number of entries (default 200). The counts always cover everything."`
}

func (s *Session) RefDiff(req RefDiffRequest) (*index.ArchiveDiffSummary, error) {
	ws, err := s.refWorkspace()
	if err != nil {
		return nil, err
	}
	sum := index.CompareArchives(ws, ws.Ref(), req.PathPrefix, req.Limit)
	if sum.Entries == nil {
		sum.Entries = []index.ArchiveDiffEntry{}
	}
	return &sum, nil
}

func (s *Session) RefSearch(req SearchRequest) (*index.SearchResult, error) {
	ws, err := s.refWorkspace()
	if err != nil {
		return nil, err
	}
	return search(ws.RefIndex, req)
}

func (s *Session) RefRead(req ReadRequest) (*ReadResult, error) {
	ws, err := s.refWorkspace()
	if err != nil {
		return nil, err
	}
	ref, p := ws.Ref(), pvf.NormalizePath(req.Path)
	if !ref.Has(p) {
		return nil, notFound(p, "reference PVF")
	}
	raw, err := ref.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", p, err)
	}
	if strings.EqualFold(strings.TrimSpace(req.View), "outline") {
		if !pvf.IsBinaryScript(raw) {
			return nil, fmt.Errorf("%q is not a binary script; use view=\"text\"", p)
		}
		outline, _ := workspace.InspectScriptSections(raw, ref.StringTable(), ref.StringView())
		return &ReadResult{Path: p, Source: "ref", View: "outline", IsScript: true, Outline: outline}, nil
	}
	if res, err := readBinaryANI(raw, ref.Encoding(), req); res != nil || err != nil {
		if res != nil {
			res.Source = "ref"
		}
		return res, err
	}
	if !pvf.IsBinaryScript(raw) && slices.Contains(raw[:len(strings.TrimRight(string(raw), "\x00"))], 0) {
		return nil, fmt.Errorf("%q is a binary asset, not text", p)
	}
	text, isScript, err := pvf.DecodeFileText(p, raw, ref.StringTable(), ref.StringView(), ref.Encoding())
	if err != nil {
		return nil, err
	}
	res := newReadResult(p, text, isScript, req)
	res.Source = "ref"
	return res, nil
}

type PortPlanRequest struct {
	Item ItemRef `json:"item" req:"true" doc:"Virtual path or numeric code in the reference PVF."`
}

func (s *Session) PortPlan(req PortPlanRequest) (*index.PortPlan, error) {
	ws, err := s.refWorkspace()
	if err != nil {
		return nil, err
	}
	r, err := reference(ws).resolve(req.Item, "", "")
	if err != nil {
		return nil, err
	}
	idx, err := ws.Index()
	if err != nil {
		return nil, err
	}
	refIdx, err := ws.RefIndex()
	if err != nil {
		return nil, err
	}
	plan, err := index.BuildPortPlan(idx, refIdx, r.path)
	if err != nil {
		return nil, err
	}
	if plan.FilesToCopy == nil {
		plan.FilesToCopy = []string{}
	}
	return &plan, nil
}

type PortRequest struct {
	Item   ItemRef `json:"item" req:"true" doc:"Virtual path or numeric code in the reference PVF."`
	Code   *int32  `json:"code,omitempty" doc:"Code to register it under. Default: its reference code, or the next free one if that is taken."`
	DryRun bool    `json:"dry_run,omitempty" doc:"Return the resulting diffs without staging anything."`
}

func (s *Session) Port(req PortRequest) (res *workspace.PortResult, err error) {
	ws, err := s.refWorkspace()
	if err != nil {
		return nil, err
	}
	r, err := reference(ws).resolve(req.Item, "", "")
	if err != nil {
		return nil, err
	}
	err = s.mutate(func(ws *workspace.Workspace) (err error) {
		res, err = ws.PortFromRef(r.path, req.Code, req.DryRun)
		return err
	})
	return res, err
}

type KBSearchRequest struct {
	Query  string `json:"query" req:"true" doc:"Search text, Chinese or English, e.g. 暴击率 公式."`
	Domain string `json:"domain,omitempty" enum:"study,doc,qa,version,tool,asset,video,all" doc:"Kind of article. Default study (doc and qa)."`
	Topic  string `json:"topic,omitempty" doc:"Text contained in the topic or category."`
	Limit  int    `json:"limit,omitempty" doc:"Maximum number of results (default 10)."`
}

type KBHits struct {
	Hits []kb.SearchHit `json:"hits"`
}

func (s *Session) KBSearch(req KBSearchRequest) (*KBHits, error) {
	if strings.TrimSpace(req.Query) == "" {
		return nil, errors.New("query is required")
	}
	k, err := s.KB()
	if err != nil {
		return nil, err
	}
	hits, err := k.Search(kb.SearchQuery{Query: req.Query, Domain: req.Domain, Topic: req.Topic, Limit: req.Limit})
	if err != nil {
		return nil, err
	}
	return &KBHits{Hits: append([]kb.SearchHit{}, hits...)}, nil
}

type KBShowRequest struct {
	KBID     string `json:"kb_id" req:"true" doc:"Article ID from kb_search or kb_field_help."`
	Offset   int    `json:"offset,omitempty" doc:"Characters of the body to skip."`
	MaxChars int    `json:"max_chars,omitempty" doc:"Maximum number of characters of the body (default 20000)."`
}

type KBRecord struct {
	kb.Record
	BodyChars int  `json:"body_chars"`
	Partial   bool `json:"partial"`
}

func (s *Session) KBShow(req KBShowRequest) (*KBRecord, error) {
	k, err := s.KB()
	if err != nil {
		return nil, err
	}
	rec, err := k.Show(req.KBID)
	if err != nil {
		return nil, err
	}
	body := []rune(rec.Body)
	from, to := min(max(req.Offset, 0), len(body)), len(body)
	if req.MaxChars > 0 {
		to = min(to, from+req.MaxChars)
	}
	res := &KBRecord{Record: *rec, BodyChars: len(body), Partial: to-from < len(body)}
	res.Body = string(body[from:to])
	return res, nil
}

type NutRequest struct {
	Query string `json:"query" req:"true" doc:"Function name or words of its description. Every word must match."`
	Limit int    `json:"limit,omitempty" doc:"Maximum number of results (default 10)."`
}

type NutResult struct {
	Entries []kb.NutAPIEntry `json:"entries"`
}

func (s *Session) KBNut(req NutRequest) (*NutResult, error) {
	k, err := s.KB()
	if err != nil {
		return nil, err
	}
	if err := k.NutAPIError(); err != nil {
		return nil, err
	}
	return &NutResult{Entries: append([]kb.NutAPIEntry{}, k.SearchNutAPI(req.Query, req.Limit)...)}, nil
}

type FieldRequest struct {
	Tag   string `json:"tag" req:"true" doc:"Tag such as [minimum level], or a keyword such as 冷却时间."`
	Limit int    `json:"limit,omitempty" doc:"Maximum number of results (default 10)."`
}

func (s *Session) KBField(req FieldRequest) (*KBHits, error) {
	k, err := s.KB()
	if err != nil {
		return nil, err
	}
	hits, err := k.LookupFieldHelp(req.Tag, req.Limit)
	if err != nil {
		return nil, err
	}
	return &KBHits{Hits: append([]kb.SearchHit{}, hits...)}, nil
}

type IconRequest struct {
	ItemPath   ItemRef `json:"item_path,omitempty" doc:"Virtual path or numeric code of an item whose [icon] is wanted. Use either this or icon_path."`
	IconPath   string  `json:"icon_path,omitempty" doc:"IMG path as written in scripts, e.g. item/weapon/swordman/sswd.img."`
	FrameIndex *int    `json:"frame_index,omitempty" doc:"Frame of the IMG. Default: the frame named by the item, or 0 with icon_path."`
}

type IconResult struct {
	ItemPath     string `json:"item_path,omitempty"`
	ItemName     string `json:"item_name,omitempty"`
	IconPath     string `json:"icon_path"`
	FrameIndex   int    `json:"frame_index"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	X            int    `json:"x"`
	Y            int    `json:"y"`
	CanvasWidth  int    `json:"canvas_width"`
	CanvasHeight int    `json:"canvas_height"`
	Format       string `json:"format"`
	NPK          string `json:"npk,omitempty"`
	PNG          []byte `json:"-"`
}

func (s *Session) Icon(req IconRequest) (*IconResult, error) {
	res := &IconResult{IconPath: req.IconPath}
	switch {
	case (req.ItemPath != "") == (req.IconPath != ""):
		return nil, errors.New("give either an item (item_path) or an IMG path (icon_path)")
	case req.ItemPath != "":
		it, err := s.Item(ItemRequest{Item: req.ItemPath})
		if err != nil {
			return nil, err
		}
		sum := it.Summary
		if sum.IconPath == "" {
			return nil, fmt.Errorf("%q has no [icon]", sum.Path)
		}
		res.ItemPath, res.ItemName, res.IconPath, res.FrameIndex = sum.Path, sum.Name, sum.IconPath, sum.IconIndex
	}
	if req.FrameIndex != nil {
		res.FrameIndex = *req.FrameIndex
	}
	packs, err := s.Packs()
	if err != nil {
		return nil, err
	}
	data, info, err := packs.GetIconPNG(res.IconPath, res.FrameIndex)
	if errors.Is(err, npk.ErrFrameIndex) {
		if img, ierr := packs.OpenIMG(res.IconPath); ierr == nil {
			err = fmt.Errorf("%w: %d (the IMG has %d frames)", err, res.FrameIndex, img.FrameCount())
		}
	}
	if err != nil {
		return nil, err
	}
	res.Width, res.Height, res.X, res.Y = info.Width, info.Height, info.X, info.Y
	res.CanvasWidth, res.CanvasHeight, res.Format, res.PNG = info.CanvasWidth, info.CanvasHeight, info.ColorFormat.String(), data
	if e, ok := packs.Entry(res.IconPath); ok {
		res.NPK = filepath.Base(e.NPKPath)
	}
	return res, nil
}
