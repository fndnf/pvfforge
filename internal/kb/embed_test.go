package kb

import "testing"

func TestEmbeddedKB(t *testing.T) {
	if !HasEmbedded() {
		t.Skip("embedded KB archives not generated yet (run 'make kb')")
	}
	k, err := OpenEmbedded()
	if err != nil {
		t.Fatalf("OpenEmbedded: %v", err)
	}
	defer k.Close()
	if !k.Embedded() {
		t.Fatal("expected Embedded() == true")
	}

	hits, err := k.Search(SearchQuery{Query: "暴击率 公式", Limit: 5})
	if err != nil || len(hits) == 0 {
		t.Fatalf("Search embedded KB failed: err=%v hits=%d", err, len(hits))
	}

	fields, err := k.LookupFieldHelp("[minimum level]", 5)
	if err != nil || len(fields) == 0 {
		t.Fatalf("LookupFieldHelp failed: err=%v hits=%d", err, len(fields))
	}

	nuts := k.SearchNutAPI("seterrorhandler", 5)
	if len(nuts) == 0 || k.NutAPIError() != nil {
		t.Fatalf("SearchNutAPI failed: err=%v count=%d", k.NutAPIError(), len(nuts))
	}
}
