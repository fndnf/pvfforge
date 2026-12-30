package presentertest

import (
	"database/sql"
	"encoding/binary"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	_ "modernc.org/sqlite"

	"pvfforge/internal/app"
	"pvfforge/internal/pvf"
)

const (
	Sword  = "equipment/character/swordman/weapon/sword.equ"
	Coat   = "equipment/character/common/jacket/coat.equ"
	Gift   = "stackable/gift.stk"
	Potion = "stackable/potion.stk"
	Shop   = "npc/kiri.shp"
	Nut    = "sqr/custom.nut"
	Image  = "sprite/raw.bin"
)

const SwordText = "#PVF_File\r\n[name]\r\n`无影剑-艾雷诺`\r\n[name2]\r\n`Areno`\r\n[grade]\r\n55\r\n[rarity]\r\n4\r\n" +
	"[usable job]\r\n`[swordman]`\r\n[/usable job]\r\n[attach type]\r\n`[trade]`\r\n[minimum level]\r\n50\r\n" +
	"[price]\r\n128000\r\n[repair price]\r\n1200\r\n[weight]\r\n2800\r\n[durability]\r\n35\r\n" +
	"[equipment type]\r\n`[weapon]`\r\n[icon]\r\n`Item/Weapon/sword.img`\t1\r\n" +
	"[equipment physical attack]\r\n520\t500\r\n[equipment magical attack]\r\n410\t390\r\n[physical attack]\r\n45\r\n" +
	"[attack speed]\r\n30\r\n[physical critical hit]\r\n3\r\n[light attack]\r\n12\r\n" +
	"[skill levelup]\r\n`[swordman]`\t47\t2\r\n[/skill levelup]\r\n" +
	"[basic explain]\r\n`攻击时有 3% 的几率施放裂波斩。\r\n持续 10 秒。`\r\n" +
	"[flavor text]\r\n`传说中看不见剑身的光剑。`\r\n"

var scripts = map[string]string{
	Sword: SwordText,
	Coat: "#PVF_File\r\n[name]\r\n`羊毛背心`\r\n[rarity]\r\n0\r\n[minimum level]\r\n5\r\n[equipment type]\r\n`[coat]`\r\n" +
		"[sub type]\r\n0\r\n[equipment physical defense]\r\n120\t110\r\n",
	Gift: "#PVF_File\r\n[name]\r\n`冒险家礼盒`\r\n[rarity]\r\n2\r\n[stackable type]\r\n`[booster]`\t1\r\n" +
		"[package data]\r\n20001\t1\t30002\t5\r\n[/package data]\r\n[basic explain]\r\n`打开后获得道具`\r\n",
	Potion:                 "#PVF_File\r\n[name]\r\n`体力药水`\r\n[rarity]\r\n1\r\n[stackable type]\r\n`[waste]`\t1\r\n",
	Shop:                   "#PVF_File\r\n[sell item]\r\n20001\t20002\r\n[/sell item]\r\n",
	"skill/swordman/w.skl": "#PVF_File\r\n[name]\r\n`里·鬼剑术`\r\n",
}

func WritePVF(t testing.TB, dir, name string, edit func(scripts map[string]string)) string {
	t.Helper()
	src := maps.Clone(scripts)
	if edit != nil {
		edit(src)
	}
	st := pvf.NewStringTable(pvf.EncodingUTF8)
	files := map[string][]byte{
		Nut:   []byte("// 发放道具 20001\r\nfunction grant(obj)\r\n{\r\n\treturn 20001;\r\n}\r\n"),
		Image: {1, 0, 2, 3, 0, 9},
	}
	for _, p := range slices.Sorted(maps.Keys(src)) {
		bin, errs := pvf.Compile(src[p], st, false)
		if len(errs) > 0 {
			t.Fatalf("compile %s: %v", p, errs)
		}
		files[p] = bin
	}
	for p, entries := range map[string][]pvf.LstEntry{
		"equipment/equipment.lst": {
			{Code: 20001, RelPath: "character/swordman/weapon/sword.equ"},
			{Code: 20002, RelPath: "character/common/jacket/coat.equ"},
		},
		"stackable/stackable.lst": {{Code: 30001, RelPath: "gift.stk"}, {Code: 30002, RelPath: "potion.stk"}},
		"skill/swordmanskill.lst": {{Code: 47, RelPath: "swordman/w.skl"}},
		"skill/skilllist.lst":     {{Code: 0, RelPath: "swordmanskill.lst"}},
	} {
		bin, err := pvf.EncodeLst(entries, st)
		if err != nil {
			t.Fatal(err)
		}
		files[p] = bin
	}
	files["stringtable.bin"] = st.Encode()
	path := filepath.Join(dir, name)
	if err := pvf.CreateSyntheticArchive(path, nil, 1, files); err != nil {
		t.Fatal(err)
	}
	return path
}

func WriteClient(t testing.TB, dir string) string {
	t.Helper()
	const size = 28
	frame := func(blade [4]byte) []byte {
		px := make([]byte, 0, size*size*4)
		for y := range size {
			for x := range size {
				switch d := x + y - size; {
				case d >= -2 && d <= 1 && x > 4 && y > 3:
					px = append(px, blade[:]...)
				case x < 1 || y < 1 || x == size-1 || y == size-1:
					px = append(px, 0x30, 0xA0, 0xD8, 0xFF)
				default:
					px = append(px, byte(0x50-y), 0x22, byte(0x20+x), 0xFF)
				}
			}
		}
		return px
	}
	le := func(b []byte, vals ...int32) []byte {
		for _, v := range vals {
			b = binary.LittleEndian.AppendUint32(b, uint32(v))
		}
		return b
	}
	var idx, body []byte
	for _, f := range [][]byte{frame([4]byte{0x40, 0x40, 0xFF, 0xFF}), frame([4]byte{0xFF, 0xF0, 0xD0, 0xFF})} {

		idx = le(idx, 0x10, 5, size, size, int32(len(f)), 0, 0, size, size)
		body = append(body, f...)
	}
	img := append(le([]byte("Neople Img File\x00"), int32(len(idx)), 0, 2, 2), idx...)
	img = append(img, body...)

	key := make([]byte, 256)
	n := copy(key, "puchikon@neople dungeon and fighter ")
	for i := n; i < 255; i++ {
		key[i] = "DNF"[i%3]
	}
	for i, c := range []byte("sprite/item/weapon/sword.img") {
		key[i] ^= c
	}
	npk := le([]byte("NeoplePack_Bill\x00"), 1, 16+4+264+32, int32(len(img)))
	npk = append(npk, key...)
	npk = append(npk, make([]byte, 32)...)
	npk = append(npk, img...)

	packs := filepath.Join(dir, "ImagePacks2")
	if err := os.MkdirAll(packs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packs, "sprite_item_weapon.NPK"), npk, 0o644); err != nil {
		t.Fatal(err)
	}
	return packs
}

func WriteKB(t testing.TB, dir string) string {
	t.Helper()
	dir = filepath.Join(dir, "kb")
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
	add := func(id int, kbID, dom, topic, title, titleTok, body, bodyTok string) {
		exec(`INSERT INTO records VALUES (?,?,?,?,?,'教程',?,'佚名','2026',1,2,0,'[]','[]','','docs/x.md',?)`,
			id, kbID, dom, dom, topic, title, body)
		exec(`INSERT INTO records_fts(rowid,title_tok,cat_tok,body_tok) VALUES (?,?,'教程',?)`, id, titleTok, bodyTok)
	}
	add(1, "doc_1", "doc", "02-装备", "暴击率公式", "暴击率公式 暴击 击率 公式 暴击率",
		"# 暴击率公式\n\n暴击率的**公式**说明：\n\n- 物理暴击\n- 魔法暴击\n\n```\n[physical critical hit]\n3\n```\n", "暴击 击率 暴击率 公式 说明")
	add(2, "qa_1", "qa", "02-装备", "暴击怎么改", "暴击 怎么", "只提到暴击", "提到 暴击")
	add(3, "dict_1", "doc", "11-PVF规范与词典参考", "字段注释词典", "字段 注释 词典",
		"# 词典\n\n### `minimum level`\n\n**标题**：等级限制\n", "minimum level 等级 限制")

	nut := `{"sq_AddPassiveObject":{"name":"sq_AddPassiveObject","summary":"创建被动对象",` +
		`"usage":"sq_AddPassiveObject(obj, id)","params":"obj 角色, id 编号","returns":"bool"}}`
	if err := os.WriteFile(filepath.Join(dir, "data", "nut_api_index.json"), []byte(nut), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Home gives the test user directories of its own, so that default sessions do not reach the real ones.
func Home(t testing.TB) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LocalAppData", filepath.Join(home, "local"))
	t.Setenv("AppData", filepath.Join(home, "roaming"))
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	return home
}

func Config(t testing.TB, all bool) (cfg app.Config, cfgPath string) {
	t.Helper()
	dir := t.TempDir()
	cfg = app.Config{
		PVFPath:    WritePVF(t, dir, "Script.pvf", nil),
		SessionDir: filepath.Join(dir, "session"),
		Encoding:   pvf.EncodingUTF8,
	}
	if all {
		cfg.ClientDir, cfg.KBDir = WriteClient(t, dir), WriteKB(t, dir)
	}
	return cfg, filepath.Join(dir, "config.json")
}
