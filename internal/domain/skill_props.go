package domain

import (
	"regexp"
	"strings"

	"pvfforge/internal/pvf"
)

// SkillColumnHints maps [static data] and [level info] column indices of a .skl
// file to human-readable labels dynamically extracted from its [level property].
type SkillColumnHints struct {
	Static map[int]string
	Level  map[int]string
}

var levelPropPlaceholderRe = regexp.MustCompile(`<(?:int|float[0-9]*|string)>`)

// ParseSkillColumnHints parses a skill (.skl) script's [level property] section
// and returns dynamic column-index -> label hints for [static data] and [level info].
// Columns not mentioned in [level property] are omitted rather than guessed.
func ParseSkillColumnHints(raw []byte, st *pvf.StringTable, sv *pvf.StringView) SkillColumnHints {
	hints := SkillColumnHints{}
	if !pvf.IsBinaryScript(raw) || st == nil {
		return hints
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return hints
	}
	doc, _ := newEffectDoc(tokens, st, sv)
	if doc == nil {
		return hints
	}

	for ni := range doc.nodes {
		if doc.nodes[ni].name != "[level property]" {
			continue
		}
		vals := doc.values(ni)
		// Each block inside [level property] has:
		//   minLv(num) maxLv(num) template(str) followed by N triples of (refType, col, scale).
		for i := 0; i < len(vals); {
			if i+2 < len(vals) && vals[i].isNum() && vals[i+1].isNum() && vals[i+2].isStr() {
				labels := extractPlaceholderLabels(vals[i+2].Str)
				i += 3
				for _, label := range labels {
					if i+2 >= len(vals) || !vals[i].isNum() || !vals[i+1].isNum() || !vals[i+2].isNum() {
						break
					}
					refType := int(vals[i].Num)
					col := int(vals[i+1].Num)
					i += 3
					if label == "" || col < 0 {
						continue
					}
					if refType < 0 {
						if hints.Level == nil {
							hints.Level = map[int]string{}
						}
						if _, exists := hints.Level[col]; !exists {
							hints.Level[col] = label
						}
					} else {
						if hints.Static == nil {
							hints.Static = map[int]string{}
						}
						if _, exists := hints.Static[col]; !exists {
							hints.Static[col] = label
						}
					}
				}
				continue
			}
			i++
		}
	}
	return hints
}

func extractPlaceholderLabels(tmpl string) []string {
	norm := strings.ReplaceAll(strings.ReplaceAll(tmpl, `\n`, "\n"), "\r\n", "\n")
	lines := strings.Split(norm, "\n")
	var out []string
	for _, line := range lines {
		matches := levelPropPlaceholderRe.FindAllStringIndex(line, -1)
		if len(matches) == 0 {
			continue
		}
		label := extractLineLabel(line)
		for range matches {
			out = append(out, label)
		}
	}
	return out
}

func extractLineLabel(line string) string {
	s := strings.TrimSpace(line)
	for _, sep := range []string{"：", ":"} {
		if idx := strings.Index(s, sep); idx > 0 {
			s = strings.TrimSpace(s[:idx])
			break
		}
	}
	// If no colon existed, drop placeholders and punctuation to keep only clean words.
	s = levelPropPlaceholderRe.ReplaceAllString(s, "")
	s = strings.TrimSpace(strings.Trim(s, "-·•"))
	// Limit overly long prose lines so hints stay concise.
	if rs := []rune(s); len(rs) > 24 {
		s = string(rs[:24]) + "…"
	}
	return s
}

// ExtractAPCName extracts the display name of an .aic (AI character / APC) script.
// In DNF PVF, APC names are stored as the first string token inside [minimum info].
func ExtractAPCName(raw []byte, st *pvf.StringTable, sv *pvf.StringView) string {
	if !pvf.IsBinaryScript(raw) || st == nil {
		return ""
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return ""
	}
	secs := pvf.ParseSections(tokens, st)
	if sec, ok := pvf.FindSection(secs, "[minimum info]"); ok {
		if name := cleanInlineNewlines(pvf.SectionString(*sec, st, sv)); name != "" {
			return name
		}
	}
	if sec, ok := pvf.FindSection(secs, "[name]"); ok {
		return cleanInlineNewlines(pvf.SectionString(*sec, st, sv))
	}
	return ""
}

// ExtractAppendageNote returns a compact one-line summary for an .apd script
// (e.g. "change status · 3秒" or "skill data up").
func ExtractAppendageNote(raw []byte, st *pvf.StringTable, sv *pvf.StringView) string {
	if !pvf.IsBinaryScript(raw) || st == nil {
		return ""
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return ""
	}
	secs := pvf.ParseSections(tokens, st)
	var parts []string
	if sec, ok := pvf.FindSection(secs, "[type]"); ok {
		if typ := strings.TrimSpace(pvf.SectionString(*sec, st, sv)); typ != "" {
			parts = append(parts, typ)
		}
	}
	if sec, ok := pvf.FindSection(secs, "[duration]"); ok {
		if ints := pvf.SectionInts(*sec); len(ints) > 0 && ints[0] > 0 {
			parts = append(parts, formatDurationMs(float64(ints[0])))
		}
	}
	return strings.Join(parts, " · ")
}
