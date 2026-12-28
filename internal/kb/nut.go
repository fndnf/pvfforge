package kb

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type NutAPIEntry struct {
	Name          string `json:"name"`
	Summary       string `json:"summary,omitempty"`
	Usage         string `json:"usage,omitempty"`
	Params        string `json:"params,omitempty"`
	Returns       string `json:"returns,omitempty"`
	ReturnsDetail string `json:"returnsDetail,omitempty"`
	Raw           string `json:"raw,omitempty"`
}

func (k *KB) loadNut() {
	k.nutOnce.Do(func() {
		p := filepath.Join(k.dir, "data", "nut_api_index.json")
		data, err := os.ReadFile(p)
		if err != nil {
			k.nutErr = fmt.Errorf("nut api index: %w", err)
			return
		}
		var byName map[string]NutAPIEntry
		if err := json.Unmarshal(data, &byName); err != nil {
			k.nutErr = fmt.Errorf("parse nut api index %q: %w", p, err)
			return
		}
		k.nut = make([]NutAPIEntry, 0, len(byName))
		for key, e := range byName {
			if e.Name == "" {
				e.Name = key
			}
			k.nut = append(k.nut, e)
		}
		sort.Slice(k.nut, func(i, j int) bool { return k.nut[i].Name < k.nut[j].Name })
	})
}

func (k *KB) NutAPIError() error {
	k.loadNut()
	return k.nutErr
}

func (k *KB) SearchNutAPI(query string, limit int) []NutAPIEntry {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return nil
	}
	k.loadNut()

	type ranked struct {
		entry *NutAPIEntry
		rank  int
	}
	var matches []ranked
	for i := range k.nut {
		e := &k.nut[i]
		name := strings.ToLower(e.Name)
		summary := strings.ToLower(e.Summary)
		params := strings.ToLower(e.Params)
		raw := ""
		if summary == "" && params == "" {
			raw = strings.ToLower(e.Raw)
		}
		total, ok := 0, true
		for _, t := range terms {
			switch {
			case name == t:
			case strings.HasPrefix(name, t):
				total++
			case strings.Contains(name, t):
				total += 2
			case strings.Contains(summary, t):
				total += 5
			case strings.Contains(params, t), strings.Contains(raw, t):
				total += 8
			default:
				ok = false
			}
			if !ok {
				break
			}
		}
		if ok {
			matches = append(matches, ranked{e, total})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].rank < matches[j].rank })

	matches = matches[:min(len(matches), normalizeLimit(limit))]
	if len(matches) == 0 {
		return nil
	}
	out := make([]NutAPIEntry, len(matches))
	for i, m := range matches {
		out[i] = *m.entry
	}
	return out
}
