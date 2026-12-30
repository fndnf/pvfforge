package gui

import (
	"bytes"
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"pvfforge/internal/presenter"
	"pvfforge/internal/pvf"
)

func (a *App) codeTab(d *doc) {
	if d.item.Peek().TextErr != "" {
		emptyState("无法以文本显示这个文件", d.item.Peek().TextErr, nil)
		return
	}
	ui.Shortcut(ui.Cmd, ui.KeyS, func() { a.saveCode(d) })
	ui.Row().Style(stToolbar).Children(func() {
		ui.PrimaryButton("保存到暂存").OnClick(func() { a.saveCode(d) }).Tooltip("Ctrl/Cmd + S").
			Disabled(func() bool { return !d.modified() || a.saving.Get() })
		ui.Button("还原").Tooltip("放弃未保存的修改").OnClick(func() { d.reset(d.item.Peek().Text) }).Disabled(func() bool { return !d.modified() })
		ui.Spacer()
		ui.Show(d.hasRef, func() {
			ui.Text("修改标记对比").Style(stSmall)
			sel := ui.NewSignal(0)
			if d.vsRef.Peek() {
				sel.Set(1)
			}
			ui.Segmented(sel, "原始 PVF", "参考 PVF").Label("对比基准")
			ui.Watch(sel.Get, func(v, _ int) {
				d.vsRef.Set(v == 1)
				d.rebase()
			})
		})
		ui.Text(func() string {
			p := d.st.CursorPos()
			d.st.Version()
			return fmt.Sprintf("第 %d 行，第 %d 列　共 %d 行", p.Line+1, p.Col+1, d.buf.LineCount())
		}).Style(stSmall, s.NoWrap(true))
	})
	editor.View(d.st).Style(stGrow)
	ui.Show(func() bool { return d.saveErr.Get() != "" }, func() { a.saveErrors(d) })
}

func (a *App) saveErrors(d *doc) {
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Background(s.Hex("#241719")), s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Danger.Alpha(0.5)), s.Padding(8, 12), s.Gap(4)).Label("保存错误").Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(d.saveErr).Style(s.Grow(1), s.MinWidth(0), s.TextColor(s.Palette.Danger), s.FontWeight(s.Semibold), s.LineHeight(1.5))
			ui.Button("关闭").Label("关闭错误列表").OnClick(func() { d.saveErr.Set("") })
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(140)).Children(func() {
			ui.Dynamic(func() {
				for _, e := range d.errs.Get() {
					ui.ButtonBase().OnClick(func() {
						d.st.GoTo(editor.Pos{Line: max(e.Line-1, 0)})
					}).Style(s.Width(s.Fill), s.Justify(s.Start), s.Gap(10), s.Padding(3, 6), s.Radius(4),
						s.Hover(s.Background(s.RGBA(255, 255, 255, 0.06)))).Children(func() {
						ui.Text(fmt.Sprintf("第 %d 行", e.Line)).Style(s.NoWrap(true), s.NoShrink(true), stMuted)
						ui.Text(compileMessage(e)).Style(stOneLine)
					})
				}
			})
		})
	})
}

func compileMessage(e pvf.CompileError) string {
	msg := e.Message
	for _, m := range [][2]string{
		{"unclosed section tag", "标签缺少右方括号 ]"},
		{"unclosed string literal", "字符串缺少结尾的反引号 `"},
		{"invalid stringlink index", "字符串链接的编号无效"},
	} {
		if msg == m[0] {
			msg = m[1]
		}
	}
	if e.Token != "" {
		msg += "：" + e.Token
	}
	return msg
}

func (a *App) saveCode(d *doc) { a.saveCodeThen(d, func(bool) {}) }

func (a *App) saveCodeThen(d *doc, then func(ok bool)) {
	if !d.buf.Modified() || a.busy() {
		then(false)
		return
	}
	var out bytes.Buffer
	if _, err := d.buf.WriteTo(&out); err != nil {
		a.fail("保存失败", err)
		then(false)
		return
	}
	at, text := d.buf.Snapshot(), out.String()
	d.saveErr.Set("")
	d.errs.Set(nil)
	a.edit(d, func() (*presenter.ItemView, error) { return a.p.SaveScriptText(d.path, text) }, func(err error) {
		errs := presenter.CompileErrors(err)
		d.errs.Set(errs)
		if len(errs) == 0 {
			d.saveErr.Set("保存失败：" + err.Error())
		} else {
			d.saveErr.Set(fmt.Sprintf("脚本有 %d 处错误，未保存到暂存", len(errs)))
		}
		diags := make([]editor.Diagnostic, len(errs))
		for i, e := range errs {
			line := min(max(e.Line-1, 0), d.buf.LineCount()-1)
			start := d.buf.Offset(editor.Pos{Line: line})
			diags[i] = editor.Diagnostic{
				Start: start, End: start + len(d.buf.Line(line)), Severity: editor.SeverityError, Message: compileMessage(e),
			}
		}
		if d.buf.Version() == at.Version() {
			d.st.SetDiagnostics(d.st.Version(), diags)
		}
	}, func() {
		d.markSaved(at)
		d.st.SetDiagnostics(d.st.Version(), nil)
	}, then)
}

func (a *App) explainTag(d *doc, r editor.HoverRequest) {
	if !a.info.Peek().KBLoaded {
		return
	}
	pos := d.buf.Pos(r.Offset)
	line := d.buf.Line(pos.Line)
	if pos.Col > len(line) {
		return
	}
	start := strings.LastIndexByte(line[:pos.Col], '[')
	if start < 0 && pos.Col < len(line) && line[pos.Col] == '[' {
		start = pos.Col
	}
	if start < 0 {
		return
	}
	end := strings.IndexByte(line[start:], ']')
	if end < 0 || start+end < pos.Col-1 {
		return
	}
	name := line[start : start+end+1]
	from := d.buf.Offset(editor.Pos{Line: pos.Line, Col: start})
	a.bg(func() func() {
		hits, err := a.p.LookupFieldHelp(name, 1)
		return func() {
			if err != nil || len(hits) == 0 || d.buf.Version() != r.Version {
				return
			}
			d.st.ShowHover(from, from+len(name), hits[0].Title+"\n"+cleanSnippet(hits[0].Snippet), nil)
		}
	})
}

func cleanSnippet(t string) string {
	return strings.TrimSpace(strings.NewReplacer("**", "", "`", "", "### ", "", "## ", "", "# ", "").Replace(t))
}
