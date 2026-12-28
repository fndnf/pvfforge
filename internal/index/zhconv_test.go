package index

import (
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
)

func TestNormalizeZH(t *testing.T) {

	pairs := [][2]string{
		{"劍", "剑"}, {"無影劍", "无影剑"}, {"強化", "强化"}, {"護腿", "护腿"}, {"傳承", "传承"},
		{"鬼劍士", "鬼剑士"}, {"史詩", "史诗"}, {"禮盒", "礼盒"}, {"寵物", "宠物"}, {"傳說", "传说"},
		{"槍鎧鞋戒鍊項環寶石", "枪铠鞋戒炼项环宝石"}, {"裝備屬性擊防體", "装备属性击防体"},
		{"氣速斬龍鳳聖藝覺", "气速斩龙凤圣艺觉"}, {"幣券點圖副怪任務戰", "币券点图副怪任务战"},
		{"格鬥家 神槍手 魔法師 聖職者 暗夜使者", "格斗家 神枪手 魔法师 圣职者 暗夜使者"},
		{"項鏈", "项链"}, {"頭肩", "头肩"}, {"遠古", "远古"}, {"發光", "发光"}, {"頭髮", "头发"},
		{"裡鬼", "里鬼"}, {"隻", "只"}, {"臺灣", "台湾"}, {"殭屍", "僵尸"}, {"迷濛", "迷蒙"},
		{"牠們", "它们"}, {"妳", "你"}, {"甦醒", "苏醒"}, {"穿著", "穿着"}, {"格鬪", "格斗"},
	}
	for _, p := range pairs {
		a, b := NormalizeZH(p[0]), NormalizeZH(p[1])
		if a != b {
			t.Errorf("%s -> %s but %s -> %s", p[0], a, p[1], b)
		}
	}
	for in, want := range map[string]string{
		"":                "",
		"ABC Def":         "abc def",
		"Lv.50 鬼劍士 EX":    "lv.50 鬼剑士 ex",
		"한국어 ÄÖ":          "한국어 äö",
		"劍\xff\xfeA":      "剑\xff\xfea",
		"equipment/a.equ": "equipment/a.equ",
	} {
		if got := NormalizeZH(in); got != want {
			t.Errorf("NormalizeZH(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeZHTable(t *testing.T) {
	n := utf8.RuneCountInString(zhPairs)
	if n%2 != 0 || n/2 < 2500 {
		t.Fatalf("table has %d characters", n)
	}
	var prev rune
	for i, r := range []rune(zhPairs) {
		if i%2 == 0 {
			if r <= prev {
				t.Errorf("%c is duplicated or out of order", r)
			}
			prev = r
			continue
		}
		if foldRune(r) != r {
			t.Errorf("folded form %c is folded again", r)
		}
		if foldRune(prev) != r {
			t.Errorf("%c folds to %c, want %c", prev, foldRune(prev), r)
		}
	}
}

func TestNormalizeZHAllocations(t *testing.T) {
	for _, s := range []string{"equipment/character/common/coat.equ", "无影剑-艾雷诺 lv50"} {
		if n := testing.AllocsPerRun(100, func() { NormalizeZH(s) }); n != 0 {
			t.Errorf("%q: %v allocations, want 0", s, n)
		}
	}
}

func BenchmarkNormalizeZH(b *testing.B) {
	for _, s := range []string{"equipment/character/common/coat.equ", "傳承 : 無影劍-艾雷諾"} {
		b.Run(s[:3], func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				NormalizeZH(s)
			}
		})
	}
}

func openZHArchive(t *testing.T) *pvf.Archive {
	t.Helper()
	st := pvf.NewStringTable(pvf.EncodingTW)
	compile := func(text string) []byte {
		data, errs := pvf.Compile(text, st, false)
		if len(errs) > 0 {
			t.Fatal(errs)
		}
		return data
	}
	files := map[string][]byte{
		"equipment/a.equ": compile("#PVF_File\n[name]\n`無影劍 - 傳承`\n[name2]\n`Shadowless`\n[equipment type]\n`[weapon]`\n"),
		"equipment/b.equ": compile("#PVF_File\n[name]\n`强化护腿`\n[equipment type]\n`[pants]`\n[explain]\n`史詩裝備`\n"),
	}
	lst, err := pvf.EncodeLst([]pvf.LstEntry{{Code: 1, RelPath: "a.equ"}, {Code: 2, RelPath: "b.equ"}}, st)
	if err != nil {
		t.Fatal(err)
	}
	files["equipment/equipment.lst"] = lst
	files["stringtable.bin"] = st.Encode()
	p := filepath.Join(t.TempDir(), "Script.pvf")
	if err := pvf.CreateSyntheticArchive(p, nil, 1, files); err != nil {
		t.Fatal(err)
	}
	arc, err := pvf.Open(p, pvf.OpenOptions{Encoding: pvf.EncodingTW})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { arc.Close() })
	return arc
}

func TestSearchFoldsChinese(t *testing.T) {
	idx, err := Build(openZHArchive(t), BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		q    SearchQuery
		want int32
	}{
		{SearchQuery{Query: "无影剑"}, 1},
		{SearchQuery{Query: "無影劍"}, 1},
		{SearchQuery{Query: "SHADOW"}, 1},
		{SearchQuery{Query: "強化護腿"}, 2},
		{SearchQuery{Query: "weapon"}, 1},
		{SearchQuery{EquipType: "PANTS"}, 2},
		{SearchQuery{Tag: "[explain]", TagValue: "史诗装备"}, 2},
	} {
		res := idx.Search(tc.q)
		if res.Total != 1 || res.Items[0].Code != tc.want {
			t.Errorf("%+v: got %+v, want code %d", tc.q, res, tc.want)
			continue
		}
		if pos, ok := idx.FindItemPosition(tc.q, res.Items[0].Path); !ok || pos != 0 {
			t.Errorf("%+v: position %d, %v", tc.q, pos, ok)
		}
	}
}

func TestRealPVFSearchFoldsChinese(t *testing.T) {
	pvfPath := os.Getenv("PVFFORGE_TEST_PVF")
	if pvfPath == "" {
		t.Skip("PVFFORGE_TEST_PVF not set")
	}
	arc, err := pvf.Open(pvfPath, pvf.OpenOptions{Encoding: pvf.EncodingAuto})
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	idx, err := Build(arc, BuildOptions{Categories: []domain.Category{domain.CategoryEquipment, domain.CategoryStackable}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range [][2]string{
		{"剑", "劍"}, {"无影剑", "無影劍"}, {"强化", "強化"}, {"护腿", "護腿"}, {"传承", "傳承"},
		{"鬼剑士", "鬼劍士"}, {"礼盒", "禮盒"}, {"宠物", "寵物"},
	} {
		hans, hant := idx.Search(SearchQuery{Query: p[0]}), idx.Search(SearchQuery{Query: p[1]})
		if hans.Total == 0 || hans.Total != hant.Total {
			t.Errorf("%s: %d results, %s: %d", p[0], hans.Total, p[1], hant.Total)
			continue
		}
		t.Logf("%s / %s: %d results, first %d %s", p[0], p[1], hans.Total, hans.Items[0].Code, hans.Items[0].Name)
	}
}
