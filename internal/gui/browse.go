package gui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/presenter"
)

const (
	modeItems = iota
	modeTree
)

const (
	tabPreview = iota
	tabCode
	tabRefs
)

const (
	pageRows    = 2000
	typingPause = 180 * time.Millisecond

	reindexPause = 3 * time.Second
)

type itemRow struct {
	domain.ItemSummary
	key string
}

const rowKeySep = "\x00"

func rowPath(key string) string {
	path, _, _ := strings.Cut(key, rowKeySep)
	return path
}

type navEntry struct {
	path   string
	cat    domain.Category
	query  string
	rarity string
	mode   int
}

type browseState struct {
	width *ui.Signal[float32]
	mode  *ui.Signal[int]
	tab   *ui.Signal[int]

	cats      *ui.Signal[[]presenter.CategoryCount]
	cat       *ui.Signal[domain.Category]
	query     *ui.Signal[string]
	rarity    *ui.Signal[string]
	rows      *ui.Signal[[]itemRow]
	total     *ui.Signal[int]
	limit     int
	searching *ui.Signal[bool]
	searchSeq int
	selRow    *ui.Signal[string]
	tableRows *ui.ListElement[itemRow, string]
	wantRow   string
	navSeq    int

	treeQuery *ui.Signal[string]
	tree      *ui.Signal[[]*presenter.TreeNode]
	treeCount *ui.Signal[int]
	treeBusy  *ui.Signal[bool]
	treeSeq   int
	selNode   *ui.Signal[string]
	expanded  *ui.Set[string]

	cur      *ui.Signal[*doc]
	docs     map[string]*doc
	loading  *ui.Signal[string]
	openSeq  int
	back     *ui.Signal[[]navEntry]
	stopIdle func()
}

func (b *browseState) init() {
	b.width = ui.NewSignal[float32](540)
	b.mode, b.tab = ui.NewSignal(modeItems), ui.NewSignal(tabPreview)
	b.cats = ui.NewSignalFunc[[]presenter.CategoryCount](nil, nil)
	for _, c := range domain.AllBusinessCategories {
		b.cats.Update(func(v []presenter.CategoryCount) []presenter.CategoryCount {
			return append(v, presenter.CategoryCount{Category: c, Label: domain.CategoryLabel(c)})
		})
	}
	b.cat = ui.NewSignal(domain.CategoryEquipment)
	b.query, b.rarity = ui.NewSignal(""), ui.NewSignal("")
	b.rows, b.total, b.limit = ui.NewSignalFunc[[]itemRow](nil, nil), ui.NewSignal(0), pageRows
	b.searching, b.selRow = ui.NewSignal(false), ui.NewSignal("")
	b.treeQuery, b.selNode = ui.NewSignal(""), ui.NewSignal("")
	b.tree, b.treeCount = ui.NewSignalFunc[[]*presenter.TreeNode](nil, nil), ui.NewSignal(0)
	b.treeBusy, b.expanded = ui.NewSignal(false), ui.NewSet[string]()
	b.cur, b.docs, b.loading = ui.NewSignal[*doc](nil), map[string]*doc{}, ui.NewSignal("")
	b.back = ui.NewSignalFunc[[]navEntry](nil, nil)
}

func (a *App) resetBrowse() {
	b := &a.browse
	b.searchSeq++
	b.treeSeq++
	b.openSeq++
	b.docs = map[string]*doc{}
	b.cur.Set(nil)
	b.loading.Set("")
	b.back.Set(nil)
	b.rows.Set(nil)
	b.total.Set(0)
	b.selRow.Set("")
	b.wantRow = ""
	b.selNode.Set("")
	b.tree.Set(nil)
	b.treeCount.Set(0)
	b.expanded.Clear()
}

func categoryHasRarity(c domain.Category) bool {
	return c == domain.CategoryEquipment || c == domain.CategoryStackable
}

func (a *App) search() {
	b := &a.browse
	if !a.p.HasPVF() {
		return
	}
	cat := b.cat.Peek()
	q := index.SearchQuery{Query: strings.TrimSpace(b.query.Peek()), Category: cat, Limit: b.limit}
	if categoryHasRarity(cat) {
		if r, err := strconv.Atoi(b.rarity.Peek()); err == nil {
			q.Rarity = &r
		}
	}
	b.searchSeq++
	seq := b.searchSeq
	b.searching.Set(true)
	a.bg(func() func() {
		res, err := a.p.SearchItems(q)
		rows := make([]itemRow, len(res.Items))
		seen := make(map[string]int, len(rows))
		for i, it := range res.Items {
			rows[i] = itemRow{it, it.Path}
			if n := seen[it.Path]; n > 0 {
				rows[i].key += rowKeySep + strconv.Itoa(n)
			}
			seen[it.Path]++
		}
		return func() {
			if seq != b.searchSeq {
				return
			}
			b.searching.Set(false)
			if err != nil {
				a.fail("搜索失败", err)
				return
			}
			b.rows.Set(rows)
			b.total.Set(res.Total)
			if want := b.wantRow; want != "" {
				for i, r := range rows {
					if r.Path == want {
						b.wantRow = ""
						if b.selRow.Peek() != r.key {
							b.selRow.Set(r.key)
						}
						idx := i
						a.c.Post(func() {
							if b.tableRows != nil {
								b.tableRows.ScrollTo(idx, s.Center, ui.Smooth)
							}
						})
						break
					}
				}
			}
		}
	})
}

func (a *App) loadTree() {
	b := &a.browse
	if !a.p.HasPVF() {
		return
	}
	query := strings.TrimSpace(b.treeQuery.Peek())
	b.treeSeq++
	seq := b.treeSeq
	b.treeBusy.Set(true)
	a.bg(func() func() {
		roots, n, err := a.p.FilteredTree(query)
		var open []string
		if query != "" && n <= 400 {
			var walk func([]*presenter.TreeNode)
			walk = func(nodes []*presenter.TreeNode) {
				for _, nd := range nodes {
					if nd.IsDir {
						open = append(open, nodeKey(nd))
						walk(nd.Children)
					}
				}
			}
			walk(roots)
		}
		return func() {
			if seq != b.treeSeq {
				return
			}
			b.treeBusy.Set(false)
			if err != nil {
				a.fail("目录读取失败", err)
				return
			}
			b.tree.Set(roots)
			b.treeCount.Set(n)
			if query != "" {
				b.expanded.Replace(open...)
			}
		}
	})
}

func nodeKey(n *presenter.TreeNode) string {
	if n.IsDir {
		return n.Path + "/"
	}
	return n.Path
}

func (a *App) afterTyping(sig *ui.Signal[string], fn func()) {
	stop := func() {}
	ui.Watch(sig.Get, func(string, string) {
		stop()
		stop = a.c.After(typingPause, fn)
	})
	ui.OnCleanup(func() { stop() })
}

func (a *App) stagingChanged() {
	a.refreshInfo()
	a.search()
	if a.browse.stopIdle != nil {
		a.browse.stopIdle()
	}
	a.browse.stopIdle = a.c.After(reindexPause, func() { a.reindex(nil) })
}

func (a *App) browseView() {
	b := &a.browse
	a.afterTyping(b.query, func() {
		if b.wantRow == "" {
			b.limit = pageRows
		}
		a.search()
	})
	a.afterTyping(b.treeQuery, a.loadTree)
	ui.Watch(func() string { return string(b.cat.Get()) + "|" + b.rarity.Get() }, func(string, string) {
		if b.wantRow == "" {
			b.limit = pageRows
		}
		a.search()
	})
	ui.Watch(b.mode.Get, func(mode, _ int) {
		if mode == modeTree && len(b.tree.Peek()) == 0 {
			a.loadTree()
		}
	})
	ui.Watch(b.selRow.Get, func(key, _ string) { a.choose(rowPath(key)) })
	ui.Watch(b.selNode.Get, func(key, _ string) {
		if !strings.HasSuffix(key, "/") {
			a.choose(key)
		}
	})
	ui.Show(func() bool { return a.info.Get().FileCount == 0 && a.opening.Get() == "" }, a.welcome, func() {
		ui.Split(b.width, a.leftPane, a.mainPane).Reset(540).Label("调整列表宽度").
			Limits(ui.SplitLimits{FirstMin: 380, SecondMin: 520}).Style(stFill)
	})
}

func (a *App) welcome() {
	emptyState("打开一个 PVF 开始编辑", "PvfForge 不会改动原文件：所有修改先进入暂存区，检查后再导出为新的 PVF。\n客户端贴图与知识库是可选的，分别用于显示物品图标和查询字段说明。", func() {
		ui.PrimaryButton("选择 Script.pvf").OnClick(a.choosePVF)
		ui.Button("设置客户端贴图目录").OnClick(a.chooseClient)
	})
}

func (a *App) leftPane() {
	b := &a.browse
	ui.Column().Style(stFill, s.Background(colBar)).Children(func() {
		ui.Row().Style(stToolbar).Children(func() {
			ui.Segmented(b.mode, "业务分类", "原始目录").Label("列表方式")
		})
		ui.Show(func() bool { return b.mode.Get() == modeTree }, a.treePane, a.itemsPane)
	})
}

func (a *App) itemsPane() {
	b := &a.browse
	ui.Row().Style(stGrow, s.Align(s.Stretch)).Children(func() {
		ui.ScrollView().Style(s.Width(124), s.NoShrink(true), s.Padding(8, 6), s.Gap(2),
			s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border)).Label("业务分类").Children(func() {
			ui.For(b.cats, func(c presenter.CategoryCount) domain.Category { return c.Category }, a.categoryItem)
		})
		ui.Column().Style(stGrow, s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.SearchField(b.query).Placeholder("ID、名称或路径").Label("搜索物品").Style(s.Grow(1), s.MinWidth(0))
				ui.Show(func() bool { return categoryHasRarity(b.cat.Get()) }, func() {
					options := []string{""}
					for _, r := range presenter.RarityOptions() {
						options = append(options, strconv.Itoa(r.Code))
					}
					ui.SelectNamed(b.rarity, options, func(v string) string {
						if n, err := strconv.Atoi(v); err == nil {
							return domain.RarityMeta(n).Name
						}
						return "全部品级"
					}).Label("品级").Style(s.Width(104), s.NoShrink(true))
				})
			})
			table := ui.Table(b.rows, func(r itemRow) string { return r.key }, []ui.TableColumn{
				{Title: "ID", Width: 78}, {Title: "名称", MinWidth: 130}, {Title: "等级", Width: 48, Align: s.End},
				{Title: "路径", Width: 116},
			}, func(r itemRow, col int) {
				switch col {
				case 0:
					ui.Text(strconv.Itoa(int(r.Code))).Style(stOneLine, stSmall)
				case 1:
					name := r.Name
					if name == "" {
						name = "（未命名）"
					}
					ui.Text(name).Style(stOneLine, s.TextColor(rarityColor(domain.RarityMeta(r.Rarity).Color)))
				case 2:
					if r.MinLevel > 0 {
						ui.Text(strconv.Itoa(r.MinLevel)).Style(stSmall)
					}
				case 3:
					ui.Text(r.Path).Style(stOneLine, stSmall).Tooltip(r.Path)
				}
			}).Select(b.selRow).RowHeight(28).RowLabel(func(r itemRow) string { return r.Name }).Label("物品列表").Style(stGrow)
			table.Rows.SelectionColor(colSelected).SelectionTextColor(s.Palette.Text)
			b.tableRows = table.Rows
			ui.Row().Style(s.Width(s.Fill), s.Height(34), s.NoShrink(true), s.Padding(0, 10), s.Gap(8), s.Align(s.Center),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
				ui.Text(func() string {
					n, total := len(b.rows.Get()), b.total.Get()
					switch {
					case b.searching.Get() && n == 0:
						return "正在搜索…"
					case total == 0 && strings.TrimSpace(b.query.Get()) != "":
						return "没有匹配的条目（支持简体/繁体与路径混合搜索）"
					case total == 0:
						return "没有符合条件的条目"
					case n < total:
						return fmt.Sprintf("已列出 %s / %s 项", thousands(n), thousands(total))
					}
					return thousands(total) + " 项"
				}).Style(stSmall, s.Grow(1), stOneLine)
				ui.Show(func() bool { return len(b.rows.Get()) < b.total.Get() }, func() {
					ui.Button("加载更多").OnClick(func() { b.limit *= 4; a.search() }).Style(s.Padding(2, 8), s.FontSize(12))
				})
			})
		})
	})
}

func (a *App) categoryItem(c presenter.CategoryCount) {
	b := &a.browse
	on := func() bool { return b.cat.Get() == c.Category }
	ui.ButtonBase().Label(c.Label).OnClick(func() {
		if !categoryHasRarity(c.Category) && b.rarity.Peek() != "" {
			b.rarity.Set("")
		}
		b.cat.Set(c.Category)
	}).AccessSelected(on).Style(
		s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Padding(6, 8), s.Radius(6), s.Gap(4),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.When(on, s.Background(colSelected))).Children(func() {
		ui.Text(c.Label).Style(s.NoWrap(true), s.When(on, s.FontWeight(s.Semibold)))
		ui.Text(thousands(c.Count)).Style(s.FontSize(11), stMuted, s.NoWrap(true))
	})
}

func (a *App) treePane() {
	b := &a.browse
	ui.Column().Style(stGrow).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.SearchField(b.treeQuery).Placeholder("按路径或中文名称筛选，空格分隔关键字").Label("筛选路径").Style(s.Grow(1), s.MinWidth(0))
			ui.Show(b.treeBusy, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
		})

		t := *a.theme
		t.Background, t.Accent, t.InactiveAccent, t.AccentText = colBar, colSelected, colSelected, t.Text
		ui.Themed(&t).Style(stGrow).Children(func() {
			ui.OutlineTable(b.tree, nodeKey, func(n *presenter.TreeNode) []*presenter.TreeNode { return n.Children },
				[]ui.TableColumn{
					{Title: "目录 / 文件", MinWidth: 190},
					{Title: "说明 / 名称", MinWidth: 140},
					{Title: "文件数", Width: 68, Align: s.End},
				},
				func(n *presenter.TreeNode, col int) {
					switch col {
					case 0:
						if n.IsDir {
							ui.Text(n.Name).Style(stOneLine, s.FontWeight(s.Medium))
						} else {
							ui.Text(n.Name).Style(stOneLine, s.TextColor(colLink)).Tooltip(n.Path)
						}
					case 1:
						if n.Label != "" {
							c := s.Palette.TextMuted
							if !n.IsDir {
								c = s.Palette.Text
								if n.Color != "" {
									c = rarityColor(n.Color)
								}
							}
							ui.Text(n.Label).Style(stOneLine, s.FontSize(12), s.TextColor(c)).Tooltip(n.Label)
						}
					case 2:
						if n.IsDir {
							ui.Text(thousands(n.Count)).Style(stSmall)
						}
					}
				}).Select(b.selNode).Expanded(b.expanded).RowHeight(26).Label("目录树").
				OnActivate(func(n *presenter.TreeNode) {
					if n.IsDir {
						b.expanded.Toggle(nodeKey(n))
					}
				}).RowLabel(func(n *presenter.TreeNode) string {
				if n.Label != "" {
					return n.Name + " " + n.Label
				}
				return n.Name
			}).Style(stGrow)
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(34), s.NoShrink(true), s.Padding(0, 10), s.Align(s.Center),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Text(func() string { return thousands(b.treeCount.Get()) + " 个文件" }).Style(stSmall)
		})
	})
}

func (a *App) mainPane() {
	b := &a.browse
	ui.DynamicOn(b.cur.Get, func(d *doc) {
		if d == nil {
			ui.Show(func() bool { return b.loading.Get() != "" || a.opening.Get() != "" }, func() {
				ui.Column().Style(stFill, s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
					ui.Spinner()
					ui.Text("正在载入…").Style(stMuted)
				})
			}, func() { emptyState("选择左侧的条目", "预览、代码与引用会显示在这里。", nil) })
			return
		}
		ui.Column().Style(stFill).Children(func() {
			a.docHeader(d)
			ui.DynamicOn(b.tab.Get, func(tab int) {
				ui.Column().Style(stGrow).Children(func() {
					switch tab {
					case tabCode:
						a.codeTab(d)
					case tabRefs:
						a.refsTab(d)
					default:
						a.previewTab(d)
					}
				})
			})
		})
	})
}

func (a *App) docHeader(d *doc) {
	b := &a.browse
	ui.Row().Style(stToolbar).Children(func() {
		ui.Segmented(b.tab, "仿游戏预览 & 直改", "代码视图", "引用反查").Label("查看方式")
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			ui.Show(func() bool { return b.loading.Get() != "" }, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
			ui.Text(d.path).Style(stOneLine, stSmall).Tooltip(d.path).Selectable()
			ui.Show(d.modified, func() { tag("未保存", s.Hex("#7FB2FF")) })
			ui.Dynamic(func() {
				if it := d.item.Get(); it.Staged {
					statusTag(it.Status)
				}
			})
			ui.Show(func() bool { return len(b.back.Get()) > 0 }, func() {
				ui.Button("返回").Tooltip("回到上一个文件").OnClick(a.goBack).Style(s.NoShrink(true))
			})
		})
	})
}
