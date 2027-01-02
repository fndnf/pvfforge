package presenter

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

var errCompareNoRef = errors.New("尚未挂载参考 PVF")

const (
	CompareAddedInRef    = "added_in_ref"
	CompareModified      = "modified"
	CompareOnlyInPrimary = "only_in_primary"
)

func (p *Presenter) compareViews() (ws, ref *workspace.Workspace, err error) {
	if ws, err = p.svc.Workspace(); err != nil {
		return nil, nil, err
	}
	if p.refView == nil {
		return nil, nil, errCompareNoRef
	}
	return ws, p.refView, nil
}

type CompareResult struct {
	index.ArchiveDiffSummary
}

func (p *Presenter) CompareWithRef() (*CompareResult, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, ref, err := p.compareViews()
	if err != nil {
		return nil, err
	}
	theirs := map[string]*pvf.Entry{}
	for _, e := range ref.Entries() {
		theirs[e.Path] = e
	}
	res := &CompareResult{}
	var both []index.ArchiveDiffEntry
	for _, e := range ws.Entries() {
		if r, ok := theirs[e.Path]; ok {
			both = append(both, index.ArchiveDiffEntry{Path: e.Path, Status: CompareModified, PrimarySize: e.DataLen, RefSize: r.DataLen})
			delete(theirs, e.Path)
			continue
		}
		res.Entries = append(res.Entries, index.ArchiveDiffEntry{Path: e.Path, Status: CompareOnlyInPrimary, PrimarySize: e.DataLen})
	}
	res.OnlyInPrimary, res.AddedInRef = len(res.Entries), len(theirs)
	for _, e := range theirs {
		res.Entries = append(res.Entries, index.ArchiveDiffEntry{Path: e.Path, Status: CompareAddedInRef, RefSize: e.DataLen})
	}

	c := newCompareContext(ws, ref)
	same := make([]bool, len(both))
	const batch = 128
	jobs := make(chan int, 64)
	var wg sync.WaitGroup
	for range max(2, runtime.NumCPU()) {
		wg.Go(func() {
			for start := range jobs {
				for i := start; i < min(start+batch, len(both)); i++ {
					same[i] = c.same(both[i].Path)
				}
			}
		})
	}
	for start := 0; start < len(both); start += batch {
		jobs <- start
	}
	close(jobs)
	wg.Wait()
	for i, e := range both {
		if same[i] {
			res.Unchanged++
		} else {
			res.Modified++
			res.Entries = append(res.Entries, e)
		}
	}
	slices.SortFunc(res.Entries, func(a, b index.ArchiveDiffEntry) int { return strings.Compare(a.Path, b.Path) })
	return res, nil
}

func (r *CompareResult) Filter(query, status string, limit int) (rows []index.ArchiveDiffEntry, total int) {
	terms := mediaTerms(query)
	for _, e := range r.Entries {
		if status != "" && e.Status != status || !mediaMatches(terms, e.Path) {
			continue
		}
		if total++; len(rows) < limit {
			rows = append(rows, e)
		}
	}
	return rows, total
}

type compareContext struct {
	ws, ref         *workspace.Workspace
	strs, refStrs   []string
	view, refView   *pvf.StringView
	sameTextEncoded bool
}

func newCompareContext(ws, ref *workspace.Workspace) *compareContext {
	list := func(st *pvf.StringTable) []string {
		out := make([]string, st.Count())
		for i := range out {
			out[i], _ = st.Get(i)
		}
		return out
	}
	return &compareContext{
		ws: ws, ref: ref, strs: list(ws.StringTable()), refStrs: list(ref.StringTable()),
		view: ws.StringView(), refView: ref.StringView(), sameTextEncoded: ws.Encoding() == ref.Encoding(),
	}
}

func (c *compareContext) same(p string) bool {
	a, err1 := c.ws.ReadFile(p)
	b, err2 := c.ref.ReadFile(p)
	if err1 != nil || err2 != nil {
		return false
	}
	scriptA, scriptB := pvf.IsBinaryScript(a), pvf.IsBinaryScript(b)
	switch {
	case scriptA && scriptB:
		return c.sameScript(a, b)
	case scriptA != scriptB:
		return false
	case bytes.Equal(a, b):
		return true
	case c.sameTextEncoded:
		return false
	}
	textA, _, err1 := c.ws.ReadText(p)
	textB, _, err2 := c.ref.ReadText(p)
	return err1 == nil && err2 == nil && textA == textB
}

func (c *compareContext) sameScript(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	link := -1
	i := 2
	for ; i+5 <= len(a); i += 5 {
		t := pvf.ScriptType(a[i])
		if t != pvf.ScriptType(b[i]) {
			return false
		}
		x, y := binary.LittleEndian.Uint32(a[i+1:]), binary.LittleEndian.Uint32(b[i+1:])
		switch t {
		case pvf.TokenSection, pvf.TokenCommand, pvf.TokenString, pvf.TokenCommandSeparator, pvf.TokenStringLink:
			if x == pvf.NkpiEmptyString && y == pvf.NkpiEmptyString {
				break
			}
			if x == pvf.NkpiEmptyString || y == pvf.NkpiEmptyString {
				return false
			}
			if int64(x) >= int64(len(c.strs)) || int64(y) >= int64(len(c.refStrs)) || c.strs[x] != c.refStrs[y] {
				return false
			}
			if t == pvf.TokenStringLink && link >= 0 {

				textA, _ := c.view.Lookup(link, c.strs[x])
				textB, _ := c.refView.Lookup(link, c.refStrs[y])
				if textA != textB {
					return false
				}
			}
		default:
			if x != y {
				return false
			}
		}
		link = -1
		if t == pvf.TokenStringLinkIndex {
			link = int(int32(x))
		}
	}
	return bytes.Equal(a[i:], b[i:])
}

type CompareFile struct {
	Path               string
	Primary, Ref       string
	InPrimary, InRef   bool
	PrimaryErr, RefErr string
	IsScript           bool
}

func (p *Presenter) CompareTexts(virtualPath string) (*CompareFile, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, ref, err := p.compareViews()
	if err != nil {
		return nil, err
	}
	f := &CompareFile{Path: pvf.NormalizePath(virtualPath)}
	side := func(w *workspace.Workspace) (text string, in bool, problem string) {
		if !w.Has(f.Path) {
			return "", false, ""
		}
		text, script, err := w.ReadText(f.Path)
		f.IsScript = f.IsScript || script
		if err != nil {
			return "", true, err.Error()
		}
		return text, true, ""
	}
	f.Primary, f.InPrimary, f.PrimaryErr = side(ws)
	f.Ref, f.InRef, f.RefErr = side(ref)
	if !f.InPrimary && !f.InRef {
		return nil, fmt.Errorf("文件不存在：%s", f.Path)
	}
	return f, nil
}

func (p *Presenter) CompareSearchRef(q index.SearchQuery) (index.SearchResult, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, _, err := p.compareViews()
	if err != nil {
		return index.SearchResult{}, err
	}
	idx, err := ws.RefIndex()
	if err != nil {
		return index.SearchResult{}, err
	}
	limit := q.Limit
	if limit <= 0 {
		limit = indexPageSize
	}
	var res index.SearchResult
	for len(res.Items) < limit {
		page := q
		page.Offset, page.Limit = q.Offset+len(res.Items), min(limit-len(res.Items), indexPageSize)
		r := idx.Search(page)
		res.Total = r.Total
		res.Items = append(res.Items, r.Items...)
		if len(r.Items) < page.Limit {
			break
		}
	}
	return res, nil
}

type ComparePortPlan struct {
	*workspace.PortResult
	Item     *domain.ItemSummary
	Replaces bool

	Occupant string
	CodeErr  string

	HasClient     bool
	MissingImages []string
}

func (p *Presenter) ComparePlanPort(virtualPath string, code *int32) (*ComparePortPlan, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, _, err := p.compareViews()
	if err != nil {
		return nil, err
	}
	plan := &ComparePortPlan{}
	plan.PortResult, err = ws.PortFromRef(virtualPath, code, true)
	if err != nil && code != nil {
		plan.CodeErr = err.Error()
		plan.PortResult, err = ws.PortFromRef(virtualPath, nil, true)
	}
	if err != nil {
		return nil, err
	}
	plan.Replaces = ws.Has(plan.TargetPath)
	refIdx, err := ws.RefIndex()
	if err != nil {
		return nil, err
	}
	if it, ok := refIdx.LookupByPath(plan.TargetPath); ok {
		item := *it
		plan.Item = &item
		if idx, err := p.currentIndex(ws); err == nil {
			if reg, ok := idx.Registry(item.Registry); ok {
				if other := reg.ByCode[item.Code]; other != plan.TargetPath {
					plan.Occupant = other
				}
			}
		}
	}
	if packs, err := p.mediaPacks(); err == nil {
		plan.HasClient = true
		for _, img := range plan.ClientImages {
			if !packs.HasImage(domain.ResolveANIImagePath(img, packs)) {
				plan.MissingImages = append(plan.MissingImages, img)
			}
		}
	}
	return plan, nil
}

func (p *Presenter) ComparePort(virtualPath string, code *int32) (*workspace.PortResult, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, _, err := p.compareViews()
	if err != nil {
		return nil, err
	}
	res, err := ws.PortFromRef(virtualPath, code, false)
	if err != nil {
		return nil, err
	}
	for _, f := range res.Copied {
		p.noteFresh(ws, f)
	}
	return res, nil
}
