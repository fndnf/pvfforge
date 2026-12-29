package workspace

import (
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"

	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
)

type GuardOptions struct {
	Strict bool

	Ack string
}

type GuardRef struct {
	Path string `json:"path"`
	Name string `json:"name,omitempty"`
	Via  string `json:"via,omitempty"`
}

type GuardError struct {
	Code            string     `json:"code"`
	Message         string     `json:"message"`
	Ack             string     `json:"ack,omitempty"`
	RefCount        int        `json:"ref_count,omitempty"`
	References      []GuardRef `json:"references,omitempty"`
	DroppedSections []string   `json:"dropped_sections,omitempty"`
	Alternative     string     `json:"alternative,omitempty"`
}

func (e *GuardError) Error() string {
	var sb strings.Builder
	sb.WriteString(e.Message)
	if len(e.References) > 0 {
		var items []string
		for _, r := range e.References {
			if r.Name != "" {
				items = append(items, fmt.Sprintf("%s (%s via %s)", r.Path, r.Name, r.Via))
			} else {
				items = append(items, fmt.Sprintf("%s (via %s)", r.Path, r.Via))
			}
		}
		fmt.Fprintf(&sb, "; referenced by: %s", strings.Join(items, ", "))
	}
	if len(e.DroppedSections) > 0 {
		fmt.Fprintf(&sb, "; dropped sections: %s", strings.Join(e.DroppedSections, ", "))
	}
	if e.Alternative != "" {
		fmt.Fprintf(&sb, ". %s", e.Alternative)
	}
	if e.Ack != "" {
		fmt.Fprintf(&sb, " [ack=%q]", e.Ack)
	}
	return sb.String()
}

func isExemptGuardKind(kind string) bool {
	return kind == opRollbackFile || kind == opRollbackOp || kind == opRollbackAll || kind == opStageRaw
}

func (tx *txn) checkGuards(kind string) error {
	w := tx.w
	for _, p := range tx.order {
		f := tx.files[p]
		if f.restore {
			continue
		}
		before, _ := w.ReadFile(p)

		if f.deleted {
			if tx.guardStrict && w.Has(p) {
				if err := tx.checkReferencedDelete(p); err != nil {
					return err
				}
			}
			continue
		}

		after := f.data
		// For items cloned/created from an existing template file, diff against the template's
		// origin bytes so pre-existing quirks in official PVF templates don't block cloning.
		baseline := before
		if len(baseline) == 0 && len(f.origin) > 0 {
			baseline = f.origin
		}

		if err := tx.checkHardSemantics(p, baseline, after); err != nil {
			return err
		}

		if !tx.guardStrict {
			continue
		}

		if len(before) > 0 && index.IsSharedAssetPath(p) {
			if err := tx.checkSharedAssetEdit(p); err != nil {
				return err
			}
		}

		if kind == opStageText && len(before) > 0 && pvf.IsBinaryScript(before) && pvf.IsBinaryScript(after) {
			if err := tx.checkDroppedSections(p, before, after); err != nil {
				return err
			}
		}
	}
	return nil
}

func (tx *txn) checkHardSemantics(p string, before, after []byte) error {
	var beforeFindings, afterFindings []finding
	baseStr := tableStr(tx.st)
	if pvf.IsBinaryScript(after) {
		if tokens, _, err := decodeScript(after); err == nil {
			secs, orphans := parseSections(tokens, tx.str)
			afterFindings = append(afterFindings, tx.w.inspectSectionBalance(p, secs, orphans, before, baseStr)...)
			afterFindings = append(afterFindings, inspectQuestSemantics(p, tokens, secs)...)
			afterFindings = append(afterFindings, inspectGradeTables(p, tokens, secs)...)
			afterFindings = append(afterFindings, inspectIndependentDrop(p, tokens, secs)...)
		}
		if len(before) > 0 && pvf.IsBinaryScript(before) {
			if tokens, _, err := decodeScript(before); err == nil {
				secs, orphans := parseSections(tokens, baseStr)
				beforeFindings = append(beforeFindings, tx.w.inspectSectionBalance(p, secs, orphans, nil, baseStr)...)
				beforeFindings = append(beforeFindings, inspectQuestSemantics(p, tokens, secs)...)
				beforeFindings = append(beforeFindings, inspectGradeTables(p, tokens, secs)...)
				beforeFindings = append(beforeFindings, inspectIndependentDrop(p, tokens, secs)...)
			}
		}
	} else if strings.HasSuffix(strings.ToLower(p), ".nut") {
		enc, clean := pvf.DetectTextEncoding(after, tx.enc)
		if clean {
			txt, _ := pvf.DecodeText(after, enc)
			afterFindings = append(afterFindings, inspectNutBraces(txt)...)
		}
		if len(before) > 0 {
			if benc, bclean := pvf.DetectTextEncoding(before, tx.enc); bclean {
				btxt, _ := pvf.DecodeText(before, benc)
				beforeFindings = append(beforeFindings, inspectNutBraces(btxt)...)
			}
		}
	}

	if strings.HasSuffix(p, ".lst") {
		afterFindings = append(afterFindings, tx.checkLstDuplicates(p, after)...)
		if len(before) > 0 {
			beforeFindings = append(beforeFindings, tx.checkLstDuplicates(p, before)...)
		}
		if shared := sharedIDRegistry(p); shared != "" && tx.has(shared) {
			afterFindings = append(afterFindings, tx.checkLstSharedCollision(p, after, shared)...)
			if len(before) > 0 {
				beforeFindings = append(beforeFindings, tx.checkLstSharedCollision(p, before, shared)...)
			}
		}
	}

	if msg := tx.w.aniFormatProblem(p, after); msg != "" {
		return &GuardError{Code: IssueANIFormat, Message: fmt.Sprintf("guard rejected %q: %s", p, msg)}
	}

	known := make(map[string]int, len(beforeFindings))
	for _, bf := range beforeFindings {
		known[bf.key]++
	}
	for _, af := range afterFindings {
		if known[af.key] > 0 {
			known[af.key]--
			continue
		}
		if af.severity == SeverityError {
			return &GuardError{
				Code:    af.code,
				Message: fmt.Sprintf("guard rejected %q: %s", p, af.message),
			}
		}
	}
	return nil
}

func (tx *txn) checkLstDuplicates(lstPath string, raw []byte) []finding {
	d, err := tx.parseLst(lstPath, raw)
	if err != nil {
		return nil
	}
	var out []finding
	count := make(map[int32]int)
	for _, e := range d.entries() {
		count[e.Code]++
		if count[e.Code] > 1 {
			out = append(out, finding{
				severity: SeverityError,
				code:     IssueLstDuplicate,
				key:      fmt.Sprintf("dup:%d", e.Code),
				message:  fmt.Sprintf("code %d is registered more than once (%q)", e.Code, e.RelPath),
			})
		}
	}
	return out
}

func (tx *txn) checkLstSharedCollision(lstPath string, raw []byte, sharedPath string) []finding {
	d, err := tx.parseLst(lstPath, raw)
	if err != nil {
		return nil
	}
	otherRaw, err := tx.read(sharedPath)
	if err != nil {
		return nil
	}
	other, err := tx.parseLst(sharedPath, otherRaw)
	if err != nil {
		return nil
	}
	var out []finding
	seen := make(map[int32]bool)
	for _, e := range d.entries() {
		if seen[e.Code] {
			continue
		}
		if _, clash := other.byCode[e.Code]; clash {
			seen[e.Code] = true
			out = append(out, finding{
				severity: SeverityError,
				code:     IssueSharedCode,
				key:      fmt.Sprintf("shared:%d", e.Code),
				message:  fmt.Sprintf("code %d collides with %q (equipment and stackable share item ID space)", e.Code, sharedPath),
			})
		}
	}
	return out
}

func (tx *txn) checkSharedAssetEdit(p string) error {
	idx, err := tx.w.Index()
	if err != nil {
		return nil
	}
	g := idx.RefGraph()
	refCount := g.IncomingFileCount(p)
	if refCount < 2 {
		return nil
	}
	ack := fmt.Sprintf("shared:%s:%d", p, refCount)
	if strings.TrimSpace(tx.guardAck) == ack {
		return nil
	}
	return &GuardError{
		Code:       "shared_asset",
		Message:    fmt.Sprintf("refusing in-place edit of shared asset %q (referenced by %d files)", p, refCount),
		Ack:        ack,
		RefCount:   refCount,
		References: topGuardRefs(g.Incoming(p), 5),
		Alternative: "Use pvf_fork_asset to copy this shared asset, register a new code, and repoint only your target item. " +
			"Only retry with ack if the user explicitly asked for a global change affecting all referencing items.",
	}
}

func (tx *txn) checkReferencedDelete(p string) error {
	idx, err := tx.w.Index()
	if err != nil {
		return nil
	}
	g := idx.RefGraph()
	refCount := g.IncomingFileCount(p)
	if refCount == 0 {
		return nil
	}
	ack := fmt.Sprintf("delete:%s:%d", p, refCount)
	if strings.TrimSpace(tx.guardAck) == ack {
		return nil
	}
	return &GuardError{
		Code:        "referenced_delete",
		Message:     fmt.Sprintf("refusing to delete %q because %d file(s) still reference it", p, refCount),
		Ack:         ack,
		RefCount:    refCount,
		References:  topGuardRefs(g.Incoming(p), 5),
		Alternative: "Update or remove references first, or retry with ack if deleting this referenced file is intentional.",
	}
}

func (tx *txn) checkDroppedSections(p string, before, after []byte) error {
	bt, _, err1 := decodeScript(before)
	at, _, err2 := decodeScript(after)
	if err1 != nil || err2 != nil {
		return nil
	}
	bSecs, _ := parseSections(bt, tableStr(tx.st))
	aSecs, _ := parseSections(at, tx.str)

	afterHas := make(map[string]bool, len(aSecs))
	for _, s := range aSecs {
		if s.topLevel {
			afterHas[strings.ToLower(s.name)] = true
		}
	}
	var dropped []string
	seen := make(map[string]bool)
	for _, s := range bSecs {
		if !s.topLevel {
			continue
		}
		k := strings.ToLower(s.name)
		if !afterHas[k] && !seen[k] {
			seen[k] = true
			dropped = append(dropped, s.name)
		}
	}
	if len(dropped) == 0 {
		return nil
	}
	sort.Strings(dropped)
	ack := fmt.Sprintf("drop_sections:%s:%d", p, len(dropped))
	if strings.TrimSpace(tx.guardAck) == ack {
		return nil
	}
	shown := dropped
	if len(shown) > 10 {
		shown = append(append([]string(nil), dropped[:10]...), fmt.Sprintf("... (+%d more)", len(dropped)-10))
	}
	return &GuardError{
		Code:            "dropped_sections",
		Message:         fmt.Sprintf("full-file edit of %q drops %d existing top-level section(s)", p, len(dropped)),
		Ack:             ack,
		DroppedSections: shown,
		Alternative:     "Use pvf_stage_patch_fields to modify specific sections without losing the rest of the file, or retry with ack if removing these sections is intentional.",
	}
}

func topGuardRefs(edges []index.RefEdge, limit int) []GuardRef {
	out := make([]GuardRef, 0, min(len(edges), limit))
	seen := make(map[string]bool)
	for _, e := range edges {
		if seen[e.SourcePath] {
			continue
		}
		seen[e.SourcePath] = true
		out = append(out, GuardRef{Path: e.SourcePath, Name: e.SourceName, Via: e.Via})
		if len(out) >= limit {
			break
		}
	}
	return out
}

func inspectQuestSemantics(p string, tokens []pvf.Token, secs []section) []finding {
	if !strings.EqualFold(path.Ext(p), ".qst") {
		return nil
	}
	var subType *int32
	var intDataCount *int
	for _, s := range secs {
		if !s.topLevel {
			continue
		}
		switch strings.ToLower(s.name) {
		case "[sub type]":
			for _, t := range s.values(tokens) {
				if t.Type == pvf.TokenInt || t.Type == pvf.TokenIntEx {
					v := t.Int32()
					subType = &v
					break
				}
			}
		case "[int data]":
			n := 0
			for _, t := range s.values(tokens) {
				if t.Type == pvf.TokenInt || t.Type == pvf.TokenIntEx {
					n++
				}
			}
			intDataCount = &n
		}
	}
	if subType != nil && *subType == 5 && intDataCount != nil && *intDataCount != 3 {
		return []finding{{
			severity: SeverityError,
			code:     IssueQuestFormat,
			key:      fmt.Sprintf("qst_sub5_intdata:%d", *intDataCount),
			message:  fmt.Sprintf("quest [sub type] 5 requires exactly 3 integers in [int data] (dungeon_id, difficulty, party_size), got %d (multi-dungeon rows cause Loading Quests Fail; split into separate .qst files)", *intDataCount),
		}}
	}
	return nil
}

func inspectGradeTables(p string, tokens []pvf.Token, secs []section) []finding {
	if !strings.EqualFold(path.Ext(p), ".etc") {
		return nil
	}
	var out []finding

	for _, s := range secs {
		if !strings.EqualFold(s.name, "[emblem compound result]") {
			continue
		}
		var ints []int32
		for _, t := range s.values(tokens) {
			if t.Type == pvf.TokenInt || t.Type == pvf.TokenIntEx {
				ints = append(ints, t.Int32())
			}
		}
		if len(ints) >= 6 && len(ints)%6 == 0 {
			seen := make(map[int32]bool)
			for i := 0; i < len(ints); i += 6 {
				g := ints[i]
				if seen[g] {
					out = append(out, finding{
						severity: SeverityError,
						code:     IssueDuplicateGrade,
						key:      fmt.Sprintf("emblem_grade:%d", g),
						message:  fmt.Sprintf("[emblem compound result] has duplicate grade %d (column 1 is a unique grade key, not weight; duplicate grade causes server startup failure)", g),
					})
				}
				seen[g] = true
			}
		}
	}

	avatarGrades := make(map[int32]string)
	for _, s := range secs {
		low := strings.ToLower(s.name)
		if low != "[avatar convert result]" && low != "[rare avatar convert result]" {
			continue
		}
		var ints []int32
		for _, t := range s.values(tokens) {
			if t.Type == pvf.TokenInt || t.Type == pvf.TokenIntEx {
				ints = append(ints, t.Int32())
			}
		}
		if len(ints) > 0 {
			g := ints[0]
			if prev, dup := avatarGrades[g]; dup {
				out = append(out, finding{
					severity: SeverityError,
					code:     IssueDuplicateGrade,
					key:      fmt.Sprintf("avatar_grade:%d", g),
					message:  fmt.Sprintf("%s reuses grade %d already defined in %s (duplicate grade causes server startup failure)", s.name, g, prev),
				})
			} else {
				avatarGrades[g] = s.name
			}
		}
	}
	return out
}

func inspectNutBraces(text string) []finding {
	depth := 0
	line := 1
	inLineComment := false
	inBlockComment := false
	inString := byte(0)
	verbatim := false

	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '\n' {
			line++
			inLineComment = false
			if !verbatim {
				inString = 0
			}
			continue
		}
		if inLineComment {
			continue
		}
		if inBlockComment {
			if c == '*' && i+1 < len(text) && text[i+1] == '/' {
				inBlockComment = false
				i++
			}
			continue
		}
		if inString != 0 {
			if verbatim {
				if c == '"' {
					if i+1 < len(text) && text[i+1] == '"' {
						i++
					} else {
						inString = 0
						verbatim = false
					}
				}
				continue
			}
			if c == '\\' {
				i++
				continue
			}
			if c == inString {
				inString = 0
			}
			continue
		}
		if c == '/' && i+1 < len(text) {
			if text[i+1] == '/' {
				inLineComment = true
				i++
				continue
			}
			if text[i+1] == '*' {
				inBlockComment = true
				i++
				continue
			}
		}
		if c == '@' && i+1 < len(text) && text[i+1] == '"' {
			inString = '"'
			verbatim = true
			i++
			continue
		}
		if c == '"' || c == '\'' {
			inString = c
			continue
		}
		switch c {
		case '{':
			depth++
		case '}':
			depth--
			if depth < 0 {
				return []finding{{
					severity: SeverityError,
					code:     IssueNutSyntax,
					key:      "nut_extra_close_brace",
					message:  fmt.Sprintf("unmatched closing '}' at line %d in .nut script", line),
				}}
			}
		}
	}
	if depth > 0 {
		return []finding{{
			severity: SeverityError,
			code:     IssueNutSyntax,
			key:      "nut_unclosed_brace",
			message:  fmt.Sprintf("%d unclosed '{' brace(s) in .nut script", depth),
		}}
	}
	return nil
}

type SectionSummary struct {
	Name       string `json:"name"`
	Occurrence int    `json:"occurrence,omitempty"`
	Closed     bool   `json:"closed,omitempty"`
	Tokens     int    `json:"tokens"`
	Preview    string `json:"preview,omitempty"`
}

type DuplicateSectionInfo struct {
	Section  string   `json:"section"`
	Count    int      `json:"count"`
	Behavior string   `json:"behavior"`
	Values   []string `json:"values,omitempty"`
}

var lastWinsTags = map[string]bool{
	"[need material]":             true,
	"[price]":                     true,
	"[repair price]":              true,
	"[sell price]":                true,
	"[name]":                      true,
	"[name2]":                     true,
	"[basic explain]":             true,
	"[detail explain]":            true,
	"[flavor text]":               true,
	"[grade]":                     true,
	"[rarity]":                    true,
	"[minimum level]":             true,
	"[attach type]":               true,
	"[creation rate]":             true,
	"[stack limit]":               true,
	"[cool time]":                 true,
	"[cooltime]":                  true,
	"[booster selection num]":     true,
	"[equipment physical attack]": true,
	"[equipment magical attack]":  true,
}

func InspectScriptSections(raw []byte, st *pvf.StringTable, sv *pvf.StringView) ([]SectionSummary, []DuplicateSectionInfo) {
	if !pvf.IsBinaryScript(raw) {
		return nil, nil
	}
	tokens, _, err := decodeScript(raw)
	if err != nil {
		return nil, nil
	}
	str := tableStr(st)
	secs, _ := parseSections(tokens, str)

	var outline []SectionSummary
	counts := make(map[string]int)
	dupOrder := []string{}
	dupVals := make(map[string][]string)
	dupDisplay := make(map[string]string)

	for _, s := range secs {
		if !s.topLevel {
			continue
		}
		key := strings.ToLower(s.name)
		counts[key]++
		if counts[key] == 1 {
			dupDisplay[key] = s.name
		} else if counts[key] == 2 {
			dupOrder = append(dupOrder, key)
		}
		vals := s.values(tokens)
		preview := strings.TrimSpace(strings.ReplaceAll(renderTokens(vals, str, sv), "\r\n", " "))
		if rs := []rune(preview); len(rs) > 80 {
			preview = string(rs[:80]) + "..."
		}
		dupVals[key] = append(dupVals[key], preview)
		outline = append(outline, SectionSummary{
			Name:       s.name,
			Occurrence: counts[key],
			Closed:     s.closed,
			Tokens:     len(vals),
			Preview:    preview,
		})
	}

	var dups []DuplicateSectionInfo
	for _, k := range dupOrder {
		behavior := "repeatable"
		if lastWinsTags[k] {
			behavior = "last_wins"
		}
		vals := dupVals[k]
		if len(vals) > 5 {
			vals = vals[:5]
		}
		dups = append(dups, DuplicateSectionInfo{
			Section:  dupDisplay[k],
			Count:    counts[k],
			Behavior: behavior,
			Values:   vals,
		})
	}
	return outline, dups
}

type TagSample struct {
	Path  string `json:"path"`
	Value string `json:"value"`
}

type TagProfile struct {
	Tag           string         `json:"tag"`
	Ext           string         `json:"ext,omitempty"`
	SampledFiles  int            `json:"sampled_files"`
	FileCount     int            `json:"file_count"`
	ClosedCount   int            `json:"closed_count"`
	OpenCount     int            `json:"open_count"`
	Repeatable    bool           `json:"repeatable"`
	ArgCounts     map[string]int `json:"arg_counts,omitempty"`
	TypeSignature string         `json:"type_signature,omitempty"`
	Samples       []TagSample    `json:"samples,omitempty"`
}

func (w *Workspace) SampleTagProfile(tag, ext string) TagProfile {
	normTag := strings.ToLower(strings.TrimSpace(tag))
	if normTag != "" && !strings.HasPrefix(normTag, "[") {
		normTag = "[" + normTag + "]"
	}
	normExt := strings.ToLower(strings.TrimSpace(ext))
	if normExt != "" && !strings.HasPrefix(normExt, ".") {
		normExt = "." + normExt
	}

	var candidates []*pvf.Entry
	for _, e := range w.base.Entries() {
		pe := strings.ToLower(path.Ext(e.Path))
		if normExt != "" {
			if pe == normExt {
				candidates = append(candidates, e)
			}
		} else if pe == ".equ" || pe == ".stk" || pe == ".skl" || pe == ".qst" || pe == ".mob" || pe == ".npc" || pe == ".etc" || pe == ".apd" || pe == ".obj" || pe == ".shp" {
			candidates = append(candidates, e)
		}
	}

	prof := TagProfile{
		Tag:       normTag,
		Ext:       normExt,
		ArgCounts: make(map[string]int),
	}
	if len(candidates) == 0 || normTag == "" {
		return prof
	}

	str := tableStr(w.base.StringTable())
	sv := w.StringView()
	step := max(1, len(candidates)/tagSampleFiles)
	sigCount := make(map[string]int)

	for i := 0; i < len(candidates); i += step {
		prof.SampledFiles++
		raw, err := w.base.ReadEntry(candidates[i])
		if err != nil || !pvf.IsBinaryScript(raw) {
			continue
		}
		tokens, _, err := decodeScript(raw)
		if err != nil {
			continue
		}
		secs, _ := parseSections(tokens, str)
		inFile := 0
		for _, s := range secs {
			if !strings.EqualFold(s.name, normTag) {
				continue
			}
			inFile++
			if s.closed {
				prof.ClosedCount++
			} else {
				prof.OpenCount++
			}
			vals := s.values(tokens)
			prof.ArgCounts[strconv.Itoa(len(vals))]++
			sigCount[tokenTypeSignature(vals)]++
			if len(prof.Samples) < 3 && inFile == 1 {
				v := strings.TrimSpace(strings.ReplaceAll(renderTokens(vals, str, sv), "\r\n", " "))
				if rs := []rune(v); len(rs) > 120 {
					v = string(rs[:120]) + "..."
				}
				prof.Samples = append(prof.Samples, TagSample{Path: candidates[i].Path, Value: v})
			}
		}
		if inFile > 0 {
			prof.FileCount++
		}
		if inFile > 1 {
			prof.Repeatable = true
		}
	}
	if len(prof.ArgCounts) == 0 {
		prof.ArgCounts = nil
	}
	bestSig, bestN := "", 0
	for sig, n := range sigCount {
		if n > bestN {
			bestSig, bestN = sig, n
		}
	}
	prof.TypeSignature = bestSig
	return prof
}

func tokenTypeSignature(vals []pvf.Token) string {
	if len(vals) == 0 {
		return "(flag/empty)"
	}
	limit := min(len(vals), 8)
	parts := make([]string, 0, limit)
	for _, t := range vals[:limit] {
		switch t.Type {
		case pvf.TokenInt, pvf.TokenIntEx:
			parts = append(parts, "int")
		case pvf.TokenFloat:
			parts = append(parts, "float")
		case pvf.TokenString, pvf.TokenStringLink:
			parts = append(parts, "string")
		case pvf.TokenSection:
			parts = append(parts, "section")
		default:
			parts = append(parts, "tok")
		}
	}
	if len(vals) > limit {
		parts = append(parts, fmt.Sprintf("...(%d)", len(vals)))
	}
	return strings.Join(parts, ", ")
}
