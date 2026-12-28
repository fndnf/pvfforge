package index

import (
	"os"
	"path/filepath"
	"testing"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
)

func buildSyntheticArchive(t *testing.T, extraPrice string) *pvf.Archive {
	t.Helper()
	st := pvf.NewStringTable(pvf.EncodingUTF8)

	equText := "#PVF_File\r\n[name]\r\n`无影剑-艾雷诺`\r\n[rarity]\r\n4\r\n[minimum level]\r\n50\r\n[equipment type]\r\n`[weapon]`\r\n[equipment physical attack]\r\n500\t520\r\n[price]\r\n" + extraPrice + "\r\n[icon]\r\n`item/weapon/sswd.img`\t12\r\n"
	equBin, errs := pvf.Compile(equText, st, false)
	if len(errs) > 0 {
		t.Fatalf("compile equ: %v", errs)
	}

	shopText := "#PVF_File\r\n[sell item]\r\n10001\t10002\r\n[/sell item]\r\n"
	shopBin, errs := pvf.Compile(shopText, st, false)
	if len(errs) > 0 {
		t.Fatalf("compile shop: %v", errs)
	}

	lstBin, err := pvf.EncodeLst([]pvf.LstEntry{
		{Code: 10001, RelPath: "weapon/wuying.equ"},
	}, st)
	if err != nil {
		t.Fatalf("encode lst: %v", err)
	}

	p := filepath.Join(t.TempDir(), "Script.pvf")
	err = pvf.CreateSyntheticArchive(p, nil, 1, map[string][]byte{
		"stringtable.bin":             st.Encode(),
		"equipment/equipment.lst":     lstBin,
		"equipment/weapon/wuying.equ": equBin,
		"npc/shop_kiri.shp":           shopBin,
		"sqr/custom.nut":              []byte("// grants item 10001\n"),
	})
	if err != nil {
		t.Fatalf("create synthetic pvf: %v", err)
	}
	arc, err := pvf.Open(p, pvf.OpenOptions{Encoding: pvf.EncodingUTF8})
	if err != nil {
		t.Fatalf("open synthetic pvf: %v", err)
	}
	t.Cleanup(func() { _ = arc.Close() })
	return arc
}

func TestIndexSearchRefsAndCompare(t *testing.T) {
	primary := buildSyntheticArchive(t, "10000")
	ref := buildSyntheticArchive(t, "25000")

	idx, err := Build(primary, BuildOptions{})
	if err != nil {
		t.Fatalf("build index: %v", err)
	}

	res := idx.Search(SearchQuery{Query: "无影剑", Category: domain.CategoryEquipment})
	if res.Total != 1 || res.Items[0].Code != 10001 {
		t.Fatalf("unexpected search result: %+v", res)
	}

	tagRes := idx.Search(SearchQuery{Tag: "[equipment physical attack]", TagValue: "500"})
	if tagRes.Total != 1 {
		t.Fatalf("expected 1 tag hit, got %d", tagRes.Total)
	}

	hits := idx.FindReferences("10001", RefSearchOptions{})
	if len(hits) < 2 {
		t.Fatalf("expected >=2 reverse references (shop + nut), got %+v", hits)
	}

	deps := idx.ExtractDependencies("equipment/weapon/wuying.equ", 3)
	if len(deps.ClientImages) != 1 || deps.ClientImages[0] != "item/weapon/sswd.img" {
		t.Fatalf("unexpected dependencies: %+v", deps)
	}

	diff := CompareArchives(primary, ref, "", 50)
	if diff.Modified < 1 {
		t.Fatalf("expected modified equipment in dual-PVF diff, got %+v", diff)
	}
}

func TestRealPVFIndexAndRefs(t *testing.T) {
	pvfPath := os.Getenv("PVFFORGE_TEST_PVF")
	if pvfPath == "" {
		t.Skip("PVFFORGE_TEST_PVF not set")
	}
	arc, err := pvf.Open(pvfPath, pvf.OpenOptions{Encoding: pvf.EncodingAuto})
	if err != nil {
		t.Fatalf("open real pvf: %v", err)
	}
	defer arc.Close()

	idx, err := Build(arc, BuildOptions{})
	if err != nil {
		t.Fatalf("build real index: %v", err)
	}

	t.Logf("Registries discovered: %d, category counts: %+v", len(idx.Registries()), idx.CategoryCounts())

	res := idx.Search(SearchQuery{Query: "羊毛背心", Category: domain.CategoryEquipment, Limit: 5})
	if res.Total == 0 {
		t.Fatalf("expected matches for 羊毛背心 in real 70-cap PVF")
	}
	t.Logf("Search '羊毛背心': total=%d first=%+v", res.Total, res.Items[0])

	codeStr := "10018"
	hits := idx.FindReferences(codeStr, RefSearchOptions{Limit: 10})
	t.Logf("Reverse refs for %s: %d hits", codeStr, len(hits))
	for _, h := range hits {
		t.Logf("  -> %s [%s] (%s): %s", h.SourcePath, h.Section, h.MatchKind, h.Snippet)
	}
}
