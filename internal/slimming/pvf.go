package slimming

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

type Tier string

const (
	TierSafe      Tier = "safe"
	TierReview    Tier = "review"
	TierProtected Tier = "protected"
)

var registeredExts = map[string]bool{
	".equ": true, ".stk": true, ".mob": true, ".qst": true, ".dgn": true,
	".shp": true, ".npc": true, ".skl": true, ".cre": true, ".twn": true,
}

type PVFAnalyzeOptions struct {
	ExtraKeepPrefixes []string `json:"extra_keep_prefixes,omitempty"`
	ExtraKeepPaths    []string `json:"extra_keep_paths,omitempty"`
	CheckStringTable  *bool    `json:"check_string_table,omitempty"`
}

type OrphanFile struct {
	Path   string `json:"path"`
	Tier   Tier   `json:"tier"`
	Size   int    `json:"size"`
	Packed int64  `json:"packed"`
}

type ZombieLstEntry struct {
	LstPath  string `json:"lst_path"`
	Registry string `json:"registry,omitempty"`
	Code     int32  `json:"code"`
	RelPath  string `json:"rel_path"`
	FullPath string `json:"full_path"`

	Locked string `json:"locked,omitempty"`
}

type PVFHealthReport struct {
	TotalFiles int   `json:"total_files"`
	TotalBytes int64 `json:"total_bytes"`

	Orphans               []OrphanFile `json:"orphans"`
	SafeCount             int          `json:"safe_count"`
	SafeBytes             int64        `json:"safe_bytes"`
	ReviewCount           int          `json:"review_count"`
	ReviewBytes           int64        `json:"review_bytes"`
	ReclaimableBytes      int64        `json:"reclaimable_bytes"`
	ProtectedSkippedCount int          `json:"protected_skipped_count"`

	ZombieLstEntries []ZombieLstEntry `json:"zombie_lst_entries"`

	StringTableChecked bool  `json:"string_table_checked"`
	StringCount        int   `json:"string_count"`
	UnusedStringCount  int   `json:"unused_string_count"`
	UnusedStringBytes  int64 `json:"unused_string_bytes"`

	Warnings []string      `json:"warnings,omitempty"`
	Duration time.Duration `json:"duration_ns"`
}

func AnalyzePVF(ws *workspace.Workspace, idx *index.Index, opts PVFAnalyzeOptions) (*PVFHealthReport, error) {
	if ws == nil {
		return nil, errors.New("workspace is required")
	}
	start := time.Now()
	entries := ws.Entries()
	g := newRefGraph(ws, entries)
	checkStrings := opts.CheckStringTable == nil || *opts.CheckStringTable
	rep := &PVFHealthReport{TotalFiles: len(entries), Orphans: []OrphanFile{}, StringTableChecked: checkStrings}

	var workers []*refWorker
	rep.Warnings = scanFiles(ws, entries, func() func(int, []byte) {
		w := &refWorker{g: g}
		if checkStrings {
			w.used = make([]bool, len(g.strs))
		}
		workers = append(workers, w)
		return w.visit
	})
	g.markDerived()

	rules := append(DefaultPVFProtectedRules(), userRules(opts.ExtraKeepPrefixes, opts.ExtraKeepPaths)...)
	for i, e := range entries {
		packed := int64(e.BlockLen() + len(e.NameBytes) + 20)
		rep.TotalBytes += packed
		if g.referenced[i].Load() {
			continue
		}
		if _, ok := protection(rules, e.Path); ok {
			rep.ProtectedSkippedCount++
			continue
		}
		o := OrphanFile{Path: e.Path, Tier: TierReview, Size: e.DataLen, Packed: packed}
		if registeredExts[path.Ext(e.Path)] {
			o.Tier = TierSafe
			rep.SafeCount++
			rep.SafeBytes += packed
		} else {
			rep.ReviewCount++
			rep.ReviewBytes += packed
		}
		rep.Orphans = append(rep.Orphans, o)
	}
	rep.ReclaimableBytes = rep.SafeBytes + rep.ReviewBytes
	slices.SortFunc(rep.Orphans, func(a, b OrphanFile) int {
		if a.Tier != b.Tier {
			if a.Tier == TierSafe {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Path, b.Path)
	})

	zombies, warnings := findZombies(ws, idx, entries)
	rep.ZombieLstEntries = zombies
	rep.Warnings = append(rep.Warnings, warnings...)
	if checkStrings {
		if err := countUnusedStrings(ws, workers, rep); err != nil {
			rep.Warnings = append(rep.Warnings, err.Error())
		}
	}
	slices.Sort(rep.Warnings)
	rep.Duration = time.Since(start)
	return rep, nil
}

type refGraph struct {
	paths      []string
	byPath     map[string]int32
	byName     map[string][]int32
	animDirs   map[string][]int32
	exts       map[string]bool
	strs       []refString
	referenced []atomic.Bool
}

type refString struct {
	path string
	name string
}

func newRefGraph(ws *workspace.Workspace, entries []*pvf.Entry) *refGraph {
	g := &refGraph{
		paths:  make([]string, len(entries)),
		byPath: make(map[string]int32, len(entries)), byName: make(map[string][]int32, len(entries)/2),
		animDirs: make(map[string][]int32), exts: make(map[string]bool),
		referenced: make([]atomic.Bool, len(entries)),
	}
	for i, e := range entries {
		p, id := e.Path, int32(i)
		g.paths[i] = p
		g.byPath[p] = id
		dir, name := path.Split(p)
		g.byName[name] = append(g.byName[name], id)
		g.exts[path.Ext(p)] = true
		if strings.HasPrefix(p, "equipment/") && strings.Contains(name, ".ani") {
			d := path.Base(dir)
			g.animDirs[d] = append(g.animDirs[d], id)
		}
	}
	delete(g.exts, "")
	st := ws.StringTable()
	g.strs = make([]refString, st.Count())
	for i := range g.strs {
		s, _ := st.Get(i)
		if s == "" || len(s) > 260 {
			continue
		}
		s = pvf.NormalizePath(s)
		if g.exts[path.Ext(s)] {
			g.strs[i].path = s
		} else if g.animDirs[path.Base(s)] != nil {
			g.strs[i].name = path.Base(s)
		}
	}
	return g
}

type refWorker struct {
	g    *refGraph
	used []bool
}

func (w *refWorker) visit(i int, raw []byte) {
	g, src := w.g, w.g.paths[i]
	dir := path.Dir(src)
	if pvf.IsBinaryScript(raw) {
		equipment := strings.HasPrefix(src, "equipment/")
		eachStringToken(raw, func(t pvf.ScriptType, idx uint32) {
			if int64(idx) >= int64(len(g.strs)) {
				return
			}
			if w.used != nil {
				w.used[idx] = true
			}
			if t == pvf.TokenSection {
				return
			}
			s := &g.strs[idx]
			if s.path != "" {
				g.resolve(int32(i), dir, s.path)
			}
			if equipment && s.name != "" {

				for _, id := range g.animDirs[s.name] {
					g.mark(int32(i), id)
				}
			}
		})
		return
	}
	if isText(raw) {
		for _, s := range quotedStrings(raw) {
			p := pvf.NormalizePath(strings.ReplaceAll(s, `\\`, `\`))
			if !g.exts[path.Ext(p)] || g.resolve(int32(i), dir, p) {
				continue
			}

			for _, id := range g.byName[path.Base(p)] {
				if strings.HasSuffix(g.paths[id], "/"+p) {
					g.mark(int32(i), id)
				}
			}
		}
	}
}

func (g *refGraph) resolve(src int32, dir, p string) bool {
	found := false
	try := func(candidate string) {
		if id, ok := g.byPath[candidate]; ok {
			g.mark(src, id)
			found = true
		}
	}
	clean := strings.Contains(p, "./") || strings.Contains(p, "//")
	join := func(d string) string {
		if clean {
			return strings.TrimPrefix(path.Join(d, p), "../")
		}
		if d == "" {
			return p
		}
		return d + "/" + p
	}
	for d := dir; d != "." && d != ""; {
		try(join(d))
		i := strings.LastIndexByte(d, '/')
		if i < 0 {
			break
		}
		d = d[:i]
	}
	try(join(""))
	if dir != "." {
		for strings.HasPrefix(p, "../") || strings.HasPrefix(p, "./") {
			_, p, _ = strings.Cut(p, "/")
		}
		for _, id := range g.byName[path.Base(p)] {
			if f := g.paths[id]; len(f) > len(dir)+len(p) && strings.HasPrefix(f, dir) && f[len(dir)] == '/' && strings.HasSuffix(f, p) && f[len(f)-len(p)-1] == '/' {
				g.mark(src, id)
				found = true
			}
		}
	}
	return found
}

func (g *refGraph) mark(src, target int32) {
	if src != target && !g.referenced[target].Load() {
		g.referenced[target].Store(true)
	}
}

func (g *refGraph) markDerived() {
	for i, p := range g.paths {
		if !strings.HasSuffix(p, ".als") && !strings.Contains(p, ".[") {
			continue
		}
		base := variantTag.ReplaceAllString(strings.TrimSuffix(p, ".als"), "")
		if id, ok := g.byPath[base]; ok && g.referenced[id].Load() {
			g.referenced[i].Store(true)
		}
	}
}

var variantTag = regexp.MustCompile(`\.\[[a-z]+\]`)

func isText(raw []byte) bool { return slices.Index(raw, 0) < 0 }

func quotedStrings(raw []byte) []string {
	var out []string
	for i := 0; i < len(raw); i++ {
		q := raw[i]
		if q != '"' && q != '`' {
			continue
		}
		for j := i + 1; j < len(raw) && raw[j] != '\n'; j++ {
			if raw[j] == q {
				if j > i+1 && j-i < 260 {
					out = append(out, string(raw[i+1:j]))
				}
				i = j
				break
			}
		}
	}
	return out
}

func findZombies(ws *workspace.Workspace, idx *index.Index, entries []*pvf.Entry) (zombies []ZombieLstEntry, warnings []string) {
	registry := map[string]string{}
	if idx != nil {
		for _, r := range idx.Registries() {
			registry[r.LstPath] = r.Key
		}
	}
	zombies = []ZombieLstEntry{}
	for _, e := range entries {
		if !strings.HasSuffix(e.Path, ".lst") {
			continue
		}
		raw, err := ws.ReadFile(e.Path)
		if err != nil {
			continue
		}
		rows, err := pvf.ParseLst(raw, e.Path, ws.StringTable(), ws.Encoding())
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", e.Path, err))
			continue
		}
		exists := func(r pvf.LstEntry) bool {
			return ws.Has(r.FullPath) || ws.Has(path.Clean(r.FullPath)) || ws.Has(r.RelPath)
		}
		alive := map[int32]bool{}
		for _, r := range rows {
			if exists(r) {
				alive[r.Code] = true
			}
		}
		for _, r := range rows {
			if !looksLikeFile(r.RelPath) || exists(r) {
				continue
			}
			z := ZombieLstEntry{LstPath: e.Path, Registry: registry[e.Path], Code: r.Code, RelPath: r.RelPath, FullPath: r.FullPath}
			switch {
			case e.Path == "n_string.lst":
				z.Locked = "entries of n_string.lst are addressed by position"
			case alive[r.Code]:
				z.Locked = fmt.Sprintf("code %d is also registered for an existing file", r.Code)
			}
			zombies = append(zombies, z)
		}
	}
	slices.SortStableFunc(zombies, func(a, b ZombieLstEntry) int {
		return cmp.Or(strings.Compare(a.LstPath, b.LstPath), cmp.Compare(a.Code, b.Code))
	})
	return zombies, warnings
}

func looksLikeFile(s string) bool {
	x := path.Ext(pvf.NormalizePath(s))
	return len(x) >= 2 && len(x) <= 8 && x[1] >= 'a' && x[1] <= 'z' && !strings.Contains(x, " ")
}

func countUnusedStrings(ws *workspace.Workspace, workers []*refWorker, rep *PVFHealthReport) error {
	raw, err := ws.ReadFile(stringTablePath)
	if err != nil || len(raw) < 8 {
		return nil
	}
	n := int(binary.LittleEndian.Uint32(raw))
	if n < 0 || n > (len(raw)-8)/4 {
		return fmt.Errorf("%s: %d entries do not fit in %d bytes", stringTablePath, n, len(raw))
	}
	rep.StringCount = n
	for i := range n {
		if slices.ContainsFunc(workers, func(w *refWorker) bool { return i < len(w.used) && w.used[i] }) {
			continue
		}
		from, to := binary.LittleEndian.Uint32(raw[4+i*4:]), binary.LittleEndian.Uint32(raw[8+i*4:])
		rep.UnusedStringCount++
		rep.UnusedStringBytes += int64(to) - int64(from) + 4
	}
	return nil
}

type LstRef struct {
	LstPath string `json:"lst_path"`
	Code    int32  `json:"code"`
}

type PVFSlimRequest struct {
	Orphans []string `json:"orphans,omitempty"`
	Zombies []LstRef `json:"zombies,omitempty"`

	ForceProtected bool `json:"force_protected,omitempty"`

	ExtraKeepPrefixes []string `json:"extra_keep_prefixes,omitempty"`
	ExtraKeepPaths    []string `json:"extra_keep_paths,omitempty"`

	Note   string `json:"note,omitempty"`
	DryRun bool   `json:"dry_run,omitempty"`

	Progress func(done, total int) `json:"-"`
}

type SlimSkip struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type PVFSlimResult struct {
	DryRun         bool       `json:"dry_run"`
	Deleted        []string   `json:"deleted"`
	ZombiesRemoved []LstRef   `json:"zombies_removed"`
	Skipped        []SlimSkip `json:"skipped,omitempty"`
	ReclaimedBytes int64      `json:"reclaimed_bytes"`
	OpIDs          []string   `json:"op_ids,omitempty"`
}

func ApplyPVFSlim(ws *workspace.Workspace, req PVFSlimRequest) (*PVFSlimResult, error) {
	if ws == nil {
		return nil, errors.New("workspace is required")
	}
	if len(req.Orphans) == 0 && len(req.Zombies) == 0 {
		return nil, errors.New("nothing selected: list orphans or zombies to remove")
	}
	rules := append(DefaultPVFProtectedRules(), userRules(req.ExtraKeepPrefixes, req.ExtraKeepPaths)...)
	var selected, refused []string
	for _, p := range req.Orphans {
		p = pvf.NormalizePath(p)
		if p == stringTablePath {
			return nil, fmt.Errorf("%s cannot be deleted", stringTablePath)
		}
		if r, ok := protection(rules, p); ok && !req.ForceProtected {
			refused = append(refused, fmt.Sprintf("%s (%s)", p, r.Reason))
		}
		selected = append(selected, p)
	}
	if n := len(refused); n > 0 {
		return nil, fmt.Errorf("%d selected files are protected, nothing was staged: %s", n, strings.Join(refused[:min(n, 5)], "; "))
	}
	slices.Sort(selected)
	selected = slices.Compact(selected)

	res := &PVFSlimResult{DryRun: req.DryRun, Deleted: []string{}, ZombiesRemoved: []LstRef{}}
	skip := func(p, reason string) { res.Skipped = append(res.Skipped, SlimSkip{p, reason}) }

	var deletions []string
	if len(selected) > 0 {
		entries := ws.Entries()
		g := newRefGraph(ws, entries)
		if warnings := scanFiles(ws, entries, func() func(int, []byte) { return (&refWorker{g: g}).visit }); len(warnings) > 0 {
			return nil, fmt.Errorf("cannot verify the selection, nothing was staged: %s", warnings[0])
		}
		g.markDerived()
		for _, p := range selected {
			id, ok := g.byPath[p]
			switch {
			case !ok:
				skip(p, "file does not exist")
			case g.referenced[id].Load():
				skip(p, "file is referenced")
			default:
				deletions = append(deletions, p)
				res.ReclaimedBytes += int64(entries[id].BlockLen() + len(entries[id].NameBytes) + 20)
			}
		}
	}

	patches := map[string][]pvf.LstPatchOp{}
	var lists []string
	if len(req.Zombies) > 0 {
		zombies, _ := findZombies(ws, nil, ws.Entries())
		locked := make(map[LstRef]string, len(zombies))
		for _, z := range zombies {
			locked[LstRef{z.LstPath, z.Code}] = z.Locked
		}
		seen := map[LstRef]bool{}
		for _, r := range req.Zombies {
			r.LstPath = pvf.NormalizePath(r.LstPath)
			if seen[r] {
				continue
			}
			seen[r] = true
			label := fmt.Sprintf("%s: %d", r.LstPath, r.Code)
			if reason, dead := locked[r]; !dead {
				skip(label, "not a registration of a missing file")
				continue
			} else if reason != "" {
				skip(label, reason)
				continue
			}
			if patches[r.LstPath] == nil {
				lists = append(lists, r.LstPath)
			}
			patches[r.LstPath] = append(patches[r.LstPath], pvf.LstPatchOp{Action: "delete", Code: r.Code})
		}
	}

	if req.DryRun {
		res.Deleted = append(res.Deleted, deletions...)
		for _, l := range lists {
			for _, op := range patches[l] {
				res.ZombiesRemoved = append(res.ZombiesRemoved, LstRef{l, op.Code})
			}
		}
		return res, nil
	}

	note := cmp.Or(req.Note, "PVF slimming")
	before := len(ws.History())
	finish := func(err error) (*PVFSlimResult, error) {
		for _, op := range ws.History()[before:] {
			res.OpIDs = append(res.OpIDs, op.ID)
		}
		return res, err
	}
	for _, l := range lists {
		if err := ws.StagePatchLst(l, patches[l], note); err != nil {
			return finish(fmt.Errorf("clean %s: %w", l, err))
		}
		for _, op := range patches[l] {
			res.ZombiesRemoved = append(res.ZombiesRemoved, LstRef{l, op.Code})
		}
	}
	if len(deletions) > 0 {
		if err := ws.StageDeleteBatch(deletions, note); err != nil {
			return finish(fmt.Errorf("delete %d orphan files: %w", len(deletions), err))
		}
		res.Deleted = append(res.Deleted, deletions...)
		if req.Progress != nil {
			req.Progress(len(deletions), len(deletions))
		}
	}
	return finish(nil)
}
