package gui

import (
	"fmt"
	"image"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/presenter"
)

type docEditor struct {
	a *App
	d *doc

	kind  *ui.Signal[string]
	model any
	text  string
	seq   int

	loaded  *ui.Signal[int]
	tick    *ui.Signal[int]
	edits   *ui.Signal[int]
	dirty   *ui.Signal[bool]
	stale   *ui.Signal[bool]
	loading *ui.Signal[bool]
	err     *ui.Signal[string]
	loadErr string
	notice  string

	ro      []string
	invalid map[*int]string
	prices  map[int32]bool

	page  map[string]int
	sel   map[string]int
	mark  string
	click diagramClick
	texts map[string]*ui.Signal[string]

	tree *presenter.SkillTreeView

	bitmaps map[*image.NRGBA]*ui.Bitmap
	folded  map[string]string
}

func newDocEditor(a *App, d *doc) *docEditor {
	return &docEditor{
		a: a, d: d, kind: ui.NewSignal(""),
		loaded: ui.NewSignal(0), tick: ui.NewSignal(0), edits: ui.NewSignal(0),
		dirty: ui.NewSignal(false), stale: ui.NewSignal(false), loading: ui.NewSignal(false), err: ui.NewSignal(""),
		invalid: map[*int]string{}, prices: map[int32]bool{},
		page: map[string]int{}, sel: map[string]int{}, texts: map[string]*ui.Signal[string]{},
		bitmaps: map[*image.NRGBA]*ui.Bitmap{}, folded: map[string]string{},
	}
}

var editorTitles = map[string]string{
	presenter.EditorGiftBox: "礼盒 / 随机盒", presenter.EditorShop: "NPC 商店", presenter.EditorCeraShop: "点券商城",
	presenter.EditorIndependentDrop: "独立掉落", presenter.EditorWorldDrop: "世界掉落", presenter.EditorMonsterDrop: "怪物掉落",
	presenter.EditorHellParty: "深渊派对", presenter.EditorQuest: "任务", presenter.EditorDungeon: "副本",
	presenter.EditorTown: "城镇", presenter.EditorMap: "地图", presenter.EditorSkill: "技能",
}

func withCard(kind string) bool {
	switch kind {
	case "", presenter.EditorGiftBox, presenter.EditorMonsterDrop, presenter.EditorQuest, presenter.EditorSkill:
		return true
	}
	return false
}

func (e *docEditor) sync(it *presenter.ItemView) {
	kind := presenter.EditorKind(it.Path, it.Category, it.Sections)
	if it.TextErr != "" {
		kind = ""
	}
	e.kind.Set(kind)
	switch {
	case kind == "":
		return
	case kind == presenter.EditorANI:
		e.d.ani.load()
		return
	case e.dirty.Peek():
		e.stale.Set(it.Text != e.text)
		return
	}
	e.load(it)
}

func (e *docEditor) load(it *presenter.ItemView) {
	e.seq++
	seq, kind, p := e.seq, e.kind.Peek(), e.a.p
	e.loading.Set(true)
	e.a.bg(func() func() {
		model, file, err := loadEditorModel(p, kind, it.Path)
		return func() {
			if seq != e.seq {
				return
			}
			e.loading.Set(false)
			e.model, e.text, e.loadErr, e.tree = model, it.Text, "", nil
			e.ro, e.notice = file.ReadOnly, file.Notice
			if err != nil {
				e.model, e.loadErr = nil, err.Error()
			}
			clear(e.invalid)
			clear(e.prices)
			clear(e.bitmaps)
			e.stale.Set(false)
			e.loaded.Update(func(n int) int { return n + 1 })
		}
	})
}

func loadEditorModel(p *presenter.Presenter, kind, file string) (any, presenter.EditorFile, error) {
	switch kind {
	case presenter.EditorGiftBox:
		if v, err := p.LoadGiftBox(file); err != nil {
			return nil, presenter.EditorFile{}, err
		} else {
			return v, v.EditorFile, nil
		}
	case presenter.EditorShop:
		if v, err := p.LoadShop(file); err != nil {
			return nil, presenter.EditorFile{}, err
		} else {
			return v, v.EditorFile, nil
		}
	case presenter.EditorCeraShop:
		if v, err := p.LoadCeraShop(file); err != nil {
			return nil, presenter.EditorFile{}, err
		} else {
			return v, v.EditorFile, nil
		}
	case presenter.EditorIndependentDrop, presenter.EditorWorldDrop, presenter.EditorMonsterDrop, presenter.EditorHellParty:
		if v, err := p.LoadDropTable(file); err != nil {
			return nil, presenter.EditorFile{}, err
		} else {
			return v, v.EditorFile, nil
		}
	case presenter.EditorQuest:
		if v, err := p.LoadQuest(file); err != nil {
			return nil, presenter.EditorFile{}, err
		} else {
			return v, v.EditorFile, nil
		}
	case presenter.EditorDungeon:
		if v, err := p.LoadDungeon(file); err != nil {
			return nil, presenter.EditorFile{}, err
		} else {
			return v, v.EditorFile, nil
		}
	case presenter.EditorTown:
		if v, err := p.LoadTown(file); err != nil {
			return nil, presenter.EditorFile{}, err
		} else {
			return v, v.EditorFile, nil
		}
	case presenter.EditorMap:
		if v, err := p.LoadMap(file); err != nil {
			return nil, presenter.EditorFile{}, err
		} else {
			return v, v.EditorFile, nil
		}
	case presenter.EditorSkill:
		if v, err := p.LoadSkill(file); err != nil {
			return nil, presenter.EditorFile{}, err
		} else {
			return v, v.EditorFile, nil
		}
	}
	return nil, presenter.EditorFile{}, fmt.Errorf("没有 %s 的可视化编辑器", file)
}

func (e *docEditor) locked() bool { return e.loading.Peek() || e.a.saving.Peek() }

func (e *docEditor) touch() {
	e.dirty.Set(true)
	e.err.Set("")
	e.edits.Update(func(n int) int { return n + 1 })
}

func (e *docEditor) redraw() { e.tick.Update(func(n int) int { return n + 1 }) }

func (e *docEditor) change() {
	e.touch()
	e.redraw()
}

func (e *docEditor) revert() {
	if e.locked() {
		return
	}
	e.dirty.Set(false)
	e.stale.Set(false)
	e.err.Set("")
	e.load(e.d.item.Peek())
}

func (e *docEditor) save() { e.saveThen(func(bool) {}) }

func (e *docEditor) saveThen(then func(ok bool)) {
	if !e.dirty.Peek() || e.loading.Peek() || e.a.busy() {
		then(false)
		return
	}
	switch {
	case e.d.buf.Modified():
		e.err.Set("代码视图中有未保存的修改，请先保存或还原。")
		then(false)
		return
	case e.stale.Peek():
		e.err.Set("文件已在别处修改，请先放弃这里的修改并重新载入。")
		then(false)
		return
	case len(e.invalid) > 0:
		var names []string
		for _, n := range e.invalid {
			names = append(names, n)
		}
		slices.Sort(names)
		e.err.Set("这些栏位不是有效的数字：" + strings.Join(slices.Compact(names), "、"))
		then(false)
		return
	}
	e.err.Set("")
	p, file, text, model := e.a.p, e.d.path, e.text, e.model
	shop, _ := model.(*presenter.ShopView)
	prices := map[string]domain.ItemPriceData{}
	if shop != nil {
		for code := range e.prices {
			if price, r := shop.Prices[code], shop.Items[code]; price != nil && r.Known() {
				prices[r.Path] = *price
			}
		}
	}
	e.a.edit(e.d, func() (*presenter.ItemView, error) {
		if err := p.CheckUnchanged(file, text); err != nil {
			return nil, err
		}
		for item, price := range prices {
			if _, err := p.SaveItemPrice(item, price, ""); err != nil {
				return nil, err
			}
		}
		return saveEditorModel(p, file, model)
	}, func(err error) {
		e.err.Set("未能应用：" + err.Error())
		if len(prices) > 0 {
			e.a.stagingChanged()
		}
	}, func() { e.dirty.Set(false) }, then)
}

func saveEditorModel(p *presenter.Presenter, file string, model any) (*presenter.ItemView, error) {
	switch v := model.(type) {
	case *presenter.GiftBoxView:
		return p.SaveGiftBox(file, v.Data, "")
	case *presenter.ShopView:
		return p.SaveShop(file, v.Data, "")
	case *presenter.CeraShopView:
		return p.SaveCeraShop(file, v.Data, "")
	case *presenter.DropTable:
		return p.SaveDropTable(file, *v, "")
	case *presenter.QuestView:
		return p.SaveQuest(file, v.Data, "")
	case *presenter.DungeonView:
		return p.SaveDungeon(file, v.Data, "")
	case *presenter.TownView:
		return p.SaveTown(file, v.Data, "")
	case *presenter.MapView:
		return p.SaveMap(file, v.Data, "")
	case *presenter.SkillView:
		return p.SaveSkill(file, v.Data, "")
	}
	return nil, fmt.Errorf("没有可保存的内容")
}

func editorBanner(text string, c s.Color, action func()) {
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(12), s.Padding(8, 16), s.Align(s.Center),
		s.Background(c.Alpha(0.12)), s.BorderWidth(0, 0, 1, 0), s.BorderColor(c.Alpha(0.35))).Children(func() {
		ui.Text(text).Style(s.Grow(1), s.MinWidth(0), s.LineHeight(1.5)).Selectable()
		if action != nil {
			action()
		}
	})
}

func (e *docEditor) bar(kind string) {
	ui.Shortcut(ui.Cmd, ui.KeyS, e.save)
	ui.Row().Style(stToolbar).Children(func() {
		ui.Text("可视化编辑 · "+editorTitles[kind]).Style(stOneLine, s.FontWeight(s.Semibold))
		ui.Show(e.dirty, func() { tag("有未应用的修改", s.Hex("#7FB2FF")) })
		ui.Show(func() bool { return e.loading.Get() || e.a.saving.Get() }, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
		ui.Spacer()
		ui.Button("放弃修改").OnClick(e.revert).Disabled(func() bool { return !e.dirty.Get() || e.a.saving.Get() }).Style(s.NoShrink(true))
		ui.PrimaryButton("应用到暂存区").Tooltip("Ctrl/Cmd + S").OnClick(e.save).Style(s.NoShrink(true)).
			Disabled(func() bool { return !e.dirty.Get() || e.loading.Get() || e.a.saving.Get() })
	})
	ui.Show(func() bool { return e.err.Get() != "" }, func() {
		ui.Row().Label("编辑器错误").Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(12), s.Padding(8, 16), s.Align(s.Center),
			s.Background(s.Hex("#241719"))).Children(func() {
			ui.Text(e.err).Style(s.Grow(1), s.MinWidth(0), s.LineHeight(1.5), s.TextColor(s.Palette.Danger)).Selectable()
		})
	})
	ui.Show(e.stale, func() {
		editorBanner("文件已在代码视图或别处修改，这里的修改基于旧内容，不能应用。", s.Palette.Warning, func() {
			ui.Button("放弃修改并重新载入").OnClick(e.revert)
		})
	})
	ui.DynamicOn(e.loaded.Get, func(int) {
		if e.notice != "" {
			editorBanner(e.notice, s.Palette.Warning, nil)
		}
	})
}

func (e *docEditor) content() {
	ui.DynamicOn(e.loaded.Get, func(n int) {
		if n == 0 {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(40)).Children(func() { ui.Spinner() })
			return
		}
		if e.model == nil {
			e.section("无法解析这个文件", "", nil, func() {
				ui.Text(e.loadErr).Style(stMuted, s.LineHeight(1.6)).Selectable()
				ui.Button("打开代码视图").OnClick(func() { e.a.browse.tab.Set(tabCode) })
			})
			return
		}
		box := ui.Column().Label("可视化编辑器").Style(s.Width(s.Fill), s.Gap(14))
		box.Disabled(func() bool { return e.loading.Get() || e.a.saving.Get() }).DimDisabled(false)
		box.Children(func() {
			switch v := e.model.(type) {
			case *presenter.GiftBoxView:
				e.region(func() { e.giftBox(v) })
			case *presenter.ShopView:
				e.region(func() { e.shop(v) })
			case *presenter.CeraShopView:
				e.ceraShop(v)
			case *presenter.DropTable:
				e.drops(v)
			case *presenter.QuestView:
				e.region(func() { e.quest(v) })
			case *presenter.DungeonView:
				e.region(func() { e.dungeon(v) })
			case *presenter.TownView:
				e.region(func() { e.town(v) })
			case *presenter.MapView:
				e.region(func() { e.mapRoom(v) })
			case *presenter.SkillView:
				e.region(func() { e.skill(v) })
			}
		})
	})
}

func (e *docEditor) region(fn func()) {
	ui.DynamicOn(e.tick.Get, func(int) { ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(fn) })
}

func (e *docEditor) isReadOnly(tags []string) bool {
	return slices.ContainsFunc(e.ro, func(key string) bool {
		return slices.ContainsFunc(tags, func(t string) bool { return strings.Contains(strings.ToLower(key), t) })
	})
}

func (e *docEditor) section(title, hint string, tags []string, body func()) {
	locked := e.isReadOnly(tags)
	ui.Column().Label(title).Style(s.Width(s.Fill), s.Gap(8), s.Padding(12, 14), s.Background(colCard), s.BorderWidth(1),
		s.BorderColor(colCardLine), s.Radius(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Semibold), s.NoShrink(true), s.NoWrap(true))
			if locked {
				tag("只读", s.Hex("#E9B04A")).Tooltip("内容与标准格式不符，只能在代码视图中修改")
			}
			if len(tags) > 0 {
				ui.Text(strings.Join(tags, " ")).Style(stMono, stMuted, stOneLine)
			}
		})
		if hint != "" {
			ui.Text(hint).Style(stSmall, s.LineHeight(1.5))
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Disabled(locked).Children(body)
	})
}

func (e *docEditor) input(label, text string, set func(string) bool) ui.Element {
	sig, bad, last, key := ui.NewSignal(text), ui.NewSignal(false), text, new(int)
	ui.OnCleanup(func() { delete(e.invalid, key) })
	ui.Watch(sig.Get, func(v, _ string) {
		if v == last {
			return
		}
		last = v
		ok := set(v)
		if ok {
			delete(e.invalid, key)
		} else {
			e.invalid[key] = label
		}
		bad.Set(!ok)
		e.touch()
	})
	return ui.TextInput(sig).Label(label).Invalid(bad).Style(s.MinWidth(0))
}

func (e *docEditor) num(label string, v *int32, after ...func()) ui.Element {
	return e.input(label, strconv.Itoa(int(*v)), func(t string) bool {
		n, err := strconv.ParseInt(strings.TrimSpace(t), 10, 32)
		if err != nil {
			return false
		}
		*v = int32(n)
		for _, fn := range after {
			fn()
		}
		return true
	}).Style(s.Width(72), s.NoShrink(true))
}

func formatFloat(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'f', -1, 32)
}

func (e *docEditor) float(label string, v *float64) ui.Element {
	return e.input(label, formatFloat(*v), func(t string) bool {
		f, err := strconv.ParseFloat(strings.TrimSpace(t), 32)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return false
		}
		*v = f
		return true
	}).Style(s.Width(76), s.NoShrink(true))
}

func (e *docEditor) str(label string, v *string) ui.Element {
	return e.input(label, *v, func(t string) bool { *v = t; return true }).Style(s.Grow(1), s.MinWidth(0))
}

func (e *docEditor) area(label string, v *string) {
	start := strings.ReplaceAll(*v, "\r\n", "\n")
	sig, last := ui.NewSignal(start), start
	ui.Watch(sig.Get, func(t, _ string) {
		if t != last {
			last, *v = t, t
			e.touch()
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
		ui.Text(label).Style(stSmall)
		ui.TextArea(sig).Lines(2, 8).Label(label).Style(s.Width(s.Fill), s.LineHeight(1.6))
	})
}

func (e *docEditor) check(label string, on bool, set func(bool)) {
	sig, last := ui.NewSignal(on), on
	ui.Watch(sig.Get, func(v, _ bool) {
		if v != last {
			last = v
			set(v)
		}
	})
	ui.Checkbox(sig, label)
}

type option struct{ value, label string }

func optionLabel(options []option, value string) string {
	for _, o := range options {
		if o.value == value {
			return o.label
		}
	}
	return value
}

func (e *docEditor) pick(label string, v *string, options []option) ui.Element {
	values := make([]string, 0, len(options)+1)
	for _, o := range options {
		values = append(values, o.value)
	}
	if !slices.Contains(values, *v) {
		values = append(values, *v)
	}
	sig, last := ui.NewSignal(*v), *v
	ui.Watch(sig.Get, func(t, _ string) {
		if t != last {
			last, *v = t, t
			e.touch()
		}
	})
	return ui.SelectNamed(sig, values, func(v string) string {
		if name := optionLabel(options, v); name != v {
			return name + " " + v
		} else if v == "" {
			return "（未设置）"
		}
		return v
	}).Label(label).Style(s.MinWidth(120), s.NoShrink(true))
}

func fields(fn func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Wrap(true), s.Align(s.End)).Children(fn)
}

func labelled(label string, fn func()) {
	ui.Column().Style(s.Gap(3)).Children(func() {
		ui.Text(label).Style(stSmall, s.NoWrap(true))
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(fn)
	})
}

func (e *docEditor) numField(label string, v *int32) {
	labelled(label, func() { e.num(label, v) })
}

func (e *docEditor) strField(label string, v *string) {
	ui.Column().Style(s.Gap(3), s.Grow(1), s.Basis(200), s.MinWidth(0)).Children(func() {
		ui.Text(label).Style(stSmall, s.NoWrap(true))
		e.str(label, v).Style(s.Width(s.Fill))
	})
}

type col struct {
	title string
	width float32
}

const colDelete = 26

func listHead(cols ...col) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(0, 6)).Children(func() {
		for _, c := range cols {
			el := ui.Text(c.title).Style(s.FontSize(11), stMuted, stOneLine)
			if c.width > 0 {
				el.Style(s.Width(c.width), s.NoShrink(true))
			} else {
				el.Style(s.Grow(1), s.Basis(0))
			}
		}
	})
}

func listRow(marked bool, fn func()) ui.Element {
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(4, 6), s.Align(s.Center), s.Radius(4),
		s.Background(s.RGBA(255, 255, 255, 0.025)))
	if marked {
		row.Style(s.Background(colSelected))
	}
	return row.Children(fn)
}

func listEmpty(text string) { ui.Text(text).Style(stSmall, s.Padding(4, 6)) }

func (e *docEditor) smallButton(sign, label string, fn func()) ui.Element {
	return ui.ButtonBase().Label(label).Tooltip(label).OnClick(func() {
		if !e.locked() {
			fn()
		}
	}).Style(s.Width(colDelete), s.Height(24), s.NoShrink(true), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
		s.Hover(s.Background(s.RGBA(255, 255, 255, 0.10)))).Children(func() { ui.Text(sign).Style(stMuted) })
}

func (e *docEditor) deleteButton(what string, fn func()) {
	e.smallButton("✕", "删除"+what, func() {
		fn()
		e.change()
	})
}

func (e *docEditor) chips(label, key string, names []string) int {
	at := min(max(e.sel[key], 0), max(len(names)-1, 0))
	ui.Row().Label(label).Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
		for i, name := range names {
			b := ui.ButtonBase().Label(name).OnClick(func() {
				e.sel[key] = i
				e.redraw()
			}).AccessSelected(i == at).Style(s.Padding(4, 10), s.Radius(5), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(s.Palette.SurfaceHover)))
			if i == at {
				b.Style(s.Background(colSelected), s.BorderColor(s.Palette.Accent.Alpha(0.7)))
			}
			b.Children(func() { ui.Text(name).Style(s.NoWrap(true), s.FontSize(12)) })
		}
	})
	return at
}

func (e *docEditor) paged(key string, n, size int, row func(i int)) {
	pages := max(1, (n+size-1)/size)
	at := min(max(e.page[key], 0), pages-1)
	for i := at * size; i < min(n, (at+1)*size); i++ {
		row(i)
	}
	if pages == 1 {
		return
	}
	turn := func(to int) func() {
		return func() {
			e.page[key] = to
			e.redraw()
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Padding(4, 0, 0, 0)).Children(func() {
		ui.Button("上一页").Disabled(at == 0).OnClick(turn(at - 1))
		ui.Text(fmt.Sprintf("第 %d / %d 页 · 共 %s 条", at+1, pages, thousands(n))).Style(stSmall, s.NoWrap(true))
		ui.Button("下一页").Disabled(at == pages-1).OnClick(turn(at + 1))
	})
}

const lastPage = 1 << 30

func (e *docEditor) filter(key, placeholder string) {
	sig := e.texts[key]
	if sig == nil {
		sig = ui.NewSignal("")
		e.texts[key] = sig
	}
	ui.SearchField(sig).Placeholder(placeholder).Label(placeholder).Style(s.Width(s.Fill))
	last := sig.Peek()
	e.a.afterTyping(sig, func() {
		if v := sig.Peek(); v != last {
			last, e.page[key] = v, 0
			e.redraw()
		}
	})
}

func (e *docEditor) filterText(key string) string {
	if sig := e.texts[key]; sig != nil {
		return strings.TrimSpace(sig.Peek())
	}
	return ""
}

func (e *docEditor) matches(query string, refs ...presenter.EntityRef) bool {
	if query == "" {
		return true
	}
	code, err := strconv.ParseInt(query, 10, 32)
	want := index.NormalizeZH(query)
	return slices.ContainsFunc(refs, func(r presenter.EntityRef) bool {
		if err == nil && r.Code == int32(code) {
			return true
		}
		if r.Name == "" {
			return false
		}
		name, ok := e.folded[r.Name]
		if !ok {
			name = index.NormalizeZH(r.Name)
			e.folded[r.Name] = name
		}
		return strings.Contains(name, want)
	})
}

func refName(r presenter.EntityRef) string {
	switch {
	case r.Name != "":
		return r.Name
	case r.Known():
		return path.Base(r.Path)
	}
	return fmt.Sprintf("未登记 #%d", r.Code)
}

func refOf(refs presenter.Refs, code int32) presenter.EntityRef {
	r := refs[code]
	r.Code = code
	return r
}

func (e *docEditor) link(r presenter.EntityRef) ui.Element {
	c := colLink
	if r.Color != "" {
		c = rarityColor(r.Color)
	}
	body := func() {
		if r.Icon != nil {
			b := e.bitmaps[r.Icon]
			if b == nil {
				b = ui.NewBitmap(r.Icon).Pixelated()
				e.bitmaps[r.Icon] = b
			}
			ui.Image(b).Fit(ui.Contain).Style(s.Width(22), s.Height(22), s.NoShrink(true))
		}
		name := ui.Text(refName(r)).Style(stOneLine)
		if r.Known() {
			name.Style(s.TextColor(c))
		} else {
			name.Style(stMuted)
		}
		if r.Known() {
			ui.Text(strconv.Itoa(int(r.Code))).Style(stSmall, s.NoShrink(true))
		}
	}
	if !r.Known() {
		return ui.Row().Style(s.MinWidth(0), s.Gap(6), s.Align(s.Center), s.Padding(2, 4)).Children(body)
	}
	return ui.ButtonBase().Label("打开 "+refName(r)).Tooltip(r.Path).OnClick(func() { e.a.choose(r.Path) }).Style(
		s.MinWidth(0), s.Gap(6), s.Align(s.Center), s.Justify(s.Start), s.Padding(2, 4), s.Radius(3), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.RGBA(255, 255, 255, 0.07)))).Children(body)
}

func (e *docEditor) cell(r presenter.EntityRef) { e.link(r).Style(s.Grow(1), s.Basis(0)) }

type finder func(query string) ([]presenter.EntityRef, error)

func (e *docEditor) find(cat domain.Category) finder {
	p := e.a.p
	return func(q string) ([]presenter.EntityRef, error) { return p.QuickSearchItems(q, cat, 40) }
}

func findIn(refs presenter.Refs) finder {
	return func(q string) ([]presenter.EntityRef, error) {
		want := index.NormalizeZH(q)
		var out []presenter.EntityRef
		for _, r := range refs {
			if strconv.Itoa(int(r.Code)) == q || strings.Contains(index.NormalizeZH(r.Name), want) {
				out = append(out, r)
			}
		}
		slices.SortFunc(out, func(a, b presenter.EntityRef) int { return int(a.Code) - int(b.Code) })
		return out[:min(len(out), 40)], nil
	}
}

func (e *docEditor) picker(label string, find finder, chosen func(presenter.EntityRef)) ui.Element {
	open, query := ui.NewSignal(false), ui.NewSignal("")
	found := ui.NewSignalFunc[[]presenter.EntityRef](nil, nil)
	searched := ui.NewSignal("")
	seq := 0
	choose := func(r presenter.EntityRef) {
		open.Set(false)
		if !e.locked() {
			chosen(r)
		}
	}
	search := func(then func()) {
		q := strings.TrimSpace(query.Peek())
		seq++
		n := seq
		if q == "" {
			found.Set(nil)
			searched.Set("")
			return
		}
		e.a.bg(func() func() {
			refs, err := find(q)
			return func() {
				if n != seq {
					return
				}
				if err != nil {
					e.a.fail("搜索失败", err)
					return
				}
				found.Set(refs)
				searched.Set(q)
				if then != nil {
					then()
				}
			}
		})
	}
	unknown := func() (presenter.EntityRef, bool) {
		code, err := strconv.ParseInt(searched.Get(), 10, 32)
		return presenter.EntityRef{Code: int32(code)}, err == nil && code >= 0 &&
			!slices.ContainsFunc(found.Get(), func(r presenter.EntityRef) bool { return r.Code == int32(code) })
	}
	btn := ui.Button(label).Style(s.NoShrink(true)).OnClick(func() {
		if !open.Peek() {
			query.Set("")
			found.Set(nil)
			searched.Set("")
		}
		open.Set(!open.Peek())
	})
	ui.Popover(btn, open, func(panel ui.Element) {
		panel.Style(s.Width(340), s.Padding(8), s.Gap(6)).Label(label)
		ui.SearchField(query).Placeholder("编号或名称（简繁皆可）").OnSubmit(func() {
			search(func() {
				if refs := found.Peek(); len(refs) > 0 {
					choose(refs[0])
				}
			})
		}).Label("查找" + strings.TrimLeft(label, "+ ")).Style(s.Width(s.Fill)).AutoFocus()
		e.a.afterTyping(query, func() {
			if strings.TrimSpace(query.Peek()) != searched.Peek() {
				search(nil)
			}
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(300)).Children(func() {
			ui.Dynamic(func() {
				line := func(r presenter.EntityRef, name string) {
					ui.ButtonBase().Label("选择 "+name).Tooltip(r.Path).OnClick(func() { choose(r) }).Style(s.Width(s.Fill), s.Gap(8),
						s.Padding(5, 8), s.Radius(4), s.Hover(s.Background(colSelected))).Children(func() {
						ui.Text(name).Style(s.Grow(1), stOneLine, s.TextAlign(s.Start), s.TextColor(rarityColor(r.Color)))
						ui.Text(strconv.Itoa(int(r.Code))).Style(stSmall)
					})
				}
				for _, r := range found.Get() {
					line(r, refName(r))
				}
				if r, ok := unknown(); ok {
					line(r, fmt.Sprintf("使用未登记的编号 %d", r.Code))
				} else if searched.Get() != "" && len(found.Get()) == 0 {
					listEmpty("没有找到匹配的条目")
				} else if searched.Get() == "" {
					listEmpty("输入编号或名称搜索")
				}
			})
		})
	})
	return btn
}

type diagramClick struct {
	label string
	x, y  float32
	at    time.Time
}

func (e *docEditor) clicked(label string, x, y float32) bool {
	last, now := e.click, e.a.c.Now()
	twice := last.label == label && now.Sub(last.at) < 500*time.Millisecond && math.Abs(float64(x-last.x)) < 6 && math.Abs(float64(y-last.y)) < 6
	if e.click = (diagramClick{label, x, y, now}); twice {
		e.click = diagramClick{}
	}
	return twice
}

func (e *docEditor) diagram(label string, height float32, paint func(p *ui.Painter, w, h float32), press func(x, y, w, h float32, twice bool)) {
	var cv *ui.Canvas
	drawn := -1
	el := ui.Box().Label(label).Style(s.Width(s.Fill), s.Height(height), s.NoShrink(true), s.Radius(5), s.Overflow(s.Clip),
		s.BorderWidth(1), s.BorderColor(colCardLine), s.Cursor(s.CursorPointer))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		k := p.Scale()
		w, h := int(math.Ceil(float64(r.W*k))), int(math.Ceil(float64(r.H*k)))
		if w < 1 || h < 1 {
			return
		}
		if cv != nil {
			if cw, ch := cv.Size(); cw != w || ch != h {
				cv = nil
			}
		}
		if at := e.edits.Peek(); cv == nil || at != drawn {
			if cv == nil {
				cv = ui.NewCanvas(w, h)
			}
			cv.Draw(p, func(cp *ui.Painter) {
				cp.Fill(ui.Rect{W: float32(w), H: float32(h)}, s.Hex("#0B0D12"), 0)
				cp.Transform(ui.Scaling(k, k), func() { paint(cp, r.W, r.H) })
			})
			drawn = at
		}
		p.Image(cv.Bitmap(), r, ui.FillBox)
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && !e.locked() {
			b := el.LayoutBounds()
			press(ev.X, ev.Y, b.W, b.H, e.clicked(label, ev.X, ev.Y))
		}
	})
	ui.Watch(e.edits.Get, func(int, int) { el.Repaint() })
}

func diagramText(p *ui.Painter, text string, x, y, width float32, c s.Color) {
	p.Text(p.ShapeText(text, s.Of(s.FontSize(11), s.SingleLine(true)), width), x, y, c)
}

type viewport struct {
	zoom, dx, dy float32
}

func fitViewport(area image.Rectangle, w, h, pad float32) viewport {
	z := min((w-2*pad)/float32(max(area.Dx(), 1)), (h-2*pad)/float32(max(area.Dy(), 1)))
	z = min(max(z, 0.001), 6)
	return viewport{z, w/2 - z*(float32(area.Min.X)+float32(area.Dx())/2), h/2 - z*(float32(area.Min.Y)+float32(area.Dy())/2)}
}

func (v viewport) at(x, y int32) (float32, float32) {
	return float32(x)*v.zoom + v.dx, float32(y)*v.zoom + v.dy
}

type giftColumns struct{ count, weight, period, option, announce bool }

var giftKinds = []option{
	{"[etc]", "其他"}, {"[cera]", "点券"}, {"[equipment]", "装备"}, {"[stackable]", "道具"}, {"[avatar]", "时装"},
	{"[creature]", "宠物"}, {"[emblem]", "徽章"}, {"[title]", "称号"}, {"[default select]", "默认选择"},
}

func (e *docEditor) giftList(key string, list *[]domain.GiftItem, refs presenter.Refs, cols giftColumns) {
	head := []col{{"物品", 0}}
	if cols.count {
		head = append(head, col{"数量", 72})
	}
	if cols.weight {
		head = append(head, col{"权重", 72}, col{"概率", 58})
	}
	if cols.period {
		head = append(head, col{"期限(天)", 72})
	}
	if cols.option {
		head = append(head, col{"选项", 72})
	}
	if cols.announce {
		head = append(head, col{"公告", 48})
	}
	if len(*list) > 0 {
		listHead(append(head, col{"", colDelete})...)
	} else {
		listEmpty("还没有物品")
	}
	var chances []float64
	at := -1
	chance := func(i int) string {
		if n := e.edits.Get(); n != at {
			chances, at = domain.Chances(*list), n
		}
		if i >= len(chances) {
			return ""
		}
		return percent(chances[i])
	}
	e.paged(key, len(*list), 40, func(i int) {
		it := &(*list)[i]
		r := refOf(refs, it.Code)
		listRow(false, func() {
			e.cell(r)
			if cols.count {
				e.num(refName(r)+"的数量", &it.Count)
			}
			if cols.weight {
				e.num(refName(r)+"的权重", &it.Weight)
				ui.Text(func() string { return chance(i) }).Style(s.Width(58), s.NoShrink(true), s.TextColor(colValue), s.FontSize(12))
			}
			if cols.period {
				e.num(refName(r)+"的期限", &it.Period)
			}
			if cols.option {
				e.num(refName(r)+"的选项", &it.Option)
			}
			if cols.announce {
				ui.Row().Style(s.Width(48), s.NoShrink(true)).Children(func() {
					e.check("", it.Announce != 0, func(on bool) {
						it.Announce = 0
						if on {
							it.Announce = 1
						}
						e.touch()
					})
				})
			}
			e.deleteButton(refName(r), func() { *list = slices.Delete(slices.Clone(*list), i, i+1) })
		})
	})
	ui.Row().Children(func() {
		e.picker("+ 添加物品", e.find(""), func(r presenter.EntityRef) {
			refs[r.Code] = r
			it := domain.GiftItem{Code: r.Code, Count: 1}
			if n := len(*list); n > 0 {
				last := (*list)[n-1]
				it.Weight, it.Period, it.Option = last.Weight, last.Period, last.Option
			} else {
				it.Weight = 1000
				if cols.period {
					it.Period = -1
				}
			}
			*list = append(slices.Clone(*list), it)
			e.page[key] = lastPage
			e.change()
		})
	})
}

func percent(v float64) string {
	switch p := v * 100; {
	case p == 0:
		return "0%"
	case p < 0.01:
		return strconv.FormatFloat(p, 'g', 2, 64) + "%"
	default:
		return strconv.FormatFloat(p, 'f', 2, 64) + "%"
	}
}

func giftChoiceName(d *domain.GiftBoxData, c *domain.GiftChoice) string {
	name := func(i int) string {
		if i >= 0 && i < len(d.CategoryNames) {
			return d.CategoryNames[i]
		}
		return ""
	}
	out := name(1 + int(c.Main))
	if len(d.CategoryNum) >= 3 {
		mains, subs := int(d.CategoryNum[1]), int(d.CategoryNum[2])
		if sub := name(2 + mains + int(c.Main)*subs + int(c.Sub)); sub != "" {
			out += " / " + sub
		}
	}
	return out
}

func (e *docEditor) giftBox(v *presenter.GiftBoxView) {
	d := &v.Data
	tags := func(t ...string) []string { return t }
	if len(d.Package) > 0 || d.IsEmpty() {
		e.section("固定获得", "打开后获得列表中的全部物品。", tags("[package data]"), func() {
			e.giftList("package", &d.Package, v.Items, giftColumns{count: true})
		})
	}
	if len(d.PackagePeriod) > 0 {
		e.section("固定获得（带期限）", "期限 -1 表示永久。", tags("[package data include usable period]"), func() {
			e.giftList("period", &d.PackagePeriod, v.Items, giftColumns{count: true, period: true})
		})
	}
	for i := range d.PackageSelect {
		e.section(fmt.Sprintf("自选组 %d", i+1), "每组选择一件。", tags("[package data selection]"), func() {
			e.giftList(fmt.Sprint("select", i), &d.PackageSelect[i], v.Items, giftColumns{count: true})
		})
	}
	for i := range d.Pools {
		p := &d.Pools[i]
		e.section(fmt.Sprintf("随机池 %d · %s", i+1, optionLabel(giftKinds, p.Kind)), "按权重抽取，概率 = 权重 ÷ 本池权重之和。",
			tags("[booster info]"), func() {
				fields(func() { e.numField("抽取次数", &p.Draws) })
				e.giftList(fmt.Sprint("pool", i), &p.Items, v.Items, giftColumns{count: true, weight: true, period: p.HasPeriod, option: p.HasPeriod})
			})
	}
	if len(d.Choices) > 0 {
		e.section("自选礼盒", "可选择的件数为 0 时获得全部。", tags("[booster selection num]"), func() {
			fields(func() { e.numField("可选择的件数", &d.SelectionNum) })
		})
	}
	for i := range d.Choices {
		c := &d.Choices[i]
		title := fmt.Sprintf("自选分类 %d", i+1)
		if name := giftChoiceName(d, c); name != "" {
			title += " · " + name
		}
		e.section(title, "", tags("[booster select category]"), func() {
			for j := range c.Groups {
				g := &c.Groups[j]
				ui.Text(optionLabel(giftKinds, g.Kind)+" "+g.Kind).Style(stSmall, s.Padding(4, 0, 0, 0))
				if g.Setting {
					fields(func() {
						for k := range g.Values {
							e.num(fmt.Sprintf("%s 第 %d 个值", g.Kind, k+1), &g.Values[k])
						}
					})
					continue
				}
				e.giftList(fmt.Sprint("choice", i, "-", j), &g.Items, v.Items, giftColumns{count: true, period: g.HasPeriod, option: g.HasPeriod})
			}
		})
	}
	random := func(key, title, section string, l *domain.GiftRandomList) {
		e.section(title, "按权重抽取；没有抽中时给予保底物品。勾选公告的物品获得时会全服公告，仅数量为 1 时可靠。", tags(section), func() {
			fields(func() {
				e.numField("抽取次数", &l.Draws)
				if l.Fallback.Code > 0 {
					labelled("保底物品", func() {
						e.link(refOf(v.Items, l.Fallback.Code))
						e.num("保底数量", &l.Fallback.Count)
					})
				}
				e.picker("更换保底物品", e.find(""), func(r presenter.EntityRef) {
					v.Items[r.Code], l.Fallback.Code = r, r.Code
					l.Fallback.Count = max(l.Fallback.Count, 1)
					e.change()
				})
			})
			e.giftList(key, &l.Items, v.Items, giftColumns{count: true, weight: true, announce: true})
		})
	}
	for i := range d.RandomLists {
		random(fmt.Sprint("random", i), fmt.Sprintf("魔盒随机列表 %d", i+1), "[random list]", &d.RandomLists[i])
	}
	if len(d.RandomDefault.Items) > 0 || d.RandomDefault.Fallback.Code > 0 {
		random("default", "魔盒默认列表", "[default list]", &d.RandomDefault)
	}
	if len(d.RandomKey) > 0 {
		e.section("开启钥匙", "开启时消耗的物品。", tags("[sealing removal item]"), func() {
			e.giftList("key", &d.RandomKey, v.Items, giftColumns{count: true})
		})
	}
	if len(d.NeedMaterial) > 0 {
		e.section("开启材料", "开启时消耗的物品。", tags("[need material]"), func() {
			e.giftList("material", &d.NeedMaterial, v.Items, giftColumns{count: true})
		})
	}
}

func (e *docEditor) shop(v *presenter.ShopView) {
	d := &v.Data
	e.section("商店", "", []string{"[npc]", "[type]", "[message]"}, func() {
		fields(func() {
			labelled("NPC", func() {
				e.link(v.NPC)
				e.picker("更换", e.find(domain.CategoryNPC), func(r presenter.EntityRef) {
					v.NPC, d.NPC = r, r.Code
					e.change()
				})
			})
			e.strField("类型", &d.Type)
		})
		if d.Message != "" {
			e.area("招呼语", &d.Message)
		}
	})
	e.section("货架", "价格保存在物品自己的文件里，修改后所有出售该物品的商店都会变化。", []string{"[sell item]", "[tab name]"}, func() {
		names := make([]string, len(d.Tabs))
		for i, t := range d.Tabs {
			n := 0
			for _, c := range t.Items {
				if c != domain.ShopEmptySlot {
					n++
				}
			}
			if names[i] = t.Name; t.Name == "" {
				names[i] = fmt.Sprintf("标签页 %d", i+1)
			}
			names[i] += fmt.Sprintf("（%d）", n)
		}
		at := e.chips("标签页", "tab", names)
		fields(func() {
			if at < len(d.Tabs) {
				e.strField("标签页名称", &d.Tabs[at].Name)
			}
			ui.Button("+ 标签页").OnClick(func() {
				d.Tabs = append(slices.Clone(d.Tabs), domain.ShopTab{Name: "新标签页"})
				e.sel["tab"] = len(d.Tabs) - 1
				e.change()
			})
			if len(d.Tabs) > 1 {
				ui.Button("删除此标签页").Style(s.TextColor(s.Palette.Danger)).OnClick(func() {
					d.Tabs = slices.Delete(slices.Clone(d.Tabs), at, at+1)
					e.change()
				})
			}
		})
		if at < len(d.Tabs) {
			e.shelf(v, &d.Tabs[at], fmt.Sprint("shelf", at))
		}
	})
	if len(d.OneADay) > 0 {
		e.section("每日商品", "每天轮换一组。", []string{"[one a day item]"}, func() {
			for i := range d.OneADay {
				offer := &d.OneADay[i]
				ui.Text(fmt.Sprintf("第 %d 组", i+1)).Style(stSmall)
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
					for j, code := range *offer {
						r := refOf(v.Items, code)
						ui.Row().Style(s.Align(s.Center), s.Background(s.RGBA(255, 255, 255, 0.04)), s.Radius(4)).Children(func() {
							e.link(r)
							e.deleteButton(refName(r), func() { *offer = slices.Delete(slices.Clone(*offer), j, j+1) })
						})
					}
					e.picker("+ 添加", e.find(""), func(r presenter.EntityRef) {
						v.Items[r.Code] = r
						*offer = append(slices.Clone(*offer), r.Code)
						e.change()
					})
				})
			}
		})
	}
}

func (e *docEditor) shelf(v *presenter.ShopView, t *domain.ShopTab, key string) {
	var slots []int
	for i, c := range t.Items {
		if c != domain.ShopEmptySlot {
			slots = append(slots, i)
		}
	}
	if len(slots) == 0 {
		listEmpty("这个标签页没有商品")
	}
	e.paged(key, len(slots), 30, func(n int) {
		slot := slots[n]
		code := t.Items[slot]
		r := refOf(v.Items, code)
		listRow(false, func() {
			ui.Text(fmt.Sprintf("%d 行 %d 列", slot/domain.ShopColumns+1, slot%domain.ShopColumns+1)).Style(stSmall, s.Width(60), s.NoShrink(true), s.NoWrap(true))
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.GapX(10), s.GapY(4), s.Align(s.Center), s.Wrap(true)).Children(func() {
				e.link(r).Style(s.Grow(1), s.Basis(170))
				e.itemPrice(v, r)
			})
			swap := func(sign, label string, with int) {
				if with < 0 || with >= len(slots) {
					ui.Box().Style(s.Width(colDelete), s.NoShrink(true))
					return
				}
				e.smallButton(sign, refName(r)+label, func() {
					t.SwapSlots(slot, slots[with])
					e.change()
				})
			}
			ui.Row().Style(s.NoShrink(true)).Children(func() {
				swap("↑", "前移", n-1)
				swap("↓", "后移", n+1)
				e.deleteButton(refName(r), func() {
					t.Items = slices.Clone(t.Items)
					t.Items[slot] = domain.ShopEmptySlot
				})
			})
		})
	})
	ui.Row().Children(func() {
		e.picker("+ 添加物品", e.find(""), func(r presenter.EntityRef) {
			v.Items[r.Code] = r
			t.AddItem(r.Code)
			e.page[key] = lastPage
			e.change()
			if !r.Known() || v.Prices[r.Code] != nil {
				return
			}
			p := e.a.p
			e.a.bg(func() func() {
				price, err := p.LoadItemPrice(r.Path)
				return func() {
					if err == nil && e.model == any(v) && v.Prices[r.Code] == nil {
						v.Prices[r.Code] = &price
						e.redraw()
					}
				}
			})
		})
	})
}

func (e *docEditor) itemPrice(v *presenter.ShopView, r presenter.EntityRef) {
	price := v.Prices[r.Code]
	if price == nil {
		return
	}
	locked := len(price.ReadOnly) > 0
	touched := func() { e.prices[r.Code] = true }
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Text("金币").Style(stSmall)
		e.num(refName(r)+"的价格", &price.Price, touched).Style(s.Width(92)).Disabled(locked)
	})
	for i := range price.NeedMaterial {
		m := &price.NeedMaterial[i]
		need := refOf(v.Items, m.Code)
		ui.Row().Style(s.Gap(2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
			e.link(need)
			ui.Text("×").Style(stMuted)
			e.num(refName(r)+"所需的"+refName(need), &m.Count, touched).Style(s.Width(56)).Disabled(locked)
			if !locked {
				e.deleteButton("材料"+refName(need), func() {
					price.NeedMaterial = slices.Delete(slices.Clone(price.NeedMaterial), i, i+1)
					touched()
				})
			}
		})
	}
	if locked {
		tag("价格只读", s.Hex("#E9B04A")).Tooltip("物品的价格段落与标准格式不符，只能在它的代码视图中修改")
		return
	}
	e.picker("+ 材料", e.find(""), func(m presenter.EntityRef) {
		v.Items[m.Code] = m
		price.NeedMaterial = append(slices.Clone(price.NeedMaterial), domain.CodeCount{Code: m.Code, Count: 1})
		touched()
		e.change()
	}).Style(s.Padding(1, 8), s.FontSize(11))
}

var ceraSectionNames = []option{
	{"[coin]", "复活币"}, {"[item]", "道具"}, {"[package]", "礼包"}, {"[mileage item]", "积分商品"}, {"[avatar coin]", "时装币"},
	{"[avatar]", "时装"}, {"[dont trade avatar]", "不可交易时装"}, {"[creature]", "宠物"}, {"[cargo upgrade kit]", "仓库升级"},
	{"[equipment]", "装备"}, {"[etc]", "其他"}, {"[stackable]", "消耗品"},
}

func (e *docEditor) ceraShop(v *presenter.CeraShopView) {
	d := &v.Data
	e.filter("cera", "筛选商品：编号、物品名称或商品名")
	e.region(func() {
		if len(d.Sections) == 0 {
			e.section("点券商城", "", nil, func() { listEmpty("这个文件里没有可识别的商品分类，请使用代码视图。") })
			return
		}
		names := make([]string, len(d.Sections))
		for i, sec := range d.Sections {
			names[i] = fmt.Sprintf("%s（%d）", optionLabel(ceraSectionNames, sec.Section), len(sec.Goods))
		}
		if _, chosen := e.sel["cera"]; !chosen {
			e.sel["cera"] = max(0, slices.IndexFunc(d.Sections, func(c domain.CeraSection) bool { return len(c.Goods) > 0 }))
		}
		at := e.chips("商品分类", "cera", names)
		sec := &d.Sections[at]
		q := e.filterText("cera")
		var rows []int
		for i, g := range sec.Goods {
			if e.matches(q, refOf(v.Items, g.ItemCode), presenter.EntityRef{Code: g.GoodsID, Name: g.Name}) {
				rows = append(rows, i)
			}
		}
		avatar := strings.HasPrefix(sec.Layout, "avatar")
		hasCount := !avatar && sec.Layout != domain.CeraLayoutPackage
		hasPrice := !avatar && sec.Layout != domain.CeraLayoutMileage
		extras := map[string]int{
			domain.CeraLayoutGoods: 2, domain.CeraLayoutGoodsDiscounted: 2, domain.CeraLayoutPackage: 4, domain.CeraLayoutMileage: 1,
			domain.CeraLayoutAvatar: 2, domain.CeraLayoutAvatarOld: 3, domain.CeraLayoutAvatarBound: 4,
		}[sec.Layout]
		hint := "“未确认”的列含义尚未查明，新增商品会沿用上一件商品的值，请进游戏核实。"
		e.section(optionLabel(ceraSectionNames, sec.Section), hint, []string{sec.Section}, func() {
			if len(sec.Goods) == 0 {
				listEmpty("这个分类还没有商品")
			} else if len(rows) == 0 {
				listEmpty("没有匹配的商品")
			}
			e.paged("cera", len(rows), 20, func(n int) {
				i := rows[n]
				g := &sec.Goods[i]
				r := refOf(v.Items, g.ItemCode)
				ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(8), s.Radius(5), s.Background(s.RGBA(255, 255, 255, 0.025))).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(fmt.Sprintf("商品 %d", g.GoodsID)).Style(stSmall, s.NoWrap(true), s.NoShrink(true))
						e.cell(r)
						move := func(sign, label string, to int) {
							if q == "" && to >= 0 && to < len(sec.Goods) {
								e.smallButton(sign, refName(r)+label, func() {
									sec.Goods = slices.Clone(sec.Goods)
									sec.Goods[i], sec.Goods[to] = sec.Goods[to], sec.Goods[i]
									e.change()
								})
							}
						}
						move("↑", "前移", i-1)
						move("↓", "后移", i+1)
						e.deleteButton(refName(r), func() { sec.Goods = slices.Delete(slices.Clone(sec.Goods), i, i+1) })
					})
					fields(func() {
						of := refName(r) + "的"
						put := func(label string, p *int32) { labelled(label, func() { e.num(of+label, p).Style(s.Width(64)) }) }
						if hasCount {
							put("数量", &g.Count)
						}
						if hasPrice {
							put("点券价格", &g.Price)
						}
						if sec.Layout == domain.CeraLayoutGoodsDiscounted {
							put("原价", &g.OriginalPrice)
						}
						if avatar {
							put("时装选项", &g.Option)
							put("期限(天)", &g.Period)
						} else {
							put("积分", &g.Mileage)
							ui.Column().Style(s.Gap(3), s.Grow(1), s.Basis(160), s.MinWidth(0)).Children(func() {
								ui.Text("商品名").Style(stSmall)
								e.str(of+"商品名", &g.Name).Style(s.Width(s.Fill))
							})
						}
						if sec.Layout == domain.CeraLayoutMileage {
							put("分类", &g.Category)
						}
						if hasPrice {
							put("未确认 A", &g.AltCost)
						}
						for k := range extras {
							put(fmt.Sprintf("未确认 %d", k+1), &g.Extra[k])
						}
					})
				})
			})
			ui.Row().Children(func() {
				e.picker("+ 添加物品", e.find(""), func(r presenter.EntityRef) {
					v.Items[r.Code] = r
					var g domain.CeraGoods
					if n := len(sec.Goods); n > 0 {
						g = sec.Goods[n-1]
					}
					g.GoodsID, g.ItemCode, g.Count, g.Name = d.NextGoodsID(), r.Code, 1, r.Name
					if sec.Layout == domain.CeraLayoutGoodsDiscounted {
						g.OriginalPrice = -1
					}
					sec.Goods = append(slices.Clone(sec.Goods), g)
					e.page["cera"] = lastPage
					e.change()
				})
			})
		})
	})
}

var dropDifficulties = []string{"普通", "冒险", "勇士", "王者", "英雄"}

type draft struct {
	target, item *presenter.EntityRef
	apc          bool
	weight       int32
	from, to     int32
}

func (e *docEditor) dropList(key string, list *[]domain.DropItem, refs presenter.Refs, unit string, share bool) {
	head := []col{{"物品", 0}, {unit, 92}}
	if share {
		head = append(head, col{"占比", 58})
	}
	if len(*list) == 0 {
		listEmpty("还没有物品")
	} else {
		listHead(append(head, col{"", colDelete})...)
	}
	total := func() (sum float64) {
		for _, it := range *list {
			sum += float64(it.Weight)
		}
		return max(sum, 1)
	}
	e.paged(key, len(*list), 30, func(i int) {
		it := &(*list)[i]
		r := refOf(refs, it.Code)
		listRow(false, func() {
			e.cell(r)
			e.num(refName(r)+"的"+unit, &it.Weight).Style(s.Width(92))
			if share {
				ui.Text(func() string {
					e.edits.Get()
					return percent(float64(it.Weight) / total())
				}).Style(s.Width(58), s.NoShrink(true), s.FontSize(12), s.TextColor(colValue))
			}
			e.deleteButton(refName(r), func() { *list = slices.Delete(slices.Clone(*list), i, i+1) })
		})
	})
	ui.Row().Children(func() {
		e.picker("+ 添加物品", e.find(""), func(r presenter.EntityRef) {
			refs[r.Code] = r
			it := domain.DropItem{Code: r.Code, Weight: 1000}
			if n := len(*list); n > 0 {
				it.Weight = (*list)[n-1].Weight
			}
			*list = append(slices.Clone(*list), it)
			e.page[key] = lastPage
			e.change()
		})
	})
}

func (e *docEditor) drops(v *presenter.DropTable) {
	switch {
	case v.Independent != nil:
		e.filter("drop", "筛选掉落：怪物或物品的编号、名称")
		dr := &draft{weight: domain.DropRateMax / 100}
		e.region(func() { e.independentDrops(v, dr) })
	case v.World != nil:
		e.filter("drop", "筛选掉落：物品编号或名称")
		e.filter("level", "只看这个怪物等级（留空显示全部）")
		dr := &draft{weight: 1000, from: 1, to: 70}
		e.region(func() { e.worldDrops(v, dr) })
	case v.Shared != nil:
		e.region(func() {
			e.section("共享掉落列表", "独立掉落表按编号引用这个列表，抽中后按权重给出其中一件。", []string{"[list]"}, func() {
				e.dropList("shared", &v.Shared.Items, v.Items, "权重", true)
			})
		})
	case v.Monster != nil:
		e.region(func() {
			d := v.Monster
			for i, l := range []struct {
				title, tag string
				list       *[]domain.DropItem
			}{
				{"普通掉落", "[item]", &d.Items}, {"精英怪额外掉落", "[common champion drop item]", &d.Champion},
				{"超级精英额外掉落", "[super champion drop item]", &d.SuperChampion}, {"死亡之塔掉落", "[death tower item]", &d.DeathTower},
			} {
				e.section(l.title, "", []string{l.tag}, func() {
					e.dropList(fmt.Sprint("mob", i), l.list, v.Items, "掉率值", false)
				})
			}
		})
	case v.Hell != nil:
		e.region(func() { e.hellParty(v) })
	}
}

func (e *docEditor) target(v *presenter.DropTable, d *domain.IndependentDrop) presenter.EntityRef {
	if d.TargetType == domain.DropFromAPC {
		return refOf(v.APCs, d.Target)
	}
	return refOf(v.Monsters, d.Target)
}

func (e *docEditor) independentDrops(v *presenter.DropTable, dr *draft) {
	d := v.Independent
	e.section("新增独立掉落", fmt.Sprintf("概率以 %s 为 100%%。", thousands(domain.DropRateMax)), []string{"[independent drop]"}, func() {
		fields(func() {
			who := func(label string, r **presenter.EntityRef, find finder, refs presenter.Refs) {
				labelled(label, func() {
					if *r != nil {
						e.link(**r)
					}
					e.picker("选择"+label, find, func(ref presenter.EntityRef) {
						refs[ref.Code] = ref
						*r = &ref
						e.redraw()
					})
				})
			}
			who("怪物", &dr.target, e.find(domain.CategoryMonster), v.Monsters)
			who("物品", &dr.item, e.find(""), v.Items)
			labelled("各难度概率", func() { e.plainNum("新增掉落的概率", &dr.weight) })
			ui.PrimaryButton("+ 新增掉落").Disabled(dr.target == nil || dr.item == nil).OnClick(func() {
				d.Entries = append(slices.Clone(d.Entries), domain.NewIndependentDrop(dr.target.Code, dr.item.Code, float64(dr.weight)))
				e.page["drop"] = lastPage
				e.change()
			})
		})
	})
	q := e.filterText("drop")
	var rows []int
	for i := range d.Entries {
		en := &d.Entries[i]
		if q == "" || e.matches(q, e.target(v, en), refOf(v.Items, en.Item)) ||
			slices.ContainsFunc(en.List, func(it domain.DropItem) bool { return e.matches(q, refOf(v.Items, it.Code)) }) {
			rows = append(rows, i)
		}
	}
	e.section(fmt.Sprintf("独立掉落（%s / %s）", thousands(len(rows)), thousands(len(d.Entries))),
		"等级 0 - 0 表示不限副本等级。数量一栏在资料中有“按难度”和“按队伍人数”两种说法。", []string{"[independent drop]"}, func() {
			if len(rows) == 0 {
				listEmpty("没有匹配的掉落")
			}
			e.paged("drop", len(rows), 15, func(n int) { e.independentDrop(v, rows[n]) })
		})
	if len(d.Balance) > 0 {
		e.section("副本掉率修正", "参数的含义尚未确认。", []string{"[dungeon drop rate balance]"}, func() {
			listHead(col{"物品", 0}, col{"参数", 72}, col{"倍率", 72}, col{"", colDelete})
			e.paged("balance", len(d.Balance), 20, func(i int) {
				b := &d.Balance[i]
				r := refOf(v.Items, b.Item)
				listRow(false, func() {
					e.cell(r)
					e.num(refName(r)+"的修正参数", &b.Param)
					e.num(refName(r)+"的修正倍率", &b.Rate)
					e.deleteButton(refName(r)+"的修正", func() { d.Balance = slices.Delete(slices.Clone(d.Balance), i, i+1) })
				})
			})
		})
	}
}

func (e *docEditor) plainNum(label string, v *int32) {
	sig, bad := ui.NewSignal(strconv.Itoa(int(*v))), ui.NewSignal(false)
	ui.Watch(sig.Get, func(t, _ string) {
		n, err := strconv.ParseInt(strings.TrimSpace(t), 10, 32)
		if err == nil {
			*v = int32(n)
		}
		bad.Set(err != nil)
	})
	ui.TextInput(sig).Label(label).Invalid(bad).Style(s.MinWidth(0), s.Width(80), s.NoShrink(true))
}

func (e *docEditor) independentDrop(v *presenter.DropTable, i int) {
	d := v.Independent
	en := &d.Entries[i]
	from, item := e.target(v, en), refOf(v.Items, en.Item)
	of := fmt.Sprintf("第 %d 条", i+1)
	ui.Column().Label(of).Style(s.Width(s.Fill), s.Gap(6), s.Padding(8), s.Radius(5), s.Background(s.RGBA(255, 255, 255, 0.025))).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
			if en.TargetType == domain.DropFromAPC {
				tag("APC", s.Hex("#C792EA"))
			}
			e.cell(from)
			ui.Text("→").Style(stMuted)
			switch en.ListKind {
			case domain.DropOwnList:
				ui.Text(fmt.Sprintf("自带列表（%d 件）", len(en.List))).Style(s.Grow(1), s.Basis(0), stOneLine)
			case domain.DropSharedList:
				ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text("共享列表").Style(s.NoWrap(true))
					e.num(of+"共享列表编号", &en.ListID).Style(s.Width(56))
					if file := v.SharedLists[en.ListID]; file != "" {
						e.link(presenter.EntityRef{Code: en.ListID, Path: file})
					}
				})
			default:
				e.cell(item)
				e.picker("更换", e.find(""), func(r presenter.EntityRef) {
					v.Items[r.Code], en.Item = r, r.Code
					e.change()
				})
			}
			e.deleteButton(of, func() { d.RemoveEntry(i) })
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
			for k, name := range dropDifficulties {
				labelled(name, func() {
					ui.Column().Style(s.Gap(2)).Children(func() {
						e.float(of+name+"概率", &en.Rates[k])
						ui.Text(func() string {
							e.edits.Get()
							return percent(en.Rates[k] / domain.DropRateMax)
						}).Style(s.FontSize(11), s.TextColor(colValue))
					})
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Wrap(true)).Children(func() {
			labelled("数量", func() {
				for k, name := range dropDifficulties {
					e.num(of+name+"数量", &en.Counts[k]).Style(s.Width(44))
				}
			})
			labelled("副本等级", func() {
				e.num(of+"最低等级", &en.MinLevel).Style(s.Width(48))
				ui.Text("-").Style(stMuted)
				e.num(of+"最高等级", &en.MaxLevel).Style(s.Width(48))
			})
		})
		if en.ListKind == domain.DropOwnList {
			e.dropList(fmt.Sprint("own", i), &en.List, v.Items, "权重", true)
		}
	})
}

func (e *docEditor) worldDrops(v *presenter.DropTable, dr *draft) {
	d := v.World
	tags := []string{"[world drop]"}
	e.section("批量设置", "对等级段内的每一档生效：已有该物品则改权重，没有则添加。", tags, func() {
		fields(func() {
			labelled("物品", func() {
				if dr.item != nil {
					e.link(*dr.item)
				}
				e.picker("选择物品", e.find(""), func(r presenter.EntityRef) {
					v.Items[r.Code] = r
					dr.item = &r
					e.redraw()
				})
			})
			labelled("权重", func() { e.plainNum("批量权重", &dr.weight) })
			labelled("怪物等级", func() {
				e.plainNum("批量最低等级", &dr.from)
				ui.Text("-").Style(stMuted)
				e.plainNum("批量最高等级", &dr.to)
			})
			apply := func(what string, fn func() int) {
				n := fn()
				e.a.c.Toast(fmt.Sprintf("%s了 %d 个等级档", what, n))
				if n > 0 {
					e.change()
				}
			}
			ui.PrimaryButton("添加 / 设为").Disabled(dr.item == nil).OnClick(func() {
				apply("修改", func() int { return d.AddItem(dr.item.Code, dr.weight, dr.from, dr.to) })
			})
			ui.Button("从等级段删除").Disabled(dr.item == nil).OnClick(func() {
				apply("修改", func() int { return d.RemoveItem(dr.item.Code, dr.from, dr.to) })
			})
		})
	})
	q := e.filterText("drop")
	level, levelErr := strconv.Atoi(e.filterText("level"))
	type at struct{ tier, item int }
	var rows []at
	for i, t := range d.Tiers {
		if levelErr == nil && int(t.Level) != level {
			continue
		}
		for j, it := range t.Items {
			if e.matches(q, refOf(v.Items, it.Code)) {
				rows = append(rows, at{i, j})
			}
		}
	}
	sums := map[int]float64{}
	sumsAt := -1
	e.section(fmt.Sprintf("世界掉落（%s 条）", thousands(len(rows))), "占比 = 权重 ÷ 同等级档权重之和。", tags, func() {
		if len(rows) == 0 {
			listEmpty("没有匹配的掉落")
			return
		}
		listHead(col{"怪物等级", 64}, col{"物品", 0}, col{"权重", 92}, col{"占比", 58}, col{"", colDelete})
		e.paged("drop", len(rows), 30, func(n int) {
			at := rows[n]
			t := &d.Tiers[at.tier]
			it := &t.Items[at.item]
			r := refOf(v.Items, it.Code)
			listRow(false, func() {
				ui.Text(fmt.Sprintf("Lv.%d", t.Level)).Style(s.Width(64), s.NoShrink(true))
				e.cell(r)
				e.num(fmt.Sprintf("Lv.%d %s的权重", t.Level, refName(r)), &it.Weight).Style(s.Width(92))
				ui.Text(func() string {
					if n := e.edits.Get(); n != sumsAt {
						clear(sums)
						sumsAt = n
					}
					sum, ok := sums[at.tier]
					if !ok {
						for _, x := range t.Items {
							sum += float64(x.Weight)
						}
						sums[at.tier] = sum
					}
					return percent(float64(it.Weight) / max(sum, 1))
				}).Style(s.Width(58), s.NoShrink(true), s.FontSize(12), s.TextColor(colValue))
				e.deleteButton(refName(r), func() { t.Items = slices.Delete(slices.Clone(t.Items), at.item, at.item+1) })
			})
		})
	})
}

func (e *docEditor) numbers(label string, list []int32) {
	labelled(label, func() {
		ui.Row().Style(s.Gap(4), s.Wrap(true)).Children(func() {
			for i := range list {
				e.num(fmt.Sprintf("%s %d", label, i+1), &list[i]).Style(s.Width(60))
			}
		})
	})
}

func (e *docEditor) hellParty(v *presenter.DropTable) {
	d := v.Hell
	e.section("出现概率", "深渊派对出现的基础值与修正。", []string{"[hellparty basic values]", "[max base value]", "[base value]"}, func() {
		fields(func() {
			e.numField("基础值上限", &d.MaxBaseValue)
			e.numField("基础值下限", &d.MinBaseValue)
			e.numField("基础值", &d.BaseValue)
			e.numField("递增值", &d.BaseRisingValue)
			e.numField("远古副本加成", &d.AncientDungeonAddRate)
			e.numField("引导值", &d.GuideLineValue)
		})
		for _, l := range []struct {
			label string
			list  []int32
		}{{"难度修正", d.DifficultyRates}, {"队伍人数修正", d.PartyRates}, {"等级差修正", d.LevelDifferenceRates}, {"次级基础修正", d.SubBaseRates}} {
			if len(l.list) > 0 {
				e.numbers(l.label, l.list)
			}
		}
	})
	if len(d.Difficulties) > 0 {
		e.section("难度与掉落", "品质加成与参数的含义尚未确认。", []string{"[difficulty]"}, func() {
			listHead(col{"难度", 40}, col{"装备数", 72}, col{"道具数", 72}, col{"品质加成", 72}, col{"品质加成 2", 72}, col{"参数", 72})
			for i := range d.Difficulties {
				h := &d.Difficulties[i]
				listRow(false, func() {
					ui.Text(h.Grade).Style(s.Width(40), s.NoShrink(true), s.FontWeight(s.Semibold))
					for _, c := range []struct {
						label string
						v     *int32
					}{{"装备数", &h.EquipmentCount}, {"道具数", &h.ItemCount}, {"品质加成", &h.QualityBoost}, {"品质加成 2", &h.QualityBoost2}, {"参数", &h.Param}} {
						e.num(h.Grade+" 难度"+c.label, c.v)
					}
				})
			}
		})
	}
	member := func(m domain.HellMember) presenter.EntityRef {
		if m.IsAPC {
			return refOf(v.APCs, m.Code)
		}
		return refOf(v.Monsters, m.Code)
	}
	e.section(fmt.Sprintf("怪物组（%d）", len(d.Groups)), "", []string{"[hellparty monster group]"}, func() {
		e.paged("hell", len(d.Groups), 20, func(i int) {
			g := &d.Groups[i]
			listRow(false, func() {
				ui.Text(fmt.Sprintf("#%d", g.Index)).Style(stSmall, s.Width(40), s.NoShrink(true))
				e.pick(fmt.Sprintf("怪物组 %d 的难度", g.Index), &g.Grade, []option{{"A", "A"}, {"B", "B"}, {"C", "C"}, {"D", "D"}}).Style(s.MinWidth(64))
				ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4), s.Wrap(true), s.Align(s.Center)).Children(func() {
					for j, m := range g.Members {
						r := member(m)
						ui.Row().Style(s.Align(s.Center), s.MinWidth(0), s.Background(s.RGBA(255, 255, 255, 0.04)), s.Radius(4)).Children(func() {
							if m.IsAPC {
								tag("APC", s.Hex("#C792EA"))
							}
							e.link(r)
							e.deleteButton(refName(r), func() { g.Members = slices.Delete(slices.Clone(g.Members), j, j+1) })
						})
					}
					e.picker("+ 怪物", e.find(domain.CategoryMonster), func(r presenter.EntityRef) {
						v.Monsters[r.Code] = r
						g.Members = append(slices.Clone(g.Members), domain.HellMember{Code: r.Code})
						e.change()
					})
				})
				e.deleteButton(fmt.Sprintf("怪物组 %d", g.Index), func() { d.Groups = slices.Delete(slices.Clone(d.Groups), i, i+1) })
			})
		})
		ui.Row().Children(func() {
			ui.Button("+ 怪物组").OnClick(func() {
				g := domain.HellGroup{Grade: "A"}
				for _, o := range d.Groups {
					g.Index, g.Grade = max(g.Index, o.Index+1), o.Grade
				}
				d.Groups = append(slices.Clone(d.Groups), g)
				e.page["hell"] = lastPage
				e.change()
			})
		})
	})
}

var questGrades = []option{
	{"[epic]", "主线"}, {"[common unique]", "普通"}, {"[daily]", "每日"}, {"[normaly repeat]", "可重复"}, {"[achievement]", "成就"},
	{"[training]", "修炼"}, {"[urgent]", "紧急"}, {"[title]", "称号"},
}

var questTypes = []option{
	{"[meet npc]", "与 NPC 对话"}, {"[hunt monster]", "击杀怪物"}, {"[seeking]", "收集物品"}, {"[condition under clear]", "按条件通关"},
	{"[hunt enemy]", "击败敌人"}, {"[clear map]", "通关房间"}, {"[reach the range]", "到达地点"},
}

func (e *docEditor) quest(v *presenter.QuestView) {
	d := &v.Data
	e.section("任务", "", []string{"[name]", "[grade]", "[level]", "[min level]", "[max level]", "[difficulty]"}, func() {
		fields(func() { e.strField("任务名称", &d.Name) })
		fields(func() {
			labelled("任务类别", func() { e.pick("任务类别", &d.Grade, questGrades) })
			labelled("可接等级", func() {
				e.num("最低等级", &d.MinLevel).Style(s.Width(56))
				ui.Text("-").Style(stMuted)
				e.num("最高等级", &d.MaxLevel).Style(s.Width(56))
			})
			labelled("经验难度", func() {
				e.pick("经验难度", &d.Difficulty, []option{{"", "未设置"}, {"S", "S"}, {"A", "A"}, {"B", "B"}, {"C", "C"}, {"M", "M"}}).Style(s.MinWidth(84))
			})
			e.numField("金币倍率", &d.GoldMultiple)
		})
	})
	e.section("接取与完成", "点击 NPC 名称打开它的文件。", []string{"[npc index]", "[complete npc index]"}, func() {
		npc := func(label string, code *int32, none string) {
			listRow(false, func() {
				ui.Text(label).Style(stMuted, s.Width(72), s.NoShrink(true))
				if *code <= 0 {
					ui.Text(none).Style(s.Grow(1), stOneLine, stMuted)
				} else {
					e.cell(refOf(v.NPCs, *code))
				}
				e.picker("更换"+label, e.find(domain.CategoryNPC), func(r presenter.EntityRef) {
					v.NPCs[r.Code], *code = r, r.Code
					e.change()
				})
			})
		}
		npc("接取 NPC", &d.NPC, "无（自动接取）")
		npc("完成 NPC", &d.CompleteNPC, "无（达成后自动完成）")
	})
	e.section("目标", "目标参数的布局随任务类型变化，请在代码视图中修改。", nil, func() {
		listRow(false, func() {
			ui.Text(optionLabel(questTypes, d.Type)).Style(s.NoShrink(true), s.FontWeight(s.Medium))
			ui.Text(valuesText(slices.Concat(d.IntData, d.StringData))).Style(s.Grow(1), stOneLine, stSmall).Selectable()
		})
		links := func(label string, codes []int32) {
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Wrap(true), s.Align(s.Center)).Children(func() {
				ui.Text(label).Style(stMuted, s.Width(72), s.NoShrink(true))
				for _, c := range codes {
					e.link(refOf(v.Quests, c))
				}
			})
		}
		for i, group := range d.Prerequisites {
			label := "前置任务"
			if i > 0 {
				label = "或者"
			}
			links(label, group)
		}
		if len(d.Related) > 0 {
			links("关联任务", d.Related)
		}
	})
	e.section("对话", "", []string{"[depend message]", "[condition message]", "[solve message]", "[complete message]"}, func() {
		e.area("接取时", &d.DependMessage)
		e.area("进行中", &d.ConditionMessage)
		e.area("完成时", &d.SolveMessage)
		if d.CompleteMessage != "" {
			e.area("完成后（70 级客户端不使用）", &d.CompleteMessage)
		}
	})
	if len(d.DependItems) > 0 {
		e.section("接取时给予", "", []string{"[depend give item]"}, func() { e.codeCounts("depend", &d.DependItems, v.Items) })
	}
	switch {
	case d.RewardsAreItems || d.RewardType == "" && len(d.RewardValues) == 0:
		e.section("奖励", "全部给予。编号 0 是金币，数额由等级、经验难度和金币倍率决定。", []string{"[reward int data]"}, func() {
			e.rewards("reward", &d.Rewards, v.Items, func() { d.RewardsAreItems = true })
		})
	default:
		e.section("奖励", "这种奖励不是物品，请在代码视图中修改。", nil, func() {
			listRow(false, func() { ui.Text(d.RewardType + " " + valuesText(d.RewardValues)).Selectable() })
		})
	}
	e.section("可选奖励", "玩家选择其中一件。", []string{"[reward selection int data]"}, func() {
		e.rewards("choice", &d.SelectRewards, v.Items, nil)
	})
	if d.RewardExp != 0 || d.RewardGold != 0 || d.RewardSP != 0 {
		e.section("直接奖励", "只有部分版本使用。", []string{"[reward exp]", "[reward gold]", "[reward sp]"}, func() {
			fields(func() {
				e.numField("经验", &d.RewardExp)
				e.numField("金币", &d.RewardGold)
				e.numField("SP", &d.RewardSP)
			})
		})
	}
}

func valuesText(values []domain.Value) string {
	out := make([]string, len(values))
	for i, v := range values {
		if out[i] = v.Str; v.Str == "" {
			out[i] = formatFloat(v.Num)
		}
	}
	return strings.Join(out, "  ")
}

func (e *docEditor) codeCounts(key string, list *[]domain.CodeCount, refs presenter.Refs) {
	e.paged(key, len(*list), 30, func(i int) {
		it := &(*list)[i]
		r := refOf(refs, it.Code)
		listRow(false, func() {
			e.cell(r)
			e.num(refName(r)+"的数量", &it.Count)
			e.deleteButton(refName(r), func() { *list = slices.Delete(slices.Clone(*list), i, i+1) })
		})
	})
	ui.Row().Children(func() {
		e.picker("+ 添加物品", e.find(""), func(r presenter.EntityRef) {
			refs[r.Code] = r
			*list = append(slices.Clone(*list), domain.CodeCount{Code: r.Code, Count: 1})
			e.change()
		})
	})
}

func (e *docEditor) rewards(key string, list *[]domain.QuestReward, refs presenter.Refs, added func()) {
	if len(*list) == 0 {
		listEmpty("没有奖励物品")
	} else {
		listHead(col{"物品", 0}, col{"数量", 72}, col{"", colDelete})
	}
	e.paged(key, len(*list), 30, func(i int) {
		it := &(*list)[i]
		r := refOf(refs, it.Code)
		name := refName(r)
		if it.Code == 0 {
			name = "金币"
		}
		listRow(false, func() {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
				if it.Code == 0 {
					ui.Text(name).Style(s.TextColor(s.Hex("#F2C94C")), s.Padding(2, 4))
				} else {
					e.link(r)
				}
				if it.ForJob {
					tag(fmt.Sprintf("职业 %d · 转职 %d", it.Job, it.Grow), s.Hex("#C792EA"))
				}
			})
			e.num(name+"的奖励数量", &it.Count)
			e.deleteButton("奖励"+name, func() { *list = slices.Delete(slices.Clone(*list), i, i+1) })
		})
	})
	ui.Row().Children(func() {
		e.picker("+ 添加物品", e.find(""), func(r presenter.EntityRef) {
			refs[r.Code] = r
			*list = append(slices.Clone(*list), domain.QuestReward{Code: r.Code, Count: 1})
			if added != nil {
				added()
			}
			e.page[key] = lastPage
			e.change()
		})
	})
}

var (
	colRoom  = s.Hex("#33415C")
	colStart = s.Hex("#3FA66B")
	colBoss  = s.Hex("#C2473F")
)

func (e *docEditor) dungeon(v *presenter.DungeonView) {
	d := &v.Data
	e.section("副本", "", []string{"[name]", "[minimum required level]", "[basis level]", "[fatigue]"}, func() {
		fields(func() {
			e.strField("名称", &d.Name)
			e.numField("最低进入等级", &d.RequiredLevel)
			e.numField("基准等级", &d.BasisLevel)
			e.numField("疲劳值", &d.Fatigue)
		})
		fields(func() {
			labelled("推荐等级", func() {
				e.num("推荐等级下限", &d.RecommendedLevel[0]).Style(s.Width(56))
				ui.Text("-").Style(stMuted)
				e.num("推荐等级上限", &d.RecommendedLevel[1]).Style(s.Width(56))
			})
			labelled("经验系数", func() { e.float("经验系数", &d.ExpBonus) })
			e.numField("复活币上限", &d.CoinLimit)
			if len(d.Champions) > 0 {
				e.numbers("各难度精英怪数", d.Champions)
			}
		})
		if len(d.RequiredItem) > 0 {
			labelled("所需物品", func() { e.link(refOf(v.Items, d.RequiredItem[0])) })
		}
		e.area("说明", &d.Explain)
	})
	if len(d.Mazes) == 0 {
		e.section("迷宫", "", nil, func() { listEmpty("这个副本没有 [maze info]，请使用代码视图。") })
		return
	}
	e.section("迷宫", "绿色是起点，红色是领主房间，通道是相邻房间之间的门。点击格子查看和修改；橙色的门在对面没有对应的门。",
		[]string{"[greed]", "[size]"}, func() {
			at := 0
			if len(d.Mazes) > 1 {
				names := make([]string, len(d.Mazes))
				for i, m := range d.Mazes {
					if names[i] = fmt.Sprintf("布局 %d", i+1); m.QuestConnection != [3]int32{} {
						names[i] += "（任务）"
					}
				}
				at = e.chips("迷宫布局", "maze", names)
			}
			e.maze(v, &d.Mazes[at])
		})
}

func (e *docEditor) maze(v *presenter.DungeonView, m *domain.DungeonMaze) {
	const cell, gap = 52, 12
	cells := m.Cells()
	rows, cols := len(cells), 0
	if rows > 0 {
		cols = len(cells[0])
	}
	if rows == 0 || cols == 0 {
		listEmpty("这个布局没有房间")
		return
	}
	px, py := min(max(e.sel["x"], 0), cols-1), min(max(e.sel["y"], 0), rows-1)
	height := min(float32(rows*(cell+gap)+gap+16), 460)

	layout := func(w, h float32) (step, x0, y0 float32) {
		step = min(cell+gap, (w-16)/float32(cols), (h-16)/float32(rows))
		return step, (w - step*float32(cols)) / 2, (h - step*float32(rows)) / 2
	}
	e.diagram("副本房间图", height, func(p *ui.Painter, w, h float32) {
		cells := m.Cells()
		if len(cells) != rows {
			return
		}
		step, x0, y0 := layout(w, h)
		pad := step * gap / (cell + gap) / 2
		exits := func(x, y int) domain.RoomExits {
			if x < 0 || y < 0 || x >= cols || y >= rows {
				return 0
			}
			return cells[y][x].Exits
		}
		for y, line := range cells {
			for x, c := range line {
				rx, ry := x0+float32(x)*step+pad, y0+float32(y)*step+pad
				side := step - 2*pad
				room := ui.Rect{X: rx, Y: ry, W: side, H: side}
				if c.Empty {
					p.Fill(room, s.RGBA(255, 255, 255, 0.025), 5)
				} else {
					door := side * 0.3
					mid := (side - door) / 2
					for _, dr := range []struct {
						exit, back domain.RoomExits
						dx, dy     int
						at         ui.Rect
					}{
						{domain.ExitRight, domain.ExitLeft, 1, 0, ui.Rect{X: rx + side, Y: ry + mid, W: pad, H: door}},
						{domain.ExitLeft, domain.ExitRight, -1, 0, ui.Rect{X: rx - pad, Y: ry + mid, W: pad, H: door}},
						{domain.ExitUp, domain.ExitDown, 0, -1, ui.Rect{X: rx + mid, Y: ry - pad, W: door, H: pad}},
						{domain.ExitDown, domain.ExitUp, 0, 1, ui.Rect{X: rx + mid, Y: ry + side, W: door, H: pad}},
					} {
						if c.Exits&dr.exit != 0 {
							col := s.Hex("#6B7FA8")
							if exits(x+dr.dx, y+dr.dy)&dr.back == 0 {
								col = s.Palette.Warning
							}
							p.Fill(dr.at, col, 0)
						}
					}
					fill := colRoom
					switch {
					case c.IsBoss:
						fill = colBoss
					case c.IsStart:
						fill = colStart
					}
					p.Fill(room, fill, 5)
					diagramText(p, c.RoomCode, rx+5, ry+4, side, s.Palette.Text)
					label := ""
					switch {
					case c.IsBoss && c.IsStart:
						label = "起点/领主"
					case c.IsBoss:
						label = "领主"
					case c.IsStart:
						label = "起点"
					case len(c.Maps) > 0:
						label = fmt.Sprintf("%d 图", len(c.Maps))
					}
					if side > 34 {
						diagramText(p, label, rx+5, ry+side-18, side-6, s.Palette.Text)
					}
				}
				if x == e.sel["x"] && y == e.sel["y"] {
					p.Border(ui.Rect{X: rx - 2, Y: ry - 2, W: side + 4, H: side + 4}, s.Palette.Accent, 2, 6)
				}
			}
		}
	}, func(x, y, w, h float32, _ bool) {
		step, x0, y0 := layout(w, h)
		cx, cy := int(math.Floor(float64((x-x0)/step))), int(math.Floor(float64((y-y0)/step)))
		if cx >= 0 && cy >= 0 && cx < cols && cy < rows {
			e.sel["x"], e.sel["y"] = cx, cy
			e.redraw()
		}
	})
	c := cells[py][px]
	ui.Column().Label("房间属性").Style(s.Width(s.Fill), s.Gap(8), s.Padding(10), s.Radius(5), s.Background(s.RGBA(255, 255, 255, 0.03))).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(fmt.Sprintf("第 %d 列 第 %d 行", px+1, py+1)).Style(s.FontWeight(s.Semibold), s.NoWrap(true))
			tag("房间代码 "+c.RoomCode, s.Hex("#7FB2FF")).Tooltip("AA 表示没有门；字母由上下左右四个门的组合决定")
			for _, x := range []struct {
				label string
				exit  domain.RoomExits
			}{{"上", domain.ExitUp}, {"下", domain.ExitDown}, {"左", domain.ExitLeft}, {"右", domain.ExitRight}} {
				e.check(x.label+"门", c.Exits&x.exit != 0, func(on bool) {
					to := c.Exits &^ x.exit
					if on {
						to |= x.exit
					}
					if err := m.SetRoom(px, py, to, e.sel["unlinked"] == 0); err != nil {
						e.err.Set(err.Error())
						return
					}
					e.change()
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center), s.Wrap(true)).Children(func() {
			e.check("同步相邻房间的门", e.sel["unlinked"] == 0, func(on bool) {
				e.sel["unlinked"] = 1
				if on {
					e.sel["unlinked"] = 0
				}
			})
			here := domain.MapPoint{X: int32(px), Y: int32(py)}
			mark := func(label string, list *[]domain.MapPoint, on bool) {
				e.check(label, on, func(on bool) {
					*list = slices.DeleteFunc(slices.Clone(*list), func(p domain.MapPoint) bool { return p == here })
					if on {
						*list = append(*list, here)
					}
					e.change()
				})
			}
			mark("起点", &m.Start, c.IsStart)
			mark("领主房间", &m.Boss, c.IsBoss)
		})
		maps := func(title string, list *[]domain.RoomMaps) {
			ui.Text(title).Style(stSmall)
			n := 0
			for i := range *list {
				if r := &(*list)[i]; int(r.X) == px && int(r.Y) == py {
					for j, code := range r.Maps {
						n++
						ref := refOf(v.Maps, code)
						listRow(false, func() {
							e.cell(ref)
							e.deleteButton(refName(ref), func() {
								*list = slices.Clone(*list)
								if left := slices.Delete(slices.Clone(r.Maps), j, j+1); len(left) > 0 {
									(*list)[i].Maps = left
								} else {
									*list = slices.Delete(*list, i, i+1)
								}
							})
						})
					}
				}
			}
			if n == 0 {
				listEmpty("没有指定，由游戏按房间代码挑选")
			}
			ui.Row().Children(func() {
				e.picker("+ 地图", e.find(domain.CategoryMap), func(r presenter.EntityRef) {
					v.Maps[r.Code] = r
					*list = slices.Clone(*list)
					for i := range *list {
						if o := &(*list)[i]; int(o.X) == px && int(o.Y) == py {
							o.Maps = append(slices.Clone(o.Maps), r.Code)
							e.change()
							return
						}
					}
					*list = append(*list, domain.RoomMaps{X: int32(px), Y: int32(py), Maps: []int32{r.Code}})
					e.change()
				})
			})
		}
		maps("房间使用的地图（多个时随机一张）", &m.Rooms)
		if c.IsBoss || len(c.BossMaps) > 0 {
			maps("作为领主房间时使用的地图", &m.BossRooms)
		}
	})
	size := [2]int32{m.Width, m.Height}
	fields(func() {
		labelled("迷宫大小（列 × 行）", func() {
			e.plainNum("迷宫列数", &size[0])
			ui.Text("×").Style(stMuted)
			e.plainNum("迷宫行数", &size[1])
			ui.Button("调整大小").OnClick(func() {
				if size == [2]int32{m.Width, m.Height} {
					return
				}
				if err := m.Resize(int(size[0]), int(size[1])); err != nil {
					e.err.Set("迷宫的列数和行数须在 1 到 64 之间")
					return
				}
				e.change()
			})
		})
	})
}

var townAreaTypes = []option{
	{domain.TownAreaNormal, "普通区域"}, {domain.TownAreaGate, "返回大地图的门"}, {domain.TownAreaDungeonGate, "副本入口"},
}

func townAreaColor(kind string) s.Color {
	switch kind {
	case domain.TownAreaGate:
		return s.Hex("#58C08A")
	case domain.TownAreaDungeonGate:
		return s.Hex("#E9604F")
	}
	return s.Hex("#6F9BEF")
}

func (e *docEditor) town(v *presenter.TownView) {
	d := &v.Data
	e.section("城镇", "", []string{"[name]", "[limit level]"}, func() {
		fields(func() {
			e.strField("名称", &d.Name)
			e.numField("进入等级", &d.LimitLevel)
		})
		if len(d.MustClear) > 0 && d.MustClear[0] > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Wrap(true), s.Align(s.Center)).Children(func() {
				ui.Text("须先通关").Style(stMuted)
				for _, c := range d.MustClear {
					e.link(refOf(v.Dungeons, c))
				}
			})
		}
	})
	rectOf := func(a *domain.TownArea) image.Rectangle {
		r := a.MinimapRect
		return image.Rect(int(r[0]), int(r[1]), int(r[2]), int(r[3]))
	}
	area := func() (out image.Rectangle) {
		for i := range d.Areas {
			if d.Areas[i].HasMinimap {
				out = out.Union(rectOf(&d.Areas[i]))
			}
		}
		return out
	}
	place := func(vp viewport, r image.Rectangle) ui.Rect {
		x0, y0 := vp.at(int32(r.Min.X), int32(r.Min.Y))
		x1, y1 := vp.at(int32(r.Max.X), int32(r.Max.Y))
		return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	}
	e.section("小地图", "蓝色是普通区域，绿色是返回大地图的门，红色是副本入口。点击选中区域，双击打开对应的 .map。", []string{"[area]"}, func() {
		if area().Empty() {
			listEmpty("没有区域设置 [minimap rect]")
		} else {
			e.diagram("城镇小地图", 280, func(p *ui.Painter, w, h float32) {
				vp := fitViewport(area(), w, h, 20)
				for i := range d.Areas {
					a := &d.Areas[i]
					if !a.HasMinimap {
						continue
					}
					r, c := place(vp, rectOf(a)), townAreaColor(a.Type)
					p.Fill(r, c.Alpha(0.22), 3)
					width := float32(1)
					if i == e.sel["area"] {
						c, width = s.Palette.Accent, 2
					}
					p.Border(r, c, width, 3)
					if a.Type == domain.TownAreaGate || a.Type == domain.TownAreaDungeonGate {
						cx, cy := r.X+r.W/2, r.Y+r.H/2
						p.FillPath(new(ui.Path).MoveTo(cx, cy-7).LineTo(cx+7, cy).LineTo(cx, cy+7).LineTo(cx-7, cy).Close(), townAreaColor(a.Type))
					}
					diagramText(p, fmt.Sprintf("%d %s", a.Index, townMapName(v, a)), r.X+4, r.Y+3, max(r.W-6, 40), s.Palette.Text)
				}
			}, func(x, y, w, h float32, twice bool) {
				vp := fitViewport(area(), w, h, 20)
				hit, best := -1, float32(math.MaxFloat32)
				for i := range d.Areas {

					r := place(vp, rectOf(&d.Areas[i]))
					if d.Areas[i].HasMinimap && x >= r.X && y >= r.Y && x <= r.X+r.W && y <= r.Y+r.H && r.W*r.H < best {
						hit, best = i, r.W*r.H
					}
				}
				if hit < 0 {
					return
				}
				if m := v.Maps[d.Areas[hit].Map]; twice && m.Known() {
					e.a.choose(m.Path)
					return
				}
				e.sel["area"] = hit
				e.redraw()
			})
		}
		for i := range d.Areas {
			e.townArea(v, i)
		}
		ui.Row().Children(func() {
			e.picker("+ 区域", e.find(domain.CategoryMap), func(r presenter.EntityRef) {
				if !r.Known() {
					e.a.c.Toast("请选择已有的地图文件")
					return
				}
				a := domain.TownArea{Map: strings.TrimPrefix(r.Path, "map/"), Type: domain.TownAreaNormal}
				for _, o := range d.Areas {
					a.Index = max(a.Index, o.Index+1)
				}
				v.Maps[a.Map] = r
				d.Areas = append(slices.Clone(d.Areas), a)
				e.sel["area"] = len(d.Areas) - 1
				e.change()
			})
		})
	})
}

func townMapName(v *presenter.TownView, a *domain.TownArea) string {
	if m := v.Maps[a.Map]; m.Name != "" {
		return m.Name
	}
	return strings.TrimSuffix(path.Base(a.Map), path.Ext(a.Map))
}

func (e *docEditor) townArea(v *presenter.TownView, i int) {
	d := &v.Data
	a := &d.Areas[i]
	of := fmt.Sprintf("区域 %d ", a.Index)
	ui.Column().Label(strings.TrimSpace(of)).Style(s.Width(s.Fill), s.Gap(6), s.Padding(8), s.Radius(5), s.BorderWidth(1),
		s.BorderColor(map[bool]s.Color{true: s.Palette.Accent.Alpha(0.7), false: colCardLine}[i == e.sel["area"]])).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(fmt.Sprint(a.Index)).Style(s.FontWeight(s.Semibold), s.NoShrink(true))
			ui.Box().Style(s.Width(10), s.Height(10), s.Radius(2), s.NoShrink(true), s.Background(townAreaColor(a.Type)))
			m := v.Maps[a.Map]
			if m.Known() {
				ui.ButtonBase().Label("打开地图 "+a.Map).Tooltip(m.Path).OnClick(func() { e.a.choose(m.Path) }).Style(s.Grow(1), s.Basis(0), s.MinWidth(0),
					s.Gap(8), s.Padding(2, 4), s.Radius(3), s.Justify(s.Start), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.07)))).Children(func() {
					ui.Text(townMapName(v, a)).Style(stOneLine, s.TextColor(colLink))
					ui.Text(a.Map).Style(stOneLine, stSmall)
				})
			} else {
				ui.Text(a.Map+"（文件不存在）").Style(s.Grow(1), stOneLine, s.TextColor(s.Palette.Warning))
			}
			if i != e.sel["area"] && a.HasMinimap {
				e.smallButton("◎", "在小地图上选中"+of, func() {
					e.sel["area"] = i
					e.redraw()
				})
			}
			e.deleteButton(strings.TrimSpace(of), func() { d.Areas = slices.Delete(slices.Clone(d.Areas), i, i+1) })
		})
		fields(func() {
			if a.HasMinimap {
				labelled("小地图矩形 x1 y1 x2 y2", func() {
					for k, n := range []string{"x1", "y1", "x2", "y2"} {
						e.num(of+n, &a.MinimapRect[k]).Style(s.Width(56))
					}
				})
			} else {
				ui.Button("+ 小地图矩形").OnClick(func() {
					a.HasMinimap, a.MinimapRect = true, [4]int32{0, 0, 40, 30}
					e.sel["area"] = i
					e.change()
				})
			}
			labelled("类型", func() {
				kind := a.Type
				e.pickThen(of+"类型", kind, townAreaTypes, func(to string) {
					a.Type = to
					switch {
					case to == domain.TownAreaNormal:
						a.Args = nil
					case to == domain.TownAreaGate && len(a.Args) < 2:
						a.Args = []int32{0, 0}
					case to == domain.TownAreaDungeonGate && len(a.Args) != 1:
						a.Args = []int32{1}
					}
					e.change()
				})
			})
			label := ""
			switch a.Type {
			case domain.TownAreaGate:
				label = "门坐标 x y"
			case domain.TownAreaDungeonGate:
				label = "大地图编号"
			}
			if len(a.Args) > 0 {
				if label == "" {
					label = "参数"
				}
				labelled(label, func() {
					for k := range a.Args {
						e.num(fmt.Sprintf("%s%s %d", of, label, k+1), &a.Args[k]).Style(s.Width(60))
					}
				})
			}
		})
	})
}

func (e *docEditor) pickThen(label, value string, options []option, chosen func(string)) {
	v := value
	sig := ui.NewSignal(v)
	values := []string{}
	for _, o := range options {
		values = append(values, o.value)
	}
	if !slices.Contains(values, value) {
		values = append(values, value)
	}
	ui.Watch(sig.Get, func(t, _ string) {
		if t != v {
			v = t
			chosen(t)
		}
	})
	ui.SelectNamed(sig, values, func(o string) string { return optionLabel(options, o) }).Label(label).Style(s.MinWidth(130), s.NoShrink(true))
}

type mapGroup struct {
	key, title string
	tags       []string
	color      s.Color
	n          int
	at         func(i int) (x, y, z *int32)
	who        func(i int) (presenter.EntityRef, string)
	extra      func(i int)
	remove     func(i int)
	add        func()
}

func (e *docEditor) mapRoom(v *presenter.MapView) {
	d := &v.Data
	groups := e.mapGroups(v)
	e.section("地图", "", []string{"[map name]", "[type]"}, func() {
		fields(func() {
			e.strField("名称", &d.Name)
			e.strField("适用的房间代码", &d.Greed)
		})
		if len(d.Dungeons) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Wrap(true), s.Align(s.Center)).Children(func() {
				ui.Text("所属副本").Style(stMuted)
				for _, c := range d.Dungeons {
					e.link(refOf(v.Dungeons, c))
				}
			})
		}
	})
	area := func() (out image.Rectangle) {
		include := func(x, y, w, h int32) {
			out = out.Union(image.Rect(int(x), int(y), int(x+max(w, 1)), int(y+max(h, 1))))
		}
		for _, g := range groups {
			for i := range g.n {
				x, y, _ := g.at(i)
				include(*x, *y, 1, 1)
			}
		}
		for _, r := range d.WalkAreas {
			include(r.X, r.Y, r.Width, r.Height)
		}
		for _, r := range d.TownGates {
			include(r.X, r.Y, r.Width, r.Height)
		}
		return out
	}
	total := len(d.TownGates) + len(d.WalkAreas)
	for _, g := range groups {
		total += g.n
	}
	e.section("分布图", "点击标记选中对应的条目，双击打开它的文件。坐标单位是地图像素。", nil, func() {
		if total == 0 {
			listEmpty("这张地图没有放置任何东西")
			return
		}
		e.diagram("地图分布图", 300, func(p *ui.Painter, w, h float32) {
			vp := fitViewport(area(), w, h, 26)
			box := func(x, y, bw, bh int32, c s.Color, label string) {
				x0, y0 := vp.at(x, y)
				r := ui.Rect{X: x0, Y: y0, W: float32(bw) * vp.zoom, H: float32(bh) * vp.zoom}
				p.Fill(r, c.Alpha(0.10), 0)
				p.Border(r, c.Alpha(0.7), 1, 0)
				diagramText(p, label, x0+3, y0+2, 120, c)
			}
			for _, r := range d.WalkAreas {
				box(r.X, r.Y, r.Width, r.Height, s.Hex("#5B6784"), "")
			}
			for _, r := range d.TownGates {
				box(r.X, r.Y, r.Width, r.Height, s.Hex("#F2A65A"), "传送")
			}
			few := total <= 40
			for _, g := range groups {
				for i := range g.n {
					x, y, _ := g.at(i)
					cx, cy := vp.at(*x, *y)
					chosen := e.mark == fmt.Sprint(g.key, ":", i)
					radius := float32(5)
					if chosen {
						radius = 7
						p.FillPath(new(ui.Path).Circle(cx, cy, radius+3), s.Palette.Accent)
					}
					p.FillPath(new(ui.Path).Circle(cx, cy, radius), g.color)
					if few || chosen {
						r, label := g.who(i)
						if label == "" {
							label = refName(r)
						}
						const room = 110
						text := p.ShapeText(label, s.Of(s.FontSize(11), s.SingleLine(true)), room)
						tx := cx + 8
						if tw := text.Width; tx+tw > w {
							tx = cx - 8 - tw
						}
						p.Text(text, tx, cy-7, s.Palette.Text)
					}
				}
			}
		}, func(x, y, w, h float32, twice bool) {
			vp := fitViewport(area(), w, h, 26)
			best := float32(14 * 14)
			var hit *mapGroup
			at := 0
			for k := range groups {
				g := &groups[k]
				for i := range g.n {
					px, py, _ := g.at(i)
					cx, cy := vp.at(*px, *py)
					if dist := (cx-x)*(cx-x) + (cy-y)*(cy-y); dist < best {
						best, hit, at = dist, g, i
					}
				}
			}
			if hit == nil {
				return
			}
			if r, _ := hit.who(at); twice && r.Known() {
				e.a.choose(r.Path)
				return
			}
			e.mark, e.page["map-"+hit.key] = fmt.Sprint(hit.key, ":", at), at/mapPageRows
			e.redraw()
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Wrap(true)).Children(func() {
			for _, g := range groups {
				if g.n > 0 {
					ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Width(9), s.Height(9), s.Radius(5), s.Background(g.color))
						ui.Text(fmt.Sprintf("%s %d", g.title, g.n)).Style(stSmall, s.NoWrap(true))
					})
				}
			}
		})
	})
	for _, g := range groups {
		if g.n > 0 || g.add != nil {
			e.mapGroup(g)
		}
	}
	if len(d.TownGates) > 0 {
		e.section("城镇传送区域", "走进矩形会传送到另一个城镇区域。", []string{"[town movable area]"}, func() {
			listHead(col{"通往", 0}, col{"城镇 / 区域", 116}, col{"x  y  宽  高", 232}, col{"", colDelete})
			for i := range d.TownGates {
				g := &d.TownGates[i]
				of := fmt.Sprintf("传送区域 %d ", i+1)
				listRow(false, func() {
					e.cell(refOf(v.Towns, g.Town))
					e.num(of+"城镇", &g.Town).Style(s.Width(54))
					e.num(of+"区域", &g.Area).Style(s.Width(54))
					for _, c := range []struct {
						n string
						v *int32
					}{{"x", &g.X}, {"y", &g.Y}, {"宽", &g.Width}, {"高", &g.Height}} {
						e.num(of+c.n, c.v).Style(s.Width(52))
					}
					e.deleteButton(of, func() { d.TownGates = slices.Delete(slices.Clone(d.TownGates), i, i+1) })
				})
			}
		})
	}
}

const mapPageRows = 25

func (e *docEditor) mapGroup(g mapGroup) {
	e.section(fmt.Sprintf("%s（%d）", g.title, g.n), "", g.tags, func() {
		if g.n > 0 {
			listHead(col{"名称", 0}, col{"x", 58}, col{"y", 58}, col{"z", 48})
		}
		e.paged("map-"+g.key, g.n, mapPageRows, func(i int) {
			r, label := g.who(i)
			name := label
			if name == "" {
				name = refName(r)
			}
			of := fmt.Sprintf("%s %d %s ", g.title, i+1, name)
			listRow(e.mark == fmt.Sprint(g.key, ":", i), func() {
				ui.Box().Style(s.Width(9), s.Height(9), s.Radius(5), s.NoShrink(true), s.Background(g.color))
				if label != "" {
					ui.Text(label).Style(s.Grow(1), s.Basis(0), stOneLine)
				} else {
					e.cell(r)
				}
				if g.extra != nil {
					g.extra(i)
				}
				x, y, z := g.at(i)
				e.num(of+"x", x).Style(s.Width(58))
				e.num(of+"y", y).Style(s.Width(58))
				if z != nil {
					e.num(of+"z", z).Style(s.Width(48))
				} else {
					ui.Box().Style(s.Width(48), s.NoShrink(true))
				}
				if g.remove != nil {
					e.deleteButton(strings.TrimSpace(of), func() {
						g.remove(i)
						e.mark = ""
					})
				}
			})
		})
		if g.add != nil {
			ui.Row().Children(g.add)
		}
	})
}

var monsterKinds = []option{{"[normal]", "普通"}, {"[champion]", "精英"}, {"[super champion]", "超级精英"}, {"[boss]", "领主"}, {"[NPC]", "NPC"}}

func (e *docEditor) mapGroups(v *presenter.MapView) []mapGroup {
	d := &v.Data
	center := func() (x, y int32) {
		var n int32
		for _, m := range d.Monsters {
			x, y, n = x+m.X, y+m.Y, n+1
		}
		for _, o := range d.NPCs {
			x, y, n = x+o.X, y+o.Y, n+1
		}
		if n == 0 {
			return 400, 300
		}
		return x / n, y / n
	}
	groups := []mapGroup{
		{key: "npc", title: "NPC", tags: []string{"[npc]"}, color: s.Hex("#58C08A"), n: len(d.NPCs),
			at:  func(i int) (x, y, z *int32) { return &d.NPCs[i].X, &d.NPCs[i].Y, &d.NPCs[i].Z },
			who: func(i int) (presenter.EntityRef, string) { return refOf(v.NPCs, d.NPCs[i].Code), "" },
			extra: func(i int) {
				e.pick(fmt.Sprintf("NPC %d 朝向", i+1), &d.NPCs[i].Direction, []option{{"[left]", "朝左"}, {"[right]", "朝右"}}).Style(s.MinWidth(84))
			},
			remove: func(i int) { d.NPCs = slices.Delete(slices.Clone(d.NPCs), i, i+1) },
			add: func() {
				e.picker("+ NPC", e.find(domain.CategoryNPC), func(r presenter.EntityRef) {
					v.NPCs[r.Code] = r
					n := domain.MapNPC{Code: r.Code, Direction: "[left]"}
					n.X, n.Y = center()
					d.NPCs = append(slices.Clone(d.NPCs), n)
					e.mark, e.page["map-npc"] = fmt.Sprint("npc:", len(d.NPCs)-1), lastPage
					e.change()
				})
			}},
		{key: "monster", title: "怪物", tags: []string{"[monster]"}, color: s.Hex("#E9604F"), n: len(d.Monsters),
			at:  func(i int) (x, y, z *int32) { return &d.Monsters[i].X, &d.Monsters[i].Y, &d.Monsters[i].Z },
			who: func(i int) (presenter.EntityRef, string) { return refOf(v.Monsters, d.Monsters[i].Code), "" },
			extra: func(i int) {
				m := &d.Monsters[i]
				hint := "怪物等级"
				if m.Relative {
					ui.Text("副本+").Style(stSmall, s.NoShrink(true)).Tooltip("等级是与副本基准等级的差")
					hint = "相对副本的等级"
				}
				e.num(fmt.Sprintf("怪物 %d %s", i+1, hint), &m.Level).Style(s.Width(44)).Tooltip(hint)
				if len(m.Extra) > 0 {
					tag(optionLabel(monsterKinds, m.Kind), s.Hex("#C792EA")).Tooltip("带有附加能力，类型只能在代码视图中修改")
				} else {
					e.pick(fmt.Sprintf("怪物 %d 类型", i+1), &m.Kind, monsterKinds).Style(s.MinWidth(84), s.MaxWidth(110))
				}
			},
			remove: func(i int) { d.RemoveMonster(i) },
			add: func() {
				e.picker("+ 怪物", e.find(domain.CategoryMonster), func(r presenter.EntityRef) {
					v.Monsters[r.Code] = r
					m := domain.MapMonster{Code: r.Code, Relative: true}
					m.X, m.Y = center()
					d.AddMonster(m)
					e.mark, e.page["map-monster"] = fmt.Sprint("monster:", len(d.Monsters)-1), lastPage
					e.change()
				})
			}},
		{key: "apc", title: "APC", tags: []string{"[ai character]"}, color: s.Hex("#C792EA"), n: len(d.APCs),
			at:     func(i int) (x, y, z *int32) { return &d.APCs[i].X, &d.APCs[i].Y, &d.APCs[i].Z },
			who:    func(i int) (presenter.EntityRef, string) { return refOf(v.APCs, d.APCs[i].Code), "" },
			remove: func(i int) { d.APCs = slices.Delete(slices.Clone(d.APCs), i, i+1) }},
		{key: "object", title: "可破坏物 / 机关", tags: []string{"[passive object]"}, color: s.Hex("#E9B04A"), n: len(d.Objects),
			at:     func(i int) (x, y, z *int32) { return &d.Objects[i].X, &d.Objects[i].Y, &d.Objects[i].Z },
			who:    func(i int) (presenter.EntityRef, string) { return refOf(v.Objects, d.Objects[i].Code), "" },
			remove: func(i int) { d.Objects = slices.Delete(slices.Clone(d.Objects), i, i+1) },
			add: func() {
				e.picker("+ 机关", e.find(domain.CategoryPassiveObject), func(r presenter.EntityRef) {
					v.Objects[r.Code] = r
					o := domain.MapObject{Code: r.Code}
					o.X, o.Y = center()
					d.Objects = append(slices.Clone(d.Objects), o)
					e.mark, e.page["map-object"] = fmt.Sprint("object:", len(d.Objects)-1), lastPage
					e.change()
				})
			}},
		{key: "event", title: "活动怪物位置", tags: []string{"[event monster position]"}, color: s.Hex("#8A93A8"), n: len(d.EventMonsters),
			at: func(i int) (x, y, z *int32) {
				return &d.EventMonsters[i].X, &d.EventMonsters[i].Y, &d.EventMonsters[i].Z
			},
			who:    func(i int) (presenter.EntityRef, string) { return presenter.EntityRef{}, fmt.Sprintf("位置 %d", i+1) },
			remove: func(i int) { d.EventMonsters = slices.Delete(slices.Clone(d.EventMonsters), i, i+1) }},
	}
	if d.PathGates != [4]domain.MapPoint{} {
		groups = append(groups, mapGroup{key: "gate", title: "房间出入口", tags: []string{"[pathgate pos]"}, color: s.Hex("#7FB2FF"), n: 4,
			at: func(i int) (x, y, z *int32) { return &d.PathGates[i].X, &d.PathGates[i].Y, nil },
			who: func(i int) (presenter.EntityRef, string) {
				return presenter.EntityRef{}, []string{"左门", "右门", "上门", "下门"}[i]
			}})
	}
	return groups
}

var skillModeNames = []option{
	{"", "通用"}, {"[dungeon]", "副本"}, {"[pvp]", "决斗场"}, {"[death tower]", "死亡之塔"}, {"[warroom]", "战争区域"}, {"[assault]", "突袭"},
}

func (e *docEditor) skill(v *presenter.SkillView) {
	names := []string{"技能数据", "同职业技能树"}
	if v.JobLabel != "" {
		names[1] += " · " + v.JobLabel
	}
	if e.chips("技能视图", "tree", names) == 1 {
		e.skillTree()
		return
	}
	d := &v.Data
	e.section("技能", "", []string{"[name]", "[required level]", "[maximum level]", "[purchase cost]"}, func() {
		fields(func() {
			e.strField("名称", &d.Name)
			labelled("类型", func() { e.pick("类型", &d.Type, []option{{"[active]", "主动"}, {"[passive]", "被动"}}) })
		})
		fields(func() {
			e.numField("学习等级", &d.RequiredLevel)
			e.numField("每级间隔", &d.RequiredLevelRange)
			e.numField("最高等级", &d.MaximumLevel)
			if len(d.GrowTypeMaxLevel) > 0 {
				e.numbers("各转职最高等级", d.GrowTypeMaxLevel)
			}
		})
		if len(d.PurchaseCost) > 0 {
			label := "每级消耗 SP"
			if len(d.PurchaseCost) == 1 {
				label = "消耗 SP（所有等级）"
			}
			e.numbers(label, d.PurchaseCost)
		} else {
			ui.Row().Children(func() {
				ui.Button("+ 设置 SP 消耗").OnClick(func() {
					d.PurchaseCost = []int32{0}
					e.change()
				})
			})
		}
		if len(d.ConsumeItem) > 0 {
			labelled("消耗物品", func() { e.link(refOf(v.Items, d.ConsumeItem[0])) })
		}
	})
	e.section("说明", "", []string{"[basic explain]", "[explain]"}, func() {
		e.area("基本说明", &d.BasicExplain)
		e.area("详细说明", &d.Explain)
		if d.CommandExplain != "" {
			e.area("指令说明", &d.CommandExplain)
		}
	})
	e.section("前置技能", "点击名称打开前置技能。", []string{"[pre required skill]"}, func() {
		if len(d.PreRequired) == 0 {
			listEmpty("没有前置技能")
		}
		for i := range d.PreRequired {
			q := &d.PreRequired[i]
			r := refOf(v.Skills, q.Skill)
			listRow(false, func() {
				e.cell(r)
				ui.Text("需要等级").Style(stSmall, s.NoShrink(true))
				e.num("前置技能"+refName(r)+"的等级", &q.Level)
				e.deleteButton("前置技能"+refName(r), func() { d.PreRequired = slices.Delete(slices.Clone(d.PreRequired), i, i+1) })
			})
		}
		if v.Job != "" {
			ui.Row().Children(func() {
				e.picker("+ 前置技能", findIn(v.Skills), func(r presenter.EntityRef) {
					d.PreRequired = append(slices.Clone(d.PreRequired), domain.SkillRequirement{Skill: r.Code, Level: 1})
					e.change()
				})
			})
		}
	})
	e.skillModes(v)
}

func (e *docEditor) skillModes(v *presenter.SkillView) {
	d := &v.Data
	var modes []*domain.SkillMode
	var names []string
	for i := range d.Modes {
		if m := &d.Modes[i]; !m.IsEmpty() || m.Section == "[dungeon]" {
			modes = append(modes, m)
			names = append(names, optionLabel(skillModeNames, m.Section))
		}
	}
	if len(modes) == 0 {
		return
	}
	var tags []string
	e.section("数值", "同一技能可以为副本、决斗场等分别设置数值。", tags, func() {
		m := modes[e.chips("数值适用的模式", "mode", names)]
		lock := func(tag string) bool {
			return slices.ContainsFunc(e.ro, func(key string) bool {
				key = strings.ToLower(key)
				return strings.HasSuffix(strings.TrimRight(key, "#0123456789"), tag) && (m.Section == "") != strings.Contains(key, "/") &&
					strings.Contains(key, m.Section)
			})
		}
		pair := func(label, tag string, v *[2]float64) {
			labelled(label, func() {
				off := lock(tag)
				e.float(label+"（1 级）", &v[0]).Disabled(off)
				ui.Text("→").Style(stMuted)
				e.float(label+"（满级）", &v[1]).Disabled(off)
			})
		}
		fields(func() {
			pair("冷却时间 ms（1 级 → 满级）", "[cool time]", &m.CoolTime)
			pair("消耗 MP（1 级 → 满级）", "[consume mp]", &m.ConsumeMP)
			pair("施放时间 ms（1 级 → 满级）", "[casting time]", &m.CastTime)
		})
		if len(m.StaticData) > 0 {
			ui.Text(fmt.Sprintf("[static data] 固定数值（%d）", len(m.StaticData))).Style(stSmall, s.Padding(6, 0, 0, 0))
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Disabled(lock("[static data]")).Children(func() {
				for i := range m.StaticData {
					labelled(fmt.Sprint(i), func() { e.float(fmt.Sprintf("固定数值 %d", i), &m.StaticData[i]).Style(s.Width(68)) })
				}
			})
		}
		e.levelTable(&m.LevelInfo, lock("[level info]"))
	})
}

func (e *docEditor) levelTable(t *domain.SkillLevelTable, locked bool) {
	if t.Columns == 0 && len(t.Rows) == 0 {
		return
	}
	n := int32(len(t.Rows))
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Padding(6, 0, 0, 0)).Children(func() {
		ui.Text(fmt.Sprintf("[level info] 每级数值（%d 级 × %d 列）", len(t.Rows), t.Columns)).Style(stSmall, s.Grow(1), stOneLine)
		if !locked {
			e.plainNum("等级行数", &n)
			ui.Button("设置行数").Tooltip("新增的等级按最后两级的差值递推").OnClick(func() {
				if n < 1 || n > 1000 || int(n) == len(t.Rows) {
					return
				}
				t.SetLevels(int(n))
				e.change()
			})
		}
	})
	width := 0
	rows := make([]int, len(t.Rows))
	for i, r := range t.Rows {
		rows[i], width = i, max(width, len(r))
	}
	cols := []ui.TableColumn{{Title: "等级", Width: 48, Align: s.End}}
	for i := range width {
		cols = append(cols, ui.TableColumn{Title: fmt.Sprint(i), Width: 84})
	}
	ui.Table(rows, func(i int) int { return i }, cols, func(i, col int) {
		if col == 0 {
			ui.Text(strconv.Itoa(i + 1)).Style(stSmall)
		} else if col <= len(t.Rows[i]) {
			e.float(fmt.Sprintf("%d 级第 %d 列", i+1, col-1), &t.Rows[i][col-1]).Style(s.Width(s.Fill)).Disabled(locked)
		}
	}).RowHeight(34).Label("每级数值").Style(s.Width(s.Fill), s.Height(min(float32(len(rows))*34+40, 380)))
}

const (
	treeNodeW, treeNodeH = 150, 40
	treeGapX, treeGapY   = 12, 22
	treeLabelW           = 52
)

func (e *docEditor) skillTree() {
	if e.tree == nil {
		p, file, model := e.a.p, e.d.path, e.model
		e.a.c.Post(func() {
			e.a.bg(func() func() {
				tree, err := p.LoadJobSkillTree(file)
				return func() {
					switch {
					case e.model != model:
					case err != nil:
						e.sel["tree"] = 0
						e.err.Set("技能树载入失败：" + err.Error())
						e.redraw()
					default:
						e.tree = tree
						e.redraw()
					}
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(40)).Children(func() { ui.Spinner() })
		return
	}
	v := e.tree
	title := "技能树"
	if v.JobLabel != "" {
		title = v.JobLabel + " 技能树"
	}
	e.section(title, "按学习等级分层，连线指向需要前置技能的技能，数字是要求的前置等级。点击技能打开它的文件。", nil, func() {
		if len(v.Tree.Tiers) == 0 {
			listEmpty("没有找到技能")
			return
		}
		if len(v.Tree.Cycles) > 0 {
			ui.Text(fmt.Sprintf("有 %d 个技能互为前置，无法学习", len(v.Tree.Cycles))).Style(s.TextColor(s.Palette.Warning))
		}
		room := ui.Column().Style(s.Width(s.Fill))
		size := room.Size()
		room.Children(func() {
			ui.DynamicOn(func() int {
				w := size.Get().Width
				if w == 0 {
					return 0
				}
				return max(1, int((w-treeLabelW+treeGapX)/(treeNodeW+treeGapX)))
			}, func(cols int) {
				if cols > 0 {
					e.skillTreeNodes(v, cols)
				}
			})
		})
	})
}

func (e *docEditor) skillTreeNodes(v *presenter.SkillTreeView, cols int) {
	type spot struct{ x, y float32 }
	spots := map[int32]spot{}
	type line struct {
		level int32
		y     float32
	}
	var tiers []line
	y := float32(8)
	for _, t := range v.Tree.Tiers {
		tiers = append(tiers, line{t.Level, y})
		for i, code := range t.Skills {
			spots[code] = spot{treeLabelW + float32(i%cols)*(treeNodeW+treeGapX), y + float32(i/cols)*(treeNodeH+treeGapY)}
		}
		y += float32((len(t.Skills)+cols-1)/cols) * (treeNodeH + treeGapY)
	}
	ui.Box().Label("技能树").Style(s.Width(s.Fill), s.Height(y), s.NoShrink(true)).Children(func() {
		lines := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(y))
		lines.Draw(func(p *ui.Painter, r ui.Rect) {
			for i, t := range tiers {
				if i > 0 {
					p.Line(r.X, r.Y+t.y-treeGapY/2, r.X+r.W, r.Y+t.y-treeGapY/2, 1, colCardLine)
				}
			}
			for _, edge := range v.Tree.Edges {
				from, ok1 := spots[edge.From]
				to, ok2 := spots[edge.To]
				if !ok1 || !ok2 {
					continue
				}
				c, width := s.Hex("#5B6784"), float32(1)
				if edge.From == v.Current || edge.To == v.Current {
					c, width = s.Palette.Accent, 2
				}
				x0, y0 := r.X+from.x+treeNodeW/2, r.Y+from.y+treeNodeH
				x1, y1 := r.X+to.x+treeNodeW/2, r.Y+to.y
				bend := max((y1-y0)/2, 12)
				p.StrokePath(new(ui.Path).MoveTo(x0, y0).CubeTo(x0, y0+bend, x1, y1-bend, x1, y1), width, c)
				diagramText(p, fmt.Sprintf("Lv%d", edge.Level), x1+4, y1-15, 40, c)
			}
		})
		for _, t := range tiers {
			ui.Text(fmt.Sprintf("Lv.%d", t.level)).Style(s.Position(s.Absolute), s.Left(0), s.Top(t.y+11), stSmall, s.NoWrap(true))
		}
		for _, t := range v.Tree.Tiers {
			for _, code := range t.Skills {
				n, at := v.Tree.Nodes[code], spots[code]
				if n == nil {
					continue
				}
				name := n.Name
				if name == "" {
					name = path.Base(n.Path)
				}
				border := colCardLine
				if n.Type == "[passive]" {
					border = s.Hex("#4B6B57")
				}
				if code == v.Current {
					border = s.Palette.Accent
				}
				ui.ButtonBase().Label("技能 "+name).Tooltip(fmt.Sprintf("%s\nLv.%d 学习 · 最高 %d 级 · SP %d\n%s", name, n.RequiredLevel, n.MaximumLevel, n.Cost, n.Path)).
					OnClick(func() { e.a.choose(n.Path) }).Style(s.Position(s.Absolute), s.Left(at.x), s.Top(at.y), s.Width(treeNodeW), s.Height(treeNodeH),
					s.Gap(6), s.Padding(4, 6), s.Radius(5), s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(1), s.BorderColor(border),
					s.Background(s.Hex("#1A1E29")), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
					if img := v.Icons[code]; img != nil {
						b := e.bitmaps[img]
						if b == nil {
							b = ui.NewBitmap(img).Pixelated()
							e.bitmaps[img] = b
						}
						ui.Image(b).Fit(ui.Contain).Style(s.Width(28), s.Height(28), s.NoShrink(true))
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(name).Style(stOneLine, s.FontSize(12))
						ui.Text(fmt.Sprintf("SP %d · 上限 %d", n.Cost, n.MaximumLevel)).Style(stOneLine, s.FontSize(10), stMuted)
					})
				})
			}
		}
	})
}
