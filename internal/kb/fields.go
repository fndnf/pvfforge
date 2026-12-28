package kb

import (
	"fmt"
	"sort"
	"strings"
)

const directScoreBase = -1000.0

const fieldSnippetMaxRunes = 600

func (k *KB) LookupFieldHelp(tagOrKeyword string, limit int) ([]SearchHit, error) {
	key := normalizeTag(tagOrKeyword)
	if key == "" {
		return nil, nil
	}
	limit = normalizeLimit(limit)

	hits, err := k.dictionaryLookup(key, limit)
	if err != nil {
		return nil, err
	}
	if len(hits) >= limit {
		return hits, nil
	}
	more, err := k.Search(SearchQuery{Query: key, Domain: DomainAll, Topic: TopicPVFReference, Limit: limit})
	if err != nil {
		return nil, err
	}
	return mergeHits(hits, more, limit), nil
}

func normalizeTag(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "`")
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		s = strings.TrimPrefix(s[1:len(s)-1], "/")
	}
	return strings.ToLower(strings.TrimSpace(s))
}

func (k *KB) dictionaryLookup(key string, limit int) ([]SearchHit, error) {
	rows, err := k.db.Query(`
		SELECT kb_id, domain, topic, category, title, md_path, body
		FROM records
		WHERE topic = ? AND instr(lower(body), ?) > 0
		ORDER BY category = 'PVF词典' DESC, kb_id`, TopicPVFReference, key)
	if err != nil {
		return nil, fmt.Errorf("field dictionary lookup: %w", err)
	}
	defer rows.Close()

	type ranked struct {
		hit  SearchHit
		rank int
	}
	var found []ranked
	for rows.Next() {
		var h SearchHit
		var body string
		if err := rows.Scan(&h.KBID, &h.Domain, &h.Topic, &h.Category, &h.Title, &h.MDPath, &body); err != nil {
			return nil, fmt.Errorf("field dictionary lookup: %w", err)
		}
		snippet, rank := dictionarySnippet(body, key)
		if rank < 0 {
			continue
		}
		h.Snippet = snippet
		if isLegacyToolchainDoc(h.Title, h.MDPath, body) {
			h.LegacyToolchain = true
			h.Note = "Legacy pvfUtility toolchain doc: ignore tool names like pvf_propose_edit/save_pvf/27000 and use pvfforge tools instead."
			rank += 10
		}
		h.Score = directScoreBase + float64(rank)
		found = append(found, ranked{h, rank})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("field dictionary lookup: %w", err)
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].rank < found[j].rank })

	out := make([]SearchHit, 0, min(len(found), limit))
	for _, f := range found[:min(len(found), limit)] {
		out = append(out, f.hit)
	}
	return out, nil
}

const (
	rankHeading  = 0
	rankTableKey = 1
	rankTableRow = 2
	rankBracket  = 3
)

func dictionarySnippet(body, key string) (string, int) {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	quoted := "`" + key + "`"
	bracket := "[" + key + "]"

	bestLine, bestRank := -1, -1
	for i, line := range lines {
		low := strings.ToLower(line)
		if !strings.Contains(low, key) {
			continue
		}
		trimmed := strings.TrimSpace(low)
		rank := -1
		switch {
		case strings.HasPrefix(trimmed, "#") && isTagHeading(trimmed, key):
			rank = rankHeading
		case strings.HasPrefix(trimmed, "|") && firstCell(trimmed) == quoted,
			strings.HasPrefix(trimmed, "|") && firstCell(trimmed) == "`"+bracket+"`":
			rank = rankTableKey
		case strings.HasPrefix(trimmed, "|"):
			rank = rankTableRow
		case strings.Contains(low, bracket):
			rank = rankBracket
		}
		if rank >= 0 && (bestRank < 0 || rank < bestRank) {
			bestLine, bestRank = i, rank
			if rank == rankHeading {
				break
			}
		}
	}
	if bestRank < 0 {
		return "", -1
	}

	start, end := bestLine, bestLine+1
	switch bestRank {
	case rankHeading:
		level := headingLevel(lines[start])
		for end < len(lines) {
			if l := headingLevel(lines[end]); l > 0 && l <= level {
				break
			}
			end++
		}
	case rankBracket:
		start = max(0, bestLine-2)
		end = min(len(lines), bestLine+5)
	}
	text := []rune(strings.TrimSpace(strings.Join(lines[start:end], "\n")))
	if len(text) > fieldSnippetMaxRunes {
		return string(text[:fieldSnippetMaxRunes]) + "...", bestRank
	}
	return string(text), bestRank
}

func isTagHeading(trimmedLower, key string) bool {
	title := strings.TrimSpace(strings.TrimLeft(trimmedLower, "#"))
	return normalizeTag(title) == key
}

func headingLevel(line string) int {
	t := strings.TrimSpace(line)
	n := len(t) - len(strings.TrimLeft(t, "#"))
	if n == 0 || n > 6 || n >= len(t) || t[n] != ' ' {
		return 0
	}
	return n
}

func firstCell(row string) string {
	cell, _, _ := strings.Cut(strings.TrimPrefix(row, "|"), "|")
	return strings.TrimSpace(cell)
}
