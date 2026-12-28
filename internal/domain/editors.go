package domain

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"pvfforge/internal/pvf"
)

type Value struct {
	Type pvf.ScriptType
	Num  float64
	Str  string
}

func IntValue(v int32) Value { return Value{Type: pvf.TokenInt, Num: float64(v)} }

func FloatValue(v float64) Value { return Value{Type: pvf.TokenFloat, Num: v} }

func StringValue(s string) Value { return Value{Type: pvf.TokenString, Str: s} }

func TagValue(tag string) Value { return Value{Type: pvf.TokenSection, Str: tag} }

func (v Value) isNum() bool {
	return v.Type == pvf.TokenInt || v.Type == pvf.TokenIntEx || v.Type == pvf.TokenFloat
}
func (v Value) isStr() bool { return v.Type == pvf.TokenString }
func (v Value) isTag() bool { return v.Type == pvf.TokenSection }

func (v Value) isZero() bool { return v.isNum() && v.Num == 0 || v.isStr() && v.Str == "" }

func (v Value) equal(o Value) bool {
	if v.isNum() && o.isNum() {
		if v.Type == pvf.TokenFloat || o.Type == pvf.TokenFloat {
			return float32(v.Num) == float32(o.Num) || math.IsNaN(v.Num) && math.IsNaN(o.Num)
		}
		return v.Num == o.Num
	}
	return v.Type == o.Type && v.Num == o.Num && unixNewlines(v.Str) == unixNewlines(o.Str)
}

func unixNewlines(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

type SectionRef struct {
	Section    string
	Occurrence int
}

type SectionPatch struct {
	Section string
	Scope   []SectionRef

	Occurrence int
	Values     []Value

	Repeated bool
	Items    [][]Value

	Partial bool

	Closed bool
	Marker bool
	Delete bool
	Force  bool
}

func (p SectionPatch) isEmpty() bool {
	switch {
	case p.Repeated:
		return len(p.Items) == 0
	case p.Partial:
		return !slices.ContainsFunc(p.Values, func(v Value) bool { return !v.isZero() })
	}
	return len(p.Values) == 0
}

func (p SectionPatch) Key() string {
	var sb strings.Builder
	ref := func(section string, occurrence int) {
		sb.WriteString(section)
		if occurrence > 0 {
			fmt.Fprintf(&sb, "#%d", occurrence)
		}
	}
	for _, s := range p.Scope {
		ref(s.Section, s.Occurrence)
		sb.WriteByte('/')
	}
	ref(p.Section, p.Occurrence)
	return sb.String()
}

var ErrSectionNotFound = errors.New("section not found")

type scriptDoc struct {
	tokens []pvf.Token
	st     *pvf.StringTable
	sv     *pvf.StringView
	nodes  []scriptNode
}

type scriptNode struct {
	name       string
	tag        int
	start, end int
	after      int
	closed     bool
	parent     int
}

func newScriptDoc(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (*scriptDoc, error) {
	d := &scriptDoc{st: pvf.NewStringTable(pvf.EncodingUTF8), sv: sv}
	if !pvf.IsBinaryScript(raw) {
		if len(raw) == 0 {
			return d, nil
		}
		enc := pvf.EncodingUTF8
		if st != nil {
			enc = st.Encoding()
		}
		text, err := pvf.DecodeText(raw, enc)
		if err != nil {
			return nil, err
		}
		tokens, errs := pvf.CompileToTokens(strings.TrimPrefix(text, "\ufeff"), d.st, false)
		if len(errs) > 0 {
			return nil, errs[0]
		}
		d.tokens = tokens
		d.index()
		return d, nil
	}
	if st == nil {
		return nil, errors.New("a compiled script needs a string table")
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return nil, err
	}
	for i, t := range tokens {
		switch t.Type {
		case pvf.TokenSection, pvf.TokenString, pvf.TokenCommand, pvf.TokenCommandSeparator, pvf.TokenStringLink:
			s, ok := st.Get(int(t.Value))
			if !ok && t.Type == pvf.TokenSection {
				s = fmt.Sprintf("[<missing:%d>]", t.Value)
			}
			tokens[i].Value = d.intern(s)
		}
	}
	d.tokens = tokens
	d.index()
	return d, nil
}

func (d *scriptDoc) intern(s string) uint32 {
	id, _ := d.st.Intern(s)
	return uint32(id)
}

func (d *scriptDoc) text(t pvf.Token) string {
	s, _ := d.st.Get(int(t.Value))
	return s
}

func (d *scriptDoc) String() string { return pvf.DecompileTokens(d.tokens, d.st, d.sv) }

func (d *scriptDoc) index() {
	d.nodes = d.nodes[:0]
	closeOf := map[int]int{}
	var open []int
	openByName := map[string][]int{}
	tagTokens := make([]int, 0, 16)
	for i, t := range d.tokens {
		if t.Type != pvf.TokenSection {
			continue
		}
		tagTokens = append(tagTokens, i)
		name := strings.ToLower(d.text(t))
		if base, ok := strings.CutPrefix(name, "[/"); ok {
			base = "[" + base
			stack := openByName[base]
			if len(stack) == 0 {
				continue
			}
			target := stack[len(stack)-1]
			closeOf[target] = i
			for len(open) > 0 {
				n := open[len(open)-1]
				open = open[:len(open)-1]
				s := openByName[d.nodes[n].name]
				openByName[d.nodes[n].name] = s[:len(s)-1]
				if n == target {
					break
				}
			}
			continue
		}
		d.nodes = append(d.nodes, scriptNode{name: name, tag: i, start: i + 1})
		open = append(open, len(d.nodes)-1)
		openByName[name] = append(openByName[name], len(d.nodes)-1)
	}
	var parents []int
	tagPos := 0
	for i := range d.nodes {
		n := &d.nodes[i]
		for len(parents) > 0 && d.nodes[parents[len(parents)-1]].end < n.tag {
			parents = parents[:len(parents)-1]
		}
		n.parent = -1
		if len(parents) > 0 {
			n.parent = parents[len(parents)-1]
		}
		if end, ok := closeOf[i]; ok {
			n.closed, n.end, n.after = true, end, end+1
			parents = append(parents, i)
			continue
		}
		for tagPos < len(tagTokens) && tagTokens[tagPos] <= n.tag {
			tagPos++
		}
		n.end = len(d.tokens)
		if tagPos < len(tagTokens) {
			n.end = tagTokens[tagPos]
		}
		n.after = n.end
	}
}

type scriptScope struct {
	parent   int
	from, to int
	end      int
}

func (d *scriptDoc) root() scriptScope { return scriptScope{-1, 0, len(d.nodes), len(d.tokens)} }

func (d *scriptDoc) find(s scriptScope, name string) []int {
	var out []int
	name = strings.ToLower(name)
	for i := s.from; i < s.to; i++ {
		if d.nodes[i].parent == s.parent && d.nodes[i].name == name {
			out = append(out, i)
		}
	}
	return out
}

func pickOccurrence(nodes []int, occurrence int) (int, bool) {
	if occurrence == 0 {
		occurrence = len(nodes)
	}
	if occurrence < 1 || occurrence > len(nodes) {
		return 0, false
	}
	return nodes[occurrence-1], true
}

func (d *scriptDoc) inside(s scriptScope, node int) scriptScope {
	n := d.nodes[node]
	if n.closed {
		to := node + 1
		for to < s.to && d.nodes[to].tag < n.end {
			to++
		}
		return scriptScope{node, node + 1, to, n.end}
	}
	out := scriptScope{s.parent, node + 1, s.to, s.end}
	for i := node + 1; i < s.to; i++ {
		if d.nodes[i].parent == s.parent && d.nodes[i].name == n.name {
			out.to, out.end = i, d.nodes[i].tag
			break
		}
	}
	return out
}

func (d *scriptDoc) scope(refs []SectionRef) (scriptScope, bool) {
	s := d.root()
	for _, ref := range refs {
		node, ok := pickOccurrence(d.find(s, ref.Section), ref.Occurrence)
		if !ok {
			return s, false
		}
		s = d.inside(s, node)
	}
	return s, true
}

type scriptSlot struct {
	Value
	tokens []pvf.Token
}

func (d *scriptDoc) slots(start, end int) []scriptSlot {
	out := make([]scriptSlot, 0, end-start)
	for i := start; i < end; i++ {
		t := d.tokens[i]
		v := Value{Type: t.Type}
		width := 1
		switch t.Type {
		case pvf.TokenInt, pvf.TokenIntEx:
			v.Num = float64(t.Int32())
		case pvf.TokenFloat:
			v.Num = float64(t.Float32())
		case pvf.TokenStringLinkIndex:
			if i+1 < end && d.tokens[i+1].Type == pvf.TokenStringLink {
				key := d.text(d.tokens[i+1])
				v.Type, v.Str, width = pvf.TokenString, key, 2
				if s, ok := d.sv.Lookup(int(t.Int32()), key); ok {
					v.Str = s
				}
			} else {
				v.Num = float64(t.Int32())
			}
		case pvf.TokenSection, pvf.TokenString, pvf.TokenCommand, pvf.TokenCommandSeparator, pvf.TokenStringLink:
			v.Str = d.text(t)
		default:
			v.Num = float64(t.Int32())
		}
		out = append(out, scriptSlot{v, d.tokens[i : i+width]})
		i += width - 1
	}
	return out
}

func (d *scriptDoc) values(node int) []Value {
	slots := d.slots(d.nodes[node].start, d.nodes[node].end)
	out := make([]Value, len(slots))
	for i, s := range slots {
		out[i] = s.Value
	}
	return out
}

func equalValues(slots []scriptSlot, values []Value) bool {
	return slices.EqualFunc(slots, values, func(s scriptSlot, v Value) bool { return s.equal(v) })
}

func (d *scriptDoc) encode(old []scriptSlot, values []Value) ([]pvf.Token, error) {
	texts := map[string][]pvf.Token{}
	numbers, floats := 0, 0
	for _, s := range old {
		if s.isStr() {
			if key := unixNewlines(s.Str); texts[key] == nil {
				texts[key] = s.tokens
			}
		}
		if s.isNum() {
			numbers++
			if s.Type == pvf.TokenFloat {
				floats++
			}
		}
	}
	tail := len(values)
	for shift := len(old) - len(values); tail > 0 && tail+shift > 0 && old[tail+shift-1].equal(values[tail-1]); {
		tail--
	}
	out := make([]pvf.Token, 0, len(values)+8)
	for i, v := range values {
		if i >= tail {
			out = append(out, old[i+len(old)-len(values)].tokens...)
			continue
		}
		if i < len(old) && old[i].equal(v) {
			out = append(out, old[i].tokens...)
			continue
		}
		t := pvf.Token{Type: v.Type}
		switch v.Type {
		case pvf.TokenInt, pvf.TokenIntEx, pvf.TokenFloat:
			whole := v.Num == math.Trunc(v.Num)
			isFloat := v.Type == pvf.TokenFloat
			if len(old) == len(values) && old[i].isNum() {
				isFloat = old[i].Type == pvf.TokenFloat
			} else if numbers > 0 && (floats == numbers || floats == 0) {
				isFloat = floats > 0
			}
			switch {
			case math.IsNaN(v.Num) || math.IsInf(v.Num, 0) || math.Abs(v.Num) > math.MaxUint32:
				return nil, fmt.Errorf("number %v is out of range", v.Num)
			case isFloat || !whole:
				t = pvf.Token{Type: pvf.TokenFloat, Value: math.Float32bits(float32(v.Num))}
			case v.Num > math.MaxInt32 || v.Num < math.MinInt32:
				return nil, fmt.Errorf("number %.0f is out of range", v.Num)
			default:
				t.Type, t.Value = pvf.TokenInt, uint32(int32(v.Num))
			}
		case pvf.TokenString, pvf.TokenCommand, pvf.TokenCommandSeparator:
			if strings.Contains(v.Str, "`") {
				return nil, fmt.Errorf("text must not contain a backtick: %q", v.Str)
			}
			if reuse := texts[unixNewlines(v.Str)]; reuse != nil && v.isStr() {
				out = append(out, reuse...)
				continue
			}
			t.Value = d.intern(strings.ReplaceAll(unixNewlines(v.Str), "\n", "\r\n"))
		case pvf.TokenSection:
			if err := checkTag(v.Str); err != nil {
				return nil, err
			}
			t.Value = d.intern(v.Str)
		default:
			return nil, fmt.Errorf("unsupported value type %d", v.Type)
		}
		out = append(out, t)
	}
	return out, nil
}

func checkTag(tag string) error {
	if len(tag) < 3 || tag[0] != '[' || strings.IndexByte(tag, ']') != len(tag)-1 || strings.ContainsAny(tag, "\r\n`") {
		return fmt.Errorf("invalid section tag %q", tag)
	}
	return nil
}

type scriptEdit struct {
	from, to int
	tokens   []pvf.Token
}

func (d *scriptDoc) splice(edits []scriptEdit) {
	if len(edits) == 0 {
		return
	}
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].from < edits[j].from })
	out := make([]pvf.Token, 0, len(d.tokens)+16)
	pos := 0
	for _, e := range edits {
		out = append(out, d.tokens[pos:e.from]...)
		out = append(out, e.tokens...)
		pos = e.to
	}
	d.tokens = append(out, d.tokens[pos:]...)
	d.index()
}

func (d *scriptDoc) newSection(p SectionPatch, values []Value) ([]pvf.Token, error) {
	if err := checkTag(p.Section); err != nil {
		return nil, err
	}
	body, err := d.encode(nil, values)
	if err != nil {
		return nil, err
	}
	out := append([]pvf.Token{{Type: pvf.TokenSection, Value: d.intern(p.Section)}}, body...)
	if p.Closed {
		out = append(out, pvf.Token{Type: pvf.TokenSection, Value: d.intern("[/" + p.Section[1:])})
	}
	return out, nil
}

func (d *scriptDoc) setValues(edits []scriptEdit, node int, values []Value, partial bool) ([]scriptEdit, error) {
	n := d.nodes[node]
	old := d.slots(n.start, n.end)
	if partial {

		for len(values) > len(old) && values[len(values)-1].isZero() {
			values = values[:len(values)-1]
		}
		if len(old) > len(values) {
			values = slices.Clone(values)
			for _, s := range old[len(values):] {
				values = append(values, s.Value)
			}
		}
	}
	if equalValues(old, values) {
		return edits, nil
	}
	body, err := d.encode(old, values)
	if err != nil {
		return nil, err
	}
	return append(edits, scriptEdit{n.start, n.end, body}), nil
}

func (d *scriptDoc) plan(p SectionPatch) ([]scriptEdit, error) {
	nothing := p.Delete || !p.Force && p.isEmpty()
	scope, ok := d.scope(p.Scope)
	if !ok {
		if nothing {
			return nil, nil
		}

		if len(p.Scope) == 1 && p.Scope[0].Occurrence == 0 {
			inner := p
			inner.Scope = nil
			items := [][]Value{p.Values}
			if p.Repeated {
				items = p.Items
			}
			var body []pvf.Token
			for _, values := range items {
				section, err := d.newSection(inner, values)
				if err != nil {
					return nil, err
				}
				body = append(body, section...)
			}
			outer, err := d.newSection(SectionPatch{Section: p.Scope[0].Section, Closed: true}, nil)
			if err != nil {
				return nil, err
			}
			return []scriptEdit{{len(d.tokens), len(d.tokens), slices.Insert(outer, 1, body...)}}, nil
		}
		return nil, fmt.Errorf("%w: %s", ErrSectionNotFound, p.Key())
	}
	nodes := d.find(scope, p.Section)
	appendAt := scope.end
	if len(nodes) > 0 && !p.Marker {
		appendAt = d.nodes[nodes[len(nodes)-1]].after
	}
	if p.Repeated {
		return d.planRepeated(p, nodes, appendAt)
	}
	node, ok := pickOccurrence(nodes, p.Occurrence)
	switch {
	case !ok && nothing:
		return nil, nil
	case !ok:
		if p.Occurrence > len(nodes)+1 {
			return nil, fmt.Errorf("%w: %s", ErrSectionNotFound, p.Key())
		}
		section, err := d.newSection(p, p.Values)
		return []scriptEdit{{appendAt, appendAt, section}}, err
	case p.Delete:
		to := d.nodes[node].after
		if p.Marker {
			to = d.inside(scope, node).end
		}
		return []scriptEdit{{from: d.nodes[node].tag, to: to}}, nil
	}
	if n := d.nodes[node]; n.start == n.end && p.isEmpty() {
		return nil, nil
	}
	return d.setValues(nil, node, p.Values, p.Partial)
}

func (d *scriptDoc) planRepeated(p SectionPatch, nodes []int, appendAt int) ([]scriptEdit, error) {
	same := func(node int, values []Value) bool {
		n := d.nodes[node]
		return equalValues(d.slots(n.start, n.end), values)
	}
	items := p.Items
	for len(nodes) > 0 && len(items) > 0 && same(nodes[0], items[0]) {
		nodes, items = nodes[1:], items[1:]
	}
	var edits []scriptEdit
	var err error
	insertAt := appendAt
	for len(nodes) > 0 && len(items) > 0 && same(nodes[len(nodes)-1], items[len(items)-1]) {
		insertAt = d.nodes[nodes[len(nodes)-1]].tag
		nodes, items = nodes[:len(nodes)-1], items[:len(items)-1]
	}
	for len(nodes) > 0 && len(items) > 0 {
		if edits, err = d.setValues(edits, nodes[0], items[0], false); err != nil {
			return nil, err
		}
		nodes, items = nodes[1:], items[1:]
	}
	for _, n := range nodes {
		edits = append(edits, scriptEdit{from: d.nodes[n].tag, to: d.nodes[n].after})
	}
	for _, values := range items {
		section, err := d.newSection(p, values)
		if err != nil {
			return nil, err
		}
		edits = append(edits, scriptEdit{insertAt, insertAt, section})
	}
	return edits, nil
}

func ApplySectionPatches(raw []byte, st *pvf.StringTable, sv *pvf.StringView, patches []SectionPatch) (string, error) {
	d, err := newScriptDoc(raw, st, sv)
	if err != nil {
		return "", err
	}
	for _, p := range patches {
		edits, err := d.plan(p)
		if err != nil {
			return "", fmt.Errorf("%s: %w", p.Key(), err)
		}
		d.splice(edits)
	}
	return d.String(), nil
}

type field struct {
	SectionPatch
	load  func(sections [][]Value)
	store func() [][]Value
}

func (d *scriptDoc) load(fields []field) {
	for _, f := range fields {
		scope, ok := d.scope(f.Scope)
		if !ok {
			continue
		}
		nodes := d.find(scope, f.Section)
		if !f.Repeated {
			node, ok := pickOccurrence(nodes, f.Occurrence)
			if !ok {
				continue
			}
			nodes = []int{node}
		}
		if len(nodes) == 0 {
			continue
		}
		sections := make([][]Value, len(nodes))
		for i, n := range nodes {
			sections[i] = d.values(n)
		}
		f.load(sections)
	}
}

func buildPatches(fields []field, readOnly []string) []SectionPatch {
	out := make([]SectionPatch, 0, len(fields))
	for _, f := range fields {
		p := f.SectionPatch
		if slices.Contains(readOnly, p.Key()) {
			continue
		}
		stored := f.store()
		switch {
		case p.Repeated:
			p.Items = stored
		case stored == nil:
			continue
		case len(stored) == 0:
			p.Delete = true
		default:
			p.Values = stored[0]
		}
		out = append(out, p)
	}
	return out
}

func (d *scriptDoc) readOnlyFields(fields []field) []string {
	var out []string
	for _, p := range buildPatches(fields, nil) {
		if edits, err := d.plan(p); err != nil || len(edits) > 0 {
			out = append(out, p.Key())
		}
	}
	return out
}

func parseFields(raw []byte, st *pvf.StringTable, sv *pvf.StringView, fields []field) ([]string, error) {
	d, err := newScriptDoc(raw, st, sv)
	if err != nil {
		return nil, err
	}
	d.load(fields)
	return d.readOnlyFields(fields), nil
}

func assign(target any, v Value) bool {
	switch p := target.(type) {
	case *int32:
		if v.isNum() {
			*p = int32(v.Num)
		}
		return v.isNum()
	case *float64:
		if v.isNum() {
			*p = v.Num
		}
		return v.isNum()
	case *bool:
		if v.isNum() {
			*p = v.Num != 0
		}
		return v.isNum()
	case *string:
		if v.isStr() {
			*p = v.Str
		}
		return v.isStr()
	}
	return false
}

func valueOf(source any) Value {
	switch p := source.(type) {
	case *int32:
		return IntValue(*p)
	case *float64:
		return numberValue(*p)
	case *bool:
		if *p {
			return IntValue(1)
		}
		return IntValue(0)
	case *string:
		return StringValue(*p)
	}
	return Value{}
}

func row(section string, targets ...any) field {
	return field{
		SectionPatch: SectionPatch{Section: section, Partial: true},
		load: func(sections [][]Value) {
			for i, v := range sections[0] {
				if i == len(targets) || !assign(targets[i], v) {
					break
				}
			}
		},
		store: func() [][]Value {
			values := make([]Value, len(targets))
			for i, t := range targets {
				values[i] = valueOf(t)
			}
			return [][]Value{values}
		},
	}
}

func flag(section string, target *bool) field {
	return field{
		SectionPatch: SectionPatch{Section: section, Partial: true, Force: true},
		load:         func([][]Value) { *target = true },
		store: func() [][]Value {
			if *target {
				return [][]Value{{}}
			}
			return [][]Value{}
		},
	}
}

func numberValue(v float64) Value {
	if v == math.Trunc(v) {
		return Value{Type: pvf.TokenInt, Num: v}
	}
	return FloatValue(v)
}

func parseRows[T any](values []Value, columns func(*T) []any) []T {
	var zero T
	width := len(columns(&zero))
	out := leadingRows(values, columns)
	if len(out)*width != len(values) {
		return nil
	}
	return out
}

func leadingRows[T any](values []Value, columns func(*T) []any) []T {
	var zero T
	width := len(columns(&zero))
	out := make([]T, len(values)/width)
	for i := range out {
		for j, target := range columns(&out[i]) {
			if !assign(target, values[i*width+j]) {
				return out[:i:i]
			}
		}
	}
	return out
}

func formatRows[T any](rows []T, columns func(*T) []any) []Value {
	out := []Value{}
	for i := range rows {
		for _, source := range columns(&rows[i]) {
			out = append(out, valueOf(source))
		}
	}
	return out
}

func table[T any](section string, closed bool, target *[]T, columns func(*T) []any) field {
	return field{
		SectionPatch: SectionPatch{Section: section, Closed: closed},
		load:         func(s [][]Value) { *target = leadingRows(s[0], columns) },
		store:        func() [][]Value { return [][]Value{formatRows(*target, columns)} },
	}
}

func tables[T any](section string, target *[][]T, columns func(*T) []any) field {
	return field{
		SectionPatch: SectionPatch{Section: section, Closed: true, Repeated: true},
		load: func(sections [][]Value) {
			*target = nil
			for _, values := range sections {
				*target = append(*target, leadingRows(values, columns))
			}
		},
		store: func() [][]Value {
			var out [][]Value
			for _, rows := range *target {
				out = append(out, formatRows(rows, columns))
			}
			return out
		},
	}
}

func one[T any](v *T) []any { return []any{v} }

func list[T int32 | float64 | string](section string, closed bool, target *[]T) field {
	return table(section, closed, target, one[T])
}

func raws(section string, closed bool, target *[]Value) field {
	return field{
		SectionPatch: SectionPatch{Section: section, Closed: closed},
		load:         func(s [][]Value) { *target = s[0] },
		store:        func() [][]Value { return [][]Value{append([]Value{}, *target...)} },
	}
}

func custom(section string, closed bool, load func([]Value), store func() []Value) field {
	return field{
		SectionPatch: SectionPatch{Section: section, Closed: closed},
		load:         func(s [][]Value) { load(s[0]) },
		store:        func() [][]Value { return [][]Value{store()} },
	}
}

func customs[T any](section string, target *[]T, load func([]Value) T, store func(T) []Value) field {
	return field{
		SectionPatch: SectionPatch{Section: section, Closed: true, Repeated: true},
		load: func(sections [][]Value) {
			*target = nil
			for _, values := range sections {
				*target = append(*target, load(values))
			}
		},
		store: func() [][]Value {
			var out [][]Value
			for _, item := range *target {
				out = append(out, store(item))
			}
			return out
		},
	}
}

func within(scope SectionRef, fields ...field) []field {
	for i := range fields {
		fields[i].Scope = append([]SectionRef{scope}, fields[i].Scope...)
	}
	return fields
}

type valueReader struct {
	values []Value
	pos    int
}

func (r *valueReader) more() bool { return r.pos < len(r.values) }

func (r *valueReader) peek() Value {
	if r.more() {
		return r.values[r.pos]
	}
	return Value{}
}

func (r *valueReader) num() int32 {
	if !r.peek().isNum() {
		return 0
	}
	r.pos++
	return int32(r.values[r.pos-1].Num)
}

func (r *valueReader) nums() []int32 {
	var out []int32
	for r.peek().isNum() {
		out = append(out, r.num())
	}
	return out
}

func (r *valueReader) str() string {
	if !r.peek().isStr() {
		return ""
	}
	r.pos++
	return r.values[r.pos-1].Str
}

func (r *valueReader) tag(name string) bool {
	if v := r.peek(); v.isTag() && strings.EqualFold(v.Str, name) {
		r.pos++
		return true
	}
	return false
}

func closing(tag string) string { return "[/" + strings.TrimPrefix(tag, "[") }

func intValues(nums ...int32) []Value {
	out := make([]Value, len(nums))
	for i, n := range nums {
		out[i] = IntValue(n)
	}
	return out
}

func removeAt[T any](s []T, i int) []T {
	if i < 0 || i >= len(s) {
		return s
	}
	return slices.Delete(slices.Clone(s), i, i+1)
}

type GiftItem struct {
	Code     int32
	Count    int32
	Weight   int32
	Period   int32
	Option   int32
	Announce int32
}

func giftPair(i *GiftItem) []any   { return []any{&i.Code, &i.Count} }
func giftPeriod(i *GiftItem) []any { return []any{&i.Code, &i.Count, &i.Period} }
func giftAvatar(i *GiftItem) []any { return []any{&i.Code, &i.Count, &i.Period, &i.Option} }
func giftRandom(i *GiftItem) []any { return []any{&i.Code, &i.Weight, &i.Count} }
func giftRandomAvatar(i *GiftItem) []any {
	return []any{&i.Code, &i.Weight, &i.Count, &i.Period, &i.Option}
}
func giftRandomAnnounce(i *GiftItem) []any { return []any{&i.Code, &i.Weight, &i.Count, &i.Announce} }

type GiftPool struct {
	Kind      string
	Draws     int32
	HasPeriod bool
	Items     []GiftItem
}

type GiftGroup struct {
	Kind      string
	Setting   bool
	HasPeriod bool
	Items     []GiftItem
	Values    []int32
}

type GiftChoice struct {
	Main, Sub int32
	Groups    []GiftGroup
}

type GiftRandomList struct {
	Draws    int32
	Fallback GiftItem
	Items    []GiftItem
}

func loadRandomList(values []Value) GiftRandomList {
	r := valueReader{values: values}
	l := GiftRandomList{Draws: r.num(), Fallback: GiftItem{Code: r.num(), Count: r.num(), Announce: r.num()}}
	l.Items = leadingRows(values[r.pos:], giftRandomAnnounce)
	return l
}

func storeRandomList(l GiftRandomList) []Value {
	if l.Draws == 0 && l.Fallback == (GiftItem{}) && len(l.Items) == 0 {
		return []Value{}
	}
	return append(intValues(l.Draws, l.Fallback.Code, l.Fallback.Count, l.Fallback.Announce), formatRows(l.Items, giftRandomAnnounce)...)
}

type GiftBoxData struct {
	Package        []GiftItem
	PackageSelect  [][]GiftItem
	PackagePeriod  []GiftItem
	Pools          []GiftPool
	SelectionNum   int32
	CategoryNum    []int32
	CategoryNames  []string
	Choices        []GiftChoice
	RandomLists    []GiftRandomList
	RandomDefault  GiftRandomList
	RandomKey      []GiftItem
	NeedMaterial   []GiftItem
	RandomIsScoped bool

	ReadOnly []string
}

func (b *GiftBoxData) IsEmpty() bool {
	return len(b.Package)+len(b.PackageSelect)+len(b.PackagePeriod)+len(b.Pools)+len(b.Choices)+len(b.RandomLists) == 0 &&
		len(b.ReadOnly) == 0
}

func isAvatarKind(kind string) bool { return strings.Contains(kind, "avatar") }

func loadPools(values []Value) []GiftPool {
	var out []GiftPool
	r := valueReader{values: values}
	for r.more() {
		if !r.peek().isTag() {
			return nil
		}
		p := GiftPool{Kind: r.peek().Str}
		r.pos++
		p.Draws = r.num()
		start := r.pos
		r.nums()
		rows := r.values[start:r.pos]
		if !r.tag(closing(p.Kind)) {
			return nil
		}
		long := parseRows(rows, giftRandomAvatar)
		short := parseRows(rows, giftRandom)

		if len(long) > 0 && isAvatarKind(strings.ToLower(p.Kind)) && minCode(long) >= minCode(short) {
			p.HasPeriod, p.Items = true, long
		} else if len(rows)%3 == 0 {
			p.Items = short
		} else {
			p.HasPeriod, p.Items = true, long
		}
		out = append(out, p)
	}
	return out
}

func minCode(items []GiftItem) int32 {
	lowest := int32(math.MinInt32)
	for i, item := range items {
		if i == 0 || item.Code < lowest {
			lowest = item.Code
		}
	}
	return lowest
}

func storePools(pools []GiftPool) []Value {
	out := []Value{}
	for _, p := range pools {
		out = append(out, TagValue(p.Kind), IntValue(p.Draws))
		if p.HasPeriod {
			out = append(out, formatRows(p.Items, giftRandomAvatar)...)
		} else {
			out = append(out, formatRows(p.Items, giftRandom)...)
		}
		out = append(out, TagValue(closing(p.Kind)))
	}
	return out
}

func loadChoice(values []Value) GiftChoice {
	r := valueReader{values: values}
	c := GiftChoice{Main: r.num(), Sub: r.num()}
	for r.more() && r.peek().isTag() {
		g := GiftGroup{Kind: r.peek().Str}
		r.pos++
		start := r.pos
		nums := r.nums()
		if !r.tag(closing(g.Kind)) {
			g.Setting, g.Values = true, nums
			c.Groups = append(c.Groups, g)
			continue
		}
		rows := r.values[start : r.pos-1]
		if isAvatarKind(strings.ToLower(g.Kind)) && len(rows)%4 == 0 && len(rows) > 0 {
			g.HasPeriod, g.Items = true, parseRows(rows, giftAvatar)
			if short := parseRows(rows, giftPair); minCode(short) > minCode(g.Items) {
				g.HasPeriod, g.Items = false, short
			}
		} else {
			g.Items = parseRows(rows, giftPair)
		}
		c.Groups = append(c.Groups, g)
	}
	return c
}

func storeChoice(c GiftChoice) []Value {
	out := intValues(c.Main, c.Sub)
	for _, g := range c.Groups {
		out = append(out, TagValue(g.Kind))
		switch {
		case g.Setting:
			out = append(out, intValues(g.Values...)...)
			continue
		case g.HasPeriod:
			out = append(out, formatRows(g.Items, giftAvatar)...)
		default:
			out = append(out, formatRows(g.Items, giftPair)...)
		}
		out = append(out, TagValue(closing(g.Kind)))
	}
	return out
}

func (b *GiftBoxData) fields() []field {
	random := []field{
		customs("[random list]", &b.RandomLists, loadRandomList, storeRandomList),
		custom("[default list]", true, func(v []Value) { b.RandomDefault = loadRandomList(v) }, func() []Value { return storeRandomList(b.RandomDefault) }),
		table("[sealing removal item]", true, &b.RandomKey, giftPair),
	}
	if b.RandomIsScoped {
		random = within(SectionRef{Section: "[random]"}, random...)
	}
	return append([]field{
		table("[package data]", true, &b.Package, giftPair),
		tables("[package data selection]", &b.PackageSelect, giftPair),
		table("[package data include usable period]", true, &b.PackagePeriod, giftPeriod),
		custom("[booster info]", true, func(v []Value) { b.Pools = loadPools(v) }, func() []Value { return storePools(b.Pools) }),
		list("[booster category num]", false, &b.CategoryNum),
		row("[booster selection num]", &b.SelectionNum),
		list("[booster category name]", true, &b.CategoryNames),
		customs("[booster select category]", &b.Choices, loadChoice, storeChoice),
		table("[need material]", false, &b.NeedMaterial, giftPair),
	}, random...)
}

func ParseGiftBox(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (GiftBoxData, error) {
	b := GiftBoxData{RandomIsScoped: true}
	d, err := newScriptDoc(raw, st, sv)
	if err != nil {
		return b, err
	}
	b.RandomIsScoped = len(d.find(d.root(), "[random list]")) == 0
	fields := b.fields()
	d.load(fields)
	b.ReadOnly = d.readOnlyFields(fields)
	return b, nil
}

func BuildGiftBoxPatch(box GiftBoxData) []SectionPatch {
	return buildPatches(box.fields(), box.ReadOnly)
}

func Chances(items []GiftItem) []float64 {
	total := 0.0
	for _, i := range items {
		total += float64(max(i.Weight, 0))
	}
	out := make([]float64, len(items))
	for i := range items {
		if total > 0 {
			out[i] = float64(max(items[i].Weight, 0)) / total
		}
	}
	return out
}

const (
	ShopColumns = 7

	ShopEmptySlot = int32(-1)

	shopTabSeparator = int32(-2)
)

type ShopTab struct {
	Name  string
	Items []int32
}

type ShopData struct {
	NPC       int32
	Type      string
	Message   string
	Tabs      []ShopTab
	OneADay   [][]int32
	OneADayAt []int32

	ReadOnly []string
}

func (s *ShopData) fields() []field {
	var names []string
	return []field{
		row("[NPC]", &s.NPC),
		row("[type]", &s.Type),
		row("[message]", &s.Message),
		custom("[tab name]", true, func(v []Value) {
			for i, name := range parseRows(v, one[string]) {
				for len(s.Tabs) <= i {
					s.Tabs = append(s.Tabs, ShopTab{})
				}
				s.Tabs[i].Name = name
			}
		}, func() []Value {
			names = names[:0]
			for _, tab := range s.Tabs {
				names = append(names, tab.Name)
			}
			for len(names) > 0 && names[len(names)-1] == "" {
				names = names[:len(names)-1]
			}
			return formatRows(names, one[string])
		}),
		custom("[sell item]", true, func(v []Value) {
			codes := parseRows(v, one[int32])
			for i := range s.Tabs {
				s.Tabs[i].Items = nil
			}
			tab := 0
			for start, i := 0, 0; i <= len(codes); i++ {
				if i < len(codes) && codes[i] != shopTabSeparator {
					continue
				}
				if len(s.Tabs) <= tab {
					s.Tabs = append(s.Tabs, ShopTab{})
				}
				s.Tabs[tab].Items = slices.Clone(codes[start:i])
				tab, start = tab+1, i+1
			}
		}, func() []Value {
			out := []Value{}
			for i, tab := range s.Tabs {
				if i > 0 {
					out = append(out, IntValue(shopTabSeparator))
				}
				out = append(out, intValues(tab.Items...)...)
			}
			return out
		}),
		customs("[one a day item]", &s.OneADay, func(v []Value) []int32 { return parseRows(v, one[int32]) },
			func(codes []int32) []Value { return intValues(codes...) }),
		list("[one a day start time]", false, &s.OneADayAt),
	}
}

func ParseShop(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (ShopData, error) {
	var s ShopData
	var err error
	s.ReadOnly, err = parseFields(raw, st, sv, s.fields())
	return s, err
}

func BuildShopPatch(shop ShopData) []SectionPatch { return buildPatches(shop.fields(), shop.ReadOnly) }

func (t *ShopTab) AddItem(code int32) {
	last := len(t.Items)
	for last > 0 && t.Items[last-1] == ShopEmptySlot {
		last--
	}
	items := append(slices.Clone(t.Items[:last]), code)
	if last+1 < len(t.Items) {
		items = append(items, t.Items[last+1:]...)
	}
	for len(items)%ShopColumns != 0 {
		items = append(items, ShopEmptySlot)
	}
	t.Items = items
}

func (t *ShopTab) RemoveItem(code int32) bool {
	removed := false
	t.Items = slices.Clone(t.Items)
	for i, c := range t.Items {
		if c == code {
			t.Items[i], removed = ShopEmptySlot, true
		}
	}
	return removed
}

func (t *ShopTab) SwapSlots(a, b int) {
	if a < 0 || b < 0 || a >= len(t.Items) || b >= len(t.Items) {
		return
	}
	t.Items = slices.Clone(t.Items)
	t.Items[a], t.Items[b] = t.Items[b], t.Items[a]
}

type CodeCount struct {
	Code  int32
	Count int32
}

func codeCount(c *CodeCount) []any { return []any{&c.Code, &c.Count} }

type ItemPriceData struct {
	Price        int32
	Value        int32
	NeedMaterial []CodeCount

	ReadOnly []string
}

func (p *ItemPriceData) fields() []field {
	return []field{
		row("[price]", &p.Price),
		row("[value]", &p.Value),
		table("[need material]", false, &p.NeedMaterial, codeCount),
	}
}

func ParseItemPrice(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (ItemPriceData, error) {
	var p ItemPriceData
	var err error
	p.ReadOnly, err = parseFields(raw, st, sv, p.fields())
	return p, err
}

func BuildItemPricePatch(price ItemPriceData) []SectionPatch {
	return buildPatches(price.fields(), price.ReadOnly)
}

type CeraGoods struct {
	GoodsID       int32
	ItemCode      int32
	Category      int32
	Count         int32
	AltCost       int32
	Mileage       int32
	Price         int32
	OriginalPrice int32
	Option        int32
	Period        int32
	Name          string
	Extra         [4]int32
}

const (
	CeraLayoutGoods           = "goods"
	CeraLayoutGoodsDiscounted = "goods+discount"
	CeraLayoutPackage         = "package"
	CeraLayoutMileage         = "mileage"
	CeraLayoutAvatar          = "avatar"
	CeraLayoutAvatarOld       = "avatar-old"
	CeraLayoutAvatarBound     = "avatar-untraded"
)

func ceraColumns(layout string) func(*CeraGoods) []any {
	switch layout {
	case CeraLayoutGoods:
		return func(g *CeraGoods) []any {
			return []any{&g.GoodsID, &g.ItemCode, &g.Count, &g.AltCost, &g.Mileage, &g.Price, &g.Name, &g.Extra[0], &g.Extra[1]}
		}
	case CeraLayoutGoodsDiscounted:
		return func(g *CeraGoods) []any {
			return []any{&g.GoodsID, &g.ItemCode, &g.Count, &g.AltCost, &g.Mileage, &g.Price, &g.Name, &g.Extra[0], &g.Extra[1], &g.OriginalPrice}
		}
	case CeraLayoutPackage:
		return func(g *CeraGoods) []any {
			return []any{&g.GoodsID, &g.ItemCode, &g.AltCost, &g.Mileage, &g.Price, &g.Name, &g.Extra[0], &g.Extra[1], &g.Extra[2], &g.Extra[3]}
		}
	case CeraLayoutMileage:
		return func(g *CeraGoods) []any {
			return []any{&g.GoodsID, &g.Category, &g.ItemCode, &g.Count, &g.Mileage, &g.Name, &g.Extra[0]}
		}
	case CeraLayoutAvatar:
		return func(g *CeraGoods) []any {
			return []any{&g.GoodsID, &g.ItemCode, &g.Option, &g.Period, &g.Extra[0], &g.Extra[1]}
		}
	case CeraLayoutAvatarOld:
		return func(g *CeraGoods) []any {
			return []any{&g.GoodsID, &g.ItemCode, &g.Option, &g.Period, &g.Extra[0], &g.Extra[1], &g.Extra[2]}
		}
	case CeraLayoutAvatarBound:
		return func(g *CeraGoods) []any {
			return []any{&g.GoodsID, &g.ItemCode, &g.Option, &g.Period, &g.Extra[0], &g.Extra[1], &g.Extra[2], &g.Extra[3]}
		}
	}
	return nil
}

type CeraSection struct {
	Section    string
	Occurrence int
	Layout     string
	Goods      []CeraGoods
}

type CeraShopData struct {
	Sections []CeraSection

	GiftDisallowed      []int32
	GiftOnly            []int32
	NotStackableBuy     []int32
	CartDisallowed      []int32
	CeraPointDisallowed []int32
	Immediate           []int32
	MaxGiftCount        int32

	ReadOnly []string
}

func isCeraSection(name string) bool {
	switch strings.ToLower(name) {
	case "[coin]", "[item]", "[premium]", "[creature]", "[package]", "[mileage item]", "[avatar]", "[dont trade avatar]",
		"[avatar coin]", "[cho service]", "[cargo upgrade kit]", "[creature coupon]", "[avagacha coupon]", "[consumable]", "[equipment]":
		return true
	}
	return false
}

func ceraLayoutOf(section string, values []Value) string {
	candidates := []string{CeraLayoutGoodsDiscounted, CeraLayoutGoods, CeraLayoutPackage, CeraLayoutMileage}
	if strings.Contains(strings.ToLower(section), "avatar]") {
		candidates = append(candidates, CeraLayoutAvatar, CeraLayoutAvatarOld, CeraLayoutAvatarBound)
	}
	best, bestScore := "", -1.0
	for _, layout := range candidates {
		columns := ceraColumns(layout)
		if len(parseRows(values, columns)) == 0 {
			continue
		}
		width, same := len(columns(&CeraGoods{})), 0
		for i := width; i < len(values); i++ {
			if values[i].equal(values[i-width]) {
				same++
			}
		}
		if score := float64(same) / float64(max(len(values)-width, 1)); score > bestScore {
			best, bestScore = layout, score
		}
	}
	return best
}

func (c *CeraShopData) fields() []field {
	var out []field
	for i := range c.Sections {
		s := &c.Sections[i]
		columns := ceraColumns(s.Layout)
		if columns == nil {
			continue
		}
		f := table(s.Section, true, &s.Goods, columns)
		f.Occurrence = s.Occurrence
		out = append(out, f)
	}
	return append(out,
		list("[gift disallowance]", true, &c.GiftDisallowed),
		list("[gift only]", true, &c.GiftOnly),
		list("[not stackable buy]", true, &c.NotStackableBuy),
		list("[cart disallowance]", true, &c.CartDisallowed),
		list("[cerapoint disallowance]", true, &c.CeraPointDisallowed),
		list("[immediately adaptive product]", true, &c.Immediate),
		row("[max gift count]", &c.MaxGiftCount),
	)
}

func ParseCeraShop(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (CeraShopData, error) {
	var c CeraShopData
	d, err := newScriptDoc(raw, st, sv)
	if err != nil {
		return c, err
	}
	seen := map[string]int{}
	goodsLayout := CeraLayoutGoods
	var unknown []string
	for i, n := range d.nodes {
		if n.parent != -1 || !n.closed || !isCeraSection(n.name) {
			continue
		}
		seen[n.name]++
		values := d.values(i)
		s := CeraSection{Section: d.text(d.tokens[n.tag]), Occurrence: seen[n.name], Layout: ceraLayoutOf(n.name, values)}
		if s.Layout == CeraLayoutGoodsDiscounted {
			goodsLayout = s.Layout
		}
		if s.Layout == "" && len(values) > 0 {
			unknown = append(unknown, SectionPatch{Section: s.Section, Occurrence: s.Occurrence}.Key())
		}
		c.Sections = append(c.Sections, s)
	}
	for i := range c.Sections {
		s := &c.Sections[i]
		if s.Layout != "" || slices.Contains(unknown, SectionPatch{Section: s.Section, Occurrence: s.Occurrence}.Key()) {
			continue
		}
		switch strings.ToLower(s.Section) {
		case "[package]":
			s.Layout = CeraLayoutPackage
		case "[mileage item]":
			s.Layout = CeraLayoutMileage
		case "[avatar]":
			s.Layout = CeraLayoutAvatar
		case "[dont trade avatar]":
			s.Layout = CeraLayoutAvatarBound
		default:
			s.Layout = goodsLayout
		}
	}
	fields := c.fields()
	d.load(fields)
	c.ReadOnly = append(unknown, d.readOnlyFields(fields)...)
	return c, nil
}

func BuildCeraShopPatch(shop CeraShopData) []SectionPatch {
	return buildPatches(shop.fields(), shop.ReadOnly)
}

func (c *CeraShopData) Section(tag string) *CeraSection {
	for i := len(c.Sections) - 1; i >= 0; i-- {
		if strings.EqualFold(c.Sections[i].Section, tag) {
			return &c.Sections[i]
		}
	}
	return nil
}

func (c *CeraShopData) NextGoodsID() int32 {
	highest := int32(0)
	for _, s := range c.Sections {
		for _, g := range s.Goods {
			highest = max(highest, g.GoodsID)
		}
	}
	return highest + 1
}

const DropRateMax = 1000000

type DropItem struct {
	Code   int32
	Weight int32
}

func dropItem(i *DropItem) []any { return []any{&i.Code, &i.Weight} }

const (
	DropFromMonster = int32(0)
	DropFromAPC     = int32(1)
)

const (
	DropSingleItem = int32(0)
	DropOwnList    = int32(1)
	DropSharedList = int32(2)
)

type IndependentDrop struct {
	TargetType int32
	Target     int32
	Item       int32

	Rates [5]float64

	Counts             [5]int32
	MinLevel, MaxLevel int32
	Param              int32
	ListKind           int32
	List               []DropItem
	ListID             int32
}

func independentColumns(e *IndependentDrop) []any {
	out := []any{&e.TargetType, &e.Target, &e.Item}
	for i := range e.Rates {
		out = append(out, &e.Rates[i])
	}
	for i := range e.Counts {
		out = append(out, &e.Counts[i])
	}
	return append(out, &e.MinLevel, &e.MaxLevel, &e.Param, &e.ListKind)
}

const independentWidth = 17

type DungeonDropRate struct {
	Item  int32
	Param int32
	Rate  int32
}

type IndependentDropData struct {
	Entries []IndependentDrop
	Balance []DungeonDropRate

	ReadOnly []string
}

func (d *IndependentDropData) fields() []field {
	return []field{
		custom("[independent drop]", true, func(v []Value) {
			r := valueReader{values: v}
			for r.more() {
				if len(v)-r.pos < independentWidth {
					d.Entries = nil
					return
				}
				rows := parseRows(v[r.pos:r.pos+independentWidth], independentColumns)
				if rows == nil {
					d.Entries = nil
					return
				}
				e := rows[0]
				r.pos += independentWidth
				if r.tag("[list]") {
					start := r.pos
					nums := r.nums()
					if e.ListKind == DropSharedList && len(nums) == 1 {
						e.ListID = nums[0]
					} else {
						e.List = parseRows(v[start:r.pos], dropItem)
					}
					r.tag("[/list]")
				}
				d.Entries = append(d.Entries, e)
			}
		}, func() []Value {
			out := []Value{}
			for i := range d.Entries {
				e := &d.Entries[i]
				out = append(out, formatRows(d.Entries[i:i+1], independentColumns)...)
				switch e.ListKind {
				case DropOwnList:
					out = append(out, TagValue("[list]"))
					out = append(out, formatRows(e.List, dropItem)...)
					out = append(out, TagValue("[/list]"))
				case DropSharedList:
					out = append(out, TagValue("[list]"), IntValue(e.ListID), TagValue("[/list]"))
				}
			}
			return out
		}),
		table("[dungeon drop rate balance]", true, &d.Balance, func(b *DungeonDropRate) []any { return []any{&b.Item, &b.Param, &b.Rate} }),
	}
}

func ParseIndependentDrop(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (IndependentDropData, error) {
	var d IndependentDropData
	var err error
	d.ReadOnly, err = parseFields(raw, st, sv, d.fields())
	return d, err
}

func BuildIndependentDropPatch(drops IndependentDropData) []SectionPatch {
	return buildPatches(drops.fields(), drops.ReadOnly)
}

func NewIndependentDrop(monster, item int32, rate float64) IndependentDrop {
	e := IndependentDrop{Target: monster, Item: item, Param: -1}
	for i := range e.Rates {
		e.Rates[i], e.Counts[i] = min(max(rate, 0), DropRateMax), 1
	}
	return e
}

type DropFilter struct {
	Target     int32
	Item       int32
	Level      int32
	SharedList int32
	Offset     int
	Limit      int
}

func page(count int, f DropFilter, match func(i int) bool) (indexes []int, total int) {
	for i := range count {
		if !match(i) {
			continue
		}
		if total >= f.Offset && (f.Limit <= 0 || len(indexes) < f.Limit) {
			indexes = append(indexes, i)
		}
		total++
	}
	return indexes, total
}

func hasDrop(items []DropItem, code int32) bool {
	return slices.ContainsFunc(items, func(i DropItem) bool { return i.Code == code })
}

func (d *IndependentDropData) Page(f DropFilter) (indexes []int, total int) {
	return page(len(d.Entries), f, func(i int) bool {
		e := &d.Entries[i]
		return (f.Target == 0 || e.Target == f.Target) &&
			(f.Item == 0 || e.Item == f.Item || hasDrop(e.List, f.Item)) &&
			(f.Level == 0 || e.MinLevel == 0 && e.MaxLevel == 0 || f.Level >= e.MinLevel && f.Level <= e.MaxLevel) &&
			(f.SharedList == 0 || e.ListKind == DropSharedList && e.ListID == f.SharedList)
	})
}

func (d *IndependentDropData) RemoveEntry(index int) { d.Entries = removeAt(d.Entries, index) }

type DropListData struct {
	Items []DropItem

	ReadOnly []string
}

func (d *DropListData) fields() []field { return []field{table("[list]", true, &d.Items, dropItem)} }

func ParseDropList(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (DropListData, error) {
	var d DropListData
	var err error
	d.ReadOnly, err = parseFields(raw, st, sv, d.fields())
	return d, err
}

func BuildDropListPatch(list DropListData) []SectionPatch {
	return buildPatches(list.fields(), list.ReadOnly)
}

type WorldDropTier struct {
	Level int32
	Param int32
	Items []DropItem
}

type WorldDropData struct {
	Tiers []WorldDropTier

	ReadOnly []string
}

func (d *WorldDropData) fields() []field {
	return []field{custom("[world drop]", true, func(v []Value) {
		nums := parseRows(v, one[int32])
		for len(nums) > 0 {

			end := 2
			for end < len(nums) && nums[end] != -1 {
				end += 2
			}
			if end >= len(nums) {
				d.Tiers = nil
				return
			}
			d.Tiers = append(d.Tiers, WorldDropTier{Level: nums[0], Param: nums[1], Items: parseRows(intValues(nums[2:end]...), dropItem)})
			nums = nums[end+1:]
		}
	}, func() []Value {
		out := []Value{}
		for _, t := range d.Tiers {
			out = append(out, IntValue(t.Level), IntValue(t.Param))
			out = append(out, formatRows(t.Items, dropItem)...)
			out = append(out, IntValue(-1))
		}
		return out
	})}
}

func ParseWorldDrop(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (WorldDropData, error) {
	var d WorldDropData
	var err error
	d.ReadOnly, err = parseFields(raw, st, sv, d.fields())
	return d, err
}

func BuildWorldDropPatch(drops WorldDropData) []SectionPatch {
	return buildPatches(drops.fields(), drops.ReadOnly)
}

type WorldDropRow struct {
	Tier, Index int
	Level       int32
	DropItem
	Chance float64
}

func (d *WorldDropData) Page(f DropFilter) (rows []WorldDropRow, total int) {
	for t := range d.Tiers {
		tier := &d.Tiers[t]
		if f.Level != 0 && tier.Level != f.Level {
			continue
		}
		weights := 0.0
		for _, item := range tier.Items {
			weights += float64(max(item.Weight, 0))
		}
		for i, item := range tier.Items {
			if f.Item != 0 && item.Code != f.Item {
				continue
			}
			if total >= f.Offset && (f.Limit <= 0 || len(rows) < f.Limit) {
				r := WorldDropRow{Tier: t, Index: i, Level: tier.Level, DropItem: item}
				if weights > 0 {
					r.Chance = float64(max(item.Weight, 0)) / weights
				}
				rows = append(rows, r)
			}
			total++
		}
	}
	return rows, total
}

func (d *WorldDropData) SetWeight(code, weight, minLevel, maxLevel int32) int {
	changed := 0
	d.eachTier(minLevel, maxLevel, func(t *WorldDropTier) {
		if hasDrop(t.Items, code) {
			t.Items = slices.Clone(t.Items)
			for i := range t.Items {
				if t.Items[i].Code == code {
					t.Items[i].Weight = weight
				}
			}
			changed++
		}
	})
	return changed
}

func (d *WorldDropData) AddItem(code, weight, minLevel, maxLevel int32) int {
	d.eachTier(minLevel, maxLevel, func(t *WorldDropTier) {
		if !hasDrop(t.Items, code) {
			t.Items = append(slices.Clone(t.Items), DropItem{Code: code})
		}
	})
	return d.SetWeight(code, weight, minLevel, maxLevel)
}

func (d *WorldDropData) RemoveItem(code, minLevel, maxLevel int32) int {
	changed := 0
	d.eachTier(minLevel, maxLevel, func(t *WorldDropTier) {
		if hasDrop(t.Items, code) {
			t.Items = slices.DeleteFunc(slices.Clone(t.Items), func(i DropItem) bool { return i.Code == code })
			changed++
		}
	})
	return changed
}

func (d *WorldDropData) eachTier(minLevel, maxLevel int32, fn func(*WorldDropTier)) {
	for i := range d.Tiers {
		if t := &d.Tiers[i]; minLevel == 0 && maxLevel == 0 || t.Level >= minLevel && t.Level <= maxLevel {
			fn(t)
		}
	}
}

type MonsterDropData struct {
	Items         []DropItem
	Champion      []DropItem
	SuperChampion []DropItem
	DeathTower    []DropItem

	ReadOnly []string
}

func (d *MonsterDropData) fields() []field {
	return []field{
		table("[item]", true, &d.Items, dropItem),
		table("[common champion drop item]", true, &d.Champion, dropItem),
		table("[super champion drop item]", true, &d.SuperChampion, dropItem),
		table("[death tower item]", true, &d.DeathTower, dropItem),
	}
}

func ParseMonsterDrop(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (MonsterDropData, error) {
	var d MonsterDropData
	var err error
	d.ReadOnly, err = parseFields(raw, st, sv, d.fields())
	return d, err
}

func BuildMonsterDropPatch(drops MonsterDropData) []SectionPatch {
	return buildPatches(drops.fields(), drops.ReadOnly)
}

type HellDifficulty struct {
	Grade          string
	EquipmentCount int32
	ItemCount      int32
	QualityBoost   int32
	QualityBoost2  int32
	Param          int32
}

type HellMember struct {
	Code  int32
	IsAPC bool
}

type HellGroup struct {
	Index   int32
	Grade   string
	Members []HellMember
}

type HellPartyData struct {
	MaxBaseValue, MinBaseValue int32
	BaseValue, BaseRisingValue int32
	SubBaseRates               []int32
	LevelDifferenceRates       []int32
	DifficultyRates            []int32
	PartyRates                 []int32
	AncientDungeonAddRate      int32
	GuideLineValue             int32

	Difficulties []HellDifficulty
	Groups       []HellGroup

	difficultyCount int32

	ReadOnly []string
}

func (h *HellPartyData) fields() []field {
	difficulty := func(d *HellDifficulty) []any {
		return []any{&d.Grade, &d.EquipmentCount, &d.ItemCount, &d.QualityBoost, &d.QualityBoost2, &d.Param}
	}
	member := func(m *HellMember) []any { return []any{&m.Code, &m.IsAPC} }
	return append(within(SectionRef{Section: "[hellparty basic values]"},
		row("[max base value]", &h.MaxBaseValue),
		row("[min base value]", &h.MinBaseValue),
		row("[base value]", &h.BaseValue),
		row("[base rising value]", &h.BaseRisingValue),
		list("[sub base rates]", false, &h.SubBaseRates),
		list("[level difference rates]", false, &h.LevelDifferenceRates),
		list("[difficulty rates]", false, &h.DifficultyRates),
		list("[party rates]", false, &h.PartyRates),
		row("[ancient dungeon add rate]", &h.AncientDungeonAddRate),
		row("[guide line value]", &h.GuideLineValue),
	),
		custom("[difficulty]", true, func(v []Value) {
			r := valueReader{values: v}
			h.difficultyCount = r.num()
			h.Difficulties = parseRows(v[r.pos:], difficulty)
			h.difficultyCount -= int32(len(h.Difficulties))
		}, func() []Value {
			if h.difficultyCount == 0 && len(h.Difficulties) == 0 {
				return []Value{}
			}
			return append(intValues(h.difficultyCount+int32(len(h.Difficulties))), formatRows(h.Difficulties, difficulty)...)
		}),
		custom("[hellparty monster group]", true, func(v []Value) {
			r := valueReader{values: v}
			for r.tag("[group index]") {
				g := HellGroup{Index: r.num()}
				if !r.tag("[group]") {
					break
				}
				g.Grade = r.str()
				start := r.pos
				r.nums()
				g.Members = parseRows(v[start:r.pos], member)
				if !r.tag("[/group]") {
					break
				}
				h.Groups = append(h.Groups, g)
			}
		}, func() []Value {
			out := []Value{}
			for _, g := range h.Groups {
				out = append(out, TagValue("[group index]"), IntValue(g.Index), TagValue("[group]"), StringValue(g.Grade))
				out = append(out, formatRows(g.Members, member)...)
				out = append(out, TagValue("[/group]"))
			}
			return out
		}),
	)
}

func ParseHellParty(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (HellPartyData, error) {
	var h HellPartyData
	var err error
	h.ReadOnly, err = parseFields(raw, st, sv, h.fields())
	return h, err
}

func BuildHellPartyPatch(hell HellPartyData) []SectionPatch {
	return buildPatches(hell.fields(), hell.ReadOnly)
}

type QuestReward struct {
	Code   int32
	Count  int32
	ForJob bool
	Job    int32
	Grow   int32
}

type QuestData struct {
	Name             string
	Grade            string
	Difficulty       string
	GoldMultiple     int32
	NPC              int32
	CompleteNPC      int32
	MinLevel         int32
	MaxLevel         int32
	Jobs             []string
	GrowTypes        []int32
	Type             string
	SubType          int32
	IntData          []Value
	StringData       []Value
	Prerequisites    [][]int32
	Related          []int32
	QuestPoint       int32
	DependItems      []CodeCount
	DependMessage    string
	ConditionMessage string
	SolveMessage     string
	CompleteMessage  string

	RewardType      string
	Rewards         []QuestReward
	SelectRewards   []QuestReward
	RewardValues    []Value
	RewardsAreItems bool

	RewardExp, RewardGold, RewardSP int32

	splitLevels bool

	ReadOnly []string
}

const QuestRewardItem = "[item]"

const questRewardJobTag = "[job]"

func loadRewards(values []Value) []QuestReward {
	var out []QuestReward
	r := valueReader{values: values}
	for r.more() {
		item := QuestReward{Code: r.num()}
		if r.peek().isStr() {
			if r.str() != questRewardJobTag {
				return nil
			}
			item.ForJob, item.Job, item.Grow = true, r.num(), r.num()
		}
		if !r.peek().isNum() {
			return nil
		}
		item.Count = r.num()
		out = append(out, item)
	}
	return out
}

func storeRewards(rewards []QuestReward) []Value {
	out := []Value{}
	for _, item := range rewards {
		out = append(out, IntValue(item.Code))
		if item.ForJob {
			out = append(out, StringValue(questRewardJobTag), IntValue(item.Job), IntValue(item.Grow))
		}
		out = append(out, IntValue(item.Count))
	}
	return out
}

func (q *QuestData) fields() []field {
	levels := []field{row("[level]", &q.MinLevel, &q.MaxLevel)}
	if q.splitLevels {
		levels = []field{row("[min level]", &q.MinLevel), row("[max level]", &q.MaxLevel)}
	}
	return append(levels,
		row("[name]", &q.Name),
		row("[grade]", &q.Grade),
		row("[difficulty]", &q.Difficulty),
		row("[gold multiple]", &q.GoldMultiple),
		row("[npc index]", &q.NPC),
		row("[complete npc index]", &q.CompleteNPC),
		list("[job]", false, &q.Jobs),
		list("[grow type]", false, &q.GrowTypes),
		row("[type]", &q.Type),
		row("[sub type]", &q.SubType),
		raws("[int data]", true, &q.IntData),
		raws("[string data]", true, &q.StringData),
		customs("[pre required quest]", &q.Prerequisites, func(v []Value) []int32 { return parseRows(v, one[int32]) },
			func(ids []int32) []Value { return intValues(ids...) }),
		list("[relation quest]", false, &q.Related),
		row("[quest point]", &q.QuestPoint),
		table("[depend give item]", true, &q.DependItems, codeCount),
		row("[depend message]", &q.DependMessage),
		row("[condition message]", &q.ConditionMessage),
		row("[solve message]", &q.SolveMessage),
		row("[complete message]", &q.CompleteMessage),
		row("[reward type]", &q.RewardType),
		custom("[reward int data]", true, func(v []Value) {
			if q.RewardsAreItems {
				q.Rewards = loadRewards(v)
				return
			}
			q.RewardValues = v
		}, func() []Value {
			if q.RewardsAreItems {
				return storeRewards(q.Rewards)
			}
			return append([]Value{}, q.RewardValues...)
		}),
		custom("[reward selection int data]", true, func(v []Value) { q.SelectRewards = loadRewards(v) },
			func() []Value { return storeRewards(q.SelectRewards) }),
		row("[reward exp]", &q.RewardExp),
		row("[reward gold]", &q.RewardGold),
		row("[reward sp]", &q.RewardSP),
	)
}

func ParseQuest(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (QuestData, error) {
	var q QuestData
	d, err := newScriptDoc(raw, st, sv)
	if err != nil {
		return q, err
	}
	d.load([]field{row("[reward type]", &q.RewardType)})
	root := d.root()
	q.splitLevels = len(d.find(root, "[level]")) == 0 && len(d.find(root, "[min level]"))+len(d.find(root, "[max level]")) > 0
	q.RewardsAreItems = q.RewardType == QuestRewardItem || q.RewardType == ""
	fields := q.fields()
	d.load(fields)
	q.ReadOnly = d.readOnlyFields(fields)
	return q, nil
}

func BuildQuestPatch(quest QuestData) []SectionPatch {
	return buildPatches(quest.fields(), quest.ReadOnly)
}

type MapPoint struct{ X, Y int32 }

func mapPoint(p *MapPoint) []any { return []any{&p.X, &p.Y} }

type RoomExits uint8

const (
	ExitRight RoomExits = 1 << iota
	ExitUp
	ExitLeft
	ExitDown
)

func (e RoomExits) RoomCode() string { return strings.Repeat(string(rune('A'+e&15)), 2) }

func ParseRoomCode(code string) (RoomExits, bool) {
	if len(code) != 2 || code[0] != code[1] || code[0] < 'A' || code[0] > 'P' {
		return 0, false
	}
	return RoomExits(code[0] - 'A'), true
}

type RoomMaps struct {
	X, Y int32
	Maps []int32
}

type DungeonMaze struct {
	QuestConnection [3]int32
	Width, Height   int32
	Greed           string
	Rooms           []RoomMaps
	BossRooms       []RoomMaps
	Start           []MapPoint
	Boss            []MapPoint
}

type DungeonCell struct {
	Row, Col int
	RoomCode string
	Exits    RoomExits
	Empty    bool
	IsStart  bool
	IsBoss   bool
	Maps     []int32
	BossMaps []int32
}

func (m *DungeonMaze) codes() []string {
	var out []string
	for _, line := range strings.Split(m.Greed, "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		for i := 0; i < len(line); i += 2 {
			out = append(out, line[i:min(i+2, len(line))])
		}
		for int32(len(out))%max(m.Width, 1) != 0 {
			out = append(out, "AA")
		}
	}
	return out
}

func containsPoint(points []MapPoint, x, y int32) bool {
	return slices.Contains(points, MapPoint{x, y})
}

func (m *DungeonMaze) Cells() [][]DungeonCell {
	const limit = 64
	codes := m.codes()
	width, height := int(min(max(m.Width, 0), limit)), int(min(max(m.Height, 0), limit))
	out := make([][]DungeonCell, height)
	for y := range out {
		out[y] = make([]DungeonCell, width)
		for x := range out[y] {
			c := &out[y][x]
			*c = DungeonCell{Row: y, Col: x, RoomCode: "AA"}
			if i := y*int(m.Width) + x; i < len(codes) {
				c.RoomCode = codes[i]
			}
			c.Exits, _ = ParseRoomCode(c.RoomCode)
			c.IsStart = containsPoint(m.Start, int32(x), int32(y))
			c.IsBoss = containsPoint(m.Boss, int32(x), int32(y))
			for _, r := range m.Rooms {
				if r.X == int32(x) && r.Y == int32(y) {
					c.Maps = append(c.Maps, r.Maps...)
				}
			}
			for _, r := range m.BossRooms {
				if r.X == int32(x) && r.Y == int32(y) {
					c.BossMaps = append(c.BossMaps, r.Maps...)
				}
			}
			c.Empty = c.Exits == 0 && !c.IsStart && !c.IsBoss && len(c.Maps) == 0
		}
	}
	return out
}

func (m *DungeonMaze) SetRoom(col, row int, exits RoomExits, link bool) error {
	width, height := int(m.Width), int(m.Height)
	if col < 0 || row < 0 || col >= width || row >= height {
		return fmt.Errorf("room %d,%d is outside of the %dx%d grid", col, row, width, height)
	}
	codes := m.codes()
	for len(codes) < width*height {
		codes = append(codes, "AA")
	}
	codes = codes[:width*height]
	exits &= 15
	if link {
		for _, d := range []struct {
			dx, dy    int
			own, back RoomExits
		}{{1, 0, ExitRight, ExitLeft}, {0, -1, ExitUp, ExitDown}, {-1, 0, ExitLeft, ExitRight}, {0, 1, ExitDown, ExitUp}} {
			x, y := col+d.dx, row+d.dy
			if x < 0 || y < 0 || x >= width || y >= height {
				exits &^= d.own
				continue
			}
			other, _ := ParseRoomCode(codes[y*width+x])
			other &^= d.back
			if exits&d.own != 0 {
				other |= d.back
			}
			codes[y*width+x] = other.RoomCode()
		}
	}
	codes[row*width+col] = exits.RoomCode()
	m.setCodes(codes)
	return nil
}

func (m *DungeonMaze) Resize(width, height int) error {
	if width < 1 || height < 1 || width > 64 || height > 64 {
		return fmt.Errorf("invalid grid size %dx%d", width, height)
	}
	old, oldWidth := m.codes(), int(m.Width)
	codes := make([]string, width*height)
	for i := range codes {
		x, y := i%width, i/width
		codes[i] = "AA"
		if j := y*oldWidth + x; x < oldWidth && j < len(old) {
			codes[i] = old[j]
		}
	}
	m.Width, m.Height = int32(width), int32(height)
	m.setCodes(codes)
	outside := func(x, y int32) bool { return x >= m.Width || y >= m.Height }
	m.Rooms = slices.DeleteFunc(slices.Clone(m.Rooms), func(r RoomMaps) bool { return outside(r.X, r.Y) })
	m.BossRooms = slices.DeleteFunc(slices.Clone(m.BossRooms), func(r RoomMaps) bool { return outside(r.X, r.Y) })
	m.Start = slices.DeleteFunc(slices.Clone(m.Start), func(p MapPoint) bool { return outside(p.X, p.Y) })
	m.Boss = slices.DeleteFunc(slices.Clone(m.Boss), func(p MapPoint) bool { return outside(p.X, p.Y) })
	return nil
}

func (m *DungeonMaze) setCodes(codes []string) {
	var rows []string
	for i := 0; i < len(codes); i += int(m.Width) {
		rows = append(rows, strings.Join(codes[i:i+int(m.Width)], ""))
	}
	m.Greed = strings.Join(rows, "\r\n ")
}

type DungeonData struct {
	Name             string
	Explain          string
	EnteringTitle    string
	RequiredLevel    int32
	BasisLevel       int32
	RecommendedLevel [2]int32
	ExpBonus         float64
	Champions        []int32
	CoinLimit        int32
	Fatigue          int32
	NoFatigue        bool
	RequiredItem     []int32
	SealDoorMap      int32
	SealDoorPos      MapPoint
	Mazes            []DungeonMaze

	ReadOnly []string
}

const mazeTag = "[maze info]"

func loadRoomMaps(v []Value) RoomMaps {
	nums := parseRows(v, one[int32])
	if len(nums) < 2 {
		return RoomMaps{}
	}
	return RoomMaps{nums[0], nums[1], nums[2:]}
}

func storeRoomMaps(r RoomMaps) []Value { return intValues(append([]int32{r.X, r.Y}, r.Maps...)...) }

func (d *DungeonData) fields() []field {
	out := []field{
		row("[name]", &d.Name),
		row("[explain]", &d.Explain),
		row("[entering title]", &d.EnteringTitle),
		row("[minimum required level]", &d.RequiredLevel),
		row("[basis level]", &d.BasisLevel),
		row("[recommended level]", &d.RecommendedLevel[0], &d.RecommendedLevel[1]),
		row("[experience increasing point]", &d.ExpBonus),
		list("[champion]", false, &d.Champions),
		row("[coin limit]", &d.CoinLimit),
		row("[fatigue]", &d.Fatigue),
		flag("[no fatigue]", &d.NoFatigue),
		list("[required item]", false, &d.RequiredItem),
		row("[seal door map index]", &d.SealDoorMap),
		row("[seal door pos]", &d.SealDoorPos.X, &d.SealDoorPos.Y),
	}
	for i := range d.Mazes {
		m := &d.Mazes[i]
		out = append(out, field{
			SectionPatch: SectionPatch{Section: mazeTag, Occurrence: i + 1, Marker: true, Partial: true, Force: true},
			load:         func([][]Value) {},
			store:        func() [][]Value { return [][]Value{{}} },
		})
		out = append(out, within(SectionRef{mazeTag, i + 1},
			row("[quest connection]", &m.QuestConnection[0], &m.QuestConnection[1], &m.QuestConnection[2]),
			row("[size]", &m.Width, &m.Height),
			row("[greed]", &m.Greed),
			customs("[map specification]", &m.Rooms, loadRoomMaps, storeRoomMaps),
			customs("[boss map specification]", &m.BossRooms, loadRoomMaps, storeRoomMaps),
			table("[start map]", true, &m.Start, mapPoint),
			table("[boss map]", true, &m.Boss, mapPoint),
		)...)
	}
	return out
}

func ParseDungeon(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (DungeonData, error) {
	var data DungeonData
	d, err := newScriptDoc(raw, st, sv)
	if err != nil {
		return data, err
	}
	data.Mazes = make([]DungeonMaze, len(d.find(d.root(), mazeTag)))
	fields := data.fields()
	d.load(fields)
	data.ReadOnly = d.readOnlyFields(fields)
	return data, nil
}

func BuildDungeonPatch(dungeon DungeonData) []SectionPatch {
	return buildPatches(dungeon.fields(), dungeon.ReadOnly)
}

func RemoveMazePatch(maze int) SectionPatch {
	return SectionPatch{Section: mazeTag, Occurrence: maze + 1, Marker: true, Delete: true}
}

const (
	TownAreaNormal      = "[normal]"
	TownAreaGate        = "[gate]"
	TownAreaDungeonGate = "[dungeon gate]"
)

type TownArea struct {
	Index        int32
	Map          string
	HasMinimap   bool
	MinimapRect  [4]int32
	PrivateStore []int32
	Type         string
	Args         []int32
}

const (
	minimapRectTag  = "[minimap rect]"
	privateStoreTag = "[use private store]"
)

func (a *TownArea) Gate() (MapPoint, bool) {
	if a.Type != TownAreaGate || len(a.Args) < 2 {
		return MapPoint{}, false
	}
	return MapPoint{a.Args[0], a.Args[1]}, true
}

func (a *TownArea) SetGate(p MapPoint) { a.Type, a.Args = TownAreaGate, []int32{p.X, p.Y} }

func loadTownArea(v []Value) TownArea {
	r := valueReader{values: v}
	a := TownArea{Index: r.num(), Map: r.str()}

	if r.peek().isStr() && r.peek().Str == minimapRectTag {
		r.pos++
		a.HasMinimap = true
		for i := range a.MinimapRect {
			a.MinimapRect[i] = r.num()
		}
		if r.str() != closing(minimapRectTag) {
			return a
		}
	}
	if r.peek().isStr() && r.peek().Str == privateStoreTag {
		r.pos++
		a.PrivateStore = r.nums()
	}
	a.Type, a.Args = r.str(), r.nums()
	return a
}

func storeTownArea(a TownArea) []Value {
	out := []Value{IntValue(a.Index), StringValue(a.Map)}
	if a.HasMinimap {
		out = append(out, StringValue(minimapRectTag))
		out = append(out, intValues(a.MinimapRect[:]...)...)
		out = append(out, StringValue(closing(minimapRectTag)))
	}
	if a.PrivateStore != nil {
		out = append(append(out, StringValue(privateStoreTag)), intValues(a.PrivateStore...)...)
	}
	if a.Type != "" {
		out = append(out, StringValue(a.Type))
	}
	return append(out, intValues(a.Args...)...)
}

type TownData struct {
	Name          string
	EnteringTitle string
	CutsceneImage string
	CutsceneFrame int32
	LimitLevel    int32
	MustClear     []int32
	Areas         []TownArea

	ReadOnly []string
}

func (t *TownData) fields() []field {
	return []field{
		row("[name]", &t.Name),
		row("[entering title]", &t.EnteringTitle),
		row("[cutscene image]", &t.CutsceneImage, &t.CutsceneFrame),
		row("[limit level]", &t.LimitLevel),
		list("[dungeon what must be cleared]", false, &t.MustClear),
		customs("[area]", &t.Areas, loadTownArea, storeTownArea),
	}
}

func ParseTown(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (TownData, error) {
	var t TownData
	var err error
	t.ReadOnly, err = parseFields(raw, st, sv, t.fields())
	return t, err
}

func BuildTownPatch(town TownData) []SectionPatch { return buildPatches(town.fields(), town.ReadOnly) }

type MapNPC struct {
	Code      int32
	Direction string
	X, Y, Z   int32
}

type MapMonster struct {
	Code int32

	Relative bool
	Level    int32
	X, Y, Z  int32
	Param1   int32
	Param2   int32
	Mode     string
	Kind     string
	Extra    []Value
}

type MapObject struct{ Code, X, Y, Z int32 }

type MapAnimation struct {
	Path    string
	Layer   string
	X, Y, Z int32
}

type MapAPC struct {
	Code, X, Y, Z int32
	Team          string
	Kind          string
	Param1        int32
	Param2        int32
}

type MapMonsterAI struct {
	Kind string
	Args []int32
}

type TownGate struct {
	X, Y, Width, Height int32
	Town, Area          int32
}

type MapRect struct{ X, Y, Width, Height int32 }

type MapPoint3 struct{ X, Y, Z int32 }

type MapData struct {
	Name          string
	Type          string
	Greed         string
	Dungeons      []int32
	BackgroundPos int32
	PlayerNumber  [2]int32
	DungeonStart  []int32
	PathGates     [4]MapPoint
	NPCs          []MapNPC
	Monsters      []MapMonster

	MonsterAI     []MapMonsterAI
	APCs          []MapAPC
	Objects       []MapObject
	Animations    []MapAnimation
	EventMonsters []MapPoint3
	TownGates     []TownGate
	WalkAreas     []MapRect

	SpecialObjects []Value

	ReadOnly []string
}

func loadMapMonsters(v []Value) []MapMonster {
	const numbers = 8
	var out []MapMonster
	head := func(m *MapMonster) []any {
		return []any{&m.Code, &m.Relative, &m.Level, &m.X, &m.Y, &m.Z, &m.Param1, &m.Param2}
	}
	for pos := 0; pos < len(v); {
		if pos+numbers+2 > len(v) {
			return nil
		}
		rows := parseRows(v[pos:pos+numbers], head)
		if len(rows) != 1 || !v[pos+numbers].isStr() || !v[pos+numbers+1].isStr() {
			return nil
		}
		m := rows[0]
		m.Mode, m.Kind = v[pos+numbers].Str, v[pos+numbers+1].Str
		pos += numbers + 2

		start := pos
		for pos < len(v) {
			run := 0
			for pos+run < len(v) && v[pos+run].isNum() {
				run++
			}
			if pos+run == len(v) {
				pos = len(v)
				break
			}
			if run >= numbers {
				pos += run - numbers
				break
			}
			pos += run + 1
		}
		if pos > start {
			m.Extra = v[start:pos:pos]
		}
		out = append(out, m)
	}
	return out
}

func storeMapMonsters(monsters []MapMonster) []Value {
	out := []Value{}
	for i := range monsters {
		m := &monsters[i]
		out = append(out, IntValue(m.Code), valueOf(&m.Relative), IntValue(m.Level), IntValue(m.X), IntValue(m.Y), IntValue(m.Z),
			IntValue(m.Param1), IntValue(m.Param2), StringValue(m.Mode), StringValue(m.Kind))
		out = append(out, m.Extra...)
	}
	return out
}

func (m *MapData) AddMonster(monster MapMonster) {
	if monster.Mode == "" {
		monster.Mode = "[fixed]"
	}
	if monster.Kind == "" {
		monster.Kind = "[normal]"
	}
	ai := slices.Clone(m.MonsterAI)
	if len(ai) > len(m.Monsters) {
		ai = ai[:len(m.Monsters)]
	}
	for len(ai) <= len(m.Monsters) {
		ai = append(ai, MapMonsterAI{Kind: "[normal]"})
	}
	m.Monsters, m.MonsterAI = append(slices.Clone(m.Monsters), monster), ai
}

func (m *MapData) RemoveMonster(index int) {
	if index < 0 || index >= len(m.Monsters) {
		return
	}
	m.Monsters, m.MonsterAI = removeAt(m.Monsters, index), removeAt(m.MonsterAI, index)
}

func (m *MapData) fields() []field {
	var gates []any
	for i := range m.PathGates {
		gates = append(gates, &m.PathGates[i].X, &m.PathGates[i].Y)
	}
	return []field{
		row("[map name]", &m.Name),
		row("[type]", &m.Type),
		row("[greed]", &m.Greed),
		list("[dungeon]", true, &m.Dungeons),
		row("[background pos]", &m.BackgroundPos),
		row("[player number]", &m.PlayerNumber[0], &m.PlayerNumber[1]),
		list("[dungeon start area]", false, &m.DungeonStart),
		row("[pathgate pos]", gates...),
		table("[NPC]", true, &m.NPCs, func(n *MapNPC) []any { return []any{&n.Code, &n.Direction, &n.X, &n.Y, &n.Z} }),
		custom("[monster]", true, func(v []Value) { m.Monsters = loadMapMonsters(v) }, func() []Value { return storeMapMonsters(m.Monsters) }),
		custom("[monster specific AI]", true, func(v []Value) {
			r := valueReader{values: v}
			for r.peek().isStr() {
				m.MonsterAI = append(m.MonsterAI, MapMonsterAI{Kind: r.str(), Args: r.nums()})
			}
		}, func() []Value {
			out := []Value{}
			for _, ai := range m.MonsterAI {
				out = append(append(out, StringValue(ai.Kind)), intValues(ai.Args...)...)
			}
			return out
		}),
		table("[ai character]", true, &m.APCs, func(a *MapAPC) []any {
			return []any{&a.Code, &a.X, &a.Y, &a.Z, &a.Team, &a.Kind, &a.Param1, &a.Param2}
		}),
		table("[passive object]", true, &m.Objects, func(o *MapObject) []any { return []any{&o.Code, &o.X, &o.Y, &o.Z} }),
		table("[animation]", true, &m.Animations, func(a *MapAnimation) []any { return []any{&a.Path, &a.Layer, &a.X, &a.Y, &a.Z} }),
		table("[event monster position]", true, &m.EventMonsters, func(p *MapPoint3) []any { return []any{&p.X, &p.Y, &p.Z} }),
		table("[town movable area]", true, &m.TownGates, func(g *TownGate) []any {
			return []any{&g.X, &g.Y, &g.Width, &g.Height, &g.Town, &g.Area}
		}),
		table("[virtual movable area]", true, &m.WalkAreas, func(r *MapRect) []any { return []any{&r.X, &r.Y, &r.Width, &r.Height} }),
		raws("[special passive object]", true, &m.SpecialObjects),
	}
}

func ParseMap(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (MapData, error) {
	var m MapData
	var err error
	m.ReadOnly, err = parseFields(raw, st, sv, m.fields())
	return m, err
}

func BuildMapPatch(m MapData) []SectionPatch { return buildPatches(m.fields(), m.ReadOnly) }

type SkillRequirement struct {
	Skill int32
	Level int32
}

type SkillLevelTable struct {
	Columns int
	Rows    [][]float64
}

type SkillMode struct {
	Section    string
	ConsumeMP  [2]float64
	CoolTime   [2]float64
	CastTime   [2]float64
	StaticData []float64
	LevelInfo  SkillLevelTable
}

func (m *SkillMode) IsEmpty() bool {
	return m.ConsumeMP == [2]float64{} && m.CoolTime == [2]float64{} && m.CastTime == [2]float64{} && len(m.StaticData) == 0 &&
		m.LevelInfo.Columns == 0 && len(m.LevelInfo.Rows) == 0
}

var skillModes = []string{"", "[dungeon]", "[pvp]", "[death tower]", "[warroom]", "[assault]"}

type SkillIcon struct {
	Path  string
	Frame int32
}

type SkillData struct {
	Name               string
	Name2              string
	BasicExplain       string
	Explain            string
	CommandExplain     string
	Type               string
	Class              int32
	RequiredLevel      int32
	RequiredLevelRange int32
	MaximumLevel       int32
	GrowTypeMaxLevel   []int32
	PurchaseCost       []int32
	SpecialCost        []int32
	PreRequired        []SkillRequirement
	FitnessGrowTypes   []int32
	Icons              []SkillIcon
	WeaponEffect       string
	ConsumeItem        []int32

	Modes []SkillMode

	ReadOnly []string
}

func (s *SkillData) Mode(section string) *SkillMode {
	for i := range s.Modes {
		if s.Modes[i].Section == section {
			return &s.Modes[i]
		}
	}
	return nil
}

func (t *SkillLevelTable) load(values []Value) {
	nums := parseRows(values, one[float64])
	if len(nums) == 0 {
		return
	}
	t.Columns = int(nums[0])
	nums = nums[1:]
	width := t.Columns
	if width < 1 || width > len(nums) {
		width = len(nums)
	}
	for len(nums) > 0 {
		n := min(width, len(nums))
		t.Rows = append(t.Rows, nums[:n:n])
		nums = nums[n:]
	}
}

func (t *SkillLevelTable) store() []Value {
	if t.Columns == 0 && len(t.Rows) == 0 {
		return []Value{}
	}
	out := intValues(int32(t.Columns))
	for _, r := range t.Rows {
		for _, v := range r {
			out = append(out, numberValue(v))
		}
	}
	return out
}

func (t *SkillLevelTable) SetLevels(levels int) {
	rows := slices.Clone(t.Rows)
	if levels < len(rows) {
		t.Rows = rows[:max(levels, 0)]
		return
	}
	for len(rows) > 0 && len(rows) < levels {
		next := slices.Clone(rows[len(rows)-1])
		if len(rows) > 1 {
			for i, v := range rows[len(rows)-2] {
				if i < len(next) {
					next[i] += next[i] - v
				}
			}
		}
		rows = append(rows, next)
	}
	t.Rows = rows
}

func (s *SkillData) fields() []field {
	out := []field{
		row("[name]", &s.Name),
		row("[name2]", &s.Name2),
		row("[basic explain]", &s.BasicExplain),
		row("[explain]", &s.Explain),
		row("[command key explain]", &s.CommandExplain),
		row("[type]", &s.Type),
		row("[skill class]", &s.Class),
		row("[required level]", &s.RequiredLevel),
		row("[required level range]", &s.RequiredLevelRange),
		row("[maximum level]", &s.MaximumLevel),
		list("[growtype maximum level]", false, &s.GrowTypeMaxLevel),
		list("[purchase cost]", true, &s.PurchaseCost),
		list("[special purchase cost]", true, &s.SpecialCost),
		table("[pre required skill]", true, &s.PreRequired, func(r *SkillRequirement) []any { return []any{&r.Skill, &r.Level} }),
		list("[skill fitness growtype]", true, &s.FitnessGrowTypes),
		table("[icon]", false, &s.Icons, func(i *SkillIcon) []any { return []any{&i.Path, &i.Frame} }),
		row("[weapon effect type]", &s.WeaponEffect),
		list("[consume item]", false, &s.ConsumeItem),
	}
	for i := range s.Modes {
		m := &s.Modes[i]
		fields := []field{
			row("[consume MP]", &m.ConsumeMP[0], &m.ConsumeMP[1]),
			row("[cool time]", &m.CoolTime[0], &m.CoolTime[1]),
			row("[casting time]", &m.CastTime[0], &m.CastTime[1]),
			list("[static data]", true, &m.StaticData),
			custom("[level info]", true, m.LevelInfo.load, m.LevelInfo.store),
		}
		if m.Section != "" {
			fields = within(SectionRef{Section: m.Section}, fields...)
		}
		out = append(out, fields...)
	}
	return out
}

func ParseSkill(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (SkillData, error) {
	var s SkillData
	for _, mode := range skillModes {
		s.Modes = append(s.Modes, SkillMode{Section: mode})
	}
	var err error
	s.ReadOnly, err = parseFields(raw, st, sv, s.fields())
	return s, err
}

func BuildSkillPatch(skill SkillData) []SectionPatch {
	return buildPatches(skill.fields(), skill.ReadOnly)
}

type SkillNode struct {
	Code          int32
	Job           string
	Path          string
	Name          string
	Type          string
	RequiredLevel int32
	LevelRange    int32
	MaximumLevel  int32
	Cost          int32
	PreRequired   []SkillRequirement
	Icon          SkillIcon
}

func NewSkillNode(code int32, job, path string, s SkillData) SkillNode {
	n := SkillNode{
		Code: code, Job: job, Path: path, Name: s.Name, Type: s.Type,
		RequiredLevel: s.RequiredLevel, LevelRange: s.RequiredLevelRange, MaximumLevel: s.MaximumLevel, PreRequired: s.PreRequired,
	}
	if len(s.PurchaseCost) > 0 {
		n.Cost = s.PurchaseCost[0]
	}
	if len(s.Icons) > 0 {
		n.Icon = s.Icons[0]
	}
	return n
}

type SkillTreeNode struct {
	SkillNode
	Tier     int
	Column   int
	Depth    int
	Children []int32
}

type SkillTreeTier struct {
	Level  int32
	Skills []int32
}

type SkillTreeEdge struct {
	From, To int32
	Level    int32
	Missing  bool
}

type SkillTreeData struct {
	Job    string
	Nodes  map[int32]*SkillTreeNode
	Tiers  []SkillTreeTier
	Edges  []SkillTreeEdge
	Cycles []int32
}

func BuildSkillTree(jobPrefix string, skills []SkillNode) SkillTreeData {
	tree := SkillTreeData{Job: jobPrefix, Nodes: map[int32]*SkillTreeNode{}}
	prefix := strings.ToLower(jobPrefix)
	for _, s := range skills {
		job := strings.ToLower(s.Job)
		if job == "" {
			job = strings.TrimPrefix(pvf.NormalizePath(s.Path), "skill/")
		}
		if strings.HasPrefix(job, prefix) {
			tree.Nodes[s.Code] = &SkillTreeNode{SkillNode: s}
		}
	}
	codes := make([]int32, 0, len(tree.Nodes))
	for code := range tree.Nodes {
		codes = append(codes, code)
	}
	slices.SortFunc(codes, func(a, b int32) int {
		x, y := tree.Nodes[a], tree.Nodes[b]
		if x.RequiredLevel != y.RequiredLevel {
			return int(x.RequiredLevel) - int(y.RequiredLevel)
		}
		return int(a) - int(b)
	})
	for _, code := range codes {
		n := tree.Nodes[code]
		for _, r := range n.PreRequired {
			from := tree.Nodes[r.Skill]
			tree.Edges = append(tree.Edges, SkillTreeEdge{From: r.Skill, To: code, Level: r.Level, Missing: from == nil})
			if from != nil {
				from.Children = append(from.Children, code)
			}
		}
	}

	const visiting = -1
	depth := map[int32]int{}
	cyclic := map[int32]bool{}
	var path []int32
	var visit func(code int32) int
	visit = func(code int32) int {
		if d, ok := depth[code]; ok {
			if d == visiting {
				for i := slices.Index(path, code); i < len(path); i++ {
					cyclic[path[i]] = true
				}
				return 0
			}
			return d
		}
		depth[code] = visiting
		path = append(path, code)
		d := 0
		for _, r := range tree.Nodes[code].PreRequired {
			if tree.Nodes[r.Skill] != nil {
				d = max(d, visit(r.Skill)+1)
			}
		}
		path = path[:len(path)-1]
		depth[code] = d
		return d
	}
	for _, code := range codes {
		n := tree.Nodes[code]
		n.Depth = visit(code)
		if len(tree.Tiers) == 0 || tree.Tiers[len(tree.Tiers)-1].Level != n.RequiredLevel {
			tree.Tiers = append(tree.Tiers, SkillTreeTier{Level: n.RequiredLevel})
		}
		tier := &tree.Tiers[len(tree.Tiers)-1]
		n.Tier, n.Column = len(tree.Tiers)-1, len(tier.Skills)
		tier.Skills = append(tier.Skills, code)
	}
	for _, code := range codes {
		if cyclic[code] {
			tree.Cycles = append(tree.Cycles, code)
		}
	}
	return tree
}
