package domain_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func apply(t *testing.T, script string, patches ...domain.SectionPatch) string {
	t.Helper()
	text, err := domain.ApplySectionPatches([]byte(script), nil, nil, patches)
	must(t, err)
	return compact(text)
}

func compact(text string) string {
	return strings.Join(strings.Fields(strings.TrimPrefix(text, "#PVF_File")), " ")
}

func ints(v ...int32) (out []domain.Value) {
	for _, n := range v {
		out = append(out, domain.IntValue(n))
	}
	return out
}

func TestApplySectionPatches(t *testing.T) {
	const script = "[a]\n1 2 3\n[list]\n1 2\n[/list]\n[m]\n[x]\n7\n[list]\n5\n[/list]\n[m]\n[x]\n8\n[rate]\n1.0 2.5\n[box]\n[x]\n9\n[/box]\n"
	base := compact(script)
	in := func(section string, n int) []domain.SectionRef {
		return []domain.SectionRef{{Section: section, Occurrence: n}}
	}
	for name, c := range map[string]struct {
		patch    domain.SectionPatch
		from, to string
	}{
		"no change":          {domain.SectionPatch{Section: "[a]", Values: ints(1, 2, 3)}, "", ""},
		"replace":            {domain.SectionPatch{Section: "[a]", Values: ints(4)}, "[a] 1 2 3", "[a] 4"},
		"partial":            {domain.SectionPatch{Section: "[A]", Values: ints(9), Partial: true}, "[a] 1 2 3", "[a] 9 2 3"},
		"last occurrence":    {domain.SectionPatch{Section: "[list]", Values: ints(6)}, "[list] 5", "[list] 6"},
		"first occurrence":   {domain.SectionPatch{Section: "[list]", Occurrence: 1, Values: ints(6)}, "[list] 1 2", "[list] 6"},
		"marker scope":       {domain.SectionPatch{Section: "[x]", Scope: in("[m]", 1), Values: ints(0)}, "[x] 7", "[x] 0"},
		"closed scope":       {domain.SectionPatch{Section: "[x]", Scope: in("[box]", 0), Values: ints(0)}, "[x] 9", "[x] 0"},
		"keeps floats":       {domain.SectionPatch{Section: "[rate]", Values: ints(3, 4)}, "1.0 2.5", "3.0 4.0"},
		"equal float":        {domain.SectionPatch{Section: "[rate]", Values: []domain.Value{domain.IntValue(1), domain.FloatValue(2.5)}}, "", ""},
		"missing and zero":   {domain.SectionPatch{Section: "[new]", Values: ints(0, 0), Partial: true}, "", ""},
		"missing in scope":   {domain.SectionPatch{Section: "[new]", Scope: in("[none]", 0), Values: ints(0), Partial: true}, "", ""},
		"delete":             {domain.SectionPatch{Section: "[list]", Occurrence: 1, Delete: true}, "[list] 1 2 [/list] ", ""},
		"delete missing":     {domain.SectionPatch{Section: "[none]", Delete: true}, "", ""},
		"zeros in a list":    {domain.SectionPatch{Section: "[new]", Values: ints(0, 0), Closed: true}, "[/box]", "[/box] [new] 0 0 [/new]"},
		"delete marker":      {domain.SectionPatch{Section: "[m]", Occurrence: 1, Marker: true, Delete: true}, "[m] [x] 7 [list] 5 [/list] ", ""},
		"repeated same":      {domain.SectionPatch{Section: "[list]", Repeated: true, Closed: true, Items: [][]domain.Value{ints(1, 2), ints(5)}}, "", ""},
		"repeated remove":    {domain.SectionPatch{Section: "[list]", Repeated: true, Closed: true, Items: [][]domain.Value{ints(5)}}, "[list] 1 2 [/list] ", ""},
		"repeated append":    {domain.SectionPatch{Section: "[list]", Repeated: true, Closed: true, Items: [][]domain.Value{ints(1, 2), ints(5), ints(6)}}, "5 [/list]", "5 [/list] [list] 6 [/list]"},
		"repeated insert":    {domain.SectionPatch{Section: "[list]", Repeated: true, Closed: true, Items: [][]domain.Value{ints(1, 2), ints(6), ints(5)}}, "[list] 5", "[list] 6 [/list] [list] 5"},
		"create":             {domain.SectionPatch{Section: "[new]", Values: ints(1), Closed: true}, "[/box]", "[/box] [new] 1 [/new]"},
		"create in marker":   {domain.SectionPatch{Section: "[new]", Scope: in("[m]", 1), Values: ints(1)}, "5 [/list]", "5 [/list] [new] 1"},
		"create in closed":   {domain.SectionPatch{Section: "[new]", Scope: in("[box]", 0), Values: ints(1)}, "[x] 9", "[x] 9 [new] 1"},
		"create scope":       {domain.SectionPatch{Section: "[new]", Scope: in("[pvp]", 0), Values: ints(1)}, "[/box]", "[/box] [pvp] [new] 1 [/pvp]"},
		"next marker":        {domain.SectionPatch{Section: "[m]", Occurrence: 3, Marker: true, Force: true}, "[/box]", "[/box] [m]"},
		"fraction in ints":   {domain.SectionPatch{Section: "[a]", Values: []domain.Value{domain.FloatValue(0.5)}}, "[a] 1 2 3", "[a] 0.5"},
		"nested tags in row": {domain.SectionPatch{Section: "[box]", Values: []domain.Value{domain.TagValue("[y]"), domain.StringValue("s")}}, "[box] [x] 9", "[box] [y] `s`"},
	} {
		want := base
		if c.from != "" {
			if strings.Count(base, c.from) != 1 {
				t.Fatalf("%s: bad test: %q", name, c.from)
			}
			want = strings.TrimSpace(strings.Replace(base, c.from, c.to, 1))
		}
		if got := apply(t, script, c.patch); got != want {
			t.Errorf("%s:\n got %s\nwant %s", name, got, want)
		}
	}

	for name, p := range map[string]domain.SectionPatch{
		"backtick":     {Section: "[a]", Values: []domain.Value{domain.StringValue("a`b")}},
		"bad tag":      {Section: "new", Values: ints(1)},
		"bad nested":   {Section: "[a]", Values: []domain.Value{domain.TagValue("[a][b]")}},
		"out of range": {Section: "[a]", Values: []domain.Value{{Type: pvf.TokenInt, Num: 1 << 40}}},
	} {
		if _, err := domain.ApplySectionPatches([]byte(script), nil, nil, []domain.SectionPatch{p}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	_, err := domain.ApplySectionPatches([]byte(script), nil, nil, []domain.SectionPatch{{Section: "[x]", Scope: in("[m]", 5), Values: ints(1)}})
	if !errors.Is(err, domain.ErrSectionNotFound) {
		t.Errorf("missing scope: %v", err)
	}
}

func TestPatchesKeepStringLinks(t *testing.T) {
	st := pvf.NewStringTable(pvf.EncodingUTF8)
	raw, errs := pvf.Compile("[name]\n<3::name_1`x`>\n[tab name]\n<3::tab_1``> <3::tab_2``>\n[/tab name]\n[sell item]\n1 -2 2\n[/sell item]", st, false)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	sv := pvf.NewStringView()
	shop, err := domain.ParseShop(raw, st, sv)
	must(t, err)
	if len(shop.Tabs) != 2 || shop.Tabs[1].Name != "tab_2" {
		t.Fatalf("%+v", shop)
	}
	shop.Tabs[0], shop.Tabs[1] = shop.Tabs[1], shop.Tabs[0]
	shop.Tabs = append(shop.Tabs, domain.ShopTab{Name: "new", Items: []int32{5}})
	text, err := domain.ApplySectionPatches(raw, st, sv, domain.BuildShopPatch(shop))
	must(t, err)
	want := "[name] <3::name_1``> [tab name] <3::tab_2``> <3::tab_1``> `new` [/tab name] [sell item] 2 -2 1 -2 5 [/sell item]"
	if got := compact(text); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestGiftBoxEditor(t *testing.T) {
	box, err := domain.ParseGiftBox([]byte(`[name]
`+"`x`"+`
[package data]
10 1 11 2
[/package data]
[booster info]
[avatar]
1 40001 500 1 7 3 40002 500 1 -1 0
[/avatar]
[cera]
2 100 900 1 101 100 5
[/cera]
[/booster info]
[booster select category]
0 1
[default select]
2
[equipment]
20 1 21 1
[/equipment]
[avatar]
40001 1 30 0
[/avatar]
[/booster select category]
[random]
[random list]
1 50 2 0 51 10 1 1
[/random list]
[default list]
1 60 3 0
[/default list]
[sealing removal item]
900 3
[/sealing removal item]
[/random]
`), nil, nil)
	must(t, err)
	want := domain.GiftBoxData{
		Package: []domain.GiftItem{{Code: 10, Count: 1}, {Code: 11, Count: 2}},
		Pools: []domain.GiftPool{
			{Kind: "[avatar]", Draws: 1, HasPeriod: true, Items: []domain.GiftItem{{Code: 40001, Weight: 500, Count: 1, Period: 7, Option: 3}, {Code: 40002, Weight: 500, Count: 1, Period: -1}}},
			{Kind: "[cera]", Draws: 2, Items: []domain.GiftItem{{Code: 100, Weight: 900, Count: 1}, {Code: 101, Weight: 100, Count: 5}}},
		},
		Choices: []domain.GiftChoice{{Sub: 1, Groups: []domain.GiftGroup{
			{Kind: "[default select]", Setting: true, Values: []int32{2}},
			{Kind: "[equipment]", Items: []domain.GiftItem{{Code: 20, Count: 1}, {Code: 21, Count: 1}}},
			{Kind: "[avatar]", HasPeriod: true, Items: []domain.GiftItem{{Code: 40001, Count: 1, Period: 30}}},
		}}},
		RandomLists: []domain.GiftRandomList{{Draws: 1, Fallback: domain.GiftItem{Code: 50, Count: 2},
			Items: []domain.GiftItem{{Code: 51, Weight: 10, Count: 1, Announce: 1}}}},
		RandomDefault:  domain.GiftRandomList{Draws: 1, Fallback: domain.GiftItem{Code: 60, Count: 3}, Items: []domain.GiftItem{}},
		RandomKey:      []domain.GiftItem{{Code: 900, Count: 3}},
		RandomIsScoped: true,
	}
	if !reflect.DeepEqual(box, want) {
		t.Errorf("got  %+v\nwant %+v", box, want)
	}
	if box.IsEmpty() {
		t.Error("IsEmpty")
	}
	if c := domain.Chances(box.Pools[1].Items); c[0] != 0.9 || c[1] != 0.1 {
		t.Errorf("chances: %v", c)
	}

	text := apply(t, "[name]\n`x`\n", domain.BuildGiftBoxPatch(domain.GiftBoxData{
		Package: []domain.GiftItem{{Code: 5, Count: 6}}, SelectionNum: 1,
	})...)
	if text != "[name] `x` [package data] 5 6 [/package data] [booster selection num] 1" {
		t.Errorf("new box: %s", text)
	}
}

func TestShopEditor(t *testing.T) {
	const script = "[NPC]\n5\n[type]\n`[etc shop]`\n[sell item]\n1 2 -1 -1 -1 -1 -1 -2 3 -1 -1 -1 -1 -1 -1\n[/sell item]\n"
	shop, err := domain.ParseShop([]byte(script), nil, nil)
	must(t, err)
	if shop.NPC != 5 || shop.Type != "[etc shop]" || len(shop.Tabs) != 2 || len(shop.Tabs[1].Items) != domain.ShopColumns {
		t.Fatalf("%+v", shop)
	}
	shop.Tabs[0].AddItem(9)
	shop.Tabs[0].SwapSlots(0, 1)
	if !shop.Tabs[1].RemoveItem(3) || shop.Tabs[1].RemoveItem(3) {
		t.Error("RemoveItem")
	}
	want := "[NPC] 5 [type] `[etc shop]` [sell item] 2 1 9 -1 -1 -1 -1 -2 -1 -1 -1 -1 -1 -1 -1 [/sell item]"
	if got := apply(t, script, domain.BuildShopPatch(shop)...); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	var tab domain.ShopTab
	for i := range int32(8) {
		tab.AddItem(i)
	}
	if len(tab.Items) != 14 || tab.Items[7] != 7 || tab.Items[8] != domain.ShopEmptySlot {
		t.Errorf("AddItem: %v", tab.Items)
	}

	price, err := domain.ParseItemPrice([]byte("[price]\n100\n[need material]\n3037 5\n"), nil, nil)
	must(t, err)
	price.Price, price.Value = 200, 40
	price.NeedMaterial = append(price.NeedMaterial, domain.CodeCount{Code: 3038, Count: 1})
	if got := apply(t, "[price]\n100\n[need material]\n3037 5\n", domain.BuildItemPricePatch(price)...); got != "[price] 200 [need material] 3037 5 3038 1 [value] 40" {
		t.Errorf("price: %s", got)
	}
}

func TestCeraShopEditor(t *testing.T) {
	const script = "[coin]\n9000 1 1 0 0 5 `a b` 0 0 -1 9002 1 10 0 0 50 `b` 0 0 60\n[/coin]\n[item]\n[/item]\n" +
		"[package]\n8 700 0 0 99 `p` 0 0 1 2\n[/package]\n[avatar]\n" +
		"1 100 0 30 0 5 9 2 101 0 30 0 5 9 3 102 0 30 0 5 9 4 103 0 30 0 5 9 5 104 0 30 0 5 9 6 105 0 30 0 5 9\n[/avatar]\n[gift only]\n9000\n[/gift only]\n"
	shop, err := domain.ParseCeraShop([]byte(script), nil, nil)
	must(t, err)
	if len(shop.ReadOnly) > 0 || len(shop.Sections) != 4 {
		t.Fatalf("%+v", shop)
	}
	coin := shop.Section("[coin]")
	if g := coin.Goods[1]; g.GoodsID != 9002 || g.Count != 10 || g.Price != 50 || g.Name != "b" || g.OriginalPrice != 60 {
		t.Errorf("goods: %+v", g)
	}

	if s := shop.Section("[avatar]"); s.Layout != domain.CeraLayoutAvatarOld || len(s.Goods) != 6 {
		t.Errorf("avatars: %+v", s)
	}
	if shop.Section("[package]").Goods[0].Price != 99 || shop.NextGoodsID() != 9003 || !slices.Equal(shop.GiftOnly, []int32{9000}) {
		t.Errorf("%+v", shop)
	}
	coin.Goods[0].Price = 7
	item := shop.Section("[item]")
	item.Goods = append(item.Goods, domain.CeraGoods{GoodsID: 9003, ItemCode: 77, Count: 1, Price: 10, Name: "新", OriginalPrice: -1})
	got := apply(t, script, domain.BuildCeraShopPatch(shop)...)
	if !strings.Contains(got, "9000 1 1 0 0 7 `a b` 0 0 -1 9002") || !strings.Contains(got, "[item] 9003 77 1 0 0 10 `新` 0 0 -1 [/item]") {
		t.Errorf("got %s", got)
	}
}

func TestDropEditors(t *testing.T) {
	const script = "[independent drop]\n" +
		"0 100 0 1 2 3 4 5 1 1 1 1 1 10 20 -1 1\n[list]\n3037 5 3038 6\n[/list]\n" +
		"1 200 3037 1 1.5 1 1 1 1 1 1 1 1 0 0 -1 0\n" +
		"0 100 0 1 1 1 1 1 1 1 1 1 1 0 0 -1 2\n[list]\n42\n[/list]\n[/independent drop]\n"
	drops, err := domain.ParseIndependentDrop([]byte(script), nil, nil)
	must(t, err)
	if len(drops.Entries) != 3 || len(drops.ReadOnly) > 0 || drops.Entries[0].List[1].Weight != 6 || drops.Entries[1].Rates[1] != 1.5 || drops.Entries[2].ListID != 42 {
		t.Fatalf("%+v", drops)
	}
	for _, c := range []struct {
		filter domain.DropFilter
		want   []int
		total  int
	}{
		{domain.DropFilter{}, []int{0, 1, 2}, 3},
		{domain.DropFilter{Offset: 1, Limit: 1}, []int{1}, 3},
		{domain.DropFilter{Target: 100}, []int{0, 2}, 2},
		{domain.DropFilter{Item: 3037}, []int{0, 1}, 2},
		{domain.DropFilter{Target: 100, Level: 30}, []int{2}, 1},
		{domain.DropFilter{SharedList: 42}, []int{2}, 1},
		{domain.DropFilter{Item: 1}, nil, 0},
	} {
		if got, total := drops.Page(c.filter); !slices.Equal(got, c.want) || total != c.total {
			t.Errorf("%+v: got %v of %d", c.filter, got, total)
		}
	}
	drops.RemoveEntry(1)
	drops.Entries = append(drops.Entries, domain.NewIndependentDrop(300, 9, domain.DropRateMax))
	got := apply(t, script, domain.BuildIndependentDropPatch(drops)...)
	if strings.Contains(got, "3037 1 1.5") || !strings.HasSuffix(got, "0 300 9 1000000 1000000 1000000 1000000 1000000 1 1 1 1 1 0 0 -1 0 [/independent drop]") {
		t.Errorf("got %s", got)
	}

	const world = "[world drop]\n1 0 10 5 11 15 -1 2 0 10 7 -1 3 0 -1\n[/world drop]\n"
	w, err := domain.ParseWorldDrop([]byte(world), nil, nil)
	must(t, err)
	if rows, total := w.Page(domain.DropFilter{Item: 10, Limit: 1}); total != 2 || len(rows) != 1 || rows[0].Chance != 0.25 {
		t.Errorf("world page: %+v of %d", rows, total)
	}
	if n := w.SetWeight(10, 0, 0, 0); n != 2 {
		t.Errorf("SetWeight changed %d tiers", n)
	}
	if n := w.AddItem(12, 3, 2, 3); n != 2 {
		t.Errorf("AddItem changed %d tiers", n)
	}
	if n := w.RemoveItem(11, 0, 0); n != 1 {
		t.Errorf("RemoveItem changed %d tiers", n)
	}
	if got := apply(t, world, domain.BuildWorldDropPatch(w)...); got != "[world drop] 1 0 10 0 -1 2 0 10 0 12 3 -1 3 0 12 3 -1 [/world drop]" {
		t.Errorf("world: %s", got)
	}

	const mob = "[item]\n3111 1000\n[/item]\n[common champion drop item]\n[/common champion drop item]\n"
	m, err := domain.ParseMonsterDrop([]byte(mob), nil, nil)
	must(t, err)
	m.Champion = append(m.Champion, domain.DropItem{Code: 5, Weight: 6})
	m.Items = nil
	if got := apply(t, mob, domain.BuildMonsterDropPatch(m)...); got != "[item] [/item] [common champion drop item] 5 6 [/common champion drop item]" {
		t.Errorf("monster: %s", got)
	}

	const hell = "[hellparty basic values]\n[max base value]\n100\n[party rates]\n0 1800\n[/hellparty basic values]\n[difficulty]\n2\n`A`\n8 5 3 70 0\n`B`\n6 4 97 30 0\n[/difficulty]\n" +
		"[hellparty monster group]\n[group index]\n1\n[group]\n`B`\n10618 1 200 0\n[/group]\n[/hellparty monster group]\n"
	h, err := domain.ParseHellParty([]byte(hell), nil, nil)
	must(t, err)
	if len(h.ReadOnly) > 0 || h.MaxBaseValue != 100 || h.Difficulties[1].Grade != "B" || !h.Groups[0].Members[0].IsAPC {
		t.Fatalf("%+v", h)
	}
	h.PartyRates[1] = 2000
	h.Difficulties = append(h.Difficulties, domain.HellDifficulty{Grade: "C", ItemCount: 1})
	h.Groups = append(h.Groups, domain.HellGroup{Index: 2, Grade: "A", Members: []domain.HellMember{{Code: 7}}})
	got = apply(t, hell, domain.BuildHellPartyPatch(h)...)
	if !strings.Contains(got, "0 2000 [/hellparty basic values] [difficulty] 3 `A`") || !strings.Contains(got, "`C` 0 1 0 0 0 [/difficulty]") ||
		!strings.HasSuffix(got, "[/group] [group index] 2 [group] `A` 7 0 [/group] [/hellparty monster group]") {
		t.Errorf("hell party: %s", got)
	}
}

func TestQuestEditor(t *testing.T) {
	const script = "[name]\n`q`\n[level]\n15 99\n[npc index]\n28\n[pre required quest]\n1\n[/pre required quest]\n[pre required quest]\n2 3\n[/pre required quest]\n" +
		"[type]\n`[meet npc]`\n[int data]\n28\n[/int data]\n[reward type]\n`[item]`\n[reward int data]\n0 1 77 `[job]` 8 2 5\n[/reward int data]\n"
	q, err := domain.ParseQuest([]byte(script), nil, nil)
	must(t, err)
	if len(q.ReadOnly) > 0 || q.MinLevel != 15 || !reflect.DeepEqual(q.Prerequisites, [][]int32{{1}, {2, 3}}) ||
		!reflect.DeepEqual(q.Rewards, []domain.QuestReward{{Count: 1}, {Code: 77, ForJob: true, Job: 8, Grow: 2, Count: 5}}) {
		t.Fatalf("%+v", q)
	}
	q.MaxLevel, q.SolveMessage = 70, "好\n了"
	q.Prerequisites = q.Prerequisites[1:]
	q.Rewards[1].Count = 6
	q.SelectRewards = []domain.QuestReward{{Code: 9, Count: 1}}
	text, err := domain.ApplySectionPatches([]byte(script), nil, nil, domain.BuildQuestPatch(q))
	must(t, err)
	if !strings.Contains(text, "`好\r\n了`") {
		t.Errorf("line break: %q", text)
	}
	again, err := domain.ParseQuest([]byte(text), nil, nil)
	must(t, err)
	again.SolveMessage = strings.ReplaceAll(again.SolveMessage, "\r\n", "\n")
	if !reflect.DeepEqual(again, q) {
		t.Errorf("got  %+v\nwant %+v", again, q)
	}

	const other = "[min level]\n1\n[max level]\n5\n[reward exp]\n100\n[reward gold]\n200\n"
	q, err = domain.ParseQuest([]byte(other), nil, nil)
	must(t, err)
	q.MinLevel, q.RewardGold, q.RewardSP = 2, 300, 4
	if got := apply(t, other, domain.BuildQuestPatch(q)...); got != "[min level] 2 [max level] 5 [reward exp] 100 [reward gold] 300 [reward sp] 4" {
		t.Errorf("split levels: %s", got)
	}
}

const dungeonScript = "[name]\n`d`\n[basis level]\n15\n[maze info]\n[size]\n3 2\n[greed]\n`BBNNEE\r\n AAII\r\n AA`\n[start map]\n0 0\n[/start map]\n[boss map]\n2 0\n[/boss map]\n" +
	"[map specification]\n1 0 501 502\n[/map specification]\n[maze info]\n[size]\n1 1\n[greed]\n`AA`\n"

func TestRoomCodes(t *testing.T) {
	for e := domain.RoomExits(0); e < 16; e++ {
		if got, ok := domain.ParseRoomCode(e.RoomCode()); !ok || got != e {
			t.Errorf("%d -> %s -> %d", e, e.RoomCode(), got)
		}
	}
	if (domain.ExitRight|domain.ExitUp|domain.ExitLeft|domain.ExitDown).RoomCode() != "PP" || domain.ExitDown.RoomCode() != "II" {
		t.Error("wrong letters")
	}
	for _, bad := range []string{"", "A", "AB", "QQ", "aa"} {
		if _, ok := domain.ParseRoomCode(bad); ok {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestDungeonEditor(t *testing.T) {
	d, err := domain.ParseDungeon([]byte(dungeonScript), nil, nil)
	must(t, err)
	if len(d.Mazes) != 2 || len(d.ReadOnly) > 0 || d.Mazes[1].Width != 1 {
		t.Fatalf("%+v", d)
	}
	m := &d.Mazes[0]
	cells := m.Cells()
	if len(cells) != 2 || len(cells[0]) != 3 || !cells[0][0].IsStart || !cells[0][2].IsBoss || cells[0][1].Exits != domain.ExitRight|domain.ExitLeft|domain.ExitDown ||
		!slices.Equal(cells[0][1].Maps, []int32{501, 502}) || !cells[1][0].Empty {
		t.Errorf("cells: %+v", cells)
	}

	must(t, m.SetRoom(0, 0, domain.ExitRight|domain.ExitDown|domain.ExitLeft, true))
	if cells = m.Cells(); cells[0][0].RoomCode != "JJ" || cells[1][0].Exits != domain.ExitUp || cells[0][1].Exits&domain.ExitLeft == 0 {
		t.Errorf("SetRoom: %q", m.Greed)
	}
	if err := m.SetRoom(3, 0, 0, false); err == nil {
		t.Error("room outside of the grid accepted")
	}
	must(t, m.Resize(2, 3))
	if len(m.Boss) != 0 || len(m.Rooms) != 1 || m.Greed != "JJNN\r\n CCII\r\n AAAA" {
		t.Errorf("Resize: %+v", m)
	}
	d.Mazes = append(d.Mazes, domain.DungeonMaze{Width: 1, Height: 1, Greed: "BB", Start: []domain.MapPoint{{}}})
	d.NoFatigue = true
	text, err := domain.ApplySectionPatches([]byte(dungeonScript), nil, nil, domain.BuildDungeonPatch(d))
	must(t, err)
	again, err := domain.ParseDungeon([]byte(text), nil, nil)
	must(t, err)
	again.Mazes[0].Boss = nil
	d.Mazes[0].Boss = nil
	if !reflect.DeepEqual(again, d) {
		t.Errorf("got  %+v\nwant %+v", again, d)
	}
	text = apply(t, dungeonScript, domain.RemoveMazePatch(0))
	if text != "[name] `d` [basis level] 15 [maze info] [size] 1 1 [greed] `AA`" {
		t.Errorf("RemoveMazePatch: %s", text)
	}
	d.NoFatigue = false
	if got := apply(t, "[no fatigue]\n[name]\n`d`", domain.BuildDungeonPatch(domain.DungeonData{Name: "d"})...); got != "[name] `d`" {
		t.Errorf("flag: %s", got)
	}
}

func TestTownAndMapEditors(t *testing.T) {
	const town = "[area]\n0 `a.map` `[minimap rect]` 1 2 3 4 `[/minimap rect]` `[normal]`\n[/area]\n[area]\n1 `g.map` `[use private store]` 1 `[gate]` 474 234\n[/area]\n[name]\n`t`\n"
	data, err := domain.ParseTown([]byte(town), nil, nil)
	must(t, err)
	if len(data.ReadOnly) > 0 || data.Areas[0].MinimapRect != [4]int32{1, 2, 3, 4} {
		t.Fatalf("%+v", data)
	}
	if p, ok := data.Areas[1].Gate(); !ok || p != (domain.MapPoint{X: 474, Y: 234}) {
		t.Errorf("gate: %v", p)
	}
	data.Areas[0].MinimapRect[3] = 9
	data.Areas[1].SetGate(domain.MapPoint{X: 5, Y: 6})
	want := "[area] 0 `a.map` `[minimap rect]` 1 2 3 9 `[/minimap rect]` `[normal]` [/area] [area] 1 `g.map` `[use private store]` 1 `[gate]` 5 6 [/area] [name] `t`"
	if got := apply(t, town, domain.BuildTownPatch(data)...); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}

	const room = "[map name]\n`m`\n[NPC]\n5 `[left]` 1 2 0\n[/NPC]\n[monster]\n" +
		"10 1 0 100 200 0 1 1 `[fixed]` `[champion]` 4 `[Immune-Fire]` `[Speedup-Move]` 11 0 60 100 200 0 1 1 `[fixed]` `[NPC]` 1007 `[boss]` 12 1 0 1 2 0 1 1 `[fixed]` `[champion]` 0\n[/monster]\n" +
		"[monster specific AI]\n`[normal]` `[roaming]` 1 5 6 `[normal]`\n[/monster specific AI]\n[passive object]\n723 0 0 1\n[/passive object]\n[pathgate pos]\n1 2 3 4 5 6 7 8\n"
	m, err := domain.ParseMap([]byte(room), nil, nil)
	must(t, err)
	if len(m.ReadOnly) > 0 || len(m.Monsters) != 3 || len(m.Monsters[0].Extra) != 3 || len(m.Monsters[1].Extra) != 2 || len(m.Monsters[2].Extra) != 1 ||
		m.Monsters[1].Relative || m.Monsters[1].Level != 60 || m.PathGates[3] != (domain.MapPoint{X: 7, Y: 8}) || len(m.MonsterAI[1].Args) != 3 {
		t.Fatalf("%+v", m)
	}
	m.RemoveMonster(1)
	m.AddMonster(domain.MapMonster{Code: 13, Relative: true, X: 50, Y: 60, Param1: 1, Param2: 1})
	m.NPCs[0].X = 9
	got := apply(t, room, domain.BuildMapPatch(m)...)
	if !strings.Contains(got, "[NPC] 5 `[left]` 9 2 0 [/NPC]") || !strings.Contains(got, "`[champion]` 0 13 1 0 50 60 0 1 1 `[fixed]` `[normal]` [/monster]") ||
		!strings.Contains(got, "[monster specific AI] `[normal]` `[normal]` `[normal]` [/monster specific AI]") {
		t.Errorf("map: %s", got)
	}
}

func TestSkillEditor(t *testing.T) {
	const script = "[name]\n`s`\n[required level]\n5\n[pre required skill]\n3 1\n[/pre required skill]\n[dungeon]\n[cool time]\n6000 5000\n[level info]\n2 10 1.5 20 2.5\n[/level info]\n[/dungeon]\n"
	s, err := domain.ParseSkill([]byte(script), nil, nil)
	must(t, err)
	mode := s.Mode("[dungeon]")
	if len(s.ReadOnly) > 0 || mode.CoolTime != [2]float64{6000, 5000} || !reflect.DeepEqual(mode.LevelInfo.Rows, [][]float64{{10, 1.5}, {20, 2.5}}) || !s.Mode("[pvp]").IsEmpty() {
		t.Fatalf("%+v", s)
	}
	mode.LevelInfo.SetLevels(3)
	mode.ConsumeMP = [2]float64{17, 196}
	s.Mode("[pvp]").CoolTime = [2]float64{1, 2}
	s.RequiredLevel, s.PurchaseCost = 10, []int32{15}
	got := apply(t, script, domain.BuildSkillPatch(s)...)
	want := "[name] `s` [required level] 10 [pre required skill] 3 1 [/pre required skill] [dungeon] [cool time] 6000 5000 [level info] 2 10 1.5 20 2.5 30 3.5 [/level info] [consume MP] 17 196 [/dungeon]" +
		" [purchase cost] 15 [/purchase cost] [pvp] [cool time] 1 2 [/pvp]"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestBuildSkillTree(t *testing.T) {
	need := func(ids ...int32) (out []domain.SkillRequirement) {
		for _, id := range ids {
			out = append(out, domain.SkillRequirement{Skill: id, Level: 1})
		}
		return out
	}
	tree := domain.BuildSkillTree("swordman", []domain.SkillNode{
		{Code: 1, Job: "swordman", RequiredLevel: 1},
		{Code: 2, Job: "swordman", RequiredLevel: 5, PreRequired: need(1)},
		{Code: 3, Path: "skill/Swordman/x.skl", RequiredLevel: 5, PreRequired: need(1, 99)},
		{Code: 4, Job: "swordman", RequiredLevel: 10, PreRequired: need(3, 2)},
		{Code: 5, Job: "swordman", RequiredLevel: 10, PreRequired: need(6)},
		{Code: 6, Job: "swordman", RequiredLevel: 10, PreRequired: need(5)},
		{Code: 1, Job: "mage", RequiredLevel: 70},
	})
	if len(tree.Nodes) != 6 || len(tree.Tiers) != 3 || !slices.Equal(tree.Tiers[1].Skills, []int32{2, 3}) || !slices.Equal(tree.Cycles, []int32{5, 6}) {
		t.Errorf("%+v", tree)
	}
	if n := tree.Nodes[4]; n.Depth != 2 || n.Tier != 2 || !slices.Equal(tree.Nodes[1].Children, []int32{2, 3}) {
		t.Errorf("%+v", n)
	}
	if !slices.Contains(tree.Edges, domain.SkillTreeEdge{From: 99, To: 3, Level: 1, Missing: true}) {
		t.Errorf("edges: %+v", tree.Edges)
	}
}

func realPVF(t *testing.T) *pvf.Archive {
	t.Helper()
	path := os.Getenv("PVFFORGE_TEST_PVF")
	if path == "" {
		t.Skip("PVFFORGE_TEST_PVF not set")
	}
	arc, err := pvf.Open(path, pvf.OpenOptions{})
	must(t, err)
	t.Cleanup(func() { arc.Close() })
	return arc
}

func oneOf(names ...string) func(string) bool {
	return func(p string) bool { return slices.Contains(names, p) }
}

func under(dir, ext string) func(string) bool {
	return func(p string) bool { return strings.HasPrefix(p, dir) && strings.HasSuffix(p, ext) }
}

type parseFunc[T any] func([]byte, *pvf.StringTable, *pvf.StringView) (T, error)

type editor struct {
	name  string
	files func(path string) bool
	run   func(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (patches []domain.SectionPatch, readOnly []string, err error)
}

func newEditor[T any](name string, files func(string) bool, parse parseFunc[T], build func(T) []domain.SectionPatch) editor {
	return editor{name, files, func(raw []byte, st *pvf.StringTable, sv *pvf.StringView) ([]domain.SectionPatch, []string, error) {
		data, err := parse(raw, st, sv)
		if err != nil {
			return nil, nil, err
		}
		return build(data), reflect.ValueOf(data).FieldByName("ReadOnly").Interface().([]string), nil
	}}
}

func TestRealEditorsAreLossless(t *testing.T) {
	arc := realPVF(t)
	st, sv := arc.StringTable(), arc.StringView()
	editors := []editor{
		newEditor("gift box", under("stackable/", ".stk"), domain.ParseGiftBox, domain.BuildGiftBoxPatch),
		newEditor("item price", under("stackable/", ".stk"), domain.ParseItemPrice, domain.BuildItemPricePatch),
		newEditor("equipment price", under("equipment/", ".equ"), domain.ParseItemPrice, domain.BuildItemPricePatch),
		newEditor("shop", under("itemshop/", ".shp"), domain.ParseShop, domain.BuildShopPatch),
		newEditor("cera shop", oneOf("etc/cerashop.etc", "etc/newcashshop.etc", "etc/cerashop_first.etc", "etc/mileageshop.etc", "cashshop/newarad_cashshop.shp"),
			domain.ParseCeraShop, domain.BuildCeraShopPatch),
		newEditor("independent drop", oneOf("etc/independent_drop.etc"), domain.ParseIndependentDrop, domain.BuildIndependentDropPatch),
		newEditor("drop list", under("etc/independentdrop/", ".etc"), domain.ParseDropList, domain.BuildDropListPatch),
		newEditor("world drop", under("etc/worlddrop", ".etc"), domain.ParseWorldDrop, domain.BuildWorldDropPatch),
		newEditor("monster drop", under("monster/", ".mob"), domain.ParseMonsterDrop, domain.BuildMonsterDropPatch),
		newEditor("hell party", oneOf("etc/hellparty.etc"), domain.ParseHellParty, domain.BuildHellPartyPatch),
		newEditor("quest", under("n_quest/", ".qst"), domain.ParseQuest, domain.BuildQuestPatch),
		newEditor("dungeon", under("dungeon/", ".dgn"), domain.ParseDungeon, domain.BuildDungeonPatch),
		newEditor("town", under("town/", ".twn"), domain.ParseTown, domain.BuildTownPatch),
		newEditor("map", under("map/", ".map"), domain.ParseMap, domain.BuildMapPatch),
		newEditor("skill", under("skill/", ".skl"), domain.ParseSkill, domain.BuildSkillPatch),
	}
	type stats struct{ files, readOnly, failed int }
	results := make([]stats, len(editors))
	var mu sync.Mutex
	paths := make(chan string, 256)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range paths {
				raw, err := arc.ReadFile(path)
				if err != nil {
					t.Errorf("%s: %v", path, err)
					continue
				}
				if !pvf.IsBinaryScript(raw) {
					continue
				}
				for i, e := range editors {
					if !e.files(strings.ToLower(path)) {
						continue
					}
					patches, readOnly, err := e.run(raw, st, sv)
					var got, want string
					if err == nil {
						got, err = domain.ApplySectionPatches(raw, st, sv, patches)
					}
					if err == nil {
						want, err = pvf.Decompile(raw, st, sv)
					}
					mu.Lock()
					results[i].files++
					results[i].readOnly += len(readOnly)
					if err != nil || got != want {
						if results[i].failed++; results[i].failed <= 3 {
							t.Errorf("%s: %s: the unedited script changed (%v)", e.name, path, err)
						}
					}
					mu.Unlock()
				}
			}
		}()
	}
	for _, e := range arc.Entries() {
		paths <- e.Path
	}
	close(paths)
	wg.Wait()
	for i, e := range editors {
		r := results[i]
		t.Logf("%-16s %5d files, %d read-only sections", e.name, r.files, r.readOnly)
		if r.files == 0 || r.readOnly*100 > max(r.files, 100) {
			t.Errorf("%s: %+v", e.name, r)
		}
	}
}

func parseReal[T any](t *testing.T, arc *pvf.Archive, path string, parse parseFunc[T]) T {
	t.Helper()
	raw, err := arc.ReadFile(path)
	must(t, err)
	data, err := parse(raw, arc.StringTable(), arc.StringView())
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return data
}

func TestRealEditorSamples(t *testing.T) {
	arc := realPVF(t)
	check := func(name string, ok bool, data any) {
		t.Helper()
		if !ok {
			t.Errorf("%s: %+v", name, data)
		}
	}
	box := parseReal(t, arc, "stackable/10000134.stk", domain.ParseGiftBox)
	check("cera pool", len(box.Pools) == 1 && box.Pools[0].Kind == "[cera]" && box.Pools[0].Draws == 1 && len(box.Pools[0].Items) == 28 &&
		box.Pools[0].Items[0] == domain.GiftItem{Code: 15, Weight: 735000, Count: 2}, box)
	box = parseReal(t, arc, "stackable/10000219.stk", domain.ParseGiftBox)
	check("selection box", box.SelectionNum == 3 && len(box.Choices) > 5 && box.Choices[0].Groups[0].Kind == "[recommend]" && len(box.Choices[0].Groups[1].Items) == 12, box)
	box = parseReal(t, arc, "stackable/cash/randomcerabox_1.stk", domain.ParseGiftBox)
	check("random list", box.RandomIsScoped && len(box.RandomLists) > 0 && box.RandomLists[0].Fallback.Code == 2600320 &&
		box.RandomLists[0].Items[0] == domain.GiftItem{Code: 2600294, Weight: 10, Count: 1}, box)

	shop := parseReal(t, arc, "itemshop/recipe3.shp", domain.ParseShop)
	check("shop", shop.NPC == 26 && shop.Type == "[etc shop]" && len(shop.Tabs) == 4 && shop.Tabs[0].Items[0] == 3242, shop)
	shop = parseReal(t, arc, "itemshop/oneadayitemshop.shp", domain.ParseShop)
	check("daily shop", len(shop.OneADay) > 2 && shop.OneADay[0][0] == 10000402, shop)
	cera := parseReal(t, arc, "etc/cerashop.etc", domain.ParseCeraShop)
	coin := cera.Section("[coin]")
	check("cera shop", coin != nil && coin.Goods[0].GoodsID == 9000 && coin.Goods[0].Price == 5 && len(cera.Section("[package]").Goods) > 0, coin)

	drops := parseReal(t, arc, "etc/independent_drop.etc", domain.ParseIndependentDrop)
	check("independent drop", len(drops.Entries) == 2336 && drops.Entries[0].Target == 61165 && drops.Entries[0].List[0] == domain.DropItem{Code: 690000176, Weight: 1000}, len(drops.Entries))
	world := parseReal(t, arc, "etc/worlddrop.etc", domain.ParseWorldDrop)
	check("world drop", len(world.Tiers) == 200 && world.Tiers[0].Level == 1, len(world.Tiers))
	hell := parseReal(t, arc, "etc/hellparty.etc", domain.ParseHellParty)
	check("hell party", len(hell.Groups) == 126 && len(hell.Difficulties) == 4 && hell.Difficulties[0].EquipmentCount == 8 && hell.DifficultyRates[0] == 2000, hell)
	mob := parseReal(t, arc, "monster/hunter/alex.mob", domain.ParseMonsterDrop)
	check("monster drop", len(mob.Items) == 1 && mob.Items[0] == domain.DropItem{Code: 3111, Weight: 1000}, mob)

	quest := parseReal(t, arc, "n_quest/job/job_w_09.qst", domain.ParseQuest)
	check("quest", quest.Name == "恭喜你轉職了！" && quest.MinLevel == 15 && quest.NPC == 28 && len(quest.Prerequisites) == 2 && len(quest.Rewards) == 12 &&
		quest.Rewards[0] == domain.QuestReward{Code: 2243103, Count: 1, ForJob: true, Job: 8, Grow: 1}, quest)

	dungeon := parseReal(t, arc, "dungeon/act1/grakkarakburning.dgn", domain.ParseDungeon)
	check("dungeon", len(dungeon.Mazes) == 2 && dungeon.BasisLevel == 15 && dungeon.Mazes[1].QuestConnection[1] == 215, dungeon)
	cells := dungeon.Mazes[0].Cells()
	check("cells", len(cells) == 4 && len(cells[0]) == 5 && cells[0][0].IsStart && cells[1][3].IsBoss && cells[0][1].Empty && cells[0][0].Exits == domain.ExitDown &&
		slices.Equal(cells[1][0].Maps, []int32{1206, 1207, 1208}), cells)
	town := parseReal(t, arc, "town/elvengard.twn", domain.ParseTown)
	gate, ok := town.Areas[1].Gate()
	check("town", len(town.Areas) == 3 && ok && gate == domain.MapPoint{X: 474, Y: 234} && town.Areas[0].MinimapRect == [4]int32{372, 242, 438, 268} && town.Areas[2].Type == domain.TownAreaDungeonGate, town)
	m := parseReal(t, arc, "map/elvengard/elvengard.map", domain.ParseMap)
	check("town map", len(m.NPCs) == 2 && len(m.TownGates) == 4 && m.TownGates[0].Town == 2 && len(m.Animations) > 5, m)
	m = parseReal(t, arc, "map/steelscales/15107(10,0)boss.map", domain.ParseMap)
	check("boss map", m.Type == "[boss]" && m.Greed == "EE EE" && len(m.Monsters) > 0 && len(m.MonsterAI) == len(m.Monsters) && m.PathGates[0] == domain.MapPoint{X: 151, Y: 210}, m)
	skill := parseReal(t, arc, "skill/swordman/hardattack.skl", domain.ParseSkill)
	mode := skill.Mode("[dungeon]")
	check("skill", skill.Name == "鬼斬" && skill.PurchaseCost[0] == 15 && mode.CoolTime[0] == 6000 && mode.LevelInfo.Columns == 2 && len(mode.LevelInfo.Rows) == 70 && mode.LevelInfo.Rows[1][0] == 292, skill)
}

func TestRealItemCodesResolve(t *testing.T) {
	arc := realPVF(t)
	st, sv := arc.StringTable(), arc.StringView()
	items := map[int32]bool{}
	for _, path := range []string{"stackable/stackable.lst", "equipment/equipment.lst"} {
		raw, err := arc.ReadFile(path)
		must(t, err)
		entries, err := pvf.ParseLst(raw, path, st, arc.Encoding())
		must(t, err)
		for _, e := range entries {
			items[int32(e.Code)] = true
		}
	}
	known, all := map[string]int{}, map[string]int{}
	check := func(kind string, code int32) {
		all[kind]++
		if items[code] {
			known[kind]++
		}
	}
	for _, e := range arc.Entries() {
		path := strings.ToLower(e.Path)
		isBox, isQuest := under("stackable/", ".stk")(path), under("n_quest/", ".qst")(path)
		isCera := oneOf("etc/cerashop.etc", "etc/newcashshop.etc", "etc/cerashop_first.etc", "etc/mileageshop.etc")(path)
		if !isBox && !isQuest && !isCera {
			continue
		}
		raw, err := arc.ReadFile(path)
		must(t, err)
		switch {
		case isBox:
			box, err := domain.ParseGiftBox(raw, st, sv)
			must(t, err)
			if len(box.ReadOnly) > 0 {
				continue
			}
			for _, i := range box.Package {
				check("package", i.Code)
			}
			for _, p := range box.Pools {
				for _, i := range p.Items {
					if p.Kind != "[cera]" {
						check("pool "+p.Kind, i.Code)
					}
				}
			}
			for _, l := range box.RandomLists {
				check("random fallback", l.Fallback.Code)
				for _, i := range l.Items {
					check("random list", i.Code)
				}
			}
		case isQuest:
			quest, err := domain.ParseQuest(raw, st, sv)
			must(t, err)
			for _, r := range append(quest.Rewards, quest.SelectRewards...) {
				if r.Code != 0 {
					check("quest reward", r.Code)
				}
			}
		case isCera:
			shop, err := domain.ParseCeraShop(raw, st, sv)
			must(t, err)
			for _, s := range shop.Sections {
				for _, g := range s.Goods {
					check("cera "+s.Layout, g.ItemCode)
				}
			}
		}
	}
	for kind, n := range all {
		if known[kind]*100 < n*95 {
			t.Errorf("%s: only %d of %d codes are items", kind, known[kind], n)
		}
	}
	if len(all) < 12 {
		t.Errorf("too few kinds: %v", all)
	}
}

func TestRealSkillTree(t *testing.T) {
	arc := realPVF(t)
	lst, err := arc.ReadFile("skill/swordmanskill.lst")
	must(t, err)
	entries, err := pvf.ParseLst(lst, "skill/swordmanskill.lst", arc.StringTable(), arc.Encoding())
	must(t, err)
	var nodes []domain.SkillNode
	for _, e := range entries {
		raw, err := arc.ReadFile(e.FullPath)
		if err != nil {
			continue
		}
		s, err := domain.ParseSkill(raw, arc.StringTable(), arc.StringView())
		must(t, err)
		nodes = append(nodes, domain.NewSkillNode(int32(e.Code), "swordman", e.FullPath, s))
	}
	tree := domain.BuildSkillTree("swordman", nodes)
	missing := 0
	for _, e := range tree.Edges {
		if e.Missing {
			missing++
		}
	}
	t.Logf("%d skills, %d tiers, %d edges (%d missing), %d in cycles", len(tree.Nodes), len(tree.Tiers), len(tree.Edges), missing, len(tree.Cycles))
	if len(tree.Nodes) < 100 || len(tree.Tiers) < 10 || len(tree.Edges) < 50 {
		t.Error("the tree is too small")
	}
}

func edit[T any](t *testing.T, ws *workspace.Workspace, path string, maxLines int, parse parseFunc[T], build func(T) []domain.SectionPatch, change func(*T)) {
	t.Helper()
	read := func() ([]byte, string, T) {
		raw, err := ws.ReadFile(path)
		must(t, err)
		text, _, err := ws.ReadText(path)
		must(t, err)
		data, err := parse(raw, ws.StringTable(), ws.StringView())
		must(t, err)
		return raw, text, data
	}
	raw, before, data := read()
	change(&data)
	text, err := domain.ApplySectionPatches(raw, ws.StringTable(), ws.StringView(), build(data))
	must(t, err)
	must(t, ws.StageScriptText(path, text, "test"))
	_, after, got := read()
	if !reflect.DeepEqual(got, data) {
		t.Errorf("%s: read back\n got %.1500v\nwant %.1500v", path, got, data)
	}
	if after == before {
		t.Errorf("%s: nothing changed", path)
	}
	count := map[string]int{}
	for _, l := range strings.Split(before, "\r\n") {
		count[l]--
	}
	for _, l := range strings.Split(after, "\r\n") {
		count[l]++
	}
	changed := 0
	for _, n := range count {
		changed += max(n, -n)
	}
	if changed > maxLines {
		t.Errorf("%s: %d changed lines, at most %d expected", path, changed, maxLines)
	}
}

func TestRealEditThroughWorkspace(t *testing.T) {
	arc := realPVF(t)
	ws, err := workspace.Open(filepath.Join(t.TempDir(), "s"), arc, workspace.Options{})
	must(t, err)
	defer ws.Close()

	edit(t, ws, "stackable/10000134.stk", 2, domain.ParseGiftBox, domain.BuildGiftBoxPatch, func(b *domain.GiftBoxData) {
		b.Pools[0].Items[0].Weight = 1
		b.Pools[0].Items = append(b.Pools[0].Items, domain.GiftItem{Code: 15, Weight: 5, Count: 999})
	})
	edit(t, ws, "stackable/10000134.stk", 2, domain.ParseItemPrice, domain.BuildItemPricePatch, func(p *domain.ItemPriceData) { p.Price += 5 })
	edit(t, ws, "itemshop/recipe3.shp", 2, domain.ParseShop, domain.BuildShopPatch, func(s *domain.ShopData) {
		s.Tabs[1].AddItem(3037)
		s.Tabs[0].RemoveItem(3242)
	})

	edit(t, ws, "etc/cerashop.etc", 4, domain.ParseCeraShop, domain.BuildCeraShopPatch, func(c *domain.CeraShopData) {
		coin := c.Section("[coin]")
		coin.Goods[0].Price = 6
		coin.Goods[1].Name = "復活幣"
	})
	edit(t, ws, "etc/independent_drop.etc", 12, domain.ParseIndependentDrop, domain.BuildIndependentDropPatch, func(d *domain.IndependentDropData) {
		d.Entries[0].List[0].Weight = 5
		d.Entries = append(d.Entries, domain.NewIndependentDrop(1, 3037, 1000))
	})
	edit(t, ws, "etc/worlddrop.etc", 2, domain.ParseWorldDrop, domain.BuildWorldDropPatch, func(d *domain.WorldDropData) {
		if d.SetWeight(3187, 7, 0, 0) == 0 {
			t.Error("SetWeight changed nothing")
		}
	})
	edit(t, ws, "etc/hellparty.etc", 4, domain.ParseHellParty, domain.BuildHellPartyPatch, func(h *domain.HellPartyData) {
		h.Difficulties[0].EquipmentCount = 9
		h.PartyRates[0] = 1
	})
	edit(t, ws, "monster/hunter/alex.mob", 2, domain.ParseMonsterDrop, domain.BuildMonsterDropPatch, func(d *domain.MonsterDropData) {
		d.Items = append(d.Items, domain.DropItem{Code: 3037, Weight: 500})
	})
	edit(t, ws, "n_quest/job/job_w_09.qst", 6, domain.ParseQuest, domain.BuildQuestPatch, func(q *domain.QuestData) {
		q.Name, q.GoldMultiple = "新的任務", 20
		q.Rewards = append(q.Rewards, domain.QuestReward{Code: 3037, Count: 10})
	})
	edit(t, ws, "dungeon/act1/grakkarakburning.dgn", 8, domain.ParseDungeon, domain.BuildDungeonPatch, func(d *domain.DungeonData) {
		must(t, d.Mazes[1].SetRoom(1, 0, domain.ExitDown, true))
		d.Mazes[1].Rooms[0].Maps = append(d.Mazes[1].Rooms[0].Maps, 1218)
	})
	edit(t, ws, "town/elvengard.twn", 4, domain.ParseTown, domain.BuildTownPatch, func(d *domain.TownData) {
		d.Areas[0].MinimapRect[0]++
		d.Areas[1].SetGate(domain.MapPoint{X: 1, Y: 2})
	})
	edit(t, ws, "map/steelscales/15107(10,0)boss.map", 8, domain.ParseMap, domain.BuildMapPatch, func(m *domain.MapData) {
		m.AddMonster(domain.MapMonster{Code: 1, Relative: true, X: 5, Y: 200, Param1: 1, Param2: 1})
		m.PathGates[0].X++
	})
	edit(t, ws, "skill/swordman/hardattack.skl", 6, domain.ParseSkill, domain.BuildSkillPatch, func(s *domain.SkillData) {
		s.RequiredLevel = 3
		s.Mode("[dungeon]").CoolTime[1] = 1000
		s.Mode("[dungeon]").LevelInfo.SetLevels(71)
	})
	if r := ws.Validate(); !r.OK {
		t.Errorf("validation: %+v", r.Issues)
	}
}
