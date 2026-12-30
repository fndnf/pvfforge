package presenter

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"pvfforge/internal/app"
	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/kb"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

var ErrNotEditable = errors.New("该内容不能在预览中直接修改，请使用代码视图")

type Presenter struct {
	svc *app.Service

	mu       sync.RWMutex
	baseline *workspace.Workspace
	refView  *workspace.Workspace

	kbMu sync.RWMutex

	idxMu         sync.Mutex
	idx           *index.Index
	fresh         map[string]domain.ItemSummary
	partSets      map[int]*domain.PartSetDef
	creatureLinks map[int32][]domain.CreatureLink
	skillHints    map[string]domain.SkillColumnHints
	apcNames      map[string]string
	apdNotes      map[string]string
}

func New(svc *app.Service) *Presenter {
	return &Presenter{svc: svc, fresh: map[string]domain.ItemSummary{}}
}

func (p *Presenter) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.kbMu.Lock()
	defer p.kbMu.Unlock()
	p.closeViews()
	p.resetIndex()
	return p.svc.Close()
}

func (p *Presenter) closeViews() {
	for _, w := range []*workspace.Workspace{p.baseline, p.refView} {
		if w != nil {
			_ = w.Close()
		}
	}
	p.baseline, p.refView = nil, nil
}

func (p *Presenter) resetIndex() {
	p.idxMu.Lock()
	defer p.idxMu.Unlock()
	p.idx, p.fresh, p.partSets, p.creatureLinks = nil, map[string]domain.ItemSummary{}, nil, nil
	p.skillHints, p.apcNames, p.apdNotes = nil, nil, nil
}

func (p *Presenter) Config() app.Config { return p.svc.Config() }

func (p *Presenter) ConfigPath() string { return p.svc.ConfigPath() }

func (p *Presenter) Service() *app.Service { return p.svc }

func (p *Presenter) SetMCPConfig(autoStart bool, port int, allowedOrigins []string) error {
	p.svc.SetMCPConfig(autoStart, port, allowedOrigins)
	return p.svc.SaveConfig()
}

func (p *Presenter) SetMCPServerConfig(ms app.MCPSettings) error {
	p.svc.SetMCPServerConfig(ms)
	return p.svc.SaveConfig()
}

func (p *Presenter) AradGate() app.AradGateConn { return p.svc.AradGate() }

func (p *Presenter) SetAradGate(url, token string) error { return p.svc.SetAradGate(url, token) }

func (p *Presenter) ClearAradGate() error { return p.svc.ClearAradGate() }

func (p *Presenter) ClearClient() error {
	p.mu.Lock()
	p.svc.ClearClient()
	p.mu.Unlock()
	return p.svc.SaveConfig()
}

func (p *Presenter) ClearKB() error {
	p.mu.Lock()
	p.kbMu.Lock()
	p.svc.ClearKB()
	p.kbMu.Unlock()
	p.mu.Unlock()
	return p.svc.SaveConfig()
}

func (p *Presenter) ClearRef() error {
	cfg := p.svc.Config()
	if cfg.PVFPath == "" {
		return nil
	}
	if err := p.OpenPVFWith(cfg.PVFPath, "", cfg.SessionDir, cfg.Encoding); err != nil {
		return err
	}
	return p.svc.SaveConfig()
}

func (p *Presenter) SaveConfig() error { return p.svc.SaveConfig() }

func (p *Presenter) Info() app.InfoSummary {
	p.mu.RLock()
	defer p.mu.RUnlock()
	info := p.svc.Info(false)
	if ws, err := p.svc.Workspace(); err != nil || ws == nil {
		info.FileCount = 0
	}
	p.idxMu.Lock()
	idx := p.idx
	p.idxMu.Unlock()
	if idx != nil {
		info.RegistryCount = len(idx.Registries())
		info.Categories = idx.CategoryCounts()
	}
	return info
}

func (p *Presenter) HasPVF() bool {
	_, err := p.svc.Workspace()
	return err == nil
}

func (p *Presenter) OpenPVF(pvfPath string) error {
	cfg := p.svc.Config()
	session, enc := "", pvf.EncodingAuto
	if samePath(pvfPath, cfg.PVFPath) {
		session, enc = cfg.SessionDir, cfg.Encoding
	}
	return p.OpenPVFWith(pvfPath, cfg.RefPVFPath, session, enc)
}

func (p *Presenter) OpenPVFWith(pvfPath, refPath, sessionDir string, enc pvf.Encoding) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	err := p.svc.OpenPVF(pvfPath, refPath, sessionDir, enc)
	var refErr error
	if err != nil && refPath != "" {
		if err2 := p.svc.OpenPVF(pvfPath, "", sessionDir, enc); err2 != nil {
			return err2
		}
		refErr = &RefError{Path: refPath, Err: err}
	} else if err != nil {
		return err
	}
	if err := p.openViews(); err != nil {
		return err
	}
	return refErr
}

// OpenInNewSession runs open after moving the session in dir aside, and returns where the old session
// is kept. If the PVF does not open, the old session is moved back.
func (p *Presenter) OpenInNewSession(dir string, open func() error) (kept string, err error) {
	if kept, err = workspace.SetAside(dir); err != nil {
		return "", err
	}
	err = open()
	var refErr *RefError
	if err == nil || errors.As(err, &refErr) {
		return kept, err
	}
	if back := os.Rename(kept, dir); back != nil {
		return kept, errors.Join(err, back)
	}
	return "", err
}

type RefError struct {
	Path string
	Err  error
}

func (e *RefError) Error() string { return fmt.Sprintf("参考 PVF 未挂载：%v", e.Err) }
func (e *RefError) Unwrap() error { return e.Err }

func (p *Presenter) openViews() error {
	p.closeViews()
	p.resetIndex()
	ws, err := p.svc.Workspace()
	if err != nil {
		return err
	}

	dir := filepath.Join(ws.Dir(), "pristine-view")
	if p.baseline, err = workspace.Open(dir, ws.Archive(), workspace.Options{}); err != nil {
		return err
	}
	if ref := ws.Ref(); ref != nil {
		if p.refView, err = workspace.Open(filepath.Join(dir, "ref"), ref, workspace.Options{}); err != nil {
			return err
		}
	}
	return nil
}

func (p *Presenter) MountRefPVF(refPath string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, err := p.svc.Workspace(); err != nil {
		return errors.New("请先打开主 PVF，再挂载参考 PVF")
	}
	if err := p.svc.MountRefPVF(refPath); err != nil {
		return err
	}
	return p.openViews()
}

func (p *Presenter) HasRef() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.refView != nil
}

func (p *Presenter) OpenClientDir(dir string) error { return p.svc.OpenClientDir(dir) }

func (p *Presenter) OpenKB(dir string) error {
	p.kbMu.Lock()
	defer p.kbMu.Unlock()
	return p.svc.OpenKB(dir)
}

func (p *Presenter) OpenEmbeddedKB() error {
	p.kbMu.Lock()
	defer p.kbMu.Unlock()
	return p.svc.OpenEmbeddedKB()
}

func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if x, err := os.Stat(a); err == nil {
		if y, err := os.Stat(b); err == nil {
			return os.SameFile(x, y)
		}
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func (p *Presenter) RefreshIndex() error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return err
	}
	return p.buildIndex(ws)
}

func (p *Presenter) buildIndex(ws *workspace.Workspace) error {
	p.idxMu.Lock()
	before := make(map[string]domain.ItemSummary, len(p.fresh))
	for k, v := range p.fresh {
		before[k] = v
	}
	p.idxMu.Unlock()
	idx, err := ws.Index()
	if err != nil {
		return err
	}
	p.idxMu.Lock()
	defer p.idxMu.Unlock()
	p.idx = idx
	p.creatureLinks = nil
	p.skillHints, p.apcNames, p.apdNotes = nil, nil, nil

	for k, v := range before {
		if p.fresh[k] == v {
			delete(p.fresh, k)
		}
	}
	return nil
}

func (p *Presenter) currentIndex(ws *workspace.Workspace) (*index.Index, error) {
	p.idxMu.Lock()
	idx := p.idx
	p.idxMu.Unlock()
	if idx != nil {
		return idx, nil
	}
	if err := p.buildIndex(ws); err != nil {
		return nil, err
	}
	p.idxMu.Lock()
	defer p.idxMu.Unlock()
	return p.idx, nil
}

type CategoryCount struct {
	Category domain.Category
	Label    string
	Count    int
}

func (p *Presenter) Categories() []CategoryCount {
	p.idxMu.Lock()
	idx := p.idx
	p.idxMu.Unlock()
	var counts map[domain.Category]int
	if idx != nil {
		counts = idx.CategoryCounts()
	}
	out := make([]CategoryCount, 0, len(domain.AllBusinessCategories))
	for _, c := range domain.AllBusinessCategories {
		out = append(out, CategoryCount{Category: c, Label: domain.CategoryLabel(c), Count: counts[c]})
	}
	return out
}

const indexPageSize = 500

func (p *Presenter) SearchItems(q index.SearchQuery) (index.SearchResult, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return index.SearchResult{}, err
	}
	idx, err := p.currentIndex(ws)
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
	p.idxMu.Lock()
	defer p.idxMu.Unlock()
	for i, it := range res.Items {
		if f, ok := p.fresh[it.Path]; ok {
			f.Code, f.Registry, f.Category = it.Code, it.Registry, it.Category
			res.Items[i] = f
		}
	}
	return res, nil
}

func (p *Presenter) LocateItem(q index.SearchQuery, targetPath string) (int, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return -1, false
	}
	idx, err := p.currentIndex(ws)
	if err != nil {
		return -1, false
	}
	return idx.FindItemPosition(q, targetPath)
}

func (p *Presenter) FilteredTree(query string) ([]*TreeNode, int, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, 0, err
	}
	entries := ws.Entries()
	paths := make([]string, len(entries))
	for i, e := range entries {
		paths[i] = e.Path
	}

	p.idxMu.Lock()
	idx := p.idx
	fresh := make(map[string]domain.ItemSummary, len(p.fresh))
	for k, v := range p.fresh {
		fresh[k] = v
	}
	p.idxMu.Unlock()

	var lookup NodeLookup
	if idx != nil || len(fresh) > 0 {
		lookup = func(filePath string) (string, string) {
			var it domain.ItemSummary
			found := false
			if f, ok := fresh[filePath]; ok {
				it, found = f, true
			} else if idx != nil {
				if m, ok := idx.LookupByPath(filePath); ok {
					it, found = *m, true
				}
			}
			if !found || it.Name == "" {
				return "", ""
			}
			label := it.Name
			if it.Code > 0 {
				label = fmt.Sprintf("%s (#%d)", it.Name, it.Code)
			}
			color := ""
			if it.Category == domain.CategoryEquipment || it.Category == domain.CategoryStackable {
				color = domain.RarityMeta(it.Rarity).Color
			}
			return label, color
		}
	}

	paths = FilterPathsWithLabels(paths, query, lookup)
	return BuildDirTreeWithLabels(paths, lookup), len(paths), nil
}

func (p *Presenter) FindReferences(pathOrCode string, limit int) ([]index.ReferenceHit, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	target := strings.TrimSpace(pathOrCode)
	if target == "" {
		return nil, errors.New("请输入物品 ID 或文件路径")
	}
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	idx, err := p.currentIndex(ws)
	if err != nil {
		return nil, err
	}
	if _, err := strconv.Atoi(target); err != nil {
		target = pvf.NormalizePath(target)
	}
	return idx.FindReferences(target, index.RefSearchOptions{Limit: limit}), nil
}

type ItemView struct {
	Path     string
	Code     int32
	Category domain.Category
	IsScript bool

	IsBinaryANI bool
	// ANITextLoss tells why the text of a binary animation is read-only. It is empty if it can be edited.
	ANITextLoss string
	Staged      bool
	Status      string

	Text    string
	TextErr string
	Base    string

	Tooltip  *TooltipView
	Icon     *image.NRGBA
	IconNote string
	Sections []string
}

func (p *Presenter) LoadItem(virtualPath string) (*ItemView, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	return p.loadItem(ws, virtualPath)
}

func (p *Presenter) loadItem(ws *workspace.Workspace, virtualPath string) (*ItemView, error) {
	norm := pvf.NormalizePath(virtualPath)
	raw, err := ws.ReadFile(norm)
	if errors.Is(err, os.ErrNotExist) || (err != nil && !ws.Has(norm)) {
		return nil, fmt.Errorf("文件不存在：%s", norm)
	}
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败：%w", norm, err)
	}
	v := &ItemView{Path: norm, Category: domain.CategoryFromPath(norm, ""), IsScript: pvf.IsBinaryScript(raw)}
	text, anim, err := readText(ws, norm, raw)
	if err != nil {
		v.TextErr = err.Error()
	}
	v.Text, v.Base, v.IsBinaryANI = text, text, anim != nil
	if anim != nil {
		v.ANITextLoss = anim.TextLoss()
	}
	for _, f := range ws.Status().Files {
		if f.Path == norm {
			v.Staged, v.Status = true, f.Status
			v.Base = readView(p.baseline, norm)
		}
	}
	if v.IsScript {
		d := p.detail(ws, norm, raw)
		tip := BuildTooltipView(d)
		v.Tooltip, v.Code, v.Category, v.Sections = &tip, tip.Code, tip.Category, d.SectionNames
		v.Icon, v.IconNote = p.icon(tip)
	}
	return v, nil
}

func readView(w *workspace.Workspace, norm string) string {
	if w == nil || !w.Has(norm) {
		return ""
	}
	raw, err := w.ReadFile(norm)
	if err != nil {
		return ""
	}
	text, _, _ := readText(w, norm, raw)
	return text
}

// readText returns the text of a file, and also the animation if it is a binary one.
func readText(w *workspace.Workspace, norm string, raw []byte) (text string, binaryANI *domain.ANIAnimation, err error) {
	if path.Ext(norm) == ".ani" && domain.IsBinaryANI(raw) {
		if anim, err := domain.ParseANI(raw, w.StringTable(), w.StringView(), w.Encoding()); err == nil {
			return domain.DecompileANI(anim), anim, nil
		}
	}
	text, _, err = w.ReadText(norm)
	return text, nil, err
}

func (p *Presenter) detail(ws *workspace.Workspace, norm string, raw []byte) domain.ItemDetail {
	sum := domain.ItemSummary{Path: norm, Category: domain.CategoryFromPath(norm, "")}
	p.idxMu.Lock()
	idx := p.idx
	p.idxMu.Unlock()
	if idx != nil {
		if it, ok := idx.LookupByPath(norm); ok {
			sum.Code, sum.Registry, sum.Category = it.Code, it.Registry, it.Category
		}
	}
	d := domain.ParseItemDetail(sum, raw, ws.StringTable(), ws.StringView())
	if idx == nil {
		p.hydrateCreature(ws, nil, &d)
		return d
	}
	for i := range d.PackageItems {
		if m := idx.LookupByCode(d.PackageItems[i].ItemCode, ""); len(m) > 0 {
			d.PackageItems[i].Name = m[0].Name
		}
	}
	for i := range d.SkillBonuses {
		hydrateSkillBonus(idx, &d.SkillBonuses[i])
	}
	p.hydrateEffects(ws, idx, d.Effects)
	p.resolveSetInfo(ws, idx, &d)
	p.hydrateCreature(ws, idx, &d)
	return d
}

func hydrateSkillBonus(idx *index.Index, b *domain.SkillBonus) {
	if idx == nil || b.Label != "" {
		return
	}
	if name, _ := lookupSkill(idx, b.Job, b.SkillID); name != "" {
		b.Label = name
	}
}

func skillRegistryKey(job string) string {
	return "skill/" + strings.ReplaceAll(strings.Trim(strings.ToLower(job), "[]"), " ", "") + "skill"
}

func lookupSkill(idx *index.Index, job string, skillID int) (name, skillPath string) {
	if idx == nil || skillID <= 0 {
		return "", ""
	}
	reg := skillRegistryKey(job)
	for _, m := range idx.LookupByCode(int32(skillID), domain.CategorySkill) {
		if m.Registry == reg {
			return m.Name, m.Path
		}
	}
	if r, ok := idx.Registry(reg); ok {
		if p, ok := r.ByCode[int32(skillID)]; ok {
			if it, ok := idx.LookupByPath(p); ok {
				return it.Name, p
			}
			return "", p
		}
	}
	return "", ""
}

func lookupByRegistryCode(idx *index.Index, regKey string, code int32) (name, itemPath string) {
	if idx == nil || code <= 0 {
		return "", ""
	}
	if r, ok := idx.Registry(regKey); ok {
		if p, ok := r.ByCode[code]; ok {
			if it, ok := idx.LookupByPath(p); ok {
				return it.Name, p
			}
			return "", p
		}
	}
	return "", ""
}

func lookupItemByCode(idx *index.Index, code int32, cat domain.Category) (name, itemPath string) {
	if idx == nil || code <= 0 {
		return "", ""
	}
	for _, m := range idx.LookupByCode(code, cat) {
		return m.Name, m.Path
	}
	return "", ""
}

func (p *Presenter) skillColumnHints(ws *workspace.Workspace, skillPath string) domain.SkillColumnHints {
	norm := pvf.NormalizePath(skillPath)
	p.idxMu.Lock()
	if p.skillHints != nil {
		if h, ok := p.skillHints[norm]; ok {
			p.idxMu.Unlock()
			return h
		}
	}
	p.idxMu.Unlock()

	var hints domain.SkillColumnHints
	if raw, err := ws.ReadFile(norm); err == nil {
		hints = domain.ParseSkillColumnHints(raw, ws.StringTable(), ws.StringView())
	}
	p.idxMu.Lock()
	if p.skillHints == nil {
		p.skillHints = map[string]domain.SkillColumnHints{}
	}
	p.skillHints[norm] = hints
	p.idxMu.Unlock()
	return hints
}

func (p *Presenter) apcName(ws *workspace.Workspace, apcPath string) string {
	norm := pvf.NormalizePath(apcPath)
	p.idxMu.Lock()
	if p.apcNames != nil {
		if name, ok := p.apcNames[norm]; ok {
			p.idxMu.Unlock()
			return name
		}
	}
	p.idxMu.Unlock()

	var name string
	if raw, err := ws.ReadFile(norm); err == nil {
		name = domain.ExtractAPCName(raw, ws.StringTable(), ws.StringView())
	}
	p.idxMu.Lock()
	if p.apcNames == nil {
		p.apcNames = map[string]string{}
	}
	p.apcNames[norm] = name
	p.idxMu.Unlock()
	return name
}

func (p *Presenter) apdNote(ws *workspace.Workspace, apdPath string) string {
	norm := pvf.NormalizePath(apdPath)
	p.idxMu.Lock()
	if p.apdNotes != nil {
		if note, ok := p.apdNotes[norm]; ok {
			p.idxMu.Unlock()
			return note
		}
	}
	p.idxMu.Unlock()

	var note string
	if raw, err := ws.ReadFile(norm); err == nil {
		note = domain.ExtractAppendageNote(raw, ws.StringTable(), ws.StringView())
	}
	p.idxMu.Lock()
	if p.apdNotes == nil {
		p.apdNotes = map[string]string{}
	}
	p.apdNotes[norm] = note
	p.idxMu.Unlock()
	return note
}

func (p *Presenter) hydrateEffects(ws *workspace.Workspace, idx *index.Index, eff *domain.EffectBundle) {
	if idx == nil || eff == nil {
		return
	}
	var rg *index.RefGraph
	sharedCount := func(targetPath string) int {
		if targetPath == "" || !index.IsSharedAssetPath(targetPath) {
			return 0
		}
		if rg == nil {
			rg = idx.RefGraph()
		}
		return rg.IncomingFileCount(targetPath)
	}

	hydrateSkillMods := func(mods []domain.SkillDataMod) {
		for i := range mods {
			m := &mods[i]
			if m.SkillName == "" || m.SkillPath == "" {
				name, sp := lookupSkill(idx, m.Job, m.SkillID)
				if m.SkillName == "" {
					m.SkillName = name
				}
				if m.SkillPath == "" {
					m.SkillPath = sp
				}
			}
			if m.SkillPath != "" && m.ColHint == "" {
				zone := strings.ToLower(strings.Trim(m.Zone, "[]"))
				if zone == "static" || zone == "level" {
					hints := p.skillColumnHints(ws, m.SkillPath)
					var hint string
					if zone == "static" {
						hint = hints.Static[m.ColIndex]
					} else {
						hint = hints.Level[m.ColIndex]
					}
					if hint != "" {
						m.ColHint = hint
						m.Text = domain.FormatSkillDataModText(*m)
					}
				}
			}
		}
	}

	hydrateAtom := func(a *domain.EffectAtom) {
		if a.RefID <= 0 || a.RefPath != "" {
			return
		}
		switch a.RefKind {
		case "skill":
			name, sp := lookupSkill(idx, a.RefJob, int(a.RefID))
			a.RefPath = sp
			if name != "" {
				a.RefName = name
				a.Text = strings.Replace(a.Text, fmt.Sprintf("[技能 #%d]", a.RefID), "["+name+"]", 1)
			}
		case "appendage":
			name, ap := lookupByRegistryCode(idx, "appendage", a.RefID)
			a.RefPath = ap
			if ap != "" {
				if name == "" {
					name = strings.TrimSuffix(path.Base(ap), path.Ext(ap))
				}
				a.RefName = name
				a.RefNote = p.apdNote(ws, ap)
				a.RefCount = sharedCount(ap)
				label := fmt.Sprintf("挂载附加效果 [%s] (#%d)", name, a.RefID)
				if a.RefNote != "" {
					label += " · " + a.RefNote
				}
				if strings.HasPrefix(a.Text, "自身携带") {
					a.Text = fmt.Sprintf("自身携带附加效果 [%s] (#%d)", name, a.RefID)
				} else {
					a.Text = label
				}
			}
		case "passive_object":
			name, op := lookupByRegistryCode(idx, "passiveobject", a.RefID)
			if op == "" {
				name, op = lookupItemByCode(idx, a.RefID, domain.CategoryPassiveObject)
			}
			a.RefPath = op
			if op != "" {
				if name == "" {
					name = strings.TrimSuffix(path.Base(op), path.Ext(op))
				}
				a.RefName = name
				a.RefCount = sharedCount(op)
				a.Text = fmt.Sprintf("释放特效对象 [%s] (#%d)", name, a.RefID)
			}
		case "monster":
			name, mp := lookupItemByCode(idx, a.RefID, domain.CategoryMonster)
			if mp == "" {
				name, mp = lookupByRegistryCode(idx, "monster", a.RefID)
			}
			a.RefPath = mp
			if name != "" {
				a.RefName = name
				a.Text = strings.Replace(a.Text, fmt.Sprintf("#%d", a.RefID), fmt.Sprintf("[%s] (#%d)", name, a.RefID), 1)
			}
		case "apc":
			_, ap := lookupByRegistryCode(idx, "aicharacter", a.RefID)
			a.RefPath = ap
			if ap != "" {
				name := p.apcName(ws, ap)
				if name == "" {
					name = strings.TrimSuffix(path.Base(ap), path.Ext(ap))
				}
				a.RefName = name
				a.Text = fmt.Sprintf("召唤人偶 [%s] (#%d)", name, a.RefID)
			}
		case "item":
			name, ip := lookupItemByCode(idx, a.RefID, "")
			a.RefPath = ip
			if name != "" {
				a.RefName = name
				if a.RefID == 3037 {
					a.Text = strings.Replace(a.Text, "无色小晶块", "["+name+"]", 1)
				} else {
					a.Text = strings.Replace(a.Text, fmt.Sprintf("物品 #%d", a.RefID), "["+name+"]", 1)
				}
			}
		}
	}

	hydrateTriggers := func(trs []domain.TriggerEffect) {
		for i := range trs {
			for j := range trs[i].Conditions {
				hydrateAtom(&trs[i].Conditions[j])
			}
			for b := range trs[i].Branches {
				for a := range trs[i].Branches[b].Actions {
					hydrateAtom(&trs[i].Branches[b].Actions[a])
				}
			}
		}
	}
	hydrateSkillMods(eff.SkillDataMods)
	hydrateSkillMods(eff.PvpSkillMods)
	hydrateTriggers(eff.Triggers)
	hydrateTriggers(eff.PvpTriggers)
}

func (p *Presenter) getPartSetTable(ws *workspace.Workspace) map[int]*domain.PartSetDef {
	p.idxMu.Lock()
	tbl := p.partSets
	p.idxMu.Unlock()
	if tbl != nil {
		return tbl
	}
	raw, err := ws.ReadFile("etc/equipmentpartset.etc")
	if err != nil || len(raw) == 0 {
		tbl = map[int]*domain.PartSetDef{}
	} else {
		tbl = domain.ParsePartSetTable(raw, ws.StringTable(), ws.StringView())
	}
	p.idxMu.Lock()
	p.partSets = tbl
	p.idxMu.Unlock()
	return tbl
}

func (p *Presenter) resolveSetInfo(ws *workspace.Workspace, idx *index.Index, d *domain.ItemDetail) {
	st, sv := ws.StringTable(), ws.StringView()

	if d.SetInfo != nil {
		p.hydrateSetInfo(ws, idx, d.SetInfo, d.Summary.Code, d.Summary.EquipType)
		return
	}

	if d.SetItemMaster > 0 && idx != nil {
		if matches := idx.LookupByCode(d.SetItemMaster, domain.CategoryEquipment); len(matches) > 0 {
			master := matches[0]
			if raw, err := ws.ReadFile(master.Path); err == nil {
				setName, codes, bonuses := domain.ParseSetData(raw, st, sv)
				if setName != "" || len(codes) > 0 || len(bonuses) > 0 {
					pieces := make([]domain.SetPiece, 0, len(codes))
					for _, c := range codes {
						pieces = append(pieces, domain.SetPiece{Code: c, Current: c == d.Summary.Code})
					}
					d.SetInfo = &domain.SetInfo{
						Name:       setName,
						Source:     "master",
						SourcePath: master.Path,
						MasterCode: d.SetItemMaster,
						Pieces:     pieces,
						Bonuses:    bonuses,
					}
					if d.SetName == "" {
						d.SetName = setName
					}
					p.hydrateSetInfo(ws, idx, d.SetInfo, d.Summary.Code, d.Summary.EquipType)
					return
				}
			}
		}
	}

	if d.SetPartIndex > 0 {
		tbl := p.getPartSetTable(ws)
		if def, ok := tbl[d.SetPartIndex]; ok {
			info := &domain.SetInfo{
				Name:         d.SetName,
				Source:       "partset",
				SourcePath:   def.PartSetPath,
				PartSetIndex: d.SetPartIndex,
				Pieces:       make([]domain.SetPiece, len(def.Pieces)),
			}
			for i, pc := range def.Pieces {
				pc.Current = strings.EqualFold(pc.EquipType, d.Summary.EquipType) && pc.EquipType != ""
				info.Pieces[i] = pc
			}
			if raw, err := ws.ReadFile(def.PartSetPath); err == nil {
				setName, _, bonuses := domain.ParseSetData(raw, st, sv)
				if setName != "" {
					info.Name = setName
				}
				info.Bonuses = bonuses
			}
			if info.Name == "" {
				info.Name = fmt.Sprintf("套装 #%d", d.SetPartIndex)
			}
			if d.SetName == "" {
				d.SetName = info.Name
			}
			p.hydrateSetInfo(ws, idx, info, d.Summary.Code, d.Summary.EquipType)
			d.SetInfo = info
		}
	}
}

func (p *Presenter) hydrateSetInfo(ws *workspace.Workspace, idx *index.Index, info *domain.SetInfo, curCode int32, curEquipType string) {
	if info == nil {
		return
	}
	if idx != nil {
		for i := range info.Pieces {
			pc := &info.Pieces[i]
			if pc.Code > 0 {
				if matches := idx.LookupByCode(pc.Code, domain.CategoryEquipment); len(matches) > 0 {
					m := matches[0]
					if pc.Name == "" {
						pc.Name = m.Name
					}
					pc.Path = m.Path
					if pc.EquipType == "" {
						pc.EquipType = m.EquipType
						pc.EquipTypeLabel = domain.TranslateEquipType(m.EquipType)
					}
				}
				if pc.Code == curCode {
					pc.Current = true
				}
			} else if pc.Name != "" && pc.Path == "" {

				if strings.EqualFold(pc.EquipType, curEquipType) && curEquipType != "" {
					pc.Current = true
				}
			}
		}
		for bi := range info.Bonuses {
			for si := range info.Bonuses[bi].SkillBonuses {
				hydrateSkillBonus(idx, &info.Bonuses[bi].SkillBonuses[si])
			}
			p.hydrateEffects(ws, idx, info.Bonuses[bi].Effects)
		}
	}
}

func (p *Presenter) hydrateCreature(ws *workspace.Workspace, idx *index.Index, d *domain.ItemDetail) {
	if d.CreatureSpecies > 0 && idx != nil {
		if matches := idx.LookupByCode(d.CreatureSpecies, domain.CategoryCreature); len(matches) > 0 {
			d.CreatureSpeciesName = matches[0].Name
			d.CreatureSpeciesPath = matches[0].Path
		}
	}
	cre := d.Creature
	if cre == nil {
		return
	}

	resolveExisting := func(resolved, rel string) string {
		if resolved != "" && ws.Has(resolved) {
			return resolved
		}
		if alt := pvf.NormalizePath(strings.ReplaceAll(strings.TrimSpace(rel), `\`, "/")); alt != "" && ws.Has(alt) {
			return alt
		}
		return ""
	}
	for i := range cre.Motions {
		cre.Motions[i].Path = resolveExisting(cre.Motions[i].Path, cre.Motions[i].RelPath)
	}
	for i := range cre.Skills {
		cre.Skills[i].MotionPath = resolveExisting(cre.Skills[i].MotionPath, cre.Skills[i].MotionRel)
		cre.Skills[i].SkillInfo = resolveExisting(cre.Skills[i].SkillInfo, cre.Skills[i].SkillInfoRel)
		cre.Skills[i].AttackInfo = resolveExisting(cre.Skills[i].AttackInfo, cre.Skills[i].AttackRel)
	}

	if cre.EvolutionCreatureID > 0 && idx != nil {
		if matches := idx.LookupByCode(cre.EvolutionCreatureID, domain.CategoryCreature); len(matches) > 0 {
			cre.EvolutionName = matches[0].Name
			cre.EvolutionPath = matches[0].Path
		}
	}

	if d.Summary.Code > 0 && idx != nil {
		links := p.getCreatureLinks(ws, idx)
		if items := links[d.Summary.Code]; len(items) > 0 {
			cre.LinkedItems = slices.Clone(items)
		}
	}

	if d.Summary.IconPath == "" {
		p.resolveCreatureIcon(ws, d)
	}
}

func (p *Presenter) getCreatureLinks(ws *workspace.Workspace, idx *index.Index) map[int32][]domain.CreatureLink {
	p.idxMu.Lock()
	tbl := p.creatureLinks
	p.idxMu.Unlock()
	if tbl != nil {
		return tbl
	}
	tbl = map[int32][]domain.CreatureLink{}
	res := idx.Search(index.SearchQuery{Category: domain.CategoryEquipment, EquipType: "[creature]", Limit: 5000})
	st := ws.StringTable()
	for _, it := range res.Items {
		if !strings.EqualFold(strings.TrimSpace(it.EquipType), "[creature]") {
			continue
		}
		raw, err := ws.ReadFile(it.Path)
		if err != nil || !pvf.IsBinaryScript(raw) {
			continue
		}
		tokens, err := pvf.DecodeTokens(raw)
		if err != nil {
			continue
		}
		var species int32
		var subType int32
		for i := 0; i < len(tokens); i++ {
			if tokens[i].Type != pvf.TokenSection {
				continue
			}
			secName, ok := st.Get(int(tokens[i].Value))
			if !ok {
				continue
			}
			switch secName {
			case "[creature species]":
				if i+1 < len(tokens) && tokens[i+1].Type == pvf.TokenInt {
					species = tokens[i+1].Int32()
					i++
				}
			case "[sub type]":
				if i+1 < len(tokens) && tokens[i+1].Type == pvf.TokenInt {
					subType = tokens[i+1].Int32()
					i++
				}
			}
		}
		if species <= 0 {
			continue
		}
		tbl[species] = append(tbl[species], domain.CreatureLink{
			Code:      it.Code,
			Name:      it.Name,
			Path:      it.Path,
			Rarity:    it.Rarity,
			IconPath:  it.IconPath,
			IconIndex: it.IconIndex,
			IsEgg:     subType != 0,
		})
	}
	for code := range tbl {
		slices.SortFunc(tbl[code], func(a, b domain.CreatureLink) int {
			if a.IsEgg != b.IsEgg {
				if !a.IsEgg {
					return -1
				}
				return 1
			}
			return cmp.Compare(a.Code, b.Code)
		})
	}
	p.idxMu.Lock()
	p.creatureLinks = tbl
	p.idxMu.Unlock()
	return tbl
}

func (p *Presenter) resolveCreatureIcon(ws *workspace.Workspace, d *domain.ItemDetail) {
	cre := d.Creature
	if cre == nil {
		return
	}
	packs := p.packs()
	var fallbackPath string
	var fallbackIdx int
	for _, m := range cre.Motions {
		if m.Path == "" {
			continue
		}
		raw, err := ws.ReadFile(m.Path)
		if err != nil {
			continue
		}
		anim, err := domain.ParseANI(raw, ws.StringTable(), ws.StringView(), ws.Encoding())
		if err != nil {
			continue
		}
		for _, f := range anim.Frames {
			if f.ImagePath == "" {
				continue
			}
			if fallbackPath == "" {
				fallbackPath, fallbackIdx = f.ImagePath, f.ImageIndex
			}
			if packs == nil {
				d.Summary.IconPath, d.Summary.IconIndex = f.ImagePath, f.ImageIndex
				return
			}
			if img, _, err := p.svc.GetIcon(f.ImagePath, f.ImageIndex); err == nil && img != nil && !img.Rect.Empty() {
				d.Summary.IconPath, d.Summary.IconIndex = f.ImagePath, f.ImageIndex
				return
			}
		}
	}
	for _, link := range cre.LinkedItems {
		if link.IconPath != "" {
			d.Summary.IconPath, d.Summary.IconIndex = link.IconPath, link.IconIndex
			return
		}
	}
	if fallbackPath != "" {
		d.Summary.IconPath, d.Summary.IconIndex = fallbackPath, fallbackIdx
	}
}

func (p *Presenter) icon(tip TooltipView) (*image.NRGBA, string) {
	if tip.IconPath == "" {
		return nil, ""
	}
	img, _, err := p.svc.GetIcon(tip.IconPath, tip.IconIndex)
	switch {
	case errors.Is(err, app.ErrNoClient):
		return nil, "未配置客户端 ImagePacks2，无法显示图标"
	case err != nil:
		return nil, "图标读取失败：" + err.Error()
	case img == nil || img.Rect.Empty():
		return nil, "图标为空帧"
	}
	return img, ""
}

func (p *Presenter) RefText(virtualPath string) (string, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	norm := pvf.NormalizePath(virtualPath)
	if p.refView == nil || !p.refView.Has(norm) {
		return "", false
	}
	raw, err := p.refView.ReadFile(norm)
	if err != nil {
		return "", false
	}
	text, _, err := readText(p.refView, norm, raw)
	return text, err == nil
}

func (p *Presenter) ApplyTooltipFieldEdit(virtualPath string, field EditableField, val1, val2 string) (*ItemView, error) {
	return p.patchField(virtualPath, field, "预览直改："+field.Label, func(f EditableField) (workspace.FieldPatch, error) {
		return BuildFieldPatch(f, val1, val2)
	})
}

func (p *Presenter) RemoveTooltipField(virtualPath string, field EditableField) (*ItemView, error) {
	if field.Section == "[name]" || field.Section == "[rarity]" {
		return nil, fmt.Errorf("不能删除%s", field.Label)
	}
	if !field.Present {
		return p.LoadItem(virtualPath)
	}
	return p.patchField(virtualPath, field, "预览直改：删除"+field.Label, func(f EditableField) (workspace.FieldPatch, error) {
		return workspace.FieldPatch{Section: f.Section, Occurrence: f.Occurrence, Delete: true, TopLevelOnly: true}, nil
	})
}

func (p *Presenter) patchField(virtualPath string, field EditableField, note string,
	build func(EditableField) (workspace.FieldPatch, error)) (*ItemView, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	norm := pvf.NormalizePath(virtualPath)
	raw, err := ws.ReadFile(norm)
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败：%w", norm, err)
	}
	if field, err = resolveField(field, raw, ws.StringTable(), ws.StringView()); err != nil {
		return nil, err
	}
	patch, err := build(field)
	if err != nil {
		return nil, err
	}
	if !unchanged(field, patch) {
		if err := ws.StagePatchFields(norm, []workspace.FieldPatch{patch}, note); err != nil {
			return nil, err
		}
	}
	return p.reload(ws, norm)
}

func unchanged(f EditableField, patch workspace.FieldPatch) bool {
	if !f.Present || patch.Delete {
		return false
	}
	if len(patch.Strings) == 1 {
		return strings.ReplaceAll(strings.ReplaceAll(patch.Strings[0], "\r\n", "\n"), `\n`, "\n") ==
			strings.ReplaceAll(strings.ReplaceAll(f.Value, "\r\n", "\n"), `\n`, "\n")
	}
	return false
}

func resolveField(f EditableField, raw []byte, st *pvf.StringTable, sv *pvf.StringView) (EditableField, error) {
	if !pvf.IsBinaryScript(raw) {
		return f, ErrNotEditable
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return f, err
	}
	secs := pvf.FindAllSections(pvf.ParseSections(tokens, st), f.Section)
	if len(secs) == 0 {
		if f.Present {
			return f, fmt.Errorf("%s 已不在文件中，请重新载入", f.Section)
		}
		return f, nil
	}
	nth := f.Occurrence
	_, isStat := statSpecOf(f.Section)
	switch {
	case !f.Present:
		return f, fmt.Errorf("文件中已有 %s，请直接修改", f.Section)
	case nth == 0 && !isStat && f.Section != "[minimum level]":
		nth = len(secs)
	case nth == 0:
		nth = 1
	}
	if nth > len(secs) {
		return f, fmt.Errorf("%s 已不在文件中，请重新载入", f.Section)
	}
	f.Occurrence = nth
	sec := secs[nth-1]
	switch f.Kind {
	case KindString, KindMultiline:
		link := len(sec.Values) == 2 && sec.Values[0].Type == pvf.TokenStringLinkIndex
		if len(sec.Values) > 1 && !link || len(sec.Values) == 1 && sec.Values[0].Type != pvf.TokenString {
			return f, fmt.Errorf("%s 含有多个值：%w", f.Section, ErrNotEditable)
		}
		cur := pvf.SectionString(sec, st, sv)
		switch {
		case strings.Contains(cur, `\n`):
			f.Newline = `\n`
		case strings.Contains(cur, "\r\n"):
			f.Newline = "\r\n"
		case strings.Contains(cur, "\n"):
			f.Newline = "\n"
		}
	case KindFloat:
		floats := make([]float32, 0, len(sec.Values))
		for _, tok := range sec.Values {
			switch tok.Type {
			case pvf.TokenFloat:
				floats = append(floats, tok.Float32())
			case pvf.TokenInt, pvf.TokenIntEx:
				floats = append(floats, float32(tok.Int32()))
			default:
				return f, fmt.Errorf("%s 含有非数值的值：%w", f.Section, ErrNotEditable)
			}
		}
		f.ExtraFloats = nil
		if len(floats) > 1 {
			f.ExtraFloats = floats[1:]
		}
	default:
		ints := pvf.SectionInts(sec)
		if len(ints) != len(sec.Values) {
			return f, fmt.Errorf("%s 含有非整数的值：%w", f.Section, ErrNotEditable)
		}
		shown := 1
		if f.Kind == KindIntPair && f.Value2 != "" {
			shown = 2
		}
		f.Extra = nil
		if len(ints) > shown {
			f.Extra = slices.Clone(ints[shown:])
		}
	}
	return f, nil
}

func (p *Presenter) reload(ws *workspace.Workspace, norm string) (*ItemView, error) {
	v, err := p.loadItem(ws, norm)
	if err != nil {
		return nil, err
	}
	p.noteFresh(ws, norm)
	return v, nil
}

func (p *Presenter) noteFresh(ws *workspace.Workspace, norm string) {
	p.idxMu.Lock()
	delete(p.skillHints, norm)
	delete(p.apcNames, norm)
	delete(p.apdNotes, norm)
	if strings.HasSuffix(norm, ".equ") {
		p.creatureLinks = nil
	}
	p.idxMu.Unlock()
	raw, err := ws.ReadFile(norm)
	if err != nil {
		return
	}
	sum := p.detail(ws, norm, raw).Summary
	p.idxMu.Lock()
	defer p.idxMu.Unlock()
	p.fresh[norm] = sum
}

func (p *Presenter) SaveScriptText(virtualPath, text string) (*ItemView, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	norm := pvf.NormalizePath(virtualPath)
	if err := ws.StageScriptText(norm, text, "代码视图编辑"); err != nil {
		return nil, err
	}
	return p.reload(ws, norm)
}

func CompileErrors(err error) []pvf.CompileError {
	var se *workspace.ScriptError
	if errors.As(err, &se) {
		return se.Errors
	}
	return nil
}

func (p *Presenter) Status() workspace.WorkspaceStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return workspace.WorkspaceStatus{Clean: true}
	}
	return ws.Status()
}

func (p *Presenter) ListDiffs() ([]workspace.FileDiff, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	return ws.Diff("")
}

type FileComparison struct {
	Path        string
	Status      string
	Before      string
	After       string
	Note        string
	BeforeTip   *TooltipView
	AfterTip    *TooltipView
	BeforeIcon  *image.NRGBA
	AfterIcon   *image.NRGBA
	HasTooltips bool
}

func (p *Presenter) FileBeforeAfter(virtualPath string) (*FileComparison, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	norm := pvf.NormalizePath(virtualPath)
	c := &FileComparison{Path: norm}
	for _, f := range ws.Status().Files {
		if f.Path == norm {
			c.Status = f.Status
		}
	}
	side := func(w *workspace.Workspace) (string, *TooltipView, *image.NRGBA) {
		if w == nil || !w.Has(norm) {
			return "", nil, nil
		}
		raw, err := w.ReadFile(norm)
		if err != nil {
			c.Note = err.Error()
			return "", nil, nil
		}
		text, _, err := readText(w, norm, raw)
		if err != nil {
			c.Note = err.Error()
		}
		if !pvf.IsBinaryScript(raw) {
			return text, nil, nil
		}
		d := p.detail(w, norm, raw)
		if cat := d.Summary.Category; cat != domain.CategoryEquipment && cat != domain.CategoryStackable {
			return text, nil, nil
		}
		tip := BuildTooltipView(d)
		img, _ := p.icon(tip)
		return text, &tip, img
	}
	c.Before, c.BeforeTip, c.BeforeIcon = side(p.baseline)
	c.After, c.AfterTip, c.AfterIcon = side(ws)
	c.HasTooltips = c.BeforeTip != nil || c.AfterTip != nil
	return c, nil
}

func (p *Presenter) Validate() (workspace.ValidationReport, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return workspace.ValidationReport{}, err
	}
	return ws.Validate(), nil
}

func (p *Presenter) RollbackFile(virtualPath string) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return err
	}
	norm := pvf.NormalizePath(virtualPath)
	if err := ws.RollbackFile(norm); err != nil {
		return err
	}
	p.noteFresh(ws, norm)
	return nil
}

func (p *Presenter) RollbackAll() error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return err
	}
	files := ws.Status().Files
	if err := ws.RollbackAll(); err != nil {
		return err
	}
	for _, f := range files {
		p.noteFresh(ws, f.Path)
	}
	return nil
}

func (p *Presenter) SuggestedOutput(now time.Time) string {
	src := p.svc.Config().PVFPath
	base := strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))
	if src == "" {
		base = "Script"
	}
	return filepath.Join(filepath.Dir(src), fmt.Sprintf("%s_%s.pvf", base, now.Format("20060102_1504")))
}

func (p *Presenter) Repack(destPath string, force bool) (*workspace.RepackResult, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	if samePath(destPath, ws.Archive().FilePath()) {
		return nil, errors.New("不能覆盖原始 PVF，请选择新的文件名")
	}
	if path.Ext(filepath.ToSlash(destPath)) == "" {

		if destPath += ".pvf"; fileExists(destPath) {
			return nil, fmt.Errorf("%s 已存在，请选择其他文件名", destPath)
		}
	}
	return ws.Repack(destPath, workspace.RepackOptions{Force: force, AllowOverwrite: true, CreateBackup: true})
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func withKB[T any](p *Presenter, fn func(*kb.KB) (T, error)) (T, error) {
	p.kbMu.RLock()
	defer p.kbMu.RUnlock()
	k, err := p.svc.KB()
	if err != nil {
		var zero T
		return zero, err
	}
	return fn(k)
}

func (p *Presenter) SearchKB(q kb.SearchQuery) ([]kb.SearchHit, error) {
	return withKB(p, func(k *kb.KB) ([]kb.SearchHit, error) { return k.Search(q) })
}

func (p *Presenter) ShowKB(id string) (*kb.Record, error) {
	return withKB(p, func(k *kb.KB) (*kb.Record, error) { return k.Show(id) })
}

func (p *Presenter) SearchNutAPI(query string, limit int) ([]kb.NutAPIEntry, error) {
	return withKB(p, func(k *kb.KB) ([]kb.NutAPIEntry, error) {
		if err := k.NutAPIError(); err != nil {
			return nil, err
		}
		return k.SearchNutAPI(query, limit), nil
	})
}

func (p *Presenter) LookupFieldHelp(tag string, limit int) ([]kb.SearchHit, error) {
	return withKB(p, func(k *kb.KB) ([]kb.SearchHit, error) { return k.LookupFieldHelp(tag, limit) })
}
