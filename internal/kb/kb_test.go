package kb

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestQueryTermToFTSTokens(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"暴", []string{"暴"}},
		{"暴击率", []string{"暴击率"}},
		{"一二三四五六", []string{"一二三四五六"}},
		{"一二三四五六七", []string{"一二", "二三", "三四", "四五", "五六", "六七"}},
		{"GM工具v2.0", []string{"gm", "工具", "v2.0"}},
		{"-./", nil},
		{"/etc/shop.etc.", []string{"etc/shop.etc"}},
		{"", nil},
	}
	for _, c := range cases {
		if got := queryTermToFTSTokens(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("queryTermToFTSTokens(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBuildFTSQuery(t *testing.T) {
	cases := []struct {
		q     string
		mode  ftsMode
		want  string
		terms []string
	}{
		{"暴击率 公式", modeAnd, `"暴击率" AND "公式"`, []string{"暴击率", "公式"}},
		{"暴击率 公式", modeOr, `"暴击" OR "击率" OR "公式"`, []string{"暴击率", "公式"}},
		{"GM工具，下载", modeAnd, `("gm" AND "工具") AND "下载"`, []string{"GM工具", "下载"}},
		{"怎么 改 暴击率？", modeOr, `"改" OR "暴击" OR "击率"`, []string{"改", "暴击率"}},
		{"怎么", modeOr, `"怎么"`, []string{"怎么"}},
		{`"" OR *`, modeAnd, `"or"`, []string{"OR"}},
		{"  ？！ ", modeAnd, "", nil},
	}
	for _, c := range cases {
		got, terms := buildFTSQuery(c.q, c.mode)
		if got != c.want || !reflect.DeepEqual(terms, c.terms) {
			t.Errorf("buildFTSQuery(%q, %d) = %q %q, want %q %q", c.q, c.mode, got, terms, c.want, c.terms)
		}
	}
}

func TestExtractSnippet(t *testing.T) {
	if got := extractSnippet(" \n ", []string{"x"}, 240); got != "（无正文）" {
		t.Errorf("empty body: %q", got)
	}
	if got := extractSnippet("短\n文", nil, 240); got != "短 文" {
		t.Errorf("short body: %q", got)
	}
	got := extractSnippet(strings.Repeat("甲", 300)+"Target"+strings.Repeat("乙", 300), []string{"tARGET"}, 240)
	if !strings.HasPrefix(got, "...甲") || !strings.HasSuffix(got, "乙...") || !strings.Contains(got, "Target") {
		t.Errorf("centred snippet: %q", got)
	}
	if n := len([]rune(got)); n != 246 {
		t.Errorf("snippet length = %d runes, want 246", n)
	}
}

func TestReadOnlyDSN(t *testing.T) {
	if got := readOnlyDSN("/a b/库?/kb.sqlite"); got != "file:///a%20b/%E5%BA%93%3F/kb.sqlite?mode=ro" {
		t.Errorf("dsn = %q", got)
	}
}

func TestOpenErrors(t *testing.T) {
	if _, err := Open(""); err == nil {
		t.Error("empty dir should fail")
	}
	if _, err := Open(t.TempDir()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing database: %v", err)
	}
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "data", "kb.sqlite"), "definitely not a database file, just text padding")
	if _, err := Open(dir); err == nil {
		t.Error("corrupt database should fail")
	}
	var nilKB *KB
	if err := nilKB.Close(); err != nil {
		t.Errorf("nil close: %v", err)
	}
}

func mustWrite(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func buildSyntheticKB(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "知识 库#1")
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "data", "kb.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TABLE records (seq_id INTEGER PRIMARY KEY, kb_id TEXT UNIQUE NOT NULL, domain TEXT NOT NULL,
		domain_name TEXT NOT NULL, topic TEXT NOT NULL, category TEXT NOT NULL, title TEXT NOT NULL, author TEXT NOT NULL,
		pub_time TEXT NOT NULL, views INTEGER NOT NULL, replies INTEGER NOT NULL, paid INTEGER NOT NULL, pan_json TEXT NOT NULL,
		other_links_json TEXT NOT NULL, source_url TEXT NOT NULL, md_path TEXT NOT NULL, body TEXT NOT NULL)`)
	exec(`CREATE VIRTUAL TABLE records_fts USING fts5(title_tok, cat_tok, body_tok, content='', tokenize='unicode61')`)
	add := func(id int, kbID, domain, topic, category, title, titleTok, body, bodyTok string) {
		exec(`INSERT INTO records VALUES (?,?,?,?,?,?,?,'a','2026',1,2,1,'[{"url":"u","pwd":"p"}]','[]','src','docs/x.md',?)`,
			id, kbID, domain, domain, topic, category, title, body)
		exec(`INSERT INTO records_fts(rowid,title_tok,cat_tok,body_tok) VALUES (?,?,?,?)`, id, titleTok, category, bodyTok)
	}
	add(1, "doc_1", "doc", "02-装备", "公式", "暴击率公式", "暴击率公式 暴击 击率 公式 暴击率", "暴击率的公式说明", "暴击 击率 暴击率 公式 说明")
	add(2, "qa_1", "qa", "02-装备", "提问", "暴击怎么改", "暴击 怎么", "只提到暴击", "提到 暴击")
	add(3, "tool_1", "tool", "工具", "GM", "GM工具", "gm 工具", "暴击率计算器", "暴击 击率 暴击率 公式")
	add(4, "dict_1", "doc", TopicPVFReference, "PVF词典", "字段注释词典", "字段 注释 词典",
		"# 词典\n\n| 标签 | 标题 |\n| `minimum level` | 等级限制 |\n\n### `minimum level`\n\n**标题**：等级限制\n\n### `other`\n无关",
		"minimum level 等级 限制 other")
	add(5, "dict_2", "doc", TopicPVFReference, "规范", "装备修改", "装备 修改", "示例\n[minimum level] 50\n结束", "minimum level 示例")
	add(6, "dict_3", "doc", TopicPVFReference, "规范", "其他说明", "其他 说明", "a minimum level mention", "minimum level mention")
	return dir
}

func openSynthetic(t *testing.T) *KB {
	t.Helper()
	k, err := Open(buildSyntheticKB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = k.Close() })
	return k
}

func ids(hits []SearchHit) string {
	var out []string
	for _, h := range hits {
		out = append(out, h.KBID)
	}
	return strings.Join(out, ",")
}

func TestSearchAndShow(t *testing.T) {
	k := openSynthetic(t)
	search := func(q SearchQuery) []SearchHit {
		t.Helper()
		hits, err := k.Search(q)
		if err != nil {
			t.Fatalf("search %+v: %v", q, err)
		}
		return hits
	}

	hits := search(SearchQuery{Query: "暴击率 公式"})
	if ids(hits) != "doc_1,qa_1" {
		t.Fatalf("default domain hits = %s", ids(hits))
	}
	if h := hits[0]; h.Score >= 0 || h.Topic != "02-装备" || h.Category != "公式" || h.MDPath != "docs/x.md" || !strings.Contains(h.Snippet, "公式说明") {
		t.Errorf("hit fields: %+v", h)
	}
	if got := ids(search(SearchQuery{Query: "暴击率 公式", Limit: 1})); got != "doc_1" {
		t.Errorf("limit 1 = %s", got)
	}
	if got := ids(search(SearchQuery{Query: "暴击率", Domain: "tool"})); got != "tool_1" {
		t.Errorf("tool domain = %s", got)
	}
	if got := search(SearchQuery{Query: "暴击率", Domain: "all"}); len(got) != 3 {
		t.Errorf("all domains = %s", ids(got))
	}
	if got := ids(search(SearchQuery{Query: "暴击", Topic: "提问"})); got != "qa_1" {
		t.Errorf("topic filter = %s", got)
	}
	for _, q := range []string{"", "  ", "？！", "*", "不存在的词条"} {
		if got := search(SearchQuery{Query: q}); len(got) != 0 {
			t.Errorf("query %q should be empty, got %s", q, ids(got))
		}
	}
	if _, err := k.Search(SearchQuery{Query: "x", Domain: "bogus"}); err == nil {
		t.Error("unknown domain should fail")
	}

	rec, err := k.Show(" doc_1 ")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Body != "暴击率的公式说明" || !rec.Paid || !strings.Contains(string(rec.PanLinks), `"pwd":"p"`) {
		t.Errorf("record = %+v", rec)
	}
	if _, err := k.Show("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing record: %v", err)
	}
	if _, err := k.db.Exec(`DELETE FROM records`); err == nil {
		t.Error("database must be opened read-only")
	}
}

func TestLookupFieldHelp(t *testing.T) {
	k := openSynthetic(t)
	for _, q := range []string{"[minimum level]", "minimum level", "`Minimum Level`", "[/minimum level]"} {
		hits, err := k.LookupFieldHelp(q, 5)
		if err != nil {
			t.Fatal(err)
		}
		if ids(hits) != "dict_1,dict_2,dict_3" {
			t.Fatalf("%q -> %s", q, ids(hits))
		}
		if s := hits[0].Snippet; !strings.Contains(s, "等级限制") || strings.Contains(s, "无关") {
			t.Errorf("dictionary section snippet: %q", s)
		}
	}
	hits, err := k.LookupFieldHelp("等级限制", 1)
	if err != nil || ids(hits) != "dict_1" || !strings.Contains(hits[0].Snippet, "minimum level") {
		t.Errorf("keyword lookup: %v %+v", err, hits)
	}
	if hits, err := k.LookupFieldHelp(" [] ", 5); err != nil || hits != nil {
		t.Errorf("empty lookup: %v %+v", err, hits)
	}
}

func TestSearchNutAPI(t *testing.T) {
	missing := openSynthetic(t)
	if got := missing.SearchNutAPI("anything", 5); got != nil {
		t.Errorf("missing index should return nil, got %+v", got)
	}
	if !errors.Is(missing.NutAPIError(), os.ErrNotExist) {
		t.Errorf("missing index error: %v", missing.NutAPIError())
	}

	dir := buildSyntheticKB(t)
	mustWrite(t, filepath.Join(dir, "data", "nut_api_index.json"), `{
		"sq_GetX": {"name":"sq_GetX","summary":"取得坐标","params":"obj：对象","returns":"int"},
		"sq_GetXPos": {"name":"sq_GetXPos","summary":"位置"},
		"other": {"name":"other","summary":"调用 sq_GetX","params":""},
		"rawonly": {"name":"rawonly","raw":"绘制窗口"}}`)
	k, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	names := func(es []NutAPIEntry) string {
		var out []string
		for _, e := range es {
			out = append(out, e.Name)
		}
		return strings.Join(out, ",")
	}
	for q, want := range map[string]string{
		"SQ_getx": "sq_GetX,sq_GetXPos,other", "对象": "sq_GetX", "sq 坐标": "sq_GetX", "窗口": "rawonly", "": "", "zzz": "",
	} {
		if got := names(k.SearchNutAPI(q, 10)); got != want {
			t.Errorf("SearchNutAPI(%q) = %s, want %s", q, got, want)
		}
	}
	if got := names(k.SearchNutAPI("sq_getx", 1)); got != "sq_GetX" {
		t.Errorf("limit: %s", got)
	}
}

func TestRealKB(t *testing.T) {
	dir := os.Getenv("PVFFORGE_TEST_KB")
	if dir == "" {
		t.Skip("PVFFORGE_TEST_KB not set")
	}
	k, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()

	for _, q := range []SearchQuery{
		{Query: "暴击率 公式", Limit: 5},
		{Query: "怎么修改装备的暴击率公式", Limit: 5},
		{Query: "GM工具", Domain: DomainTool, Limit: 3},
	} {
		hits, err := k.Search(q)
		if err != nil {
			t.Fatal(err)
		}
		if len(hits) != q.Limit {
			t.Fatalf("%+v: %d hits", q, len(hits))
		}
		for _, h := range hits {
			t.Logf("%s | %s %.4f %s", q.Query, h.KBID, h.Score, h.Title)
			if h.Snippet == "" || h.Title == "" {
				t.Errorf("incomplete hit %+v", h)
			}
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(h.MDPath))); err != nil {
				t.Errorf("md path: %v", err)
			}
		}
		rec, err := k.Show(hits[0].KBID)
		if err != nil || rec.Title != hits[0].Title {
			t.Errorf("show %s: %+v %v", hits[0].KBID, rec, err)
		}
	}

	for _, q := range []string{"[minimum level]", "[skill data up]", "冷却时间"} {
		hits, err := k.LookupFieldHelp(q, 5)
		if err != nil || len(hits) == 0 {
			t.Fatalf("field help %q: %v (%d hits)", q, err, len(hits))
		}
		for _, h := range hits {
			if h.Topic != TopicPVFReference {
				t.Errorf("field help left the reference topic: %+v", h)
			}
		}
		t.Logf("field %s -> %s: %.160q", q, hits[0].Title, hits[0].Snippet)
	}

	if err := k.NutAPIError(); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"seterrorhandler", "攻击"} {
		es := k.SearchNutAPI(q, 5)
		if len(es) == 0 {
			t.Fatalf("no nut api entries for %q", q)
		}
		t.Logf("nut %s -> %s: %s", q, es[0].Name, es[0].Summary)
	}
}
