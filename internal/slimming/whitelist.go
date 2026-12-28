package slimming

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const spriteRoot = "sprite/"

func canonicalImage(p string) string {
	p = npk.NormalizeImagePath(p)
	if strings.HasPrefix(p, spriteRoot) {
		return p
	}
	return spriteRoot + p
}

func canonicalPrefix(p string) string {
	n := npk.NormalizeImagePath(p)
	if n == "" || n == strings.TrimSuffix(spriteRoot, "/") {
		return spriteRoot
	}
	if t := strings.TrimSpace(p); strings.HasSuffix(t, "/") || strings.HasSuffix(t, `\`) {
		n += "/"
	}
	if strings.HasPrefix(n, spriteRoot) {
		return n
	}
	return spriteRoot + n
}

type ClientWhitelist struct {
	Source  string
	Skipped int

	paths    map[string]struct{}
	prefixes []string
	globs    []*regexp.Regexp
}

func LoadClientWhitelist(filePath string) (*ClientWhitelist, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read whitelist: %w", err)
	}
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(raw) {
		if dec, err := simplifiedchinese.GB18030.NewDecoder().Bytes(raw); err == nil {
			raw = dec
		}
	}
	w := &ClientWhitelist{Source: filePath, paths: make(map[string]struct{})}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		if !w.add(strings.Trim(line, "`\"'")) {
			w.Skipped++
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read whitelist %s: %w", filePath, err)
	}
	if w.Len() == 0 {
		return nil, fmt.Errorf("whitelist %s contains no image paths", filePath)
	}
	return w, nil
}

func (w *ClientWhitelist) add(entry string) bool {
	lower := strings.ToLower(entry)
	switch {
	case strings.Contains(entry, "*"):
		w.addPattern(entry)
	case strings.HasSuffix(lower, ".img"):
		w.paths[canonicalImage(entry)] = struct{}{}
	case strings.HasSuffix(entry, "/") || strings.HasSuffix(entry, `\`):
		w.addPrefix(entry)
	default:
		return false
	}
	return true
}

func (w *ClientWhitelist) addPrefix(p string) {

	if strings.TrimSpace(p) != "" {
		w.prefixes = append(w.prefixes, canonicalPrefix(p))
	}
}

func (w *ClientWhitelist) addPattern(glob string) {
	if strings.TrimSpace(glob) == "" {
		return
	}
	if !strings.HasPrefix(strings.TrimSpace(glob), "*") {
		glob = canonicalImage(glob)
	}
	expr := strings.ReplaceAll(regexp.QuoteMeta(npk.NormalizeImagePath(glob)), `\*`, `.*`)
	w.globs = append(w.globs, regexp.MustCompile(`^(?:`+expr+`)$`))
}

func (w *ClientWhitelist) Len() int {
	if w == nil {
		return 0
	}
	return len(w.paths) + len(w.prefixes) + len(w.globs)
}

func (w *ClientWhitelist) Contains(imgPath string) bool { return w.contains(canonicalImage(imgPath)) }

func (w *ClientWhitelist) contains(canonical string) bool {
	if w == nil {
		return false
	}
	if _, ok := w.paths[canonical]; ok {
		return true
	}
	return slices.ContainsFunc(w.prefixes, func(p string) bool { return strings.HasPrefix(canonical, p) }) ||
		slices.ContainsFunc(w.globs, func(re *regexp.Regexp) bool { return re.MatchString(canonical) })
}

type PVFRuleKind string

const (
	RuleRoot   PVFRuleKind = "root"
	RulePath   PVFRuleKind = "path"
	RulePrefix PVFRuleKind = "prefix"
	RuleName   PVFRuleKind = "name"
)

type PVFRule struct {
	Kind    PVFRuleKind `json:"kind"`
	Pattern string      `json:"pattern,omitempty"`
	Except  []string    `json:"except,omitempty"`
	Reason  string      `json:"reason"`
}

func DefaultPVFProtectedRules() []PVFRule {
	rules := []PVFRule{
		{Kind: RuleRoot, Reason: "root files are loaded by fixed name"},
		{Kind: RuleName, Pattern: ".lst", Reason: "registry"},
		{Kind: RuleName, Pattern: ".str", Reason: "localized strings"},
		{Kind: RuleName, Pattern: ".tbl", Reason: "engine table"},
		{Kind: RuleName, Pattern: ".dat", Reason: "engine table"},
		{Kind: RuleName, Pattern: ".evt", Reason: "event table"},
		{Kind: RulePrefix, Pattern: "character/", Except: []string{".ani", ".als", ".act", ".atk", ".ptl", ".obj"},
			Reason: "base character configuration"},
	}
	for _, d := range []struct{ dir, reason string }{
		{"etc/", "engine configuration tables"}, {"cashshop/", "cash shop tables"}, {"sqr/", "Squirrel scripts"}, {"worldmap/", "world map"},
		{"interface/", "user interface"}, {"ui/", "user interface"}, {"audio/", "sound tables"}, {"sound/", "sound tables"},
		{"clientonly/", "client tables"}, {"data/", "engine data tables"}, {"nexon/", "publisher tables"},
	} {
		rules = append(rules, PVFRule{Kind: RulePrefix, Pattern: d.dir, Reason: d.reason + " are loaded by fixed name"})
	}
	return rules
}

func userRules(prefixes, paths []string) []PVFRule {
	var rules []PVFRule
	for _, p := range prefixes {
		if n := pvf.NormalizePath(p); n != "" {
			rules = append(rules, PVFRule{Kind: RulePrefix, Pattern: n, Reason: "kept by user rule"})
		}
	}
	for _, p := range paths {
		if n := pvf.NormalizePath(p); n != "" {
			rules = append(rules, PVFRule{Kind: RulePath, Pattern: n, Reason: "kept by user rule"})
		}
	}
	return rules
}

func (r PVFRule) matches(p string) bool {
	if slices.Contains(r.Except, fileExt(p)) {
		return false
	}
	switch r.Kind {
	case RuleRoot:
		return !strings.Contains(p, "/")
	case RulePath:
		return p == r.Pattern
	case RulePrefix:
		return strings.HasPrefix(p, r.Pattern)
	case RuleName:
		return strings.Contains(path.Base(p), r.Pattern)
	}
	return false
}

func protection(rules []PVFRule, p string) (PVFRule, bool) {
	i := slices.IndexFunc(rules, func(r PVFRule) bool { return r.matches(p) })
	if i < 0 {
		return PVFRule{}, false
	}
	return rules[i], true
}

func fileExt(p string) string {
	return path.Ext(strings.TrimRight(strings.ReplaceAll(p, "(diff)", ""), " "))
}
