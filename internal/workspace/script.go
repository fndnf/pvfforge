package workspace

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"pvfforge/internal/pvf"
)

type strFunc func(idx uint32) (string, bool)

func tableStr(st *pvf.StringTable) strFunc {
	return func(idx uint32) (string, bool) { return st.Get(int(idx)) }
}

func hasStringIndex(t pvf.ScriptType) bool {
	switch t {
	case pvf.TokenSection, pvf.TokenCommand, pvf.TokenString, pvf.TokenCommandSeparator, pvf.TokenStringLink:
		return true
	}
	return false
}

func decodeScript(raw []byte) ([]pvf.Token, []byte, error) {
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return nil, nil, err
	}
	return tokens, raw[2+5*len(tokens):], nil
}

func encodeScript(tokens []pvf.Token, tail []byte) []byte {
	return append(pvf.EncodeTokens(tokens), tail...)
}

func localize(tokens []pvf.Token, str strFunc) ([]pvf.Token, *pvf.StringTable) {
	local := pvf.NewStringTable(pvf.EncodingUTF8)
	out := make([]pvf.Token, len(tokens))
	seen := make(map[uint32]uint32)
	for i, t := range tokens {
		out[i] = t
		if !hasStringIndex(t.Type) {
			continue
		}
		id, ok := seen[t.Value]
		if !ok {
			s, found := str(t.Value)
			if !found {
				continue
			}
			n, err := local.Intern(strings.ToValidUTF8(s, "\ufffd"))
			if err != nil {
				continue
			}
			id = uint32(n)
			seen[t.Value] = id
		}
		out[i].Value = id
	}
	return out, local
}

func renderTokens(tokens []pvf.Token, str strFunc, sv *pvf.StringView) string {
	toks, st := localize(tokens, str)
	return pvf.DecompileTokens(toks, st, sv)
}

type section struct {
	name     string
	start    int
	end      int
	closed   bool
	topLevel bool
}

func (s section) values(tokens []pvf.Token) []pvf.Token {
	if s.closed {
		return tokens[s.start+1 : s.end-1]
	}
	return tokens[s.start+1 : s.end]
}

func parseSections(tokens []pvf.Token, str strFunc) (secs []section, orphans []string) {
	var stack []int
	for i, t := range tokens {
		if t.Type != pvf.TokenSection {
			continue
		}
		name, _ := str(t.Value)
		if !strings.HasPrefix(name, "[/") {
			stack = append(stack, len(secs))
			secs = append(secs, section{name: name, start: i})
			continue
		}
		open := "[" + name[2:]
		at := len(stack) - 1
		for at >= 0 && secs[stack[at]].name != open {
			at--
		}
		if at < 0 {
			orphans = append(orphans, name)
			continue
		}
		s := &secs[stack[at]]
		s.end, s.closed = i+1, true
		stack = stack[:at]
	}

	next := len(tokens)
	at := len(secs) - 1
	for i := len(tokens) - 1; i >= 0; i-- {
		if at >= 0 && secs[at].start == i {
			if !secs[at].closed {
				secs[at].end = next
			}
			at--
		}
		if tokens[i].Type == pvf.TokenSection {
			next = i
		}
	}
	covered := 0
	for i := range secs {
		if secs[i].start >= covered {
			secs[i].topLevel = true
			covered = secs[i].end
		}
	}
	return secs, orphans
}

type PatchValue struct {
	String *string  `json:"string,omitempty"`
	Int    *int32   `json:"int,omitempty"`
	Float  *float32 `json:"float,omitempty"`
}

func StringValue(s string) PatchValue { return PatchValue{String: &s} }
func IntValue(i int32) PatchValue     { return PatchValue{Int: &i} }
func FloatValue(f float32) PatchValue { return PatchValue{Float: &f} }

type FieldPatch struct {
	Section      string       `json:"section"`
	Strings      []string     `json:"strings,omitempty"`
	Ints         []int32      `json:"ints,omitempty"`
	Floats       []float32    `json:"floats,omitempty"`
	Values       []PatchValue `json:"values,omitempty"`
	Closed       bool         `json:"closed,omitempty"`
	Occurrence   int          `json:"occurrence,omitempty"`
	Duplicates   string       `json:"duplicates,omitempty"`
	Delete       bool         `json:"delete,omitempty"`
	TopLevelOnly bool         `json:"top_level_only,omitempty"`
}

func normalizeSection(name string) (string, error) {
	n := strings.TrimSpace(name)
	if !strings.HasPrefix(n, "[") {
		n = "[" + n + "]"
	}
	if len(n) < 3 || !strings.HasSuffix(n, "]") || strings.HasPrefix(n, "[/") ||
		strings.ContainsAny(n[1:len(n)-1], "]`\r\n") {
		return "", fmt.Errorf("invalid section name %q", name)
	}
	return n, nil
}

func (p FieldPatch) values() ([]PatchValue, error) {
	typed := len(p.Strings) + len(p.Ints) + len(p.Floats)
	if len(p.Values) == 0 {
		vals := make([]PatchValue, 0, typed)
		for _, s := range p.Strings {
			vals = append(vals, StringValue(s))
		}
		for _, i := range p.Ints {
			vals = append(vals, IntValue(i))
		}
		for _, f := range p.Floats {
			vals = append(vals, FloatValue(f))
		}
		return vals, nil
	}
	if typed > 0 {
		return nil, errors.New("use either values or strings/ints/floats, not both")
	}
	for i, v := range p.Values {
		n := 0
		for _, set := range []bool{v.String != nil, v.Int != nil, v.Float != nil} {
			if set {
				n++
			}
		}
		if n != 1 {
			return nil, fmt.Errorf("value %d must set exactly one of string, int or float", i+1)
		}
	}
	return p.Values, nil
}

func (tx *txn) patchFields(filePath string, raw []byte, patches []FieldPatch) ([]byte, error) {
	if len(patches) == 0 {
		return nil, errors.New("at least one field patch is required")
	}
	if !pvf.IsBinaryScript(raw) {
		if isANI(filePath) {
			return nil, fmt.Errorf("%q is an animation without script sections; edit its text instead", filePath)
		}
		return nil, fmt.Errorf("%q is not a binary script; field patches need [section] tokens", filePath)
	}
	tokens, tail, err := decodeScript(raw)
	if err != nil {
		return nil, err
	}
	for _, p := range patches {
		if tokens, err = tx.patchSection(tokens, p); err != nil {
			return nil, fmt.Errorf("patch %s in %q: %w", p.Section, filePath, err)
		}
	}
	return tx.binaryANI(filePath, encodeScript(tokens, tail))
}

func (tx *txn) patchSection(tokens []pvf.Token, p FieldPatch) ([]pvf.Token, error) {
	name, err := normalizeSection(p.Section)
	if err != nil {
		return nil, err
	}
	vals, err := p.values()
	if err != nil {
		return nil, err
	}
	if p.Delete && (len(vals) > 0 || p.Closed) {
		return nil, errors.New("delete cannot be combined with values")
	}

	dupMode := strings.ToLower(strings.TrimSpace(p.Duplicates))
	if dupMode != "" && dupMode != "last" && dupMode != "collapse" {
		return nil, fmt.Errorf("invalid duplicates mode %q (expected \"last\" or \"collapse\")", p.Duplicates)
	}
	if p.Occurrence > 0 && dupMode != "" {
		return nil, errors.New("use either occurrence or duplicates, not both")
	}

	secs, _ := parseSections(tokens, tx.str)
	matches := findSections(secs, name, p.TopLevelOnly)
	count := len(matches)
	if count == 0 {
		if p.Occurrence > 1 {
			return nil, fmt.Errorf("occurrence %d requested but the section appears 0 time(s)", p.Occurrence)
		}
		if p.Delete {
			return tokens, nil
		}
		newToks, err := tx.valueTokens(vals, nil)
		if err != nil {
			return nil, err
		}
		id, err := tx.intern(name)
		if err != nil {
			return nil, err
		}
		out := append(tokens[:len(tokens):len(tokens)], pvf.Token{Type: pvf.TokenSection, Value: id})
		out = append(out, newToks...)
		if p.Closed {
			return tx.appendClose(out, name)
		}
		return out, nil
	}

	if p.Occurrence > count {
		return nil, fmt.Errorf("occurrence %d requested but the section appears %d time(s)", p.Occurrence, count)
	}

	if count > 1 && p.Occurrence == 0 && dupMode == "" {
		var previews []string
		for i, m := range matches {
			if i >= 4 {
				previews = append(previews, fmt.Sprintf("... (%d total)", count))
				break
			}
			v := strings.TrimSpace(strings.ReplaceAll(renderTokens(m.values(tokens), tx.str, tx.w.StringView()), "\r\n", " "))
			if rs := []rune(v); len(rs) > 40 {
				v = string(rs[:40]) + "..."
			}
			previews = append(previews, fmt.Sprintf("#%d=%q", i+1, v))
		}
		return nil, fmt.Errorf("section %s appears %d times (%s); specify duplicates:\"collapse\" (merges duplicates into one effective section), duplicates:\"last\" (edits the last section), or occurrence:1..%d",
			name, count, strings.Join(previews, ", "), count)
	}

	targetIdx := 0
	if p.Occurrence > 0 {
		targetIdx = p.Occurrence - 1
	} else if count > 1 {
		targetIdx = count - 1
	}

	if p.Delete {
		if dupMode == "collapse" && count > 1 {

			out := append([]pvf.Token(nil), tokens...)
			for i := count - 1; i >= 0; i-- {
				m := matches[i]
				out = append(out[:m.start], out[m.end:]...)
			}
			return out, nil
		}
		sec := matches[targetIdx]
		return append(tokens[:sec.start:sec.start], tokens[sec.end:]...), nil
	}

	sec := matches[targetIdx]
	old := sec.values(tokens)
	for _, t := range old {
		if t.Type == pvf.TokenSection {
			nested, _ := tx.str(t.Value)
			return nil, fmt.Errorf("section contains nested section %s, which this patch would discard; edit the script text instead", nested)
		}
	}
	newToks, err := tx.valueTokens(vals, old)
	if err != nil {
		return nil, err
	}

	if dupMode == "collapse" && count > 1 {

		out := append([]pvf.Token(nil), tokens...)
		repl := make([]pvf.Token, 0, len(newToks)+2)
		repl = append(repl, tokens[sec.start])
		repl = append(repl, newToks...)
		switch {
		case sec.closed:
			repl = append(repl, tokens[sec.end-1])
		case p.Closed:
			if repl, err = tx.appendClose(repl, sec.name); err != nil {
				return nil, err
			}
		}
		out = append(out[:sec.start:sec.start], append(repl, out[sec.end:]...)...)
		for i := count - 2; i >= 0; i-- {
			m := matches[i]
			out = append(out[:m.start], out[m.end:]...)
		}
		return out, nil
	}

	out := append(tokens[:sec.start+1:sec.start+1], newToks...)
	switch {
	case sec.closed:
		out = append(out, tokens[sec.end-1])
	case p.Closed:
		if out, err = tx.appendClose(out, sec.name); err != nil {
			return nil, err
		}
	}
	return append(out, tokens[sec.end:]...), nil
}

func (tx *txn) appendClose(tokens []pvf.Token, name string) ([]pvf.Token, error) {
	id, err := tx.intern("[/" + name[1:])
	if err != nil {
		return nil, err
	}
	return append(tokens, pvf.Token{Type: pvf.TokenSection, Value: id}), nil
}

func findSections(secs []section, name string, topLevelOnly bool) []section {
	match := []func(s section) bool{
		func(s section) bool { return s.topLevel && s.name == name },
		func(s section) bool { return s.topLevel && strings.EqualFold(s.name, name) },
	}
	if !topLevelOnly {
		match = append(match,
			func(s section) bool { return s.name == name },
			func(s section) bool { return strings.EqualFold(s.name, name) },
		)
	}
	for _, m := range match {
		var found []section
		for i := range secs {
			if m(secs[i]) {
				found = append(found, secs[i])
			}
		}
		if len(found) > 0 {
			return found
		}
	}
	return nil
}

func (tx *txn) valueTokens(vals []PatchValue, old []pvf.Token) ([]pvf.Token, error) {
	out := make([]pvf.Token, 0, len(vals))
	for i, v := range vals {
		var prev pvf.Token
		if i < len(old) {
			prev = old[i]
		}
		switch {
		case v.Int != nil:
			t := pvf.Token{Type: pvf.TokenInt, Value: uint32(*v.Int)}
			if prev.Type == pvf.TokenIntEx {
				t.Type = pvf.TokenIntEx
			}
			out = append(out, t)
		case v.Float != nil:
			out = append(out, floatToken(*v.Float))
		default:
			if prev.Type == pvf.TokenString {
				if s, ok := tx.str(prev.Value); ok && s == *v.String {
					out = append(out, prev)
					continue
				}
			}
			if strings.Contains(*v.String, "`") {
				return nil, fmt.Errorf("%s contains a backtick, which script text cannot represent", quoteShort(*v.String))
			}
			id, err := tx.intern(*v.String)
			if err != nil {
				return nil, err
			}
			out = append(out, pvf.Token{Type: pvf.TokenString, Value: id})
		}
	}
	return out, nil
}

type ScriptError struct {
	Path   string             `json:"path"`
	Errors []pvf.CompileError `json:"errors"`
}

func (e *ScriptError) Error() string {
	const show = 5
	var sb strings.Builder
	fmt.Fprintf(&sb, "compile %q: ", e.Path)
	for i, ce := range e.Errors {
		if i == show {
			fmt.Fprintf(&sb, "; and %d more", len(e.Errors)-show)
			break
		}
		if i > 0 {
			sb.WriteString("; ")
		}
		fmt.Fprintf(&sb, "line %d (%s): %s", ce.Line, quoteShort(ce.Token), ce.Message)
	}
	return sb.String()
}

func (tx *txn) compileText(filePath, text string, original []byte) ([]byte, error) {
	var origTokens []pvf.Token
	var tail []byte
	if pvf.IsBinaryScript(original) {
		var err error
		if origTokens, tail, err = decodeScript(original); err != nil {
			return nil, err
		}
	}
	origIdx := make(map[string][]uint32)

	var hide, unhide []string
	for _, t := range origTokens {
		if !hasStringIndex(t.Type) {
			continue
		}
		if s, ok := tx.str(t.Value); ok {
			key := unifyNewlines(s)
			if t.Type == pvf.TokenSection && len(origIdx[key]) == 0 && strings.Contains(s, "][") {
				placeholder := fmt.Sprintf("[\x01%d]", t.Value)
				hide = append(hide, s, placeholder)
				unhide = append(unhide, placeholder, s)
			}
			origIdx[key] = append(origIdx[key], t.Value)
		}
	}
	source, restore := fixExponentFloats(text), strings.NewReplacer(unhide...).Replace
	if len(hide) > 0 {
		source = strings.NewReplacer(hide...).Replace(source)
	}

	scratch := pvf.NewStringTable(pvf.EncodingUTF8)
	tokens, errs := pvf.CompileToTokens(source, scratch, false)
	if len(errs) > 0 {
		return nil, &ScriptError{Path: filePath, Errors: errs}
	}
	newCount := make(map[string]int)
	for _, t := range tokens {
		if hasStringIndex(t.Type) {
			s, _ := scratch.Get(int(t.Value))
			newCount[unifyNewlines(restore(s))]++
		}
	}

	nth := make(map[string]int)
	for i, t := range tokens {
		if !hasStringIndex(t.Type) {
			continue
		}
		s, _ := scratch.Get(int(t.Value))
		s = restore(s)
		id, err := func() (uint32, error) {
			if t.Type == pvf.TokenSection && strings.HasPrefix(s, "[<missing:") {
				return 0, errors.New("placeholder for a missing string table entry")
			}
			key := unifyNewlines(s)
			if ids := origIdx[key]; len(ids) > 0 {
				n := nth[key]
				nth[key]++
				switch {
				case allEqual(ids):
					return ids[0], nil
				case len(ids) == newCount[key]:
					return ids[n], nil
				case !strings.ContainsRune(s, unicode.ReplacementChar):
					return ids[min(n, len(ids)-1)], nil
				}
				return 0, errors.New("ambiguous reference to undecodable strings; keep all of them unchanged or replace them")
			}
			return tx.intern(s)
		}()
		if err != nil {
			errs = append(errs, pvf.CompileError{Line: lineOf(text, s), Token: s, Message: err.Error()})
			continue
		}
		tokens[i].Value = id
	}
	if len(errs) > 0 {
		return nil, &ScriptError{Path: filePath, Errors: errs}
	}
	return encodeScript(tokens, tail), nil
}

func allEqual(ids []uint32) bool {
	for _, id := range ids[1:] {
		if id != ids[0] {
			return false
		}
	}
	return true
}

func unifyNewlines(s string) string {
	if !strings.Contains(s, "\r") {
		return s
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

func lineOf(text, s string) int {
	text, s = unifyNewlines(text), unifyNewlines(s)
	i := strings.Index(text, s)
	if s == "" || i < 0 {
		return 0
	}
	return 1 + strings.Count(text[:i], "\n")
}

var exponentFloatRe = regexp.MustCompile(`(?m)(^|[ \t])([+-]?[0-9]+)([eE][+-]?[0-9]+)`)

func fixExponentFloats(text string) string {
	if !exponentFloatRe.MatchString(text) {
		return text
	}
	parts := strings.Split(text, "`")
	for i := 0; i < len(parts); i += 2 {
		parts[i] = exponentFloatRe.ReplaceAllString(parts[i], "${1}${2}.0${3}")
	}
	return strings.Join(parts, "`")
}

func detectTextEncoding(raw []byte, archive pvf.Encoding) (enc pvf.Encoding, clean bool) {
	ascii := true
	for _, b := range raw {
		if b >= utf8.RuneSelf {
			ascii = false
			break
		}
	}
	if ascii {
		return archive, true
	}
	if utf8.Valid(raw) {
		return pvf.EncodingUTF8, true
	}
	// Order matters: common Hangul occupies a subset of the range of common GBK characters.
	if commonShare(raw, 0xC8) >= 0.9 && decodesCleanly(raw, pvf.EncodingKR) {
		return pvf.EncodingKR, true
	}
	if commonShare(raw, 0xD7) >= 0.9 && decodesCleanly(raw, pvf.EncodingCN) {
		return pvf.EncodingCN, true
	}
	if decodesCleanly(raw, archive) {
		return archive, true
	}
	if guess := pvf.DetectEncoding([][]byte{raw}); decodesCleanly(raw, guess) {
		return guess, true
	}
	return archive, false
}

func commonShare(raw []byte, maxLead byte) float64 {
	const minChars = 8
	total, common := 0, 0
	for i := 0; i+1 < len(raw); i++ {
		if raw[i] < 0x80 {
			continue
		}
		lead, trail := raw[i], raw[i+1]
		i++
		if lead >= 0xA1 && lead <= 0xA3 {
			continue
		}
		total++
		if lead >= 0xB0 && lead <= maxLead && trail >= 0xA1 {
			common++
		}
	}
	if total < minChars {
		return 0
	}
	return float64(common) / float64(total)
}

func decodesCleanly(raw []byte, enc pvf.Encoding) bool {
	s, err := pvf.DecodeText(raw, enc)
	return err == nil && utf8.ValidString(s) && !strings.ContainsRune(s, unicode.ReplacementChar)
}

func lineEndings(s string) (crlf, lf int) {
	crlf = strings.Count(s, "\r\n")
	return crlf, strings.Count(s, "\n") - crlf
}

func matchLineEndings(text, original string) string {
	crlf, lf := lineEndings(original)
	switch {
	case crlf > 0 && lf == 0:
		return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	case lf > 0 && crlf == 0:
		return strings.ReplaceAll(text, "\r\n", "\n")
	}
	return text
}

func (tx *txn) encodePlainText(filePath, text string, original []byte) ([]byte, error) {
	enc := tx.enc
	existing := 0
	if original != nil {
		if isBinaryAsset(original) {
			return nil, fmt.Errorf("%q is a binary asset and cannot be replaced by text", filePath)
		}
		var clean bool
		if enc, clean = detectTextEncoding(original, tx.enc); clean {
			old, _ := pvf.DecodeText(original, enc)
			text = matchLineEndings(text, old)
			if text == old {
				return original, nil
			}
			existing = strings.Count(old, string(unicode.ReplacementChar))
		}
	}
	if strings.Count(text, string(unicode.ReplacementChar)) > existing {
		return nil, fmt.Errorf("text for %q contains U+FFFD: it was decoded with the wrong encoding and saving it would destroy characters", filePath)
	}
	if err := checkEncodable(text, enc); err != nil {
		return nil, fmt.Errorf("encode %q: %w", filePath, err)
	}
	return pvf.EncodeTextStrict(text, enc)
}

var plainTextExts = map[string]bool{
	".nut": true, ".str": true, ".txt": true, ".xml": true, ".csv": true, ".ini": true, ".json": true, ".html": true,
}

func isKnownTextFile(filePath string) bool {
	ext := path.Ext(filePath)
	return plainTextExts[ext] || ext == ".lst"
}

func hasScriptHeader(s string) bool {
	s = strings.TrimSpace(s)
	const header = "#pvf_file"
	return len(s) >= len(header) && strings.EqualFold(s[:len(header)], header)
}

func (tx *txn) encodeText(filePath, text string) ([]byte, error) {
	var original []byte
	if tx.has(filePath) {
		raw, err := tx.mustRead(filePath)
		if err != nil {
			return nil, err
		}
		original = raw
	}
	return tx.encodeTextOver(filePath, text, original)
}

func (tx *txn) encodeTextOver(filePath, text string, original []byte) ([]byte, error) {
	beforeText := ""
	if len(original) > 0 {
		if pvf.IsBinaryScript(original) {
			if dec, err := pvf.Decompile(original, tx.st, tx.w.StringView()); err == nil {
				beforeText = dec
			}
		} else if ani, _, ok := binaryANIText(filePath, original, tx.enc); ok {
			beforeText = ani
		} else if !isBinaryAsset(original) {
			if enc, clean := detectTextEncoding(original, tx.enc); clean {
				beforeText, _ = pvf.DecodeText(original, enc)
			}
		}
	}
	if err := CheckProposedText(filePath, beforeText, text); err != nil {
		return nil, err
	}
	if data, handled, err := tx.encodeANIText(filePath, text, original); handled {
		return data, err
	}
	compile := false
	switch {
	case pvf.IsBinaryScript(original):
		compile = true
	case len(original) > 0:

		compile = hasScriptHeader(text) && !hasScriptHeader(string(original[:min(len(original), 64)])) && !isBinaryAsset(original)
	default:
		compile = hasScriptHeader(text) || !plainTextExts[path.Ext(filePath)]
	}
	if compile {
		return tx.compileText(filePath, strings.TrimPrefix(text, "\ufeff"), original)
	}
	return tx.encodePlainText(filePath, text, original)
}
