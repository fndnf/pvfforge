package gui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"pvfforge/internal/kb"
)

const (
	kbDocs = iota
	kbFields
	kbNut
)

type kbState struct {
	width   *ui.Signal[float32]
	mode    *ui.Signal[int]
	query   *ui.Signal[string]
	rows    *ui.Signal[[]kbRow]
	sel     *ui.Signal[string]
	busy    *ui.Signal[bool]
	seq     int
	readSeq int
	page    *ui.Signal[*kbPage]
}

type kbRow struct {
	id, title, sub string
	entry          string
	nut            *kb.NutAPIEntry
}

type kbPage struct {
	record *kb.Record
	entry  string
	nut    *kb.NutAPIEntry
}

func (k *kbState) init() {
	k.width = ui.NewSignal[float32](380)
	k.mode, k.query = ui.NewSignal(kbDocs), ui.NewSignal("")
	k.rows, k.sel = ui.NewSignalFunc[[]kbRow](nil, nil), ui.NewSignal("")
	k.busy, k.page = ui.NewSignal(false), ui.NewSignal[*kbPage](nil)
}

func (a *App) searchKB() {
	k := &a.kb
	k.seq++
	seq := k.seq
	query, mode := strings.TrimSpace(k.query.Peek()), k.mode.Peek()
	if query == "" || !a.info.Peek().KBLoaded {
		k.rows.Set(nil)
		k.busy.Set(false)
		return
	}
	k.busy.Set(true)
	a.bg(func() func() {
		var rows []kbRow
		var hits []kb.SearchHit
		var err error
		switch mode {
		case kbNut:
			var fns []kb.NutAPIEntry
			fns, err = a.p.SearchNutAPI(query, 200)
			for i := range fns {
				rows = append(rows, kbRow{id: "nut:" + fns[i].Name, title: fns[i].Name, sub: fns[i].Summary, nut: &fns[i]})
			}
		case kbFields:
			hits, err = a.p.LookupFieldHelp(query, 60)
		default:
			hits, err = a.p.SearchKB(kb.SearchQuery{Query: query, Limit: 100})
		}
		seen := map[string]bool{}
		for _, h := range hits {
			if seen[h.KBID] {
				continue
			}
			seen[h.KBID] = true
			r := kbRow{id: h.KBID, title: h.Title, sub: strings.Join(strings.Fields(cleanSnippet(h.Snippet)), " ")}
			if mode == kbFields {
				r.entry = strings.TrimSpace(h.Snippet)
			}
			rows = append(rows, r)
		}
		return func() {
			if seq != k.seq {
				return
			}
			k.busy.Set(false)
			if err != nil {
				a.fail("知识库搜索失败", err)
				return
			}
			k.rows.Set(rows)
			k.sel.Set("")
		}
	})
}

func (a *App) readKB(id string) {
	k := &a.kb
	k.readSeq++
	seq := k.readSeq
	entry := ""
	for _, r := range k.rows.Peek() {
		switch {
		case r.id != id:
		case r.nut != nil:
			k.page.Set(&kbPage{nut: r.nut})
			return
		default:
			entry = r.entry
		}
	}
	if id == "" {
		return
	}
	a.bg(func() func() {
		rec, err := a.p.ShowKB(id)
		return func() {
			if seq != k.readSeq {
				return
			}
			if err != nil {
				a.fail("无法打开文章", err)
				return
			}
			k.page.Set(&kbPage{record: rec, entry: entry})
		}
	})
}

func (a *App) kbView() {
	k := &a.kb
	a.afterTyping(k.query, a.searchKB)
	ui.Watch(k.mode.Get, func(int, int) {
		k.rows.Set(nil)
		a.searchKB()
	})
	ui.Watch(k.sel.Get, func(id, _ string) { a.readKB(id) })
	ui.Show(func() bool { return a.info.Get().KBLoaded }, func() {
		ui.Split(k.width, a.kbList, a.kbReader).Reset(380).Label("调整结果列表宽度").
			Limits(ui.SplitLimits{FirstMin: 300, SecondMin: 480}).Style(stFill)
	}, func() {
		emptyState("还没有配置知识库", "选择本地知识库目录后，可以在这里查找教程问答、PVF 字段说明和 Nut 函数。", func() {
			ui.PrimaryButton("选择知识库目录…").OnClick(a.chooseKB)
		})
	})
}

func (a *App) kbList() {
	k := &a.kb
	ui.Column().Style(stFill, s.Background(colBar)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Padding(8, 12), s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Segmented(k.mode, "文档/问答", "字段词典", "Nut API").FillEqually().Label("知识库类型").Style(s.Width(s.Fill))
			ui.SearchField(k.query).Placeholder("输入关键字、[标签] 或函数名").Label("搜索知识库").Style(s.Width(s.Fill)).AutoFocus()
		})
		ui.Show(func() bool { return len(k.rows.Get()) == 0 }, func() {
			ui.Column().Style(stGrow, s.Padding(20), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					switch {
					case k.busy.Get():
						return "正在搜索…"
					case strings.TrimSpace(k.query.Get()) != "":
						return "没有找到相关内容，换个关键字试试。"
					case k.mode.Get() == kbFields:
						return "输入 PVF 标签（如 [minimum level]）或中文说明。"
					case k.mode.Get() == kbNut:
						return "输入函数名或用途，例如 PassiveObject。"
					}
					return "输入关键字搜索教程和问答。"
				}).Style(stMuted, s.TextAlign(s.Center), s.LineHeight(1.6))
			})
		}, func() {
			ui.List(k.rows, func(r kbRow) string { return r.id }, func(r kbRow, _ ui.ListRow) {
				ui.Column().Style(stFill, s.Padding(0, 12), s.Gap(2), s.Justify(s.Center)).Children(func() {
					title := ui.Text(r.title).Style(stOneLine, s.FontWeight(s.Medium))
					if r.nut != nil {
						title.Style(stMono)
					}
					ui.Text(r.sub).Style(stOneLine, stSmall)
				})
			}).Select(k.sel).RowHeight(50).RowLabel(func(r kbRow) string { return r.title }).
				SelectionColor(colSelected).SelectionTextColor(s.Palette.Text).Label("搜索结果").Style(stGrow)
		})
	})
}

func (a *App) kbReader() {
	k := &a.kb
	ui.DynamicOn(k.page.Get, func(pg *kbPage) {
		switch {
		case pg == nil:
			emptyState("选择左侧的结果阅读", "", nil)
		case pg.nut != nil:
			ui.ScrollView().Style(stFill).Children(func() { nutPage(pg.nut) })
		case pg.record != nil:
			ui.ScrollView().Style(stFill).Children(func() { articlePage(pg.record, pg.entry) })
		}
	})
}

var stArticle = s.Of(s.Width(s.Fill), s.MaxWidth(860), s.Padding(24, 32), s.Gap(12), s.LineHeight(1.7))

func articlePage(r *kb.Record, entry string) {
	ui.Column().Style(stArticle).Children(func() {
		var facts []string
		for _, f := range []string{r.DomainName, r.Topic, r.Category, r.Author, r.PubTime} {
			if f != "" {
				facts = append(facts, f)
			}
		}
		if entry != "" {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(12, 16), s.Radius(6), s.Background(s.Hex("#151A25")),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
				ui.Text("匹配内容").Style(stSmall)
				markdown.View(entry, nil).Style(s.Width(s.Fill))
			})
		}

		if first, _, _ := strings.Cut(strings.TrimSpace(r.Body), "\n"); !strings.HasPrefix(first, "# ") {
			ui.Text(r.Title).Style(s.FontSize(22), s.FontWeight(s.Bold), s.LineHeight(1.35)).Selectable()
		}
		ui.Text(strings.Join(facts, " · ")).Style(stSmall)
		markdown.View(r.Body, nil).Style(s.Width(s.Fill))
	})
}

func nutPage(e *kb.NutAPIEntry) {
	ui.Column().Style(stArticle).Children(func() {
		ui.Text(e.Name).Style(s.Font("monospace"), s.FontSize(18), s.FontWeight(s.Bold)).Selectable()
		if e.Summary != "" {
			ui.Text(e.Summary).Selectable()
		}
		part := func(title, text string, code bool) {
			text = strings.TrimSpace(text)
			if text == "" {
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(8, 0, 0, 0)).Children(func() {
				ui.Text(title).Style(s.FontWeight(s.Semibold), stMuted)
				t := ui.Text(text).Style(s.Width(s.Fill)).Selectable()
				if code {
					t.Style(s.Font("monospace"), s.Background(s.Hex("#0F1218")), s.Padding(12), s.Radius(6),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				}
			})
		}
		part("用法", e.Usage, true)
		part("参数", e.Params, false)
		part("返回值", strings.TrimSpace(e.Returns+"\n"+e.ReturnsDetail), false)
		if e.Usage == "" && e.Params == "" {
			part("原始说明", e.Raw, false)
		}
	})
}
