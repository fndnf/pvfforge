package kb

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

const (
	DomainStudy   = "study"
	DomainDoc     = "doc"
	DomainQA      = "qa"
	DomainVersion = "version"
	DomainTool    = "tool"
	DomainAsset   = "asset"
	DomainVideo   = "video"
	DomainAll     = "all"

	domainOtherGame = "other_game"
)

const TopicPVFReference = "11-PVF规范与词典参考"

const (
	defaultLimit = 10
	maxLimit     = 200
)

var ErrNotFound = errors.New("knowledge base record not found")

type KB struct {
	dir      string
	db       *sql.DB
	embedded bool

	nutOnce sync.Once
	nut     []NutAPIEntry
	nutErr  error
}

type SearchQuery struct {
	Query  string `json:"query"`
	Domain string `json:"domain,omitempty"`
	Topic  string `json:"topic,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

type SearchHit struct {
	KBID            string  `json:"kb_id"`
	Domain          string  `json:"domain"`
	Topic           string  `json:"topic"`
	Category        string  `json:"category,omitempty"`
	Title           string  `json:"title"`
	Snippet         string  `json:"snippet"`
	Score           float64 `json:"score"`
	MDPath          string  `json:"md_path,omitempty"`
	LegacyToolchain bool    `json:"legacy_toolchain,omitempty"`
	Note            string  `json:"note,omitempty"`
}

type Record struct {
	KBID       string          `json:"kb_id"`
	Domain     string          `json:"domain"`
	DomainName string          `json:"domain_name,omitempty"`
	Topic      string          `json:"topic"`
	Category   string          `json:"category,omitempty"`
	Title      string          `json:"title"`
	Author     string          `json:"author,omitempty"`
	PubTime    string          `json:"pub_time,omitempty"`
	Views      int             `json:"views"`
	Replies    int             `json:"replies"`
	Paid       bool            `json:"paid"`
	PanLinks   json.RawMessage `json:"pan_links,omitempty"`
	OtherLinks json.RawMessage `json:"other_links,omitempty"`
	SourceURL  string          `json:"source_url,omitempty"`
	MDPath     string          `json:"md_path,omitempty"`
	Body       string          `json:"body"`
}

func Open(kbDir string) (*KB, error) {
	if strings.TrimSpace(kbDir) == "" {
		return nil, errors.New("knowledge base directory is required")
	}
	abs, err := filepath.Abs(kbDir)
	if err != nil {
		return nil, err
	}
	dbPath := filepath.Join(abs, "data", "kb.sqlite")
	fi, err := os.Stat(dbPath)
	if err != nil {
		return nil, fmt.Errorf("knowledge base database: %w", err)
	}
	if fi.IsDir() {
		return nil, fmt.Errorf("knowledge base database %q is a directory", dbPath)
	}
	db, err := sql.Open("sqlite", readOnlyDSN(dbPath))
	if err != nil {
		return nil, fmt.Errorf("open knowledge base %q: %w", dbPath, err)
	}

	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name IN ('records', 'records_fts')`).Scan(&n); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open knowledge base %q: %w", dbPath, err)
	}
	if n != 2 {
		_ = db.Close()
		return nil, fmt.Errorf("%q is not a knowledge base (records/records_fts tables missing)", dbPath)
	}
	return &KB{dir: abs, db: db}, nil
}

func readOnlyDSN(absPath string) string {
	p := filepath.ToSlash(absPath)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // C:/dir -> /C:/dir
	}
	return "file://" + (&url.URL{Path: p}).EscapedPath() + "?mode=ro"
}

func (k *KB) Dir() string { return k.dir }

func (k *KB) Close() error {
	if k == nil || k.db == nil {
		return nil
	}
	return k.db.Close()
}

func normalizeLimit(n int) int {
	switch {
	case n <= 0:
		return defaultLimit
	case n > maxLimit:
		return maxLimit
	}
	return n
}

func (k *KB) Search(q SearchQuery) ([]SearchHit, error) {
	limit := normalizeLimit(q.Limit)

	var where strings.Builder
	var filter []any
	switch domain := strings.ToLower(strings.TrimSpace(q.Domain)); domain {
	case "", DomainStudy:
		where.WriteString(" AND r.domain IN ('doc', 'qa')")
	case DomainAll:
	case DomainDoc, DomainQA, DomainVersion, DomainTool, DomainAsset, DomainVideo, domainOtherGame:
		where.WriteString(" AND r.domain = ?")
		filter = append(filter, domain)
	default:
		return nil, fmt.Errorf("unknown knowledge base domain %q (expected doc|qa|version|tool|asset|video|all)", q.Domain)
	}
	if topic := strings.TrimSpace(q.Topic); topic != "" {
		where.WriteString(" AND (r.topic LIKE ? OR r.category LIKE ?)")
		filter = append(filter, "%"+topic+"%", "%"+topic+"%")
	}

	andExpr, terms := buildFTSQuery(q.Query, modeAnd)
	if andExpr == "" {
		return nil, nil
	}
	hits, err := k.runFTS(andExpr, where.String(), filter, terms, limit)
	if err != nil {
		return nil, err
	}
	if len(hits) >= limit {
		return hits, nil
	}
	orExpr, _ := buildFTSQuery(q.Query, modeOr)
	if orExpr == "" || orExpr == andExpr {
		return hits, nil
	}
	more, err := k.runFTS(orExpr, where.String(), filter, terms, limit*2)
	if err != nil {
		return nil, err
	}
	return mergeHits(hits, more, limit), nil
}

func mergeHits(hits, more []SearchHit, limit int) []SearchHit {
	seen := make(map[string]struct{}, len(hits))
	for _, h := range hits {
		seen[h.KBID] = struct{}{}
	}
	for _, h := range more {
		if len(hits) >= limit {
			break
		}
		if _, dup := seen[h.KBID]; dup {
			continue
		}
		seen[h.KBID] = struct{}{}
		hits = append(hits, h)
	}
	return hits
}

func (k *KB) runFTS(match, where string, filter []any, terms []string, limit int) ([]SearchHit, error) {
	args := make([]any, 0, len(filter)+2)
	args = append(args, match)
	args = append(args, filter...)
	args = append(args, limit)
	rows, err := k.db.Query(`
		SELECT r.kb_id, r.domain, r.topic, r.category, r.title, r.md_path, r.body,
		       bm25(records_fts, 12.0, 5.0, 1.0) AS score
		FROM records_fts
		JOIN records r ON r.seq_id = records_fts.rowid
		WHERE records_fts MATCH ?`+where+`
		ORDER BY
		  CASE
		    WHEN r.body LIKE '%pvf_propose_edit%' OR r.body LIKE '%save_pvf%' OR r.body LIKE '%127.0.0.1:27000%' OR r.body LIKE '%pvfUtilityWebApi%' THEN 1
		    ELSE 0
		  END ASC,
		  CASE
		    WHEN r.topic = '11-PVF规范与词典参考' THEN 0
		    WHEN r.domain = 'doc' THEN 1
		    WHEN r.domain = 'qa' THEN 2
		    ELSE 3
		  END ASC,
		  score ASC, r.views DESC
		LIMIT ?`, args...)
	if err != nil {
		return nil, fmt.Errorf("knowledge base search: %w", err)
	}
	defer rows.Close()

	var hits []SearchHit
	for rows.Next() {
		var h SearchHit
		var body string
		if err := rows.Scan(&h.KBID, &h.Domain, &h.Topic, &h.Category, &h.Title, &h.MDPath, &body, &h.Score); err != nil {
			return nil, fmt.Errorf("knowledge base search: %w", err)
		}
		h.Snippet = extractSnippet(body, terms, snippetMaxRunes)
		if isLegacyToolchainDoc(h.Title, h.MDPath, body) {
			h.LegacyToolchain = true
			h.Note = "Legacy pvfUtility toolchain doc: ignore tool names like pvf_propose_edit/save_pvf/27000 and use pvfforge tools instead."
		}
		hits = append(hits, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("knowledge base search: %w", err)
	}
	return hits, nil
}

func (k *KB) Show(kbID string) (*Record, error) {
	kbID = strings.TrimSpace(kbID)
	var r Record
	var pan, other string
	err := k.db.QueryRow(`
		SELECT kb_id, domain, domain_name, topic, category, title, author, pub_time,
		       views, replies, paid, pan_json, other_links_json, source_url, md_path, body
		FROM records WHERE kb_id = ?`, kbID).Scan(
		&r.KBID, &r.Domain, &r.DomainName, &r.Topic, &r.Category, &r.Title, &r.Author, &r.PubTime,
		&r.Views, &r.Replies, &r.Paid, &pan, &other, &r.SourceURL, &r.MDPath, &r.Body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, kbID)
	}
	if err != nil {
		return nil, fmt.Errorf("knowledge base show %q: %w", kbID, err)
	}
	if json.Valid([]byte(pan)) {
		r.PanLinks = json.RawMessage(pan)
	}
	if json.Valid([]byte(other)) {
		r.OtherLinks = json.RawMessage(other)
	}
	return &r, nil
}

func isLegacyToolchainDoc(title, mdPath, body string) bool {
	for _, needle := range []string{"pvf_propose_edit", "save_pvf", "127.0.0.1:27000", "localhost:27000", "pvfUtilityWebApi", "SaveAsPvfFile"} {
		if strings.Contains(body, needle) || strings.Contains(title, needle) || strings.Contains(mdPath, needle) {
			return true
		}
	}
	return false
}
