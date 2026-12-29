package presenter

import (
	"encoding/binary"
	"errors"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"pvfforge/internal/app"
	"pvfforge/internal/domain"
	"pvfforge/internal/presenter/presentertest"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

const (
	edGift    = presentertest.Gift
	edPool    = "stackable/pool.stk"
	edShop    = "itemshop/kiri.shp"
	edCera    = "etc/cerashop.etc"
	edIndep   = "etc/independent_drop.etc"
	edShared  = "etc/independentdrop/a.etc"
	edWorld   = "etc/worlddrop.etc"
	edHell    = "etc/hellparty.etc"
	edMob     = "monster/goblin.mob"
	edQuest   = "n_quest/first.qst"
	edDungeon = "dungeon/lorien.dgn"
	edTown    = "town/hendon.twn"
	edMap     = "map/hendon/gate.map"
	edSkill   = "skill/swordman/upper.skl"
	edANI     = "map/animation/binary.ani"
	edANIText = "map/animation/script.ani"
	edNoImage = "map/animation/missing.ani"
)

var editorScripts = map[string]string{
	edPool: "[name]\n`神秘禮盒`\n[stackable type]\n`[booster]`\t1\n[booster info]\n[etc]\n1 20001 900 1 30002 100 5\n[/etc]\n[/booster info]\n",
	edShop: "[NPC]\n7\n[type]\n`[weapon shop]`\n[tab name]\n`武器` `雜貨`\n[/tab name]\n" +
		"[sell item]\n20001 20002 -1 -1 -1 -1 -1 -2 30002 -1 -1 -1 -1 -1 -1\n[/sell item]\n",
	edCera: "[coin]\n1 30002 10 0 0 50 `藥水十個` 0 0 -1 2 20001 1 0 0 900 `無影劍` 0 0 -1\n[/coin]\n[max gift count]\n5\n",
	edIndep: "[independent drop]\n0 500 20001 100 200 300 400 500 1 1 1 1 1 0 0 -1 0\n" +
		"0 500 0 100 100 100 100 100 1 1 1 1 1 10 20 -1 1\n[list]\n30002 1000\n[/list]\n" +
		"0 501 0 5 5 5 5 5 1 1 1 1 1 0 0 -1 2\n[list]\n3\n[/list]\n[/independent drop]\n",
	edShared: "[list]\n20001 10 30002 90\n[/list]\n",
	edWorld:  "[world drop]\n1 0 20001 10 30002 30 -1 2 0 30002 5 -1\n[/world drop]\n",
	edHell: "[hellparty basic values]\n[base value]\n100\n[/hellparty basic values]\n[difficulty]\n1 `A` 8 4 0 0 0\n[/difficulty]\n" +
		"[hellparty monster group]\n[group index]\n1\n[group]\n`A` 500 0\n[/group]\n[/hellparty monster group]\n",
	edMob: "[name]\n`哥布林`\n[item]\n20001 1000\n[/item]\n",
	edQuest: "[name]\n`初次見面`\n[grade]\n`[epic]`\n[npc index]\n7\n[complete npc index]\n7\n[level]\n1 70\n[type]\n`[meet npc]`\n" +
		"[int data]\n7\n[/int data]\n[condition message]\n`去找凱麗`\n[reward type]\n`[item]`\n[reward int data]\n30002 3\n[/reward int data]\n",
	edDungeon: "[name]\n`洛蘭`\n[minimum required level]\n1\n[basis level]\n3\n[fatigue]\n2\n[maze info]\n[size]\n2 1\n[greed]\n`BBEE`\n" +
		"[map specification]\n0 0 900\n[/map specification]\n[start map]\n0 0\n[/start map]\n[boss map]\n1 0\n[/boss map]\n",
	edTown: "[name]\n`赫頓瑪爾`\n[area]\n0 `hendon/gate.map` `[minimap rect]` 0 0 100 40 `[/minimap rect]` `[gate]` 50 20\n[/area]\n" +
		"[area]\n1 `hendon/none.map` `[normal]`\n[/area]\n",
	edMap: "[map name]\n`城門`\n[NPC]\n7 `[left]` 100 200 0\n[/NPC]\n[monster]\n500 1 0 300 220 0 0 0 `[fixed]` `[normal]`\n[/monster]\n" +
		"[monster specific AI]\n`[normal]`\n[/monster specific AI]\n[town movable area]\n0 0 20 100 1 0\n[/town movable area]\n",
	edSkill: "[name]\n`上挑`\n[type]\n`[active]`\n[required level]\n5\n[maximum level]\n10\n[purchase cost]\n20\n[/purchase cost]\n" +
		"[pre required skill]\n47 1\n[/pre required skill]\n[dungeon]\n[cool time]\n5000 4000\n[level info]\n2 10 1 20 2\n[/level info]\n[/dungeon]\n",
	edANIText:      "[LOOP]\n1\n[FRAME MAX]\n1\n[FRAME000]\n[IMAGE]\n`Item/Weapon/sword.img` 0\n[IMAGE POS]\n-14 -28\n[DELAY]\n80\n",
	"npc/kiri.npc": "[name]\n`凱麗`\n",
}

func binaryANI(image string) []byte {
	le := binary.LittleEndian
	b := le.AppendUint16(nil, 2)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint32(b, uint32(len(image)))
	b = append(b, image...)
	b = append(le.AppendUint16(b, 1), 0, 0, 1)
	for i := range 2 {
		b = le.AppendUint16(b, 1)
		b = le.AppendUint16(b, 15)
		for _, v := range []int32{-5, 0, 0, 10, 4, 20} {
			b = le.AppendUint32(b, uint32(v))
		}
		b = le.AppendUint16(b, 0)
		b = le.AppendUint16(b, uint16(i))
		for _, v := range []int32{-14, -28} {
			b = le.AppendUint32(b, uint32(v))
		}
		b = le.AppendUint16(b, 1)
		b = le.AppendUint16(b, 12)
		b = le.AppendUint32(b, uint32(80+20*i))
	}
	return b
}

func openEditors(t *testing.T, client bool, edit func(map[string]string)) *Presenter {
	t.Helper()
	dir := t.TempDir()
	st := pvf.NewStringTable(pvf.EncodingUTF8)
	files := map[string][]byte{}
	base := map[string]string{
		presentertest.Sword:    presentertest.SwordText,
		presentertest.Coat:     "[name]\n`羊毛護腿`\n[rarity]\n0\n[price]\n100\n",
		edGift:                 "[name]\n`冒險家禮盒`\n[package data]\n20001 1 30002 5\n[/package data]\n",
		presentertest.Potion:   "[name]\n`體力藥水`\n[rarity]\n1\n",
		"skill/swordman/w.skl": "[name]\n`裏·鬼劍術`\n[required level]\n1\n[maximum level]\n1\n",
	}
	for p, s := range editorScripts {
		base[p] = s
	}
	if edit != nil {
		edit(base)
	}
	for p, s := range base {
		if !strings.HasPrefix(s, "#PVF_File") {
			s = "#PVF_File\r\n" + s
		}
		bin, errs := pvf.Compile(s, st, false)
		if len(errs) > 0 {
			t.Fatalf("compile %s: %v", p, errs)
		}
		files[p] = bin
	}
	files[edANI] = binaryANI("Item/Weapon/sword.img")
	files[edNoImage] = binaryANI("no/such.img")
	for p, entries := range map[string][]pvf.LstEntry{
		"equipment/equipment.lst": {{Code: 20001, RelPath: "character/swordman/weapon/sword.equ"}, {Code: 20002, RelPath: "character/common/jacket/coat.equ"}},
		"stackable/stackable.lst": {{Code: 30001, RelPath: "gift.stk"}, {Code: 30002, RelPath: "potion.stk"}, {Code: 30003, RelPath: "pool.stk"}},
		"skill/swordmanskill.lst": {{Code: 47, RelPath: "swordman/w.skl"}, {Code: 48, RelPath: "swordman/upper.skl"}},
		"skill/skilllist.lst":     {{Code: 0, RelPath: "swordmanskill.lst"}},
		"npc/npc.lst":             {{Code: 7, RelPath: "kiri.npc"}},
		"monster/monster.lst":     {{Code: 500, RelPath: "goblin.mob"}},
		"map/map.lst":             {{Code: 900, RelPath: "hendon/gate.map"}},
		"town/town.lst":           {{Code: 1, RelPath: "hendon.twn"}},
		"etc/independentdrop.lst": {{Code: 3, RelPath: "independentdrop/a.etc"}},
	} {
		bin, err := pvf.EncodeLst(entries, st)
		must(t, err)
		files[p] = bin
	}
	files["stringtable.bin"] = st.Encode()
	pvfPath := filepath.Join(dir, "Script.pvf")
	must(t, pvf.CreateSyntheticArchive(pvfPath, nil, 1, files))
	p := New(app.New(app.Config{PVFPath: pvfPath, SessionDir: filepath.Join(dir, "session"), Encoding: pvf.EncodingUTF8}, filepath.Join(dir, "config.json")))
	t.Cleanup(func() { _ = p.Close() })
	must(t, p.OpenPVF(pvfPath))
	if client {
		must(t, p.OpenClientDir(presentertest.WriteClient(t, dir)))
	}
	return p
}

func TestEditorKind(t *testing.T) {
	for _, c := range []struct {
		path     string
		sections []string
		want     string
	}{
		{"stackable/a.stk", []string{"[name]", "[package data]"}, EditorGiftBox},
		{"stackable/a.stk", []string{"[name]", "[booster info]", "[etc]"}, EditorGiftBox},
		{"stackable/a.stk", []string{"[name]"}, ""},
		{"ItemShop\\A.SHP", nil, EditorShop},
		{"cashshop/newarad_cashshop.shp", nil, EditorCeraShop},
		{"etc/cerashop.etc", nil, EditorCeraShop},
		{"etc/independent_drop.etc", nil, EditorIndependentDrop},
		{"etc/independentdrop/x.etc", nil, EditorIndependentDrop},
		{"etc/worlddrop.etc", nil, EditorWorldDrop},
		{"etc/custom.etc", []string{"[World Drop]"}, EditorWorldDrop},
		{"etc/hellparty.etc", nil, EditorHellParty},
		{"etc/upgrade.etc", []string{"[name]"}, ""},
		{"monster/a.mob", nil, EditorMonsterDrop},
		{"n_quest/a.qst", nil, EditorQuest},
		{"dungeon/a.dgn", nil, EditorDungeon},
		{"town/a.twn", nil, EditorTown},
		{"map/a.map", nil, EditorMap},
		{"skill/swordman/a.skl", nil, EditorSkill},
		{"common/a.ani", nil, EditorANI},
		{"equipment/a.equ", []string{"[name]"}, ""},
		{"npc/a.npc", nil, ""},
	} {
		if got := EditorKind(c.path, domain.CategoryFromPath(c.path, ""), c.sections); got != c.want {
			t.Errorf("%s %v: %q, want %q", c.path, c.sections, got, c.want)
		}
	}
}

func TestTreeSearchFoldsChinese(t *testing.T) {
	paths := []string{"equipment/a.equ", "equipment/b.equ", "stackable/c.stk", "creature/d.equ"}
	names := map[string]string{"equipment/a.equ": "無影劍 (#1)", "equipment/b.equ": "聖光護腿 (#2)", "stackable/c.stk": "冒險家禮盒 (#3)", "creature/d.equ": "可愛寵物 (#4)"}
	lookup := func(p string) (string, string) { return names[p], "" }
	for query, want := range map[string]string{
		"剑": "equipment/a.equ", "无影": "equipment/a.equ", "無影": "equipment/a.equ", "护腿": "equipment/b.equ",
		"护腿 equipment": "equipment/b.equ", "EQUIPMENT\\ 劍": "equipment/a.equ",
	} {
		if got := FilterPathsWithLabels(paths, query, lookup); len(got) != 1 || got[0] != want {
			t.Errorf("%q: %v", query, got)
		}
	}

	for _, query := range []string{"礼盒", "禮盒"} {
		if got := FilterPathsWithLabels(paths, query, lookup); len(got) != 1 || got[0] != "stackable/c.stk" {
			t.Errorf("%q: %v", query, got)
		}
	}
	for _, query := range []string{"宠物系统", "寵物系統"} {
		if got := FilterPathsWithLabels(paths, query, nil); len(got) != 1 || got[0] != "creature/d.equ" {
			t.Errorf("%q: %v", query, got)
		}
	}
	if got := FilterPathsWithLabels(paths, "剑 护腿", lookup); got != nil {
		t.Errorf("all terms have to match: %v", got)
	}

	p := openEditors(t, false, nil)
	must(t, p.RefreshIndex())
	for query, want := range map[string]string{"无影": presentertest.Sword, "护腿": presentertest.Coat, "冒险家礼盒": edGift} {
		roots, n, err := p.FilteredTree(query)
		must(t, err)
		var files []string
		var walk func([]*TreeNode)
		walk = func(nodes []*TreeNode) {
			for _, nd := range nodes {
				if !nd.IsDir {
					files = append(files, nd.Path)
				}
				walk(nd.Children)
			}
		}
		walk(roots)
		if n != 1 || !slices.Equal(files, []string{want}) {
			t.Errorf("%q: %v", query, files)
		}
	}
}

func TestBinaryANI(t *testing.T) {
	p := openEditors(t, true, nil)
	v := load(t, p, edANI)
	if v.TextErr != "" || !v.IsBinaryANI || v.IsScript || v.Staged || v.Base != v.Text ||
		!strings.HasPrefix(v.Text, "#PVF_File") || !strings.Contains(v.Text, "`Item/Weapon/sword.img`") {
		t.Fatalf("view: %+v", v)
	}
	if v.ANITextLoss != "" {
		t.Errorf("read-only: %s", v.ANITextLoss)
	}
	s, err := p.SaveScriptText(edNoImage, strings.ReplaceAll(load(t, p, edNoImage).Text, "-14\t-28", "-15\t-28"))
	must(t, err)
	if !s.IsBinaryANI || !s.Staged || !strings.Contains(s.Text, "-15\t-28") {
		t.Errorf("saved view: %+v", s)
	}
	if s := load(t, p, edANIText); s.IsBinaryANI || !s.IsScript {
		t.Errorf("script animation: %+v", s)
	}

	for _, path := range []string{edANI, edANIText} {
		a, err := p.LoadANI(path)
		must(t, err)
		if !a.HasClient || a.Note != "" || !a.Anim.Loop || a.Bounds != image.Rect(-14, -28, 14, 0) {
			t.Fatalf("%s: %+v", path, a)
		}
		r, err := p.RenderANIFrame(a.Anim, 0)
		must(t, err)
		if r.DelayMs != 80 || r.Image.Rect.Dx() != 28 || r.OffsetX != -14 || r.OffsetY != -28 {
			t.Errorf("%s: %+v", path, r)
		}
		if _, err := p.RenderANIFrame(a.Anim, 9); !errors.Is(err, domain.ErrANIFrameIndex) {
			t.Errorf("%s: frame 9: %v", path, err)
		}
	}
	a, err := p.LoadANI(edNoImage)
	must(t, err)
	if _, err := p.RenderANIFrame(a.Anim, 0); err == nil || a.Note == "" || !strings.Contains(err.Error(), "no/such.img") {
		t.Errorf("missing image: %v, %q", err, a.Note)
	}

	p = openEditors(t, false, nil)
	a, err = p.LoadANI(edANI)
	must(t, err)
	if a.HasClient || a.Note == "" || len(a.Anim.Frames) != 2 || !a.Bounds.Empty() {
		t.Errorf("no client: %+v", a)
	}
	if _, err := p.RenderANIFrame(a.Anim, 0); err == nil {
		t.Error("rendered without a client")
	}
	if _, err := p.LoadANI("no/such.ani"); err == nil {
		t.Error("loaded a missing file")
	}
}

func saved(t *testing.T, p *Presenter, v *ItemView, err error, want ...string) {
	t.Helper()
	must(t, err)
	if !v.Staged || load(t, p, v.Path).Text != v.Text {
		t.Fatalf("%s is not staged as shown", v.Path)
	}
	text := strings.Join(strings.Fields(v.Text), " ")
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s lacks %q:\n%s", v.Path, w, v.Text)
		}
	}
}

func TestGiftBoxAndShopEditors(t *testing.T) {
	p := openEditors(t, true, nil)
	g, err := p.LoadGiftBox(edGift)
	must(t, err)
	if len(g.Data.Package) != 2 || g.Items[20001].Name != "无影剑-艾雷诺" || g.Items[20001].Color != "#FFB400" ||
		g.Items[20001].Icon == nil || g.Items[30002].Path != presentertest.Potion || g.Notice != "" {
		t.Fatalf("%+v", g)
	}
	g.Data.Package = append(g.Data.Package, domain.GiftItem{Code: 20002, Count: 9})
	g.Data.Package[0].Count = 2
	v, err := p.SaveGiftBox(edGift, g.Data, "")
	saved(t, p, v, err, "[package data] 20001 2 30002 5 20002 9 [/package data]")
	if len(v.Tooltip.PackageItems) != 3 {
		t.Errorf("the card did not follow: %+v", v.Tooltip.PackageItems)
	}
	if ops := mustWorkspace(t, p).History(); len(ops) != 1 || ops[0].Note != "可视化编辑：礼盒内容" {
		t.Errorf("history: %+v", ops)
	}

	g, err = p.LoadGiftBox(edPool)
	must(t, err)
	g.Data.Pools[0].Items[1].Weight = 500
	v, err = p.SaveGiftBox(edPool, g.Data, "权重")
	saved(t, p, v, err, "[etc] 1 20001 900 1 30002 500 5 [/etc]")

	s, err := p.LoadShop(edShop)
	must(t, err)
	if s.NPC.Name != "凱麗" || len(s.Data.Tabs) != 2 || s.Prices[20001].Price != 128000 || s.Items[20002].Name != "羊毛護腿" {
		t.Fatalf("%+v", s)
	}
	s.Data.Tabs[1].AddItem(20002)
	s.Data.Tabs[0].SwapSlots(0, 1)
	v, err = p.SaveShop(edShop, s.Data, "")
	saved(t, p, v, err, "20002 20001 -1 -1 -1 -1 -1 -2 30002 20002 -1")
	price := *s.Prices[20001]
	price.Price = 5
	v, err = p.SaveItemPrice(s.Items[20001].Path, price, "")
	saved(t, p, v, err, "[price] 5 [")
	if now, err := p.LoadItemPrice(presentertest.Sword); err != nil || now.Price != 5 {
		t.Errorf("price: %+v, %v", now, err)
	}

	c, err := p.LoadCeraShop(edCera)
	must(t, err)
	goods := c.Data.Section("[coin]")
	if goods == nil || len(goods.Goods) != 2 || goods.Goods[0].Price != 50 || !c.Items[30002].Known() {
		t.Fatalf("%+v", c)
	}
	goods.Goods[0].Price = 45
	add := goods.Goods[1]
	add.GoodsID, add.ItemCode, add.Name = c.Data.NextGoodsID(), 20002, "護腿"
	goods.Goods = append(goods.Goods, add)
	v, err = p.SaveCeraShop(edCera, c.Data, "")
	saved(t, p, v, err, "1 30002 10 0 0 45", "3 20002 1 0 0 900 `護腿` 0 0 -1 [/coin]")
}

func TestDropEditors(t *testing.T) {
	p := openEditors(t, false, nil)
	d, err := p.LoadDropTable(edIndep)
	must(t, err)
	if d.Kind != EditorIndependentDrop || len(d.Independent.Entries) != 3 || d.Monsters[500].Name != "哥布林" ||
		d.Monsters[501].Known() || d.SharedLists[3] != edShared || !d.Items[30002].Known() {
		t.Fatalf("%+v", d)
	}
	d.Independent.Entries[0].Rates[0] = 777
	d.Independent.Entries[1].List = append(d.Independent.Entries[1].List, domain.DropItem{Code: 20001, Weight: 5})
	d.Independent.Entries = append(d.Independent.Entries, domain.NewIndependentDrop(500, 20002, 9))
	v, err := p.SaveDropTable(edIndep, *d, "")
	saved(t, p, v, err, "0 500 20001 777 200", "[list] 30002 1000 20001 5 [/list]", "0 500 20002 9 9 9 9 9 1 1 1 1 1 0 0 -1 0 [/independent drop]")

	d, err = p.LoadDropTable(edShared)
	must(t, err)
	d.Shared.Items[0].Weight = 11
	v, err = p.SaveDropTable(edShared, *d, "")
	saved(t, p, v, err, "20001 11 30002 90")

	d, err = p.LoadDropTable(edWorld)
	must(t, err)
	if n := d.World.AddItem(20002, 7, 2, 2); n != 1 {
		t.Errorf("%d tiers changed", n)
	}
	v, err = p.SaveDropTable(edWorld, *d, "")
	saved(t, p, v, err, "1 0 20001 10 30002 30 -1 2 0 30002 5 20002 7 -1")

	d, err = p.LoadDropTable(edMob)
	must(t, err)
	d.Monster.Champion = []domain.DropItem{{Code: 30002, Weight: 50}}
	v, err = p.SaveDropTable(edMob, *d, "")
	saved(t, p, v, err, "[item] 20001 1000 [/item]", "[common champion drop item] 30002 50 [/common champion drop item]")

	d, err = p.LoadDropTable(edHell)
	must(t, err)
	if d.Hell.BaseValue != 100 || len(d.Hell.Groups) != 1 || !d.Monsters[500].Known() {
		t.Fatalf("%+v", d.Hell)
	}
	d.Hell.Difficulties[0].EquipmentCount = 12
	d.Hell.Groups[0].Members = append(d.Hell.Groups[0].Members, domain.HellMember{Code: 501})
	v, err = p.SaveDropTable(edHell, *d, "")
	saved(t, p, v, err, "`A` 12 4 0 0 0", "`A` 500 0 501 0 [/group]")

	if _, err := p.LoadDropTable(edQuest); err == nil {
		t.Error("a quest is no drop table")
	}
	if _, err := p.SaveDropTable(edWorld, DropTable{}, ""); err == nil {
		t.Error("saved nothing")
	}
}

func TestQuestEditor(t *testing.T) {
	p := openEditors(t, false, func(m map[string]string) {
		m["n_quest/bare.qst"] = "[name]\n`無獎勵`\n"
	})
	q, err := p.LoadQuest(edQuest)
	must(t, err)
	if q.NPCs[7].Path != "npc/kiri.npc" || q.Items[30002].Name != "體力藥水" || q.Data.MaxLevel != 70 {
		t.Fatalf("%+v", q)
	}
	q.Data.Name, q.Data.MinLevel, q.Data.ConditionMessage = "再次見面", 5, "第一行\n第二行"
	q.Data.Rewards = append(q.Data.Rewards, domain.QuestReward{Code: 20001, Count: 1})
	v, err := p.SaveQuest(edQuest, q.Data, "")
	saved(t, p, v, err, "`再次見面`", "[level] 5 70", "`第一行 第二行`", "30002 3 20001 1 [/reward int data]")
	if v.Tooltip.Name != "再次見面" {
		t.Errorf("tooltip: %s", v.Tooltip.Name)
	}

	if refs, err := p.QuickSearchItems("first", domain.CategoryQuest, 5); err != nil || len(refs) != 0 {
		t.Errorf("an unregistered quest was found: %+v, %v", refs, err)
	}

	bare, err := p.LoadQuest("n_quest/bare.qst")
	must(t, err)
	bare.Data.Rewards = []domain.QuestReward{{Code: 30002, Count: 1}}
	v, err = p.SaveQuest("n_quest/bare.qst", bare.Data, "")
	saved(t, p, v, err, "[reward type] `[item]`", "[reward int data] 30002 1 [/reward int data]")
}

func TestDungeonTownAndMapEditors(t *testing.T) {
	p := openEditors(t, false, nil)
	d, err := p.LoadDungeon(edDungeon)
	must(t, err)
	cells := d.Data.Mazes[0].Cells()
	if d.Maps[900].Path != edMap || !cells[0][0].IsStart || !cells[0][1].IsBoss || d.Data.Fatigue != 2 {
		t.Fatalf("%+v", d)
	}
	d.Data.Fatigue, d.Data.BasisLevel = 8, 60
	must(t, d.Data.Mazes[0].SetRoom(0, 0, 0, true))
	v, err := p.SaveDungeon(edDungeon, d.Data, "")
	saved(t, p, v, err, "[fatigue] 8", "[basis level] 60", "[greed] `AAAA`", "[boss map] 1 0")

	w, err := p.LoadTown(edTown)
	must(t, err)
	if w.Maps["hendon/gate.map"].Name != "城門" || w.Maps["hendon/none.map"].Known() || len(w.Data.Areas) != 2 {
		t.Fatalf("%+v", w)
	}
	w.Data.Areas[0].MinimapRect[2] = 120
	w.Data.Areas[0].SetGate(domain.MapPoint{X: 60, Y: 25})
	v, err = p.SaveTown(edTown, w.Data, "")
	saved(t, p, v, err, "0 0 120 40", "`[gate]` 60 25", "1 `hendon/none.map` `[normal]`")

	m, err := p.LoadMap(edMap)
	must(t, err)
	if m.NPCs[7].Name != "凱麗" || m.Monsters[500].Name != "哥布林" || m.Towns[1].Path != edTown {
		t.Fatalf("%+v", m)
	}
	m.Data.NPCs[0].X = 150
	m.Data.AddMonster(domain.MapMonster{Code: 500, X: 10, Y: 20})
	v, err = p.SaveMap(edMap, m.Data, "")
	saved(t, p, v, err, "7 `[left]` 150 200 0", "500 0 0 10 20 0 0 0 `[fixed]` `[normal]` [/monster]", "`[normal]` `[normal]` [/monster specific AI]")
}

func TestSkillEditorAndTree(t *testing.T) {
	p := openEditors(t, false, nil)
	k, err := p.LoadSkill(edSkill)
	must(t, err)
	if k.Code != 48 || k.Job != "swordman" || k.JobLabel != "鬼剑士（男）" || k.Skills[47].Name != "裏·鬼劍術" ||
		k.Data.PreRequired[0].Skill != 47 {
		t.Fatalf("%+v", k)
	}
	mode := k.Data.Mode("[dungeon]")
	mode.CoolTime[0] = 3000
	mode.LevelInfo.Rows[1][0] = 25
	k.Data.RequiredLevel, k.Data.PurchaseCost[0] = 10, 15
	v, err := p.SaveSkill(edSkill, k.Data, "")
	saved(t, p, v, err, "[required level] 10", "[purchase cost] 15", "[cool time] 3000 4000", "[level info] 2 10 1 25 2")

	tree, err := p.LoadJobSkillTree(edSkill)
	must(t, err)
	n := tree.Tree.Nodes[48]
	if tree.Current != 48 || len(tree.Tree.Nodes) != 2 || n.RequiredLevel != 10 || n.Depth != 1 || len(tree.Tree.Tiers) != 2 ||
		!reflect.DeepEqual(tree.Tree.Nodes[47].Children, []int32{48}) {
		t.Errorf("%+v", tree.Tree)
	}

	p = openEditors(t, false, func(m map[string]string) { m["skill/mage/x.skl"] = "[name]\n`x`\n" })
	tree, err = p.LoadJobSkillTree("skill/mage/x.skl")
	must(t, err)
	if len(tree.Tree.Nodes) != 1 || tree.JobLabel != "魔法师（女）" || tree.Current >= 0 {
		t.Errorf("%+v", tree)
	}
}

func mustWorkspace(t *testing.T, p *Presenter) *workspace.Workspace {
	t.Helper()
	ws, err := p.Service().Workspace()
	must(t, err)
	return ws
}

func TestSavingNothingStagesNothing(t *testing.T) {
	p := openEditors(t, false, nil)
	save := map[string]func() (*ItemView, error){
		edGift:  func() (*ItemView, error) { m, _ := p.LoadGiftBox(edGift); return p.SaveGiftBox(edGift, m.Data, "") },
		edPool:  func() (*ItemView, error) { m, _ := p.LoadGiftBox(edPool); return p.SaveGiftBox(edPool, m.Data, "") },
		edShop:  func() (*ItemView, error) { m, _ := p.LoadShop(edShop); return p.SaveShop(edShop, m.Data, "") },
		edCera:  func() (*ItemView, error) { m, _ := p.LoadCeraShop(edCera); return p.SaveCeraShop(edCera, m.Data, "") },
		edQuest: func() (*ItemView, error) { m, _ := p.LoadQuest(edQuest); return p.SaveQuest(edQuest, m.Data, "") },
		edDungeon: func() (*ItemView, error) {
			m, _ := p.LoadDungeon(edDungeon)
			return p.SaveDungeon(edDungeon, m.Data, "")
		},
		edTown:  func() (*ItemView, error) { m, _ := p.LoadTown(edTown); return p.SaveTown(edTown, m.Data, "") },
		edMap:   func() (*ItemView, error) { m, _ := p.LoadMap(edMap); return p.SaveMap(edMap, m.Data, "") },
		edSkill: func() (*ItemView, error) { m, _ := p.LoadSkill(edSkill); return p.SaveSkill(edSkill, m.Data, "") },
	}
	for _, path := range []string{edIndep, edShared, edWorld, edHell, edMob} {
		save[path] = func() (*ItemView, error) { m, _ := p.LoadDropTable(path); return p.SaveDropTable(path, *m, "") }
	}
	for path, fn := range save {
		v, err := fn()
		if err != nil || v.Staged {
			t.Errorf("%s: staged %v, %v", path, v != nil && v.Staged, err)
		}
	}
	if s := p.Status(); !s.Clean {
		t.Errorf("staged %+v", s.Files)
	}
}

func TestDamagedSectionsAreKept(t *testing.T) {
	p := openEditors(t, false, func(m map[string]string) {
		m[edGift] = "[name]\n`x`\n[package data]\n20001 1 30002\n[/package data]\n[need material]\n30002 1\n"
	})
	g, err := p.LoadGiftBox(edGift)
	must(t, err)
	if !slices.Equal(g.ReadOnly, []string{"[package data]"}) || !strings.Contains(g.Notice, "[package data]") || !strings.Contains(g.Notice, "代码视图") {
		t.Fatalf("%+v", g.EditorFile)
	}
	g.Data.Package = nil
	g.Data.NeedMaterial[0].Count = 4
	g.Data.ReadOnly = nil
	v, err := p.SaveGiftBox(edGift, g.Data, "")
	saved(t, p, v, err, "[package data] 20001 1 30002 [/package data]", "[need material] 30002 4")
}

func TestCheckUnchanged(t *testing.T) {
	p := openEditors(t, false, nil)
	v := load(t, p, edGift)
	must(t, p.CheckUnchanged(edGift, v.Text))
	_, err := p.SaveScriptText(edGift, strings.Replace(v.Text, "30002", "20002", 1))
	must(t, err)
	if err := p.CheckUnchanged(edGift, v.Text); !errors.Is(err, ErrStale) {
		t.Errorf("%v", err)
	}
	ani := load(t, p, edANI)
	must(t, p.CheckUnchanged(edANI, ani.Text))
}

func TestQuickSearchItems(t *testing.T) {
	p := openEditors(t, false, nil)
	for _, c := range []struct {
		query string
		cat   domain.Category
		want  []int32
	}{
		{"无影", "", []int32{20001}},
		{"药水", "", []int32{30002}},
		{"20002", "", []int32{20002}},
		{"礼盒", "", []int32{30001, 30003}},
		{"哥布林", "", nil},
		{"哥布林", domain.CategoryMonster, []int32{500}},
		{"凯丽", domain.CategoryNPC, []int32{7}},
		{"  ", "", nil},
	} {
		refs, err := p.QuickSearchItems(c.query, c.cat, 5)
		must(t, err)
		var codes []int32
		for _, r := range refs {
			codes = append(codes, r.Code)
		}
		if !slices.Equal(codes, c.want) {
			t.Errorf("%q: %v, want %v", c.query, codes, c.want)
		}
	}
	if refs, _ := p.QuickSearchItems("礼盒", "", 1); len(refs) != 1 {
		t.Errorf("limit: %+v", refs)
	}
}

func TestEditorsAreConcurrencySafe(t *testing.T) {
	p := openEditors(t, true, nil)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range 10 {
				g, err := p.LoadGiftBox(edGift)
				if err != nil {
					t.Error(err)
					return
				}
				g.Data.Package[0].Count = int32(i + 1)
				if _, err := p.SaveGiftBox(edGift, g.Data, ""); err != nil {
					t.Error(err)
				}
				if _, err := p.QuickSearchItems("剑", "", 5); err != nil {
					t.Error(err)
				}
				a, err := p.LoadANI(edANI)
				if err != nil {
					t.Error(err)
					return
				}
				if _, err := p.RenderANIFrame(a.Anim, i%2); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
}

func TestRealEditors(t *testing.T) {
	pvfPath := os.Getenv("PVFFORGE_TEST_PVF")
	if pvfPath == "" {
		t.Skip("PVFFORGE_TEST_PVF not set")
	}
	dir := t.TempDir()
	p := New(app.New(app.Config{PVFPath: pvfPath, SessionDir: filepath.Join(dir, "session")}, filepath.Join(dir, "config.json")))
	defer p.Close()
	must(t, p.OpenPVF(pvfPath))
	must(t, p.RefreshIndex())
	for _, path := range []string{"etc/independent_drop.etc", "etc/worlddrop.etc", "etc/hellparty.etc"} {
		d, err := p.LoadDropTable(path)
		must(t, err)
		known := 0
		for _, r := range d.Items {
			if r.Known() {
				known++
			}
		}
		t.Logf("%s: %d of %d items known, %d monsters, notice %q", path, known, len(d.Items), len(d.Monsters), d.Notice)
		v, err := p.SaveDropTable(path, *d, "")
		if err != nil || v.Staged {
			t.Errorf("%s: staged by saving nothing, %v", path, err)
		}
	}
	tree, err := p.LoadJobSkillTree("skill/swordman/upperslash.skl")
	if err == nil {
		t.Logf("skill tree of %s: %d skills in %d tiers", tree.JobLabel, len(tree.Tree.Nodes), len(tree.Tree.Tiers))
	}
	for _, query := range []string{"无影", "礼盒"} {
		_, n, err := p.FilteredTree(query)
		must(t, err)
		if n == 0 {
			t.Errorf("%s: nothing found in the tree", query)
		}
	}
}
