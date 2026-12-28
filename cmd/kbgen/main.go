package main

import (
	"bufio"
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"pvfforge/internal/kb"

	_ "modernc.org/sqlite"
)

type rawRecord struct {
	KBID       string `json:"kb_id"`
	Domain     string `json:"domain"`
	DomainName string `json:"domain_name"`
	Topic      string `json:"topic"`
	Category   string `json:"category"`
	Title      string `json:"title"`
	Author     string `json:"author"`
	PubTime    string `json:"pub_time"`
	Views      int    `json:"views"`
	Replies    int    `json:"replies"`
	MDPath     string `json:"md_path"`
	Body       string `json:"body"`
}

func main() {
	var srcDir, outDir string
	flag.StringVar(&srcDir, "src", "kb", "source directory containing docs/, qa/, and nut_api_index.json")
	flag.StringVar(&outDir, "out", filepath.Join("internal", "kb", "embedded"), "output directory for kb.sqlite.gz and nut_api_index.json.gz")
	flag.Parse()

	if err := buildKB(srcDir, outDir); err != nil {
		fmt.Fprintf(os.Stderr, "kbgen: %v\n", err)
		os.Exit(1)
	}
}

func buildKB(srcDir, outDir string) error {
	records, err := loadRecords(srcDir)
	if err != nil {
		return err
	}
	if len(records) == 0 {
		return fmt.Errorf("no records found in %q", srcDir)
	}

	sort.Slice(records, func(i, j int) bool {
		if records[i].Domain != records[j].Domain {
			return records[i].Domain < records[j].Domain
		}
		if records[i].Topic != records[j].Topic {
			return records[i].Topic < records[j].Topic
		}
		return records[i].KBID < records[j].KBID
	})

	seenID := make(map[string]string, len(records))
	for _, r := range records {
		if prev, dup := seenID[r.KBID]; dup {
			return fmt.Errorf("duplicate kb_id %q in %q and %q", r.KBID, prev, r.MDPath)
		}
		seenID[r.KBID] = r.MDPath
	}

	tmpDir, err := os.MkdirTemp("", "pvfforge-kbgen-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	dbPath := filepath.Join(tmpDir, "kb.sqlite")
	if err := writeSQLite(dbPath, records); err != nil {
		return err
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	dbGz := filepath.Join(outDir, "kb.sqlite.gz")
	if err := gzipFile(dbPath, dbGz); err != nil {
		return fmt.Errorf("compress kb.sqlite: %w", err)
	}

	nutSrc := filepath.Join(srcDir, "nut_api_index.json")
	if _, err := os.Stat(nutSrc); err == nil {

		rawNut, err := os.ReadFile(nutSrc)
		if err != nil {
			return err
		}
		var check map[string]any
		if err := json.Unmarshal(rawNut, &check); err != nil {
			return fmt.Errorf("invalid nut_api_index.json: %w", err)
		}
		if err := gzipFile(nutSrc, filepath.Join(outDir, "nut_api_index.json.gz")); err != nil {
			return fmt.Errorf("compress nut_api_index.json: %w", err)
		}
	}

	fi, _ := os.Stat(dbGz)
	fmt.Printf("kbgen: compiled %d records -> %s (%.2f MiB)\n", len(records), dbGz, float64(fi.Size())/1024.0/1024.0)
	return nil
}

func loadRecords(srcDir string) ([]rawRecord, error) {
	var records []rawRecord

	for _, sub := range []struct {
		dir        string
		defDomain  string
		defDomName string
	}{
		{"docs", "doc", "技术文档"},
		{"qa", "qa", "社区问答"},
	} {
		root := filepath.Join(srcDir, sub.dir)
		if _, err := os.Stat(root); errors.Is(err, os.ErrNotExist) {
			continue
		}
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, "_") || strings.EqualFold(name, "README.md") {
				return nil
			}
			rel, _ := filepath.Rel(srcDir, p)
			relSlash := filepath.ToSlash(rel)

			switch strings.ToLower(filepath.Ext(name)) {
			case ".md":
				rec, err := parseMarkdownRecord(p, relSlash, sub.defDomain, sub.defDomName)
				if err != nil {
					return fmt.Errorf("parse %s: %w", relSlash, err)
				}
				records = append(records, rec)
			case ".jsonl":
				recs, err := parseJSONLRecords(p, relSlash, sub.defDomain, sub.defDomName)
				if err != nil {
					return fmt.Errorf("parse %s: %w", relSlash, err)
				}
				records = append(records, recs...)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return records, nil
}

func parseMarkdownRecord(filePath, relSlash, defDomain, defDomName string) (rawRecord, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return rawRecord{}, err
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = strings.TrimPrefix(text, "\ufeff")

	rec := rawRecord{
		Domain:     defDomain,
		DomainName: defDomName,
		MDPath:     relSlash,
	}

	body := text
	if strings.HasPrefix(text, "---\n") {
		rest := text[4:]
		if idx := strings.Index(rest, "\n---\n"); idx >= 0 {
			fm := rest[:idx]
			body = strings.TrimLeft(rest[idx+5:], "\n")
			for _, line := range strings.Split(fm, "\n") {
				colon := strings.IndexByte(line, ':')
				if colon <= 0 {
					continue
				}
				k := strings.TrimSpace(line[:colon])
				v := parseFrontmatterValue(strings.TrimSpace(line[colon+1:]))
				switch k {
				case "kb_id":
					rec.KBID = v
				case "domain":
					if v != "" {
						rec.Domain = v
					}
				case "domain_name":
					if v != "" {
						rec.DomainName = v
					}
				case "topic":
					rec.Topic = v
				case "category":
					rec.Category = v
				case "title":
					rec.Title = v
				case "author":
					rec.Author = v
				case "pub_time":
					rec.PubTime = v
				case "views":
					rec.Views, _ = strconv.Atoi(v)
				case "replies":
					rec.Replies, _ = strconv.Atoi(v)
				}
			}
		}
	}

	rec.Body = strings.TrimRight(body, "\n")
	if rec.KBID == "" {
		base := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
		rec.KBID = rec.Domain + "_" + base
	}
	if rec.Topic == "" {
		parts := strings.Split(relSlash, "/")
		if len(parts) >= 3 {
			rec.Topic = parts[1]
		}
	}
	if rec.Title == "" {
		rec.Title = strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	}
	return rec, nil
}

func parseFrontmatterValue(raw string) string {
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		var s string
		if err := json.Unmarshal([]byte(raw), &s); err == nil {
			return s
		}
	}
	if len(raw) >= 2 && raw[0] == '\'' && raw[len(raw)-1] == '\'' {
		return raw[1 : len(raw)-1]
	}
	return raw
}

func parseJSONLRecords(filePath, relSlash, defDomain, defDomName string) ([]rawRecord, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []rawRecord
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var rec rawRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if rec.Domain == "" {
			rec.Domain = defDomain
		}
		if rec.DomainName == "" {
			rec.DomainName = defDomName
		}
		if rec.MDPath == "" {
			rec.MDPath = relSlash
		}
		if rec.KBID == "" {
			return nil, fmt.Errorf("line %d: missing kb_id", lineNo)
		}
		out = append(out, rec)
	}
	return out, sc.Err()
}

func writeSQLite(dbPath string, records []rawRecord) error {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	schema := `
		PRAGMA page_size = 4096;
		PRAGMA journal_mode = OFF;
		PRAGMA synchronous = OFF;
		CREATE TABLE records (
			seq_id INTEGER PRIMARY KEY,
			kb_id TEXT UNIQUE NOT NULL,
			domain TEXT NOT NULL,
			domain_name TEXT NOT NULL,
			topic TEXT NOT NULL,
			category TEXT NOT NULL,
			title TEXT NOT NULL,
			author TEXT NOT NULL,
			pub_time TEXT NOT NULL,
			views INTEGER NOT NULL,
			replies INTEGER NOT NULL,
			paid INTEGER NOT NULL,
			pan_json TEXT NOT NULL,
			other_links_json TEXT NOT NULL,
			source_url TEXT NOT NULL,
			md_path TEXT NOT NULL,
			body TEXT NOT NULL
		);
		CREATE INDEX idx_records_domain ON records(domain);
		CREATE INDEX idx_records_topic ON records(topic);
		CREATE INDEX idx_records_category ON records(category);
		CREATE VIRTUAL TABLE records_fts USING fts5(
			title_tok,
			cat_tok,
			body_tok,
			content='',
			tokenize='unicode61'
		);
	`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	insRec, err := tx.Prepare(`INSERT INTO records VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer insRec.Close()

	insFTS, err := tx.Prepare(`INSERT INTO records_fts(rowid, title_tok, cat_tok, body_tok) VALUES (?,?,?,?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer insFTS.Close()

	for i, r := range records {
		seqID := i + 1
		if _, err := insRec.Exec(
			seqID, r.KBID, r.Domain, r.DomainName, r.Topic, r.Category, r.Title,
			r.Author, r.PubTime, r.Views, r.Replies, 0, "[]", "[]", "", r.MDPath, r.Body,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("insert record %q: %w", r.KBID, err)
		}
		titleTok := kb.TokenizeForFTS(r.Title)
		catTok := kb.TokenizeForFTS(r.Topic + " " + r.Category + " " + r.DomainName)
		bodyTok := kb.TokenizeForFTS(r.Body)
		if _, err := insFTS.Exec(seqID, titleTok, catTok, bodyTok); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("insert fts %q: %w", r.KBID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT INTO records_fts(records_fts) VALUES('optimize')`); err != nil {
		return err
	}
	if _, err := db.Exec(`VACUUM`); err != nil {
		return err
	}
	return nil
}

func gzipFile(srcPath, dstPath string) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dstPath), ".kbgen-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	gw, err := gzip.NewWriterLevel(tmp, gzip.BestCompression)
	if err != nil {
		return err
	}
	gw.Name = filepath.Base(srcPath)
	if _, err := io.Copy(gw, in); err != nil {
		_ = gw.Close()
		return err
	}
	if err := gw.Close(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dstPath); err != nil {
		_ = os.Remove(dstPath)
		if err2 := os.Rename(tmpPath, dstPath); err2 != nil {
			return err2
		}
	}
	cleanup = false
	return nil
}
