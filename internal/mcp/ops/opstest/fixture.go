package opstest

import (
	"database/sql"
	"encoding/binary"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"pvfforge/internal/app"
	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"

	_ "modernc.org/sqlite"
)

const (
	Sword    = "equipment/weapon/sword.equ"
	Axe      = "equipment/weapon/axe.equ"
	Potion   = "stackable/potion.stk"
	Monster  = "monster/slime.mob"
	Shop     = "etc/shop.shp"
	Script   = "sqr/a.nut"
	Binary   = "sprite/image.bin"
	RefSpear = "equipment/weapon/spear.equ"
	RefAni   = "equipment/weapon/spear.ani"
)

const (
	BinaryAni   = "passiveobject/glow.ani"
	TextAni     = "passiveobject/text.ani"
	BrokenAni   = "passiveobject/broken.ani"
	GiftBox     = "stackable/box.stk"
	ItemShop    = "itemshop/smith.shp"
	WorldDrop   = "etc/worlddrop.etc"
	CustomShop  = "event/goods.etc"
	OrphanSword = "equipment/weapon/orphan.equ"
	OrphanAct   = "monster/orphan.act"
	Protected   = "etc/unused.etc"
)

type Env struct {
	Dir, PVF, Ref, Client, KB, Session, ConfigFile string
}

func New(t testing.TB) Env {
	t.Helper()
	for _, name := range []string{"PVF", "REF_PVF", "CLIENT_DIR", "KB_DIR", "SESSION_DIR", "ENCODING", "ARADGATE_URL", "ARADGATE_TOKEN"} {
		t.Setenv("PVFFORGE_"+name, "")
	}
	dir := filepath.Join(t.TempDir(), "測試 目錄")
	e := Env{
		Dir: dir, PVF: filepath.Join(dir, "Script.pvf"), Ref: filepath.Join(dir, "Ref.pvf"), Client: filepath.Join(dir, "client"),
		KB: filepath.Join(dir, "kb"), Session: filepath.Join(dir, "session"), ConfigFile: filepath.Join(dir, "config.json"),
	}
	write(t, e.ConfigFile, []byte("{}"))
	writeArchive(t, e.PVF, map[string]string{
		Sword:   script("無影劍", 4, 50, "item/sword.img", 1),
		Axe:     script("巨斧", 2, 30, "", 0),
		Potion:  "#PVF_File\r\n[name]\r\n`藥水`\r\n[stackable type]\r\n`[waste]`\t1\r\n",
		Monster: "#PVF_File\r\n[name]\r\n`史萊姆`\r\n[level]\r\n5\t6\r\n",
		Shop:    "#PVF_File\r\n[sell]\r\n10001\t10003\r\n[/sell]\r\n",
	}, map[string][]pvf.LstEntry{
		"equipment/equipment.lst": {{Code: 10001, RelPath: "weapon/sword.equ"}, {Code: 10002, RelPath: "weapon/axe.equ"}},
		"stackable/stackable.lst": {{Code: 10003, RelPath: "potion.stk"}},
		"monster/monster.lst":     {{Code: 10001, RelPath: "slime.mob"}},
	})
	writeArchive(t, e.Ref, map[string]string{
		RefSpear: script("長槍", 3, 40, "item/spear.img", 0) + "[ani]\r\n`spear.ani`\r\n",
		RefAni:   "#PVF_File\r\n[FRAME MAX]\r\n1\r\n[FRAME000]\r\n[IMAGE]\r\n`Item/Spear.img`\t0\r\n[IMAGE POS]\r\n0\t0\r\n",
	}, map[string][]pvf.LstEntry{
		"equipment/equipment.lst": {{Code: 10001, RelPath: "weapon/spear.equ"}},
	})
	writeKB(t, e.KB)
	writeNPK(t, filepath.Join(e.Client, "ImagePacks2", "sprite_item.NPK"))
	return e
}

func NewAssets(t testing.TB) Env {
	t.Helper()
	e := New(t)
	pool := ""
	for i := range 60 {
		pool += fmt.Sprintf("%d\t%d\t1\t", 10001+i%3, 10+i)
	}
	ani := binaryANI("Item/Sword.img", "Item/Lost.img")
	archive := map[string]string{
		Sword:       script("無影劍", 4, 50, "item/sword.img", 1) + "[animation]\r\n`passiveobject/glow.ani`\t`passiveobject/text.ani`\t`passiveobject/broken.ani`\r\n",
		TextAni:     "#PVF_File\r\n[LOOP]\r\n1\r\n[FRAME MAX]\r\n1\r\n[FRAME000]\r\n[IMAGE]\r\n`Item/Sword.img`\t1\r\n[IMAGE POS]\r\n5\t6\r\n[DELAY]\r\n80\r\n",
		GiftBox:     "#PVF_File\r\n[name]\r\n`禮盒`\r\n[booster info]\r\n[etc]\r\n1\t" + pool + "\r\n[/etc]\r\n[/booster info]\r\n",
		ItemShop:    "#PVF_File\r\n[NPC]\r\n26\r\n[type]\r\n`[etc shop]`\r\n[tab name]\r\n`武器`\t`其他`\r\n[/tab name]\r\n[sell item]\r\n10001\t-1\t-2\t10003\r\n[/sell item]\r\n",
		WorldDrop:   "#PVF_File\r\n[world drop]\r\n1\t0\t10001\t5\t10003\t7\t-1\t2\t0\t10002\t9\t-1\r\n[/world drop]\r\n",
		CustomShop:  "#PVF_File\r\n[sell item]\r\n10002\r\n[/sell item]\r\n",
		OrphanSword: script("孤兒", 1, 1, "", 0),
		OrphanAct:   "#PVF_File\r\n[x]\r\n1\r\n",
		Protected:   "#PVF_File\r\n[x]\r\n1\r\n",
	}
	writeArchive(t, e.PVF, archive, map[string][]pvf.LstEntry{
		"equipment/equipment.lst": {{Code: 10001, RelPath: "weapon/sword.equ"}, {Code: 10099, RelPath: "weapon/gone.equ"}},
		"stackable/stackable.lst": {{Code: 10010, RelPath: "box.stk"}},
	}, map[string][]byte{BinaryAni: ani, BrokenAni: ani[:len(ani)-3]})

	for name, images := range map[string][]string{
		"!patch.NPK":        {"sprite/item/sword.img"},
		"sprite_unused.NPK": {"sprite/unused/a.img", "sprite/unused/b.img"},
	} {
		var entries []npk.RawEntry
		for _, p := range images {
			entries = append(entries, npk.RawEntry{Path: p, Data: testIMG()})
		}
		if err := npk.WriteNPK(filepath.Join(e.ImagePacks(), name), entries); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (e Env) ImagePacks() string { return filepath.Join(e.Client, "ImagePacks2") }

func binaryANI(images ...string) []byte {
	var b []byte
	u16 := func(vals ...uint16) {
		for _, v := range vals {
			b = binary.LittleEndian.AppendUint16(b, v)
		}
	}
	i32 := func(vals ...int32) {
		for _, v := range vals {
			b = binary.LittleEndian.AppendUint32(b, uint32(v))
		}
	}
	u16(3, uint16(len(images)))
	for _, p := range images {
		i32(int32(len(p)))
		b = append(b, p...)
	}
	u16(1, 0)
	b = append(b, 1)
	const delay = 12
	for _, f := range [][2]uint16{{0, 0}, {0, 1}, {1, 0}} {
		u16(0, f[0], f[1])
		i32(-10, -20)
		u16(1, delay)
		i32(150)
	}
	return b
}

func (e Env) Config() app.Config {
	return app.Config{PVFPath: e.PVF, RefPVFPath: e.Ref, ClientDir: e.Client, KBDir: e.KB, SessionDir: e.Session, Encoding: pvf.EncodingAuto}
}

func script(name string, rarity, level int, icon string, frame int) string {
	s := fmt.Sprintf("#PVF_File\r\n[name]\r\n`%s`\r\n[rarity]\r\n%d\r\n[minimum level]\r\n%d\r\n"+
		"[equipment type]\r\n`[weapon]`\r\n[equipment physical attack]\r\n500\t520\r\n", name, rarity, level)
	if icon != "" {
		s += fmt.Sprintf("[icon]\r\n`%s`\t%d\r\n", icon, frame)
	}
	return s
}

func write(t testing.TB, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeArchive(t testing.TB, path string, scripts map[string]string, registries map[string][]pvf.LstEntry, raw ...map[string][]byte) {
	t.Helper()

	st := pvf.NewStringTable(pvf.EncodingTW)
	for _, s := range []string{"這個裝備會在攻擊時增加傷害", "繁體中文字串範例", "與龍戰鬥時獲得經驗值"} {
		if _, err := st.Intern(s); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string][]byte{
		Script: []byte("// item 10001\r\nlocal x = 1;\r\n"),
		Binary: {1, 0, 2, 3},
	}
	for p, text := range scripts {
		data, errs := pvf.Compile(text, st, false)
		if len(errs) > 0 {
			t.Fatalf("compile %s: %v", p, errs)
		}
		files[p] = data
	}
	for p, entries := range registries {
		data, err := pvf.EncodeLst(entries, st)
		if err != nil {
			t.Fatal(err)
		}
		files[p] = data
	}
	for _, m := range raw {
		maps.Copy(files, m)
	}
	files["stringtable.bin"] = st.Encode()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := pvf.CreateSyntheticArchive(path, nil, 1, files); err != nil {
		t.Fatal(err)
	}
}

func writeKB(t testing.TB, dir string) {
	t.Helper()
	write(t, filepath.Join(dir, "data", "nut_api_index.json"), []byte(`{"sq_GetX":{"name":"sq_GetX","summary":"取得坐标","params":"obj","returns":"int"}}`))
	db, err := sql.Open("sqlite", filepath.Join(dir, "data", "kb.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{
		`CREATE TABLE records (seq_id INTEGER PRIMARY KEY, kb_id TEXT UNIQUE NOT NULL, domain TEXT, domain_name TEXT, topic TEXT,
			category TEXT, title TEXT, author TEXT, pub_time TEXT, views INTEGER, replies INTEGER, paid INTEGER, pan_json TEXT,
			other_links_json TEXT, source_url TEXT, md_path TEXT, body TEXT)`,
		`CREATE VIRTUAL TABLE records_fts USING fts5(title_tok, cat_tok, body_tok, content='', tokenize='unicode61')`,
		`INSERT INTO records VALUES (1,'doc_1','doc','doc','02-装备','公式','暴击率公式','a','2026',1,2,0,'[]','[]','src','docs/x.md','暴击率的公式说明')`,
		`INSERT INTO records_fts(rowid,title_tok,cat_tok,body_tok) VALUES (1,'暴击率公式 暴击 击率 公式 暴击率','公式','暴击 击率 暴击率 公式 说明')`,
		"INSERT INTO records VALUES (2,'dict_1','doc','doc','11-PVF规范与词典参考','PVF词典','字段注释词典','a','2026',1,2,0,'[]','[]','src','docs/y.md','# 词典\n\n### `minimum level`\n\n**标题**：等级限制\n')",
		`INSERT INTO records_fts(rowid,title_tok,cat_tok,body_tok) VALUES (2,'字段 注释 词典','PVF词典','minimum level 等级 限制')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

func le(vals ...int) (b []byte) {
	for _, v := range vals {
		b = binary.LittleEndian.AppendUint32(b, uint32(v))
	}
	return b
}

func testIMG() []byte {
	pixels := [][]byte{{0, 0, 255, 255}, {0, 255, 0, 255, 255, 0, 0, 255}}
	var index, body []byte
	for _, px := range pixels {
		const argb8888, raw = 0x10, 5
		index = append(index, le(argb8888, raw, len(px)/4, 1, len(px), 3, 4, 50, 60)...)
		body = append(body, px...)
	}
	return slices.Concat([]byte("Neople Img File\x00"), le(len(index), 0, 2, len(pixels)), index, body)
}

func writeNPK(t testing.TB, path string) {
	t.Helper()
	img := testIMG()
	const headerSize, entrySize, checksumSize = 20, 264, 32
	name := make([]byte, 256)
	n := copy(name, "puchikon@neople dungeon and fighter ")
	for i := n; i < 255; i++ {
		name[i] = "DNF"[i%3]
	}
	for i, c := range []byte("sprite/item/sword.img") {
		name[i] ^= c
	}
	write(t, path, slices.Concat([]byte("NeoplePack_Bill\x00"), le(1), le(headerSize+entrySize+checksumSize, len(img)), name, make([]byte, checksumSize), img))
}
