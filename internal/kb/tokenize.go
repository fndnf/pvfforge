package kb

import (
	"regexp"
	"strings"
	"unicode"
)

var stopTerms = map[string]struct{}{
	"怎么": {}, "如何": {}, "什么": {}, "哪些": {}, "为什么": {}, "请问": {}, "求助": {}, "有没有": {},
	"一下": {}, "一个": {}, "可以": {}, "能否": {}, "哪里": {}, "多少": {}, "关于": {}, "教程": {}, "方法": {},
}

var chunkRe = regexp.MustCompile(`[\x{4e00}-\x{9fff}]+|[A-Za-z0-9_.\-/]+`)
var subTokRe = regexp.MustCompile(`[._\-/]+`)

func TokenizeForFTS(text string) string {
	if text == "" {
		return ""
	}
	chunks := chunkRe.FindAllString(strings.ToLower(text), -1)
	if len(chunks) == 0 {
		return ""
	}
	tokens := make([]string, 0, len(chunks)*2)
	for _, chunk := range chunks {
		runes := []rune(chunk)
		if isCJK(runes[0]) {
			n := len(runes)
			if n == 1 {
				tokens = append(tokens, chunk)
			} else {
				for i := 0; i+1 < n; i++ {
					tokens = append(tokens, string(runes[i:i+2]))
				}
				if n > 2 && n <= 6 {
					tokens = append(tokens, chunk)
				}
			}
			continue
		}
		clean := strings.Trim(chunk, ".-/")
		if clean == "" {
			continue
		}
		tokens = append(tokens, clean)
		if strings.ContainsAny(clean, "._-/") {
			for _, part := range subTokRe.Split(clean, -1) {
				if part != "" && part != clean {
					tokens = append(tokens, part)
				}
			}
		}
	}
	return strings.Join(tokens, " ")
}

type ftsMode int

const (
	modeAnd ftsMode = iota
	modeOr
)

func isCJK(r rune) bool { return r >= 0x4e00 && r <= 0x9fff }

func bigrams(runes []rune) []string {
	out := make([]string, 0, len(runes)-1)
	for i := 0; i+1 < len(runes); i++ {
		out = append(out, string(runes[i:i+2]))
	}
	return out
}

func queryTermToFTSTokens(term string) []string {
	var toks []string
	for _, chunk := range chunkRe.FindAllString(strings.ToLower(term), -1) {
		runes := []rune(chunk)
		if isCJK(runes[0]) {
			if len(runes) <= 6 {
				toks = append(toks, chunk)
			} else {
				toks = append(toks, bigrams(runes)...)
			}
			continue
		}
		if clean := strings.Trim(chunk, ".-/"); clean != "" {
			toks = append(toks, clean)
		}
	}
	return toks
}

func splitQuery(raw string) []string {
	return strings.FieldsFunc(raw, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(",，。？?!！、；;：:", r)
	})
}

func quoteFTS(tok string) string {
	return `"` + strings.ReplaceAll(tok, `"`, "") + `"`
}

func buildFTSQuery(raw string, mode ftsMode) (string, []string) {
	parts := splitQuery(raw)
	var terms, andGroups, orTokens []string
	seenOr := make(map[string]struct{})
	addOr := func(tok string) {
		q := quoteFTS(tok)
		if _, dup := seenOr[q]; !dup {
			seenOr[q] = struct{}{}
			orTokens = append(orTokens, q)
		}
	}

	for _, part := range parts {
		if mode == modeOr && len(parts) > 1 {
			if _, stop := stopTerms[part]; stop {
				continue
			}
		}
		toks := queryTermToFTSTokens(part)
		if len(toks) == 0 {
			continue
		}
		terms = append(terms, part)

		quoted := make([]string, len(toks))
		for i, t := range toks {
			quoted[i] = quoteFTS(t)
		}
		if len(quoted) == 1 {
			andGroups = append(andGroups, quoted[0])
		} else {
			andGroups = append(andGroups, "("+strings.Join(quoted, " AND ")+")")
		}

		for _, chunk := range chunkRe.FindAllString(strings.ToLower(part), -1) {
			runes := []rune(chunk)
			switch {
			case isCJK(runes[0]) && len(runes) == 1:
				addOr(chunk)
			case isCJK(runes[0]):
				for _, bg := range bigrams(runes) {
					addOr(bg)
				}
			default:
				if clean := strings.Trim(chunk, ".-/"); clean != "" {
					addOr(clean)
				}
			}
		}
	}

	if mode == modeAnd {
		return strings.Join(andGroups, " AND "), terms
	}
	return strings.Join(orTokens, " OR "), terms
}

const snippetMaxRunes = 240

func lowerRunes(s string) []rune {
	rs := []rune(s)
	for i, r := range rs {
		rs[i] = unicode.ToLower(r)
	}
	return rs
}

func extractSnippet(body string, terms []string, maxLen int) string {
	text := []rune(strings.Join(strings.Fields(body), " "))
	if len(text) == 0 {
		return "（无正文）"
	}
	lower := string(lowerRunes(string(text)))
	find := func(needle string) int {
		if needle == "" {
			return -1
		}
		b := strings.Index(lower, needle)
		if b < 0 {
			return -1
		}
		return len([]rune(lower[:b]))
	}

	pos := -1
	for _, t := range terms {
		if pos = find(string(lowerRunes(t))); pos >= 0 {
			break
		}
	}
	if pos < 0 {

		for _, t := range terms {
			if rs := lowerRunes(t); len(rs) >= 2 {
				if pos = find(string(rs[:2])); pos >= 0 {
					break
				}
			}
		}
	}

	start := 0
	if pos >= 60 {
		start = pos - 60
	}
	end := min(len(text), start+maxLen)
	out := string(text[start:end])
	if start > 0 {
		out = "..." + out
	}
	if end < len(text) {
		out += "..."
	}
	return out
}
