package gui

import (
	"path"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const goos = runtime.GOOS

var (
	colBar      = s.Hex("#13161D")
	colSelected = s.Hex("#2B354A")
	colCard     = s.Hex("#12141B")
	colCardLine = s.Hex("#262A36")
	colLink     = s.Hex("#7FB2FF")
	colValue    = s.Hex("#F0EAD6")
)

func uiFonts(goos string) string {
	switch goos {
	case "windows":
		return "Microsoft YaHei UI, Microsoft YaHei, Segoe UI, SimHei"
	case "linux":
		return "Noto Sans CJK SC, Source Han Sans SC, WenQuanYi Micro Hei, sans-serif"
	}
	return ""
}

func codeFont(goos string) editor.Font {
	switch goos {
	case "windows":
		return editor.Font{Family: "Cascadia Mono, Consolas, Microsoft YaHei UI", Size: 13}
	case "linux":
		return editor.Font{Family: "monospace, Noto Sans Mono CJK SC", Size: 13}
	}
	return editor.Font{Size: 13}
}

func newTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = s.Hex("#0D0F14")
	t.Surface = s.Hex("#1C202A")
	t.SurfaceHover = s.Hex("#262B38")
	t.SurfacePressed = s.Hex("#2F3545")
	t.Border = s.Hex("#2A2F3C")
	t.Text = s.Hex("#E4E7EE")
	t.TextMuted = s.Hex("#949CAF")
	t.Accent = s.Hex("#D8A548")
	t.AccentHover = s.Hex("#E6B75F")
	t.AccentPressed = s.Hex("#BD8D37")
	t.AccentText = s.Hex("#17120A")
	t.InactiveAccent = s.Hex("#8B7444")
	t.Danger = s.Hex("#F0645C")
	t.Warning = s.Hex("#E9B04A")
	t.Success = s.Hex("#58C08A")
	t.Selection = s.RGBA(94, 135, 214, 0.45)
	t.Focus = s.RGBA(216, 165, 72, 0.55)
	t.MenuHighlight = colSelected
	t.MenuHighlightText = t.Text
	t.Inverse = s.Hex("#262C3A")
	t.InverseText = t.Text
	t.Font = uiFonts(goos)
	t.FontSize = 13
	return t
}

func newCodeTheme(t *ui.Theme) *editor.Theme {
	e := editor.DefaultTheme(t)
	e.Background = s.Hex("#0F1218")
	e.Tokens[editor.TokenTag] = editor.TokenStyle{Color: s.Hex("#7FB2FF")}
	e.Tokens[editor.TokenMeta] = editor.TokenStyle{Color: s.Hex("#C792EA")}
	e.Tokens[editor.TokenString] = editor.TokenStyle{Color: s.Hex("#E2C08D")}
	e.Tokens[editor.TokenNumber] = editor.TokenStyle{Color: s.Hex("#8FD6A4")}
	e.Tokens[editor.TokenConstant] = editor.TokenStyle{Color: s.Hex("#F2A65A")}
	e.Added, e.Deleted, e.Modified = t.Success, t.Danger, t.Accent
	return e
}

var pvfLanguage = &editor.Language{Name: "PVF", Tokenizer: editor.TokenizerFunc(tokenizePVF)}

const pvfInString = 1

func tokenizePVF(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	emit := func(end int, kind editor.TokenKind) { tokens = append(tokens, editor.Token{End: end, Kind: kind}) }
	i := 0
	for i < len(line) {
		if state == pvfInString {
			end := strings.IndexByte(line[i:], '`')
			if end < 0 {
				emit(len(line), editor.TokenString)
				return tokens, pvfInString
			}
			i += end + 1
			emit(i, editor.TokenString)
			state = 0
			continue
		}
		switch c := line[i]; {
		case c == '`':

			end := strings.IndexByte(line[i+1:], '`')
			if end < 0 {
				emit(len(line), editor.TokenString)
				return tokens, pvfInString
			}
			kind := editor.TokenString
			if strings.HasPrefix(line[i+1:], "[") {
				kind = editor.TokenConstant
			}
			i += end + 2
			emit(i, kind)
		case c == '[':
			end := strings.IndexByte(line[i:], ']')
			if end < 0 {
				end = len(line) - i - 1
			}
			i += end + 1
			emit(i, editor.TokenTag)
		case c == '#' && i == 0:
			i = len(line)
			emit(i, editor.TokenMeta)
		case c >= '0' && c <= '9', c == '-' && i+1 < len(line) && line[i+1] >= '0' && line[i+1] <= '9':
			for i++; i < len(line) && (line[i] >= '0' && line[i] <= '9' || line[i] == '.'); i++ {
			}
			emit(i, editor.TokenNumber)
		default:
			for i++; i < len(line) && !strings.ContainsRune("`[-0123456789", rune(line[i])); i++ {
			}
			emit(i, editor.TokenText)
		}
	}
	return tokens, state
}

func languageFor(file string, script bool) *editor.Language {
	switch {
	case script:
		return pvfLanguage
	case path.Ext(file) == ".nut":
		return editor.LanguageNamed("JavaScript")
	case path.Ext(file) == ".str":
		return nil
	}
	return editor.LanguageFor(file)
}

var (
	stFill    = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	stGrow    = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.MinWidth(0))
	stMuted   = s.TextColor(s.Palette.TextMuted)
	stSmall   = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	stOneLine = s.Of(s.SingleLine(true), s.MinWidth(0))
	stToolbar = s.Of(s.Width(s.Fill), s.Gap(8), s.Padding(8, 12), s.Align(s.Center), s.NoShrink(true),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	stMono = s.Of(s.Font("monospace"), s.FontSize(12))
)

func tag(text string, c s.Color) ui.Element {
	return ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.NoWrap(true), s.NoShrink(true), s.TextColor(c),
		s.Background(c.Alpha(0.14)), s.Padding(1, 6), s.Radius(4))
}

func statusTag(status string) ui.Element {
	switch status {
	case "added":
		return tag("新增", s.Hex("#58C08A"))
	case "deleted":
		return tag("删除", s.Hex("#F0645C"))
	}
	return tag("修改", s.Hex("#E9B04A"))
}

func emptyState(title, detail string, actions func()) {
	ui.Column().Style(stFill, s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(24)).Children(func() {
		ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
		if detail != "" {
			ui.Text(detail).Style(stMuted, s.TextAlign(s.Center), s.MaxWidth(420), s.LineHeight(1.6))
		}
		if actions != nil {
			ui.Row().Style(s.Gap(8), s.Padding(8, 0, 0, 0)).Children(actions)
		}
	})
}

func rarityColor(hex string) s.Color {
	if len(hex) != 7 || hex[0] != '#' {
		return s.Hex("#CCCCCC")
	}
	return s.Hex(hex)
}
