package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"

	"pvfforge/internal/pvf"
)

type FileDiff struct {
	Path    string `json:"path"`
	Status  string `json:"status"`
	OldSize int    `json:"old_size"`
	NewSize int    `json:"new_size"`

	Unified  string          `json:"unified,omitempty"`
	Sections []SectionChange `json:"sections,omitempty"`
	Codes    []LstChange     `json:"codes,omitempty"`
	EOL      string          `json:"eol,omitempty"`
	Note     string          `json:"note,omitempty"`
}

type SectionChange struct {
	Section string `json:"section"`
	Status  string `json:"status"`
	Old     string `json:"old,omitempty"`
	New     string `json:"new,omitempty"`
}

type LstChange struct {
	Code   int32  `json:"code"`
	Status string `json:"status"`
	Old    string `json:"old,omitempty"`
	New    string `json:"new,omitempty"`
}

func (w *Workspace) Diff(pathFilter string) ([]FileDiff, error) {
	w.opMu.RLock()
	defer w.opMu.RUnlock()
	match, err := pathMatcher(pathFilter)
	if err != nil {
		return nil, err
	}
	base, str := w.Archive(), tableStr(w.StringTable())
	oldView, newView := base.StringView(), w.StringView()
	out := []FileDiff{}
	for _, p := range sortedKeys(w.files) {
		if !match(p) {
			continue
		}
		before, err := base.ReadFile(p)
		inBase := err == nil
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read base %q: %w", p, err)
		}
		after, err := w.readStaged(w.files[p])
		exists := err == nil
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("diff %q: %w", p, err)
		}
		d := differ{str: str, enc: base.Encoding(), oldView: oldView, newView: newView}
		out = append(out, d.file(p, before, after, inBase, exists))
	}
	return out, nil
}

func pathMatcher(filter string) (func(string) bool, error) {
	f := pvf.NormalizePath(filter)
	if strings.ContainsAny(f, "*?") {
		if _, err := path.Match(f, ""); err != nil {
			return nil, fmt.Errorf("invalid path filter %q: %w", filter, err)
		}
		return func(p string) bool {
			ok, _ := path.Match(f, p)
			return ok
		}, nil
	}
	return func(p string) bool { return strings.Contains(p, f) }, nil
}

func (tx *txn) previewDiffs() ([]FileDiff, error) {
	view := tx.w.StringView()
	d := differ{str: tx.str, enc: tx.enc, oldView: view, newView: view}
	out := []FileDiff{}
	for _, p := range tx.order {
		before, err := tx.w.ReadFile(p)
		existed := err == nil
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("diff %q: %w", p, err)
		}
		after, err := tx.read(p)
		exists := err == nil
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("diff %q: %w", p, err)
		}
		if existed == exists && bytes.Equal(before, after) {
			continue
		}
		out = append(out, d.file(p, before, after, existed, exists))
	}
	return out, nil
}

type differ struct {
	str              strFunc
	enc              pvf.Encoding
	oldView, newView *pvf.StringView
}

func (d differ) file(p string, before, after []byte, existed, exists bool) FileDiff {
	out := FileDiff{Path: p, Status: "modified", OldSize: len(before), NewSize: len(after)}
	oldName, newName := "a/"+p, "b/"+p
	if !existed {
		out.Status, oldName = "added", "/dev/null"
	} else if !exists {
		out.Status, newName = "deleted", "/dev/null"
	}

	oldText, oldOK := d.text(p, before, d.oldView)
	newText, newOK := d.text(p, after, d.newView)
	if !oldOK || !newOK {
		out.Note = "binary content"
		return out
	}
	oldEOL, newEOL := eolName(oldText), eolName(newText)
	if existed && exists && oldEOL != newEOL && oldEOL != "" && newEOL != "" {
		out.EOL = oldEOL + " -> " + newEOL
	}
	out.Unified = unifiedDiff(oldName, newName, unifyNewlines(oldText), unifyNewlines(newText))
	if out.Unified == "" && existed && exists {
		if out.EOL != "" {
			out.Note = "only line endings differ"
		} else {
			out.Note = "same text, different binary encoding"
		}
	}
	if strings.HasSuffix(p, ".lst") {
		out.Codes = d.lstChanges(p, before, after)
	} else if pvf.IsBinaryScript(before) || pvf.IsBinaryScript(after) {
		out.Sections = d.sectionChanges(before, after)
	}
	return out
}

func (d differ) text(p string, raw []byte, view *pvf.StringView) (string, bool) {
	if len(raw) == 0 {
		return "", true
	}
	if pvf.IsBinaryScript(raw) {
		tokens, _, err := decodeScript(raw)
		if err != nil {
			return "", false
		}
		return renderTokens(tokens, d.str, view), true
	}
	if text, _, ok := binaryANIText(p, raw, d.enc); ok {
		return text, true
	}
	if isBinaryAsset(raw) {
		return "", false
	}
	enc, _ := pvf.DetectTextEncoding(raw, d.enc)
	s, err := pvf.DecodeText(raw, enc)
	return s, err == nil
}

func eolName(s string) string {
	switch crlf, lf := lineEndings(s); {
	case crlf > 0 && lf > 0:
		return "mixed"
	case crlf > 0:
		return "crlf"
	case lf > 0:
		return "lf"
	}
	return ""
}

func (d differ) lstChanges(p string, before, after []byte) []LstChange {
	parse := func(raw []byte) *lstDoc {
		doc, err := parseLst(p, raw, d.enc, d.str)
		if err != nil {
			return &lstDoc{path: p}
		}
		return doc
	}
	o, n := parse(before), parse(after)
	var out []LstChange
	seen := make(map[int32]bool)
	for _, e := range append(o.entries(), n.entries()...) {
		if seen[e.Code] {
			continue
		}
		seen[e.Code] = true
		oldRel, inOld := o.lookup(e.Code)
		newRel, inNew := n.lookup(e.Code)
		switch {
		case inOld && !inNew:
			out = append(out, LstChange{Code: e.Code, Status: "removed", Old: oldRel})
		case !inOld && inNew:
			out = append(out, LstChange{Code: e.Code, Status: "added", New: newRel})
		case oldRel != newRel:
			out = append(out, LstChange{Code: e.Code, Status: "modified", Old: oldRel, New: newRel})
		}
	}
	return out
}

func (d differ) sectionChanges(before, after []byte) []SectionChange {
	type item struct{ name, value string }
	list := func(raw []byte, view *pvf.StringView) (items []item, keys []string) {
		if !pvf.IsBinaryScript(raw) {
			return nil, nil
		}
		tokens, _, err := decodeScript(raw)
		if err != nil {
			return nil, nil
		}
		secs, _ := parseSections(tokens, d.str)
		for _, s := range secs {
			if s.topLevel {
				it := item{s.name, compactTokens(s.values(tokens), d.str, view)}
				items = append(items, it)
				keys = append(keys, fmt.Sprintf("%s\x00%t\x00%s", it.name, s.closed, it.value))
			}
		}
		return items, keys
	}
	oldItems, oldKeys := list(before, d.oldView)
	newItems, newKeys := list(after, d.newView)

	var out []SectionChange
	removed := make(map[string][]int)
	added := make(map[string][]int)
	takeFirst := func(m map[string][]int, name string) (int, bool) {
		q := m[name]
		if len(q) == 0 {
			return 0, false
		}
		m[name] = q[1:]
		return q[0], true
	}
	for _, e := range diffLines(oldKeys, newKeys) {
		switch e.op {
		case '-':
			it := oldItems[e.a]
			if i, ok := takeFirst(added, it.name); ok {
				out[i].Status, out[i].Old = "modified", it.value
				continue
			}
			removed[it.name] = append(removed[it.name], len(out))
			out = append(out, SectionChange{Section: it.name, Status: "removed", Old: it.value})
		case '+':
			it := newItems[e.b]
			if i, ok := takeFirst(removed, it.name); ok {
				out[i].Status, out[i].New = "modified", it.value
				continue
			}
			added[it.name] = append(added[it.name], len(out))
			out = append(out, SectionChange{Section: it.name, Status: "added", New: it.value})
		}
	}
	return out
}

func compactTokens(tokens []pvf.Token, str strFunc, view *pvf.StringView) string {
	text := strings.TrimPrefix(renderTokens(tokens, str, view), "#PVF_File\r\n")
	return strings.Join(strings.FieldsFunc(text, func(r rune) bool { return r == '\t' || r == '\r' || r == '\n' }), " ")
}

type edit struct {
	op   byte
	a, b int
}

const maxEditDistance = 2000

func diffLines(a, b []string) []edit {
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	suf := 0
	for suf < len(a)-pre && suf < len(b)-pre && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}
	out := make([]edit, 0, len(a)+len(b)-pre-suf)
	for i := range pre {
		out = append(out, edit{' ', i, i})
	}
	out = append(out, myers(a[pre:len(a)-suf], b[pre:len(b)-suf], pre)...)
	for i := suf; i > 0; i-- {
		out = append(out, edit{' ', len(a) - i, len(b) - i})
	}
	return out
}

func myers(a, b []string, off int) []edit {
	n, m := len(a), len(b)
	replaceAll := func() []edit {
		out := make([]edit, 0, n+m)
		for i := range n {
			out = append(out, edit{'-', off + i, off})
		}
		for j := range m {
			out = append(out, edit{'+', off + n, off + j})
		}
		return out
	}
	if n == 0 || m == 0 {
		return replaceAll()
	}

	limit := min(n+m, maxEditDistance)
	v := make([]int32, 2*limit+2)
	var trace [][]int32
	found := -1
search:
	for d := 0; d <= limit; d++ {
		trace = append(trace, append([]int32(nil), v[limit-d:limit+d+1]...))
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[limit+k-1] < v[limit+k+1]) {
				x = int(v[limit+k+1])
			} else {
				x = int(v[limit+k-1]) + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[limit+k] = int32(x)
			if x >= n && y >= m {
				found = d
				break search
			}
		}
	}
	if found < 0 {
		return replaceAll()
	}

	var rev []edit
	x, y := n, m
	for d := found; d > 0; d-- {
		tr := trace[d]
		at := func(k int) int { return int(tr[k+d]) }
		k := x - y
		down := k == -d || (k != d && at(k-1) < at(k+1))
		snakeStart := 0
		if down {
			snakeStart = at(k + 1)
		} else {
			snakeStart = at(k-1) + 1
		}
		for x > snakeStart {
			x--
			y--
			rev = append(rev, edit{' ', off + x, off + y})
		}
		if down {
			y--
			rev = append(rev, edit{'+', off + x, off + y})
		} else {
			x--
			rev = append(rev, edit{'-', off + x, off + y})
		}
	}
	for x > 0 && y > 0 {
		x--
		y--
		rev = append(rev, edit{' ', off + x, off + y})
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

const (
	diffContext    = 3
	noNewlineAtEOF = "\n\\ No newline at end of file"
)

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	last := len(lines) - 1
	if lines[last] == "" {
		return lines[:last]
	}
	lines[last] += noNewlineAtEOF
	return lines
}

func unifiedDiff(oldName, newName, oldText, newText string) string {
	if oldText == newText {
		return ""
	}
	a, b := splitLines(oldText), splitLines(newText)
	edits := diffLines(a, b)

	var sb strings.Builder
	fmt.Fprintf(&sb, "--- %s\n+++ %s\n", oldName, newName)
	for i := 0; i < len(edits); {
		if edits[i].op == ' ' {
			i++
			continue
		}

		start, end := max(0, i-diffContext), i
		for j := i; j < len(edits) && j-end <= 2*diffContext; j++ {
			if edits[j].op != ' ' {
				end = j
			}
		}
		stop := min(len(edits), end+1+diffContext)

		var oldN, newN int
		for _, e := range edits[start:stop] {
			if e.op != '+' {
				oldN++
			}
			if e.op != '-' {
				newN++
			}
		}
		fmt.Fprintf(&sb, "@@ -%s +%s @@\n", hunkRange(edits[start].a, oldN), hunkRange(edits[start].b, newN))
		for _, e := range edits[start:stop] {
			sb.WriteByte(e.op)
			if e.op == '+' {
				sb.WriteString(b[e.b])
			} else {
				sb.WriteString(a[e.a])
			}
			sb.WriteByte('\n')
		}
		i = stop
	}
	return sb.String()
}

func hunkRange(start, count int) string {
	if count == 0 {
		return fmt.Sprintf("%d,0", start)
	}
	if count == 1 {
		return fmt.Sprintf("%d", start+1)
	}
	return fmt.Sprintf("%d,%d", start+1, count)
}
