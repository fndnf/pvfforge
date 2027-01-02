package workspace

import (
	"fmt"
	"path"
	"strings"
	"unicode"

	"pvfforge/internal/pvf"
)

const (
	SeverityError   = "error"
	SeverityWarning = "warning"
)

const (
	IssueRead               = "unreadable"
	IssueSyntax             = "syntax"
	IssueLstDuplicate       = "lst_duplicate"
	IssueLstMissing         = "lst_missing"
	IssueStringIndex        = "string_index"
	IssueEncoding           = "encoding"
	IssueSharedCode         = "shared_code"
	IssuePreExisting        = "pre_existing"
	IssueStringMissing      = "missing_string"
	IssueQuestFormat        = "quest_format"
	IssueDuplicateGrade     = "duplicate_grade"
	IssueNutSyntax          = "nut_syntax"
	IssueCollapsedNewlines  = "collapsed_newlines"
	IssueCompressedNut      = "compressed_nut"
	IssueBacktickUnbalanced = "backtick_unbalanced"
	IssueColumnMismatch     = "column_mismatch"
	IssueANIFormat          = "ani_format"
)

type ValidationIssue struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Path     string `json:"path"`
	Message  string `json:"message"`
}

type ValidationReport struct {
	OK       bool              `json:"ok"`
	Checked  int               `json:"checked"`
	Errors   int               `json:"errors"`
	Warnings int               `json:"warnings"`
	Issues   []ValidationIssue `json:"issues,omitempty"`
}

func (r *ValidationReport) add(severity, code, path, format string, args ...any) {
	if severity == SeverityError {
		r.Errors++
	} else {
		r.Warnings++
	}
	r.Issues = append(r.Issues, ValidationIssue{severity, code, path, fmt.Sprintf(format, args...)})
}

type finding struct {
	severity string
	code     string
	key      string
	message  string
}

func (w *Workspace) Validate() ValidationReport {
	w.opMu.RLock()
	defer w.opMu.RUnlock()
	return w.validate()
}

func (w *Workspace) validate() ValidationReport {
	var r ValidationReport
	deleted := make(map[string]bool)
	for _, p := range sortedKeys(w.files) {
		f := w.files[p]
		r.Checked++
		if f.Action == ActionDelete {
			deleted[p] = true
			continue
		}
		raw, err := w.readStaged(f)
		if err != nil {
			r.add(SeverityError, IssueRead, p, "%v", err)
			continue
		}
		var baseline []byte
		if f.Action == ActionModify {
			baseline, _ = w.base.ReadFile(p)
		} else if f.OriginHash != "" {
			baseline, _ = w.readBlob(f.OriginHash)
		}
		w.report(&r, p, w.inspect(p, raw, baseline, false), w.inspect(p, baseline, nil, true))
		if msg := w.aniFormatProblem(p, raw); msg != "" {
			r.add(SeverityError, IssueANIFormat, p, "%s", msg)
		} else if isANI(p) && pvf.IsBinaryScript(raw) && !w.isNkpi() {
			r.add(SeverityWarning, IssuePreExisting, p, "the original PVF already stores this animation as a token script, so the format was kept; if the client crashes on it, delete the file and stage its text again to convert it")
		}
	}
	if len(deleted) > 0 {
		w.checkDanglingRegistrations(&r, deleted)
	}
	r.OK = r.Errors == 0
	return r
}

func (w *Workspace) report(r *ValidationReport, p string, found, baseline []finding) {
	known := make(map[string]int)
	for _, f := range baseline {
		known[f.key]++
	}
	inherited := 0
	var example string
	for _, f := range found {
		if known[f.key] > 0 {
			known[f.key]--
			if inherited == 0 {
				example = f.message
			}
			inherited++
			continue
		}
		r.add(f.severity, f.code, p, "%s", f.message)
	}
	if inherited > 0 {
		r.add(SeverityWarning, IssuePreExisting, p, "the original file already has %d defect(s), e.g. %s", inherited, example)
	}
}

func (w *Workspace) inspect(p string, raw, baseline []byte, asBaseline bool) []finding {
	if len(raw) == 0 {
		return nil
	}
	var out []finding
	if pvf.IsBinaryScript(raw) {
		out = w.inspectScript(p, raw, baseline)
	} else {
		out = w.inspectText(p, raw, baseline)
	}
	if strings.HasSuffix(p, ".lst") {
		out = append(out, w.inspectLst(p, raw, asBaseline)...)
	}
	return out
}

func (w *Workspace) inspectScript(p string, raw, baseline []byte) []finding {
	tokens, tail, err := decodeScript(raw)
	if err != nil {
		return []finding{{SeverityError, IssueSyntax, "decode", err.Error()}}
	}
	var out []finding
	add := func(severity, code, key, format string, args ...any) {
		out = append(out, finding{severity, code, key, fmt.Sprintf(format, args...)})
	}
	if len(tail) > 0 {
		add(SeverityError, IssueSyntax, "tail", "%d stray byte(s) after the last token", len(tail))
	}

	str := tableStr(w.st)
	checked := make(map[uint32]bool)
	for i, t := range tokens {
		switch {
		case t.Type < pvf.TokenInt || t.Type > pvf.TokenStringLink:
			add(SeverityError, IssueSyntax, fmt.Sprintf("type:%d", t.Type), "token %d has unknown type %d", i, t.Type)
		case t.Type == pvf.TokenStringLinkIndex:
			if i+1 >= len(tokens) || tokens[i+1].Type != pvf.TokenStringLink {
				add(SeverityError, IssueSyntax, "link", "token %d: string link index without its key", i)
				break
			}
			if key, ok := str(tokens[i+1].Value); ok {
				if _, ok := w.sv.Lookup(int(t.Int32()), key); !ok {
					add(SeverityWarning, IssueStringMissing, fmt.Sprintf("str:%d:%s", t.Int32(), key),
						"localized string <%d::%s> is not defined in any .str file", t.Int32(), key)
				}
			}
		case hasStringIndex(t.Type):
			if w.isNkpi() && t.Value == pvf.NkpiEmptyString {
				break
			}
			s, ok := str(t.Value)
			if !ok {
				add(SeverityError, IssueStringIndex, fmt.Sprintf("idx:%d", t.Value),
					"token %d refers to string %d, but the string table has %d entries", i, t.Value, w.st.Count())
				break
			}
			if checked[t.Value] {
				break
			}
			checked[t.Value] = true
			if int(t.Value) >= w.baseInfo.StringCount {
				if err := checkEncodable(s, w.base.Encoding()); err != nil {
					add(SeverityError, IssueEncoding, "enc:"+s, "%v", err)
				}
			} else if strings.ContainsRune(s, unicode.ReplacementChar) {

				add(SeverityWarning, IssueEncoding, fmt.Sprintf("lossy:%d", t.Value), "string %d (%s) does not decode cleanly", t.Value, quoteShort(s))
			}
		}
	}

	secs, orphans := parseSections(tokens, str)
	out = append(out, w.inspectSectionBalance(p, secs, orphans, baseline, str)...)

	out = append(out, inspectQuestSemantics(p, tokens, secs)...)
	out = append(out, inspectGradeTables(p, tokens, secs)...)
	out = append(out, inspectIndependentDrop(p, tokens, secs)...)
	return out
}

func splitTags(secs []section) (closed, open map[string]bool) {
	closed, open = make(map[string]bool), make(map[string]bool)
	for _, s := range secs {
		if s.closed {
			closed[s.name] = true
		} else {
			open[s.name] = true
		}
	}
	return closed, open
}

type tagStat struct{ closed, open int }

const tagSampleFiles = 400

func (w *Workspace) tagStat(ext, name string) tagStat {
	w.cacheMu.Lock()
	defer w.cacheMu.Unlock()
	stats, ok := w.tagStats[ext]
	if !ok {
		stats = w.sampleTags(ext)
		if w.tagStats == nil {
			w.tagStats = make(map[string]map[string]tagStat)
		}
		w.tagStats[ext] = stats
	}
	return stats[name]
}

func (w *Workspace) sampleTags(ext string) map[string]tagStat {
	var candidates []*pvf.Entry
	for _, e := range w.base.Entries() {
		if path.Ext(e.Path) == ext {
			candidates = append(candidates, e)
		}
	}
	stats := make(map[string]tagStat)
	str := tableStr(w.base.StringTable())
	step := max(1, len(candidates)/tagSampleFiles)
	for i := 0; i < len(candidates); i += step {
		raw, err := w.base.ReadEntry(candidates[i])
		if err != nil || !pvf.IsBinaryScript(raw) {
			continue
		}
		tokens, _, err := decodeScript(raw)
		if err != nil {
			continue
		}
		secs, _ := parseSections(tokens, str)
		for _, s := range secs {
			st := stats[s.name]
			if s.closed {
				st.closed++
			} else {
				st.open++
			}
			stats[s.name] = st
		}
	}
	return stats
}

func (w *Workspace) inspectText(p string, raw, baseline []byte) []finding {
	if isBinaryAsset(raw) {
		return nil
	}
	archiveEnc := w.base.Encoding()
	enc, clean := pvf.DetectTextEncoding(raw, archiveEnc)
	severity := SeverityWarning
	if isKnownTextFile(p) {
		severity = SeverityError
	}
	if !clean {
		return []finding{{severity, IssueEncoding, "undecodable", fmt.Sprintf("content is not valid %s text", archiveEnc)}}
	}
	var out []finding
	if enc != archiveEnc {
		sameAsBase := false
		if len(baseline) > 0 {
			if was, ok := pvf.DetectTextEncoding(baseline, archiveEnc); ok && was == enc {
				sameAsBase = true
			}
		}
		if !sameAsBase {
			out = append(out, finding{severity, IssueEncoding, "foreign:" + string(enc),
				fmt.Sprintf("content is encoded as %s but the archive uses %s", enc, archiveEnc)})
		}
	}
	if strings.HasSuffix(strings.ToLower(p), ".nut") {
		txt, _ := pvf.DecodeText(raw, enc)
		out = append(out, inspectNutBraces(txt)...)
	}
	return out
}

func (w *Workspace) inspectLst(p string, raw []byte, asBaseline bool) []finding {
	d, err := parseLst(p, raw, w.base.Encoding(), tableStr(w.st))
	if err != nil {
		return []finding{{SeverityError, IssueSyntax, "lst", err.Error()}}
	}
	exists := w.Has
	if asBaseline {
		exists = w.base.Has
	}
	var out []finding
	count := make(map[int32]int)
	for _, e := range d.entries() {
		count[e.Code]++
		if n := count[e.Code]; n > 1 {
			out = append(out, finding{SeverityError, IssueLstDuplicate, fmt.Sprintf("dup:%d", e.Code),
				fmt.Sprintf("code %d is registered more than once (%q)", e.Code, e.RelPath)})
		}
		if !exists(e.FullPath) {
			out = append(out, finding{SeverityError, IssueLstMissing, fmt.Sprintf("missing:%d:%s", e.Code, e.FullPath),
				fmt.Sprintf("code %d points to %q, which does not exist", e.Code, e.FullPath)})
		}
	}
	if shared := sharedIDRegistry(p); shared != "" && exists(shared) {
		read := w.ReadFile
		if asBaseline {
			read = w.base.ReadFile
		}
		if otherRaw, err := read(shared); err == nil {
			if other, err := parseLst(shared, otherRaw, w.base.Encoding(), tableStr(w.st)); err == nil {
				for _, e := range d.entries() {
					code := e.Code
					if _, clash := other.byCode[code]; clash && count[code] > 0 {
						count[code] = 0
						out = append(out, finding{SeverityError, IssueSharedCode, fmt.Sprintf("shared:%d", code),
							fmt.Sprintf("code %d is also registered in %q (equipment and stackable share item ID space)", code, shared)})
					}
				}
			}
		}
	}
	return out
}

func (w *Workspace) checkDanglingRegistrations(r *ValidationReport, deleted map[string]bool) {
	idx, err := w.registryIndex()
	if err != nil {
		r.add(SeverityWarning, IssueRead, "", "registrations of deleted files were not checked: %v", err)
		return
	}
	for _, reg := range idx.Registries() {
		if _, staged := w.files[reg.LstPath]; staged {
			continue
		}
		for _, e := range reg.Entries {
			if deleted[e.FullPath] {
				r.add(SeverityError, IssueLstMissing, reg.LstPath, "code %d still points to deleted file %q", e.Code, e.FullPath)
			}
		}
	}
}
