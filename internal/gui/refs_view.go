package gui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/domain"
)

const maxRefs = 1000

func (a *App) loadRefs(d *doc) {
	st := d.refs
	if st.loading.Peek() {
		return
	}
	st.loading.Set(true)
	a.bg(func() func() {
		hits, err := a.p.FindReferences(d.path, maxRefs)
		rows := make([]refRow, len(hits))
		for i, h := range hits {
			rows[i] = refRow{h, i + 1}
		}
		return func() {
			st.loading.Set(false)
			if err != nil {
				a.fail("引用查找失败", err)
				return
			}
			st.done.Set(true)
			st.sel.Set(0)
			st.rows.Set(rows)
		}
	})
}

func (a *App) refsTab(d *doc) {
	st := d.refs
	if !st.done.Peek() {
		a.c.Post(func() { a.loadRefs(d) })
	}
	ui.Watch(st.sel.Get, func(n, _ int) {
		if rows := st.rows.Peek(); n > 0 && n <= len(rows) {
			a.choose(rows[n-1].SourcePath)
		}
	})
	ui.Row().Style(stToolbar).Children(func() {
		ui.Text(func() string {
			n := len(st.rows.Get())
			switch {
			case st.loading.Get():
				return "正在查找引用…"
			case !st.done.Get():
				return ""
			case n >= maxRefs:
				return fmt.Sprintf("引用过多，仅列出前 %d 处", n)
			}
			return fmt.Sprintf("%d 处引用", n)
		}).Style(s.Grow(1), stOneLine, stMuted)
		ui.Show(st.loading, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
		ui.Button("重新查找").OnClick(func() { a.loadRefs(d) }).Disabled(st.loading)
	})
	ui.Show(func() bool { return st.done.Get() && !st.loading.Get() && len(st.rows.Get()) == 0 }, func() {
		emptyState("没有找到引用", "没有其他文件引用这个物品的 ID 或路径。", nil)
	}, func() {
		table := ui.Table(st.rows, func(r refRow) int { return r.n }, []ui.TableColumn{
			{Title: "来源", MinWidth: 130}, {Title: "分类", Width: 84}, {Title: "标签", Width: 130},
			{Title: "内容", MinWidth: 120}, {Title: "路径", MinWidth: 160},
		}, func(r refRow, col int) {
			switch col {
			case 0:
				name := r.SourceName
				if name == "" {
					name = "—"
				}
				ui.Text(name).Style(stOneLine)
			case 1:
				ui.Text(domain.CategoryLabel(r.SourceCategory)).Style(stOneLine, stSmall)
			case 2:
				ui.Text(r.Section).Style(stOneLine, stMono, s.TextColor(colLink))
			case 3:
				ui.Text(r.Snippet).Style(stOneLine, stSmall).Tooltip(r.Snippet)
			case 4:
				ui.Text(r.SourcePath).Style(stOneLine, stSmall).Tooltip(r.SourcePath)
			}
		}).Select(st.sel).RowHeight(28).RowLabel(func(r refRow) string { return r.SourcePath }).Label("引用列表").Style(stGrow)
		table.Rows.SelectionColor(colSelected).SelectionTextColor(s.Palette.Text)
	})
}
