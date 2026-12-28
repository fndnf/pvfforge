package workspace

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"pvfforge/internal/pvf"
)

const (
	maxTableScanLines    = 500
	maxColumnDriftIssues = 40
)

var (
	compressedKeywordLineRe = regexp.MustCompile(`[:;]\s*(?:local|let|const|var|return|throw|if|while|switch)\b`)
	compressedMemberCallRe  = regexp.MustCompile(`\b[A-Za-z_]\w*\.[A-Za-z_]\w*\s*\(`)
)

type textLintIssue struct {
	Line   int
	Code   string
	Detail string
}

func CheckProposedText(filePath, beforeText, afterText string) *GuardError {
	if beforeText == afterText {
		return nil
	}
	norm := pvf.NormalizePath(filePath)
	isNut := strings.HasSuffix(norm, ".nut")

	if len(afterText) > 300 && !strings.Contains(afterText, "\n") &&
		(len(beforeText) <= 300 || strings.Contains(beforeText, "\n")) {
		return &GuardError{
			Code: IssueCollapsedNewlines,
			Message: fmt.Sprintf("guard rejected %q: entire file (%d bytes) has no newlines; preserve normal line breaks instead of collapsing onto one line",
				norm, len(afterText)),
		}
	}

	if isNut {
		if msg := findNewCompressedNutLine(beforeText, afterText); msg != "" {
			return &GuardError{
				Code:    IssueCompressedNut,
				Message: fmt.Sprintf("guard rejected %q: %s", norm, msg),
			}
		}
	}

	beforeIssues := lintText(norm, beforeText, isNut)
	afterIssues := lintText(norm, afterText, isNut)

	beforeCounts := make(map[string]int, len(beforeIssues))
	for _, iss := range beforeIssues {
		beforeCounts[iss.Code]++
	}
	afterByCode := make(map[string][]textLintIssue)
	var codeOrder []string
	for _, iss := range afterIssues {
		if _, seen := afterByCode[iss.Code]; !seen {
			codeOrder = append(codeOrder, iss.Code)
		}
		afterByCode[iss.Code] = append(afterByCode[iss.Code], iss)
	}

	var firstCode string
	var details []string
	for _, code := range codeOrder {
		list := afterByCode[code]
		excess := len(list) - beforeCounts[code]
		if excess <= 0 {
			continue
		}
		if firstCode == "" {
			firstCode = code
		}
		limit := min(excess, 3)
		for _, iss := range list[:limit] {
			if iss.Line > 0 {
				details = append(details, fmt.Sprintf("line %d: %s", iss.Line, iss.Detail))
			} else {
				details = append(details, iss.Detail)
			}
			if len(details) >= 3 {
				break
			}
		}
		if len(details) >= 3 {
			break
		}
	}
	if len(details) == 0 {
		return nil
	}
	return &GuardError{
		Code:    firstCode,
		Message: fmt.Sprintf("guard rejected %q: %s", norm, strings.Join(details, "; ")),
	}
}

func lintText(norm, text string, isNut bool) []textLintIssue {
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	var issues []textLintIssue

	if !isNut {
		checkOrphanCloseTagLines(lines, &issues)
		if !isIndependentDropPath(norm) && !isEquipmentPartSetPath(norm) {
			checkColumnDrift(lines, &issues)
		}
		if n := strings.Count(text, "`"); n%2 != 0 {
			issues = append(issues, textLintIssue{
				Line:   0,
				Code:   IssueBacktickUnbalanced,
				Detail: fmt.Sprintf("odd number of backticks (%d): a multiline `...` string literal was cut open; edit or remove the entire `...` span together", n),
			})
		}
	}
	return issues
}

func findNewCompressedNutLine(before, after string) string {
	beforeLines := make(map[string]int)
	for _, raw := range strings.Split(strings.ReplaceAll(before, "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(raw); t != "" {
			beforeLines[t]++
		}
	}
	for i, raw := range strings.Split(strings.ReplaceAll(after, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(raw)
		if t == "" || !looksLikeCompressedNutLine(t) {
			continue
		}
		if beforeLines[t] > 0 {
			beforeLines[t]--
			continue
		}
		preview := t
		if rs := []rune(preview); len(rs) > 60 {
			preview = string(rs[:60]) + "..."
		}
		return fmt.Sprintf("line %d compresses multiple Squirrel statements onto one line (%d chars): %s — split statements onto separate lines with normal indentation",
			i+1, len(t), preview)
	}
	return ""
}

func looksLikeCompressedNutLine(trimmed string) bool {
	if strings.HasPrefix(trimmed, "for (") || strings.HasPrefix(trimmed, "for(") {
		return false
	}
	n := len(trimmed)
	if n >= 160 && strings.Contains(trimmed, "{") && strings.Contains(trimmed, "}") && strings.Count(trimmed, ";") >= 3 {
		return true
	}
	if n >= 70 {
		if compressedKeywordLineRe.MatchString(trimmed) {
			return true
		}
		if compressedMemberCallRe.MatchString(trimmed) && strings.Contains(trimmed, ";") {
			return true
		}
	}
	return false
}

func checkOrphanCloseTagLines(lines []string, issues *[]textLintIssue) {
	opened := make(map[string]bool)
	for _, raw := range lines {
		t := strings.TrimSpace(raw)
		if len(t) >= 3 && t[0] == '[' && t[len(t)-1] == ']' && t[1] != '/' && !strings.ContainsAny(t[1:len(t)-1], "[]") {
			if name := strings.ToLower(strings.TrimSpace(t[1 : len(t)-1])); name != "" {
				opened[name] = true
			}
		}
	}
	for i, raw := range lines {
		t := strings.TrimSpace(raw)
		if len(t) < 4 || !strings.HasPrefix(t, "[/") || t[len(t)-1] != ']' || strings.ContainsAny(t[2:len(t)-1], "[]") {
			continue
		}
		name := strings.TrimSpace(t[2 : len(t)-1])
		if name != "" && !opened[strings.ToLower(name)] {
			*issues = append(*issues, textLintIssue{
				Line:   i + 1,
				Code:   IssueSyntax,
				Detail: fmt.Sprintf("[/%s] has no matching [%s] opening tag", name, name),
			})
		}
	}
}

func isIndependentDropPath(norm string) bool {
	return strings.EqualFold(norm, "etc/independent_drop.etc")
}

func isEquipmentPartSetPath(norm string) bool {
	return strings.EqualFold(norm, "etc/equipmentpartset.etc")
}

func checkColumnDrift(lines []string, issues *[]textLintIssue) {
	limit := min(len(lines), maxTableScanLines)
	type rowCols struct {
		line int
		cols int
	}
	var rows []rowCols
	freq := make(map[int]int)
	for i := 0; i < limit; i++ {
		line := strings.TrimRight(lines[i], "\r")
		if line == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		cols := strings.Count(line, "\t") + 1
		if cols >= 2 {
			rows = append(rows, rowCols{line: i + 1, cols: cols})
			freq[cols]++
		}
	}
	if len(rows) < 10 {
		return
	}
	dominantCols, dominantCount := 0, 0
	for c, n := range freq {
		if n > dominantCount || (n == dominantCount && c > dominantCols) {
			dominantCols, dominantCount = c, n
		}
	}
	outliers := len(rows) - dominantCount
	if outliers == 0 || float64(outliers)/float64(len(rows)) > 0.1 {
		return
	}
	added := 0
	for _, r := range rows {
		if r.cols != dominantCols && added < maxColumnDriftIssues {
			*issues = append(*issues, textLintIssue{
				Line:   r.line,
				Code:   IssueColumnMismatch,
				Detail: fmt.Sprintf("row has %d tab-separated columns, while the table normally has %d columns", r.cols, dominantCols),
			})
			added++
		}
	}
}

func inspectIndependentDrop(p string, tokens []pvf.Token, secs []section) []finding {
	if !isIndependentDropPath(pvf.NormalizePath(p)) {
		return nil
	}
	var out []finding

	for _, s := range secs {
		low := strings.ToLower(s.name)
		if low == "[list]" {
			n := 0
			for _, t := range s.values(tokens) {
				if t.Type == pvf.TokenInt || t.Type == pvf.TokenIntEx {
					n++
				}
			}
			if n > 0 && n != 1 && n%2 != 0 {
				out = append(out, finding{
					severity: SeverityError,
					code:     IssueColumnMismatch,
					key:      fmt.Sprintf("inddrop_list:%d", n),
					message:  fmt.Sprintf("[list] in etc/independent_drop.etc must contain pairs of (item_code, weight) or 1 ref ID, got %d integer(s)", n),
				})
			}
			continue
		}
		if low != "[independent drop]" {
			continue
		}

		nested := make([]section, 0)
		for _, sub := range secs {
			if sub.start > s.start && sub.end <= s.end {
				nested = append(nested, sub)
			}
		}
		inNested := func(pos int) bool {
			for _, sub := range nested {
				if pos >= sub.start && pos < sub.end {
					return true
				}
			}
			return false
		}
		end := s.end
		if s.closed {
			end--
		}
		runInts := 0
		ruleBlock := 0
		flushRun := func() {
			if runInts > 0 {
				if runInts%17 != 0 {
					out = append(out, finding{
						severity: SeverityError,
						code:     IssueColumnMismatch,
						key:      fmt.Sprintf("inddrop_rule:%d:%d", ruleBlock, runInts%17),
						message:  fmt.Sprintf("[independent drop] rule block #%d has %d integer(s), which is not a multiple of 17 columns", ruleBlock+1, runInts),
					})
				}
				ruleBlock++
				runInts = 0
			}
		}
		for pos := s.start + 1; pos < end; pos++ {
			if inNested(pos) {
				flushRun()
				continue
			}
			t := tokens[pos]
			if t.Type == pvf.TokenInt || t.Type == pvf.TokenIntEx {
				runInts++
			}
		}
		flushRun()
	}
	return out
}

func (w *Workspace) inspectSectionBalance(p string, secs []section, orphans []string, baseline []byte, baseStr strFunc) []finding {
	var out []finding
	for _, name := range orphans {
		out = append(out, finding{
			severity: SeverityError,
			code:     IssueSyntax,
			key:      "orphan:" + name,
			message:  fmt.Sprintf("closing tag %s has no matching opening tag", name),
		})
	}
	closedHere, _ := splitTags(secs)
	var closedBefore, openBefore map[string]bool
	if pvf.IsBinaryScript(baseline) {
		if bt, _, err := decodeScript(baseline); err == nil {
			bs, _ := parseSections(bt, baseStr)
			closedBefore, openBefore = splitTags(bs)
		}
	}
	ext := path.Ext(p)
	for _, s := range secs {
		if s.closed {
			continue
		}
		stat := w.tagStat(ext, s.name)
		usuallyClosed := stat.closed > 0 && stat.open*10 <= stat.closed
		paired := closedHere[s.name] || closedBefore[s.name]
		switch {
		case usuallyClosed, closedBefore[s.name] && !openBefore[s.name], paired && !openBefore[s.name] && stat.open == 0:
			out = append(out, finding{
				severity: SeverityError,
				code:     IssueSyntax,
				key:      "open:" + s.name,
				message:  fmt.Sprintf("section %s is not closed by [/%s", s.name, s.name[min(1, len(s.name)):]),
			})
		case paired:
			out = append(out, finding{
				severity: SeverityWarning,
				code:     IssueSyntax,
				key:      "open:" + s.name,
				message:  fmt.Sprintf("section %s is closed elsewhere in this file but not here", s.name),
			})
		}
	}
	return out
}
