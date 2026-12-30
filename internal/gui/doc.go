package gui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/presenter"
	"pvfforge/internal/pvf"
)

type doc struct {
	path string
	item *ui.Signal[*presenter.ItemView]
	icon *ui.Bitmap

	st      *editor.State
	buf     *editor.Buffer
	base    *editor.Buffer
	vsRef   *ui.Signal[bool]
	refText *ui.Signal[string]
	hasRef  *ui.Signal[bool]
	saved   *ui.Signal[int]
	errs    *ui.Signal[[]pvf.CompileError]
	saveErr *ui.Signal[string]

	card      cardState
	refs      refsState
	editor    *docEditor
	ani       *docAniPlayer
	stopFlash func()
}

type refsState struct {
	rows    *ui.Signal[[]refRow]
	loading *ui.Signal[bool]
	done    *ui.Signal[bool]
	sel     *ui.Signal[int]
}

type refRow struct {
	index.ReferenceHit
	n int
}

func (a *App) newDoc(item *presenter.ItemView) *doc {
	d := &doc{
		path: item.Path, item: ui.NewSignal(item),
		buf: editor.NewBuffer(item.Text), base: editor.NewBuffer(item.Base),
		vsRef: ui.NewSignal(false), refText: ui.NewSignal(""), hasRef: ui.NewSignal(false),
		saved: ui.NewSignal(0), errs: ui.NewSignalFunc[[]pvf.CompileError](nil, nil), saveErr: ui.NewSignal(""),
		card: newCardState(),
		refs: refsState{
			rows: ui.NewSignalFunc[[]refRow](nil, nil), loading: ui.NewSignal(false), done: ui.NewSignal(false), sel: ui.NewSignal(0),
		},
	}
	lang := languageFor(item.Path, item.IsScript || item.IsBinaryANI)
	d.buf.SetLanguage(lang)
	d.base.SetLanguage(lang)
	d.st = &editor.State{Buffer: d.buf, DiffBase: d.base, Theme: a.codeTheme, Font: codeFont(goos), Label: "代码"}
	d.st.OnHover = func(r editor.HoverRequest) { a.explainTag(d, r) }
	d.icon = iconBitmap(item)
	d.editor, d.ani = newDocEditor(a, d), newDocAniPlayer(a, item.Path)
	return d
}

func iconBitmap(item *presenter.ItemView) *ui.Bitmap {
	if item == nil || item.Icon == nil {
		return nil
	}
	return ui.NewBitmap(item.Icon).Pixelated()
}

func (d *doc) modified() bool {
	d.saved.Get()
	d.st.Version()
	return d.buf.Modified()
}

func (d *doc) reset(text string) {
	d.buf.Reset(text)
	d.saved.Update(func(n int) int { return n + 1 })
	d.errs.Set(nil)
	d.saveErr.Set("")
	d.st.SetDiagnostics(d.st.Version(), nil)
}

func (d *doc) markSaved(at editor.Snapshot) {
	d.buf.MarkSavedAt(at)
	d.saved.Update(func(n int) int { return n + 1 })
}

func (d *doc) setItem(item *presenter.ItemView) {
	if !d.buf.Modified() && editor.NewBuffer(item.Text).String() != d.buf.String() {
		d.reset(item.Text)
	}
	d.st.ReadOnly = item.ANITextLoss != ""
	d.icon = iconBitmap(item)
	d.item.Set(item)
	d.rebase()
	d.editor.sync(item)
	d.syncCreatureMotion(item)
}

func (d *doc) syncCreatureMotion(item *presenter.ItemView) {
	if item == nil || item.Tooltip == nil || item.Tooltip.Creature == nil {
		return
	}
	motions := item.Tooltip.Creature.Motions
	cur := d.card.creMotion.Peek()
	valid := false
	first := ""
	for _, m := range motions {
		if m.Path == "" {
			continue
		}
		if first == "" {
			first = m.Path
		}
		if m.Path == cur {
			valid = true
		}
	}
	target := cur
	if !valid {
		target = first
	}
	if target == "" {
		return
	}
	d.ani.origin.Set(false)
	d.ani.loop.Set(true)
	if d.card.creMotion.Peek() != target {
		d.card.creMotion.Set(target)
	}
	if d.ani.file != target || d.ani.view.Peek() == nil {
		d.ani.loadFile(target)
	}
}

func (d *doc) unsaved() bool { return d.buf.Modified() || d.editor.dirty.Peek() }

func (d *doc) setRef(text string, ok bool) {
	d.refText.Set(text)
	d.hasRef.Set(ok)
	if !ok {
		d.vsRef.Set(false)
	}
}

func (d *doc) rebase() {
	text := d.item.Peek().Base
	if d.vsRef.Peek() {
		text = d.refText.Peek()
	}
	if want := editor.NewBuffer(text).String(); want != d.base.String() {
		d.base.Reset(text)
		d.st.Refresh()
	}
}

func (a *App) drafts() []string {
	var out []string
	for p, d := range a.browse.docs {
		if d.unsaved() {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

// applyDrafts stages the drafts of paths one after another and then calls done. It stops at the first
// one that cannot be staged and shows it.
func (a *App) applyDrafts(paths []string, done func()) {
	if len(paths) == 0 {
		done()
		return
	}
	d := a.browse.docs[paths[0]]
	next := func(ok bool) {
		if ok {
			a.applyDrafts(paths[1:], done)
			return
		}
		reason, tab := d.editor.err.Peek(), tabPreview
		if d.buf.Modified() {
			tab = tabCode
			if reason == "" {
				reason = d.saveErr.Peek()
			}
		}
		a.browse.tab.Set(tab)
		a.jump(d.path)
		a.fail("没有退出，有修改未能应用", fmt.Errorf("%s\n%s", d.path, reason))
	}
	switch {
	case d == nil || !d.unsaved():
		a.applyDrafts(paths[1:], done)
	case d.editor.dirty.Peek():
		d.editor.saveThen(next)
	default:
		a.saveCodeThen(d, next)
	}
}

func (a *App) choose(path string) {
	if d := a.browse.cur.Peek(); path == "" || d != nil && d.path == path && a.browse.loading.Peek() == "" {
		return
	}
	a.open(path, true)
}

func (a *App) open(path string, remember bool) {
	b := &a.browse
	b.openSeq++
	seq := b.openSeq
	b.loading.Set(path)
	a.bg(func() func() {
		item, err := a.p.LoadItem(path)
		refText, hasRef := a.p.RefText(path)
		return func() {
			if seq != b.openSeq {
				return
			}
			b.loading.Set("")
			if err != nil {
				a.fail("无法打开文件", err)
				return
			}
			a.show(item, refText, hasRef, remember)
		}
	})
}

func (a *App) show(item *presenter.ItemView, refText string, hasRef, remember bool) {
	b := &a.browse
	prev := b.cur.Peek()
	if prev != nil && prev.path != item.Path {
		if !prev.unsaved() {
			delete(b.docs, prev.path)
		}
		if remember {
			entry := navEntry{
				path:   prev.path,
				cat:    b.cat.Peek(),
				query:  b.query.Peek(),
				rarity: b.rarity.Peek(),
				mode:   b.mode.Peek(),
			}
			b.back.Update(func(v []navEntry) []navEntry {
				v = append(slices.Clone(v), entry)
				return v[max(0, len(v)-50):]
			})
		}
	}
	d := b.docs[item.Path]
	if d == nil {
		d = a.newDoc(item)
		b.docs[item.Path] = d
	}
	d.setRef(refText, hasRef)
	d.setItem(item)
	b.cur.Set(d)

	b.selNode.Set(item.Path)
	a.revealInList(item)
}

func isBusinessCategory(c domain.Category) bool {
	for _, bc := range domain.AllBusinessCategories {
		if bc == c {
			return true
		}
	}
	return false
}

func (a *App) revealInList(item *presenter.ItemView) {
	b := &a.browse
	if item == nil || b.mode.Peek() != modeItems {
		return
	}

	for i, r := range b.rows.Peek() {
		if r.Path == item.Path {
			fromExternal := rowPath(b.selRow.Peek()) != item.Path || b.wantRow == item.Path
			b.wantRow = ""
			if b.selRow.Peek() != r.key {
				b.selRow.Set(r.key)
			}
			if fromExternal {
				idx := i
				a.c.Post(func() {
					if b.tableRows != nil {
						b.tableRows.ScrollTo(idx, s.Center, ui.Smooth)
					}
				})
			}
			return
		}
	}

	targetCat := item.Category
	if !isBusinessCategory(targetCat) {
		return
	}
	b.navSeq++
	seq := b.navSeq
	curCat := b.cat.Peek()
	curQuery := strings.TrimSpace(b.query.Peek())
	curRarity := b.rarity.Peek()

	a.bg(func() func() {

		q := index.SearchQuery{Category: targetCat, Query: curQuery}
		if categoryHasRarity(targetCat) {
			if r, err := strconv.Atoi(curRarity); err == nil {
				q.Rarity = &r
			}
		}
		pos, ok := a.p.LocateItem(q, item.Path)
		clearFilter := false
		if !ok {

			pos, ok = a.p.LocateItem(index.SearchQuery{Category: targetCat}, item.Path)
			clearFilter = ok
		}
		if !ok {
			return func() {}
		}
		return func() {
			if seq != b.navSeq {
				return
			}
			b.wantRow = item.Path
			needLimit := max(pageRows, pos+200)
			if needLimit > b.limit {
				b.limit = needLimit
			}
			changed := false
			if clearFilter {
				if b.query.Peek() != "" {
					b.query.Set("")
					changed = true
				}
				if b.rarity.Peek() != "" {
					b.rarity.Set("")
					changed = true
				}
			}
			if curCat != targetCat {
				if !categoryHasRarity(targetCat) && b.rarity.Peek() != "" {
					b.rarity.Set("")
				}
				b.cat.Set(targetCat)
				changed = true
			}
			if !changed {
				a.search()
			}
		}
	})
}

func (a *App) jump(path string) {
	a.page.Set(pageBrowse)
	if path != "" {
		a.choose(path)
	}
}

func (a *App) jumpToCodeSpan(d *doc, span domain.LineSpan) {
	if d == nil || span.StartLine <= 0 {
		return
	}
	if d.buf.Modified() {
		a.c.Toast("代码视图有未保存的修改，请先保存或还原后再定位行号")
		return
	}
	a.browse.tab.Set(tabCode)
	a.c.Post(func() {
		maxLine := max(d.buf.LineCount()-1, 0)
		first := min(max(span.StartLine-1, 0), maxLine)
		last := min(max(span.EndLine-1, first), maxLine)
		d.st.GoTo(editor.Pos{Line: first})
		d.st.LineBackgrounds = []editor.LineBackground{{
			First: first, Last: last, Color: s.Palette.Accent.Alpha(0.16),
		}}
		d.st.Refresh()
		if d.stopFlash != nil {
			d.stopFlash()
		}
		d.stopFlash = a.c.After(2500*time.Millisecond, func() {
			d.st.LineBackgrounds = nil
			d.st.Refresh()
		})
	})
}

func (a *App) goBack() {
	b := &a.browse
	v := b.back.Peek()
	if len(v) == 0 {
		return
	}
	entry := v[len(v)-1]
	b.back.Set(slices.Clone(v[:len(v)-1]))

	b.wantRow = entry.path
	b.mode.Set(entry.mode)
	if b.query.Peek() != entry.query {
		b.query.Set(entry.query)
	}
	if b.rarity.Peek() != entry.rarity {
		b.rarity.Set(entry.rarity)
	}
	if b.cat.Peek() != entry.cat {
		b.cat.Set(entry.cat)
	}
	a.open(entry.path, false)
}

func (a *App) reloadDocs() {
	b := &a.browse
	for path, d := range b.docs {
		a.bg(func() func() {
			item, err := a.p.LoadItem(path)
			refText, hasRef := a.p.RefText(path)
			return func() {
				switch {
				case b.docs[path] != d:
				case err != nil:
					delete(b.docs, path)
					if b.cur.Peek() == d {
						b.cur.Set(nil)
					}
				default:
					d.setRef(refText, hasRef)
					d.setItem(item)
				}
			}
		})
	}
}

func (a *App) edit(d *doc, work func() (*presenter.ItemView, error), failed func(error), done func(), then func(ok bool)) {
	if a.busy() {
		then(false)
		return
	}
	a.saving.Set(true)
	a.bg(func() func() {
		item, err := work()
		return func() {
			a.saving.Set(false)
			if err != nil {
				failed(err)
				then(false)
				return
			}
			done()
			d.setItem(item)
			a.stagingChanged()
			then(true)
		}
	})
}
