package main

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"pvfforge/internal/kb"
)

func TestBuildKBFromMarkdownAndJSONL(t *testing.T) {
	src := t.TempDir()
	docDir := filepath.Join(src, "docs", "11-PVF规范与词典参考")
	qaDir := filepath.Join(src, "qa")
	if err := os.MkdirAll(docDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(qaDir, 0o755); err != nil {
		t.Fatal(err)
	}

	md := "---\nkb_id: \"doc_test_1\"\ndomain: \"doc\"\ndomain_name: \"技术文档\"\ntopic: \"11-PVF规范与词典参考\"\ncategory: \"词典\"\ntitle: \"暴击率公式说明\"\n---\n\n物理暴击率计算公式详解。\n"
	if err := os.WriteFile(filepath.Join(docDir, "doc_test_1.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	qa := `{"kb_id":"qa_test_1","domain":"qa","domain_name":"社区问答","topic":"01-排错","category":"问答","title":"启动报错解决","body":"检查 Script.pvf 编码设置"}` + "\n"
	if err := os.WriteFile(filepath.Join(qaDir, "01-排错.jsonl"), []byte(qa), 0o644); err != nil {
		t.Fatal(err)
	}
	nut := `{"sq_test":{"name":"sq_test","summary":"测试函数","usage":"sq_test()","params":"","returns":"void"}}`
	if err := os.WriteFile(filepath.Join(src, "nut_api_index.json"), []byte(nut), 0o644); err != nil {
		t.Fatal(err)
	}

	out := t.TempDir()
	if err := buildKB(src, out); err != nil {
		t.Fatalf("buildKB: %v", err)
	}

	verifyDir := t.TempDir()
	dataDir := filepath.Join(verifyDir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	gunzip(t, filepath.Join(out, "kb.sqlite.gz"), filepath.Join(dataDir, "kb.sqlite"))
	gunzip(t, filepath.Join(out, "nut_api_index.json.gz"), filepath.Join(dataDir, "nut_api_index.json"))

	k, err := kb.Open(verifyDir)
	if err != nil {
		t.Fatalf("kb.Open: %v", err)
	}
	defer k.Close()

	hits, err := k.Search(kb.SearchQuery{Query: "暴击率 公式", Limit: 5})
	if err != nil || len(hits) != 1 || hits[0].KBID != "doc_test_1" {
		t.Fatalf("unexpected doc search: err=%v hits=%+v", err, hits)
	}
	qaHits, err := k.Search(kb.SearchQuery{Query: "Script.pvf 编码", Domain: kb.DomainQA, Limit: 5})
	if err != nil || len(qaHits) != 1 || qaHits[0].KBID != "qa_test_1" {
		t.Fatalf("unexpected qa search: err=%v hits=%+v", err, qaHits)
	}
	if nuts := k.SearchNutAPI("sq_test", 5); len(nuts) != 1 {
		t.Fatalf("unexpected nut hits: %+v", nuts)
	}
}

func gunzip(t *testing.T, src, dst string) {
	t.Helper()
	f, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer gr.Close()
	out, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if _, err := io.Copy(out, gr); err != nil {
		t.Fatal(err)
	}
}
