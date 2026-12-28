package presenter

import (
	"errors"
	"fmt"
	"image"
	"path"
	"slices"
	"strconv"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

const (
	EditorGiftBox         = "giftbox"
	EditorShop            = "shop"
	EditorCeraShop        = "cerashop"
	EditorIndependentDrop = "independent_drop"
	EditorWorldDrop       = "world_drop"
	EditorMonsterDrop     = "monster_drop"
	EditorHellParty       = "hellparty"
	EditorQuest           = "quest"
	EditorDungeon         = "dungeon"
	EditorTown            = "town"
	EditorMap             = "map"
	EditorSkill           = "skill"
	EditorANI             = "ani"
)

var (
	giftSections = []string{"[package data]", "[package data selection]", "[package data include usable period]", "[booster info]",
		"[booster select category]", "[random list]", "[random]"}
	ceraSections = []string{"[coin]", "[mileage item]", "[avatar coin]", "[dont trade avatar]", "[cargo upgrade kit]",
		"[gift disallowance]", "[cart disallowance]", "[cerapoint disallowance]"}
)

const sharedDropDir = "etc/independentdrop/"

func EditorKind(virtualPath string, cat domain.Category, sections []string) string {
	p := pvf.NormalizePath(virtualPath)
	has := func(names ...string) bool {
		return slices.ContainsFunc(sections, func(s string) bool {
			return slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(s, n) })
		})
	}
	base := path.Base(p)
	switch path.Ext(p) {
	case ".ani":
		return EditorANI
	case ".stk":
		if has(giftSections...) {
			return EditorGiftBox
		}
		return ""
	case ".shp":
		switch {
		case has(ceraSections...):
			return EditorCeraShop
		case has("[sell item]", "[tab name]", "[one a day item]"):
			return EditorShop
		case len(sections) > 0:
			return ""
		case strings.Contains(base, "cashshop"), strings.Contains(base, "cerashop"):
			return EditorCeraShop
		}
		return EditorShop
	case ".etc":
		switch {
		case strings.HasPrefix(p, sharedDropDir), strings.HasPrefix(base, "independent_drop"), has("[independent drop]"):
			return EditorIndependentDrop
		case strings.HasPrefix(base, "worlddrop"), has("[world drop]"):
			return EditorWorldDrop
		case base == "hellparty.etc", has("[hellparty monster group]", "[hellparty basic values]"):
			return EditorHellParty
		case strings.HasPrefix(base, "cerashop"), strings.HasPrefix(base, "newcashshop"), base == "cashshop.etc", base == "mileageshop.etc":
			return EditorCeraShop
		}
		return ""
	case ".mob":
		return EditorMonsterDrop
	case ".qst":
		return EditorQuest
	case ".dgn":
		return EditorDungeon
	case ".twn":
		return EditorTown
	case ".map":
		return EditorMap
	case ".skl":
		return EditorSkill
	}
	if cat == domain.CategoryStackable && has(giftSections...) {
		return EditorGiftBox
	}
	return ""
}

type EntityRef struct {
	Code     int32
	Category domain.Category
	Name     string
	Path     string
	Color    string
	Icon     *image.NRGBA

	iconPath  string
	iconIndex int
}

func (r EntityRef) Known() bool { return r.Path != "" }

type Refs map[int32]EntityRef

type EditorFile struct {
	Path string
	Kind string

	ReadOnly []string

	Notice string
}

func readOnlyNotice(sections []string) string {
	if len(sections) == 0 {
		return ""
	}
	const limit = 6
	shown := strings.Join(sections[:min(len(sections), limit)], "、")
	if len(sections) > limit {
		shown += fmt.Sprintf(" 等 %d 处", len(sections))
	}
	return "以下段落的内容与标准格式不符，保存时会原样保留，只能在代码视图中修改：" + shown
}

type editorSource struct {
	p    *Presenter
	ws   *workspace.Workspace
	idx  *index.Index
	norm string
	raw  []byte
}

func (p *Presenter) withSource(virtualPath string, fn func(c *editorSource) error) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return err
	}
	c := &editorSource{p: p, ws: ws, norm: pvf.NormalizePath(virtualPath)}
	if c.raw, err = ws.ReadFile(c.norm); err != nil {
		return fmt.Errorf("读取 %s 失败：%w", c.norm, err)
	}
	c.idx, _ = p.currentIndex(ws)
	return fn(c)
}

type parseFunc[T any] func([]byte, *pvf.StringTable, *pvf.StringView) (T, error)

func parseSource[T any](c *editorSource, parse parseFunc[T]) (T, error) {
	data, err := parse(c.raw, c.ws.StringTable(), c.ws.StringView())
	if err != nil {
		err = fmt.Errorf("解析 %s 失败：%w", c.norm, err)
	}
	return data, err
}

func (c *editorSource) file(kind string, readOnly []string) EditorFile {
	return EditorFile{Path: c.norm, Kind: kind, ReadOnly: readOnly, Notice: readOnlyNotice(readOnly)}
}

func (p *Presenter) refOf(it domain.ItemSummary) EntityRef {
	p.idxMu.Lock()
	if f, ok := p.fresh[it.Path]; ok {
		f.Code, f.Registry, f.Category = it.Code, it.Registry, it.Category
		it = f
	}
	p.idxMu.Unlock()
	r := EntityRef{Code: it.Code, Category: it.Category, Name: it.Name, Path: it.Path, iconPath: it.IconPath, iconIndex: it.IconIndex}
	if it.Category == domain.CategoryEquipment || it.Category == domain.CategoryStackable {
		r.Color = domain.RarityMeta(it.Rarity).Color
	}
	return r
}

var itemCategories = []domain.Category{domain.CategoryStackable, domain.CategoryEquipment}

func (c *editorSource) ref(code int32, cats ...domain.Category) EntityRef {
	if c.idx != nil {
		for _, cat := range cats {
			if m := c.idx.LookupByCode(code, cat); len(m) > 0 {
				return c.p.refOf(m[0])
			}
		}
	}
	return EntityRef{Code: code}
}

func (c *editorSource) registered(registry string, code int32) EntityRef {
	r := EntityRef{Code: code}
	if c.idx == nil {
		return r
	}
	reg, ok := c.idx.Registry(registry)
	if !ok {
		return r
	}
	file, ok := reg.ByCode[code]
	if !ok {
		return r
	}
	if it, ok := c.idx.LookupByPath(file); ok {
		r = c.p.refOf(*it)
	}
	r.Code, r.Path = code, file
	return r
}

func (c *editorSource) refs(cats ...domain.Category) (Refs, func(codes ...int32)) {
	out := Refs{}
	return out, func(codes ...int32) {
		for _, code := range codes {
			if _, ok := out[code]; !ok && code > 0 {
				out[code] = c.ref(code, cats...)
			}
		}
	}
}

const maxRefIcons = 240

func (c *editorSource) loadIcons(refs Refs) Refs {
	if len(refs) > maxRefIcons {
		return refs
	}
	for code, r := range refs {
		if r.iconPath == "" {
			continue
		}
		img, _, err := c.p.svc.GetIcon(r.iconPath, r.iconIndex)
		if err != nil || img == nil || img.Rect.Empty() {
			continue
		}
		r.Icon = img
		refs[code] = r
	}
	return refs
}

var ErrStale = errors.New("文件在编辑期间已被修改，请重新载入后再编辑")

func (p *Presenter) CheckUnchanged(virtualPath, text string) error {
	return p.withSource(virtualPath, func(c *editorSource) error {
		if now, _, err := readText(c.ws, c.norm, c.raw); err != nil {
			return err
		} else if now != text {
			return ErrStale
		}
		return nil
	})
}

func saveEditor[T any](p *Presenter, virtualPath, note, defaultNote string, data T, parse parseFunc[T],
	build func(T) []domain.SectionPatch, readOnly func(*T) *[]string) (*ItemView, error) {
	if note == "" {
		note = "可视化编辑：" + defaultNote
	}
	var view *ItemView
	err := p.withSource(virtualPath, func(c *editorSource) error {

		current, err := parseSource(c, parse)
		if err != nil {
			return err
		}
		locked := slices.Clone(*readOnly(&data))
		for _, s := range *readOnly(&current) {
			if !slices.Contains(locked, s) {
				locked = append(locked, s)
			}
		}
		*readOnly(&data) = locked

		st, sv := c.ws.StringTable(), c.ws.StringView()
		text, err := domain.ApplySectionPatches(c.raw, st, sv, build(data))
		if err != nil {
			return fmt.Errorf("无法写回 %s：%w", c.norm, err)
		}
		before, err := domain.ApplySectionPatches(c.raw, st, sv, nil)
		if err != nil {
			return err
		}
		if text != before {
			if err := c.ws.StageScriptText(c.norm, text, note); err != nil {
				return err
			}
		}
		view, err = p.reload(c.ws, c.norm)
		return err
	})
	return view, err
}

func (p *Presenter) QuickSearchItems(query string, cat domain.Category, limit int) ([]EntityRef, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = 20
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	idx, err := p.currentIndex(ws)
	if err != nil {
		return nil, err
	}
	cats := []domain.Category{cat}
	if cat == "" {
		cats = itemCategories
	}
	folded := index.NormalizeZH(query)
	code, codeErr := strconv.ParseInt(query, 10, 32)
	rank := func(it domain.ItemSummary) int {
		name := index.NormalizeZH(it.Name)
		switch {
		case codeErr == nil && it.Code == int32(code):
			return 0
		case name == folded:
			return 1
		case strings.HasPrefix(name, folded):
			return 2
		case strings.Contains(name, folded):
			return 3
		}
		return 4
	}
	var found []domain.ItemSummary
	for _, c := range cats {
		if codeErr == nil {
			found = append(found, idx.LookupByCode(int32(code), c)...)
		}
		found = append(found, idx.Search(index.SearchQuery{Query: query, Category: c, Limit: indexPageSize}).Items...)
	}
	slices.SortStableFunc(found, func(a, b domain.ItemSummary) int { return rank(a) - rank(b) })
	type key struct {
		cat  domain.Category
		code int32
	}
	seen := map[key]bool{}
	var out []EntityRef
	for _, it := range found {
		if k := (key{it.Category, it.Code}); !seen[k] && len(out) < limit {
			seen[k] = true
			out = append(out, p.refOf(it))
		}
	}
	return out, nil
}

type GiftBoxView struct {
	EditorFile
	Data  domain.GiftBoxData
	Items Refs
}

func (p *Presenter) LoadGiftBox(virtualPath string) (*GiftBoxView, error) {
	var v *GiftBoxView
	err := p.withSource(virtualPath, func(c *editorSource) error {
		data, err := parseSource(c, domain.ParseGiftBox)
		if err != nil {
			return err
		}
		items, add := c.refs(itemCategories...)
		list := func(items []domain.GiftItem) {
			for _, i := range items {
				add(i.Code)
			}
		}
		for _, l := range append([][]domain.GiftItem{data.Package, data.PackagePeriod, data.RandomKey, data.NeedMaterial,
			data.RandomDefault.Items}, data.PackageSelect...) {
			list(l)
		}
		add(data.RandomDefault.Fallback.Code)
		for _, pool := range data.Pools {
			list(pool.Items)
		}
		for _, choice := range data.Choices {
			for _, g := range choice.Groups {
				list(g.Items)
			}
		}
		for _, l := range data.RandomLists {
			add(l.Fallback.Code)
			list(l.Items)
		}
		v = &GiftBoxView{EditorFile: c.file(EditorGiftBox, data.ReadOnly), Data: data, Items: c.loadIcons(items)}
		return nil
	})
	return v, err
}

func (p *Presenter) SaveGiftBox(virtualPath string, data domain.GiftBoxData, note string) (*ItemView, error) {
	return saveEditor(p, virtualPath, note, "礼盒内容", data, domain.ParseGiftBox, domain.BuildGiftBoxPatch,
		func(d *domain.GiftBoxData) *[]string { return &d.ReadOnly })
}

type ShopView struct {
	EditorFile
	Data  domain.ShopData
	NPC   EntityRef
	Items Refs

	Prices map[int32]*domain.ItemPriceData
}

func (p *Presenter) LoadShop(virtualPath string) (*ShopView, error) {
	var v *ShopView
	err := p.withSource(virtualPath, func(c *editorSource) error {
		data, err := parseSource(c, domain.ParseShop)
		if err != nil {
			return err
		}
		items, add := c.refs(itemCategories...)
		for _, t := range data.Tabs {
			add(t.Items...)
		}
		for _, offers := range data.OneADay {
			add(offers...)
		}
		prices := map[int32]*domain.ItemPriceData{}
		var materials []int32
		for code, r := range items {
			if price, ok := c.price(r); ok {
				prices[code] = &price
				for _, m := range price.NeedMaterial {
					materials = append(materials, m.Code)
				}
			}
		}
		add(materials...)
		v = &ShopView{
			EditorFile: c.file(EditorShop, data.ReadOnly), Data: data, NPC: c.ref(data.NPC, domain.CategoryNPC),
			Items: c.loadIcons(items), Prices: prices,
		}
		return nil
	})
	return v, err
}

func (c *editorSource) price(item EntityRef) (domain.ItemPriceData, bool) {
	if !item.Known() {
		return domain.ItemPriceData{}, false
	}
	raw, err := c.ws.ReadFile(item.Path)
	if err != nil {
		return domain.ItemPriceData{}, false
	}
	price, err := domain.ParseItemPrice(raw, c.ws.StringTable(), c.ws.StringView())
	return price, err == nil
}

func (p *Presenter) SaveShop(virtualPath string, data domain.ShopData, note string) (*ItemView, error) {
	return saveEditor(p, virtualPath, note, "商店货架", data, domain.ParseShop, domain.BuildShopPatch,
		func(d *domain.ShopData) *[]string { return &d.ReadOnly })
}

func (p *Presenter) LoadItemPrice(virtualPath string) (domain.ItemPriceData, error) {
	var price domain.ItemPriceData
	err := p.withSource(virtualPath, func(c *editorSource) (err error) {
		price, err = parseSource(c, domain.ParseItemPrice)
		return err
	})
	return price, err
}

func (p *Presenter) SaveItemPrice(virtualPath string, data domain.ItemPriceData, note string) (*ItemView, error) {
	return saveEditor(p, virtualPath, note, "物品价格", data, domain.ParseItemPrice, domain.BuildItemPricePatch,
		func(d *domain.ItemPriceData) *[]string { return &d.ReadOnly })
}

type CeraShopView struct {
	EditorFile
	Data  domain.CeraShopData
	Items Refs
}

func (p *Presenter) LoadCeraShop(virtualPath string) (*CeraShopView, error) {
	var v *CeraShopView
	err := p.withSource(virtualPath, func(c *editorSource) error {
		data, err := parseSource(c, domain.ParseCeraShop)
		if err != nil {
			return err
		}
		items, add := c.refs(itemCategories...)
		for _, s := range data.Sections {
			for _, g := range s.Goods {
				add(g.ItemCode)
			}
		}
		v = &CeraShopView{EditorFile: c.file(EditorCeraShop, data.ReadOnly), Data: data, Items: c.loadIcons(items)}
		return nil
	})
	return v, err
}

func (p *Presenter) SaveCeraShop(virtualPath string, data domain.CeraShopData, note string) (*ItemView, error) {
	return saveEditor(p, virtualPath, note, "点券商城", data, domain.ParseCeraShop, domain.BuildCeraShopPatch,
		func(d *domain.CeraShopData) *[]string { return &d.ReadOnly })
}

type DropTable struct {
	EditorFile
	Independent *domain.IndependentDropData
	Shared      *domain.DropListData
	World       *domain.WorldDropData
	Monster     *domain.MonsterDropData
	Hell        *domain.HellPartyData

	Items       Refs
	Monsters    Refs
	APCs        Refs
	SharedLists map[int32]string
}

func (p *Presenter) LoadDropTable(virtualPath string) (*DropTable, error) {
	var v *DropTable
	err := p.withSource(virtualPath, func(c *editorSource) error {
		t := &DropTable{APCs: Refs{}, SharedLists: map[int32]string{}}
		var addItem, addMonster func(...int32)
		t.Items, addItem = c.refs(itemCategories...)
		t.Monsters, addMonster = c.refs(domain.CategoryMonster)
		addAPC := func(code int32) {
			if _, ok := t.APCs[code]; !ok {
				t.APCs[code] = c.registered("aicharacter", code)
			}
		}
		drops := func(lists ...[]domain.DropItem) {
			for _, l := range lists {
				for _, i := range l {
					addItem(i.Code)
				}
			}
		}
		kind := EditorKind(c.norm, "", c.sections())
		var readOnly []string
		switch {
		case kind == EditorIndependentDrop && strings.HasPrefix(c.norm, sharedDropDir):
			data, err := parseSource(c, domain.ParseDropList)
			if err != nil {
				return err
			}
			drops(data.Items)
			t.Shared, readOnly = &data, data.ReadOnly
		case kind == EditorIndependentDrop:
			data, err := parseSource(c, domain.ParseIndependentDrop)
			if err != nil {
				return err
			}
			for _, e := range data.Entries {
				addItem(e.Item)
				drops(e.List)
				if e.TargetType == domain.DropFromAPC {
					addAPC(e.Target)
				} else {
					addMonster(e.Target)
				}
			}
			for _, b := range data.Balance {
				addItem(b.Item)
			}
			if c.idx != nil {
				if reg, ok := c.idx.Registry("independentdrop"); ok {
					t.SharedLists = reg.ByCode
				}
			}
			t.Independent, readOnly = &data, data.ReadOnly
		case kind == EditorWorldDrop:
			data, err := parseSource(c, domain.ParseWorldDrop)
			if err != nil {
				return err
			}
			for _, tier := range data.Tiers {
				drops(tier.Items)
			}
			t.World, readOnly = &data, data.ReadOnly
		case kind == EditorMonsterDrop:
			data, err := parseSource(c, domain.ParseMonsterDrop)
			if err != nil {
				return err
			}
			drops(data.Items, data.Champion, data.SuperChampion, data.DeathTower)
			t.Monster, readOnly = &data, data.ReadOnly
		case kind == EditorHellParty:
			data, err := parseSource(c, domain.ParseHellParty)
			if err != nil {
				return err
			}
			for _, g := range data.Groups {
				for _, m := range g.Members {
					if m.IsAPC {
						addAPC(m.Code)
					} else {
						addMonster(m.Code)
					}
				}
			}
			t.Hell, readOnly = &data, data.ReadOnly
		default:
			return fmt.Errorf("%s 不是掉落表", c.norm)
		}
		t.EditorFile = c.file(kind, readOnly)
		c.loadIcons(t.Items)
		v = t
		return nil
	})
	return v, err
}

func (c *editorSource) sections() []string {
	if !pvf.IsBinaryScript(c.raw) {
		return nil
	}
	return domain.ParseItemDetail(domain.ItemSummary{Path: c.norm}, c.raw, c.ws.StringTable(), c.ws.StringView()).SectionNames
}

func (p *Presenter) SaveDropTable(virtualPath string, table DropTable, note string) (*ItemView, error) {
	switch {
	case table.Independent != nil:
		return saveEditor(p, virtualPath, note, "独立掉落", *table.Independent, domain.ParseIndependentDrop, domain.BuildIndependentDropPatch,
			func(d *domain.IndependentDropData) *[]string { return &d.ReadOnly })
	case table.Shared != nil:
		return saveEditor(p, virtualPath, note, "共享掉落列表", *table.Shared, domain.ParseDropList, domain.BuildDropListPatch,
			func(d *domain.DropListData) *[]string { return &d.ReadOnly })
	case table.World != nil:
		return saveEditor(p, virtualPath, note, "世界掉落", *table.World, domain.ParseWorldDrop, domain.BuildWorldDropPatch,
			func(d *domain.WorldDropData) *[]string { return &d.ReadOnly })
	case table.Monster != nil:
		return saveEditor(p, virtualPath, note, "怪物掉落", *table.Monster, domain.ParseMonsterDrop, domain.BuildMonsterDropPatch,
			func(d *domain.MonsterDropData) *[]string { return &d.ReadOnly })
	case table.Hell != nil:
		return saveEditor(p, virtualPath, note, "深渊派对", *table.Hell, domain.ParseHellParty, domain.BuildHellPartyPatch,
			func(d *domain.HellPartyData) *[]string { return &d.ReadOnly })
	}
	return nil, errors.New("没有可保存的掉落数据")
}

type QuestView struct {
	EditorFile
	Data   domain.QuestData
	NPCs   Refs
	Items  Refs
	Quests Refs
}

func (p *Presenter) LoadQuest(virtualPath string) (*QuestView, error) {
	var v *QuestView
	err := p.withSource(virtualPath, func(c *editorSource) error {
		data, err := parseSource(c, domain.ParseQuest)
		if err != nil {
			return err
		}
		npcs, addNPC := c.refs(domain.CategoryNPC)
		addNPC(data.NPC, data.CompleteNPC)
		items, addItem := c.refs(itemCategories...)
		for _, r := range slices.Concat(data.Rewards, data.SelectRewards) {
			addItem(r.Code)
		}
		for _, d := range data.DependItems {
			addItem(d.Code)
		}
		quests, addQuest := c.refs(domain.CategoryQuest)
		for _, group := range data.Prerequisites {
			addQuest(group...)
		}
		addQuest(data.Related...)
		v = &QuestView{EditorFile: c.file(EditorQuest, data.ReadOnly), Data: data, NPCs: npcs, Items: c.loadIcons(items), Quests: quests}
		return nil
	})
	return v, err
}

func (p *Presenter) SaveQuest(virtualPath string, data domain.QuestData, note string) (*ItemView, error) {
	if data.RewardsAreItems && data.RewardType == "" && len(data.Rewards) > 0 {
		data.RewardType = domain.QuestRewardItem
	}
	return saveEditor(p, virtualPath, note, "任务", data, domain.ParseQuest, domain.BuildQuestPatch,
		func(d *domain.QuestData) *[]string { return &d.ReadOnly })
}

type DungeonView struct {
	EditorFile
	Data  domain.DungeonData
	Maps  Refs
	Items Refs
}

func (p *Presenter) LoadDungeon(virtualPath string) (*DungeonView, error) {
	var v *DungeonView
	err := p.withSource(virtualPath, func(c *editorSource) error {
		data, err := parseSource(c, domain.ParseDungeon)
		if err != nil {
			return err
		}
		maps, addMap := c.refs(domain.CategoryMap)
		addMap(data.SealDoorMap)
		for _, m := range data.Mazes {
			for _, r := range slices.Concat(m.Rooms, m.BossRooms) {
				addMap(r.Maps...)
			}
		}
		items, addItem := c.refs(itemCategories...)
		if len(data.RequiredItem) > 0 {
			addItem(data.RequiredItem[0])
		}
		v = &DungeonView{EditorFile: c.file(EditorDungeon, data.ReadOnly), Data: data, Maps: maps, Items: c.loadIcons(items)}
		return nil
	})
	return v, err
}

func (p *Presenter) SaveDungeon(virtualPath string, data domain.DungeonData, note string) (*ItemView, error) {
	return saveEditor(p, virtualPath, note, "副本", data, domain.ParseDungeon, domain.BuildDungeonPatch,
		func(d *domain.DungeonData) *[]string { return &d.ReadOnly })
}

type TownView struct {
	EditorFile
	Data     domain.TownData
	Maps     map[string]EntityRef
	Dungeons Refs
}

func (p *Presenter) LoadTown(virtualPath string) (*TownView, error) {
	var v *TownView
	err := p.withSource(virtualPath, func(c *editorSource) error {
		data, err := parseSource(c, domain.ParseTown)
		if err != nil {
			return err
		}
		v = &TownView{EditorFile: c.file(EditorTown, data.ReadOnly), Data: data, Maps: map[string]EntityRef{}}
		for _, a := range data.Areas {
			v.Maps[a.Map] = c.mapFile(a.Map)
		}
		dungeons, add := c.refs(domain.CategoryDungeon)
		add(data.MustClear...)
		v.Dungeons = dungeons
		return nil
	})
	return v, err
}

func (c *editorSource) mapFile(name string) EntityRef {
	file := pvf.NormalizePath("map/" + name)
	if name == "" || !c.ws.Has(file) {
		return EntityRef{Category: domain.CategoryMap}
	}
	if c.idx != nil {
		if it, ok := c.idx.LookupByPath(file); ok {
			return c.p.refOf(*it)
		}
	}
	return EntityRef{Category: domain.CategoryMap, Path: file}
}

func (p *Presenter) SaveTown(virtualPath string, data domain.TownData, note string) (*ItemView, error) {
	return saveEditor(p, virtualPath, note, "城镇", data, domain.ParseTown, domain.BuildTownPatch,
		func(d *domain.TownData) *[]string { return &d.ReadOnly })
}

type MapView struct {
	EditorFile
	Data     domain.MapData
	NPCs     Refs
	Monsters Refs
	APCs     Refs
	Objects  Refs
	Dungeons Refs
	Towns    Refs
}

func (p *Presenter) LoadMap(virtualPath string) (*MapView, error) {
	var v *MapView
	err := p.withSource(virtualPath, func(c *editorSource) error {
		data, err := parseSource(c, domain.ParseMap)
		if err != nil {
			return err
		}
		v = &MapView{EditorFile: c.file(EditorMap, data.ReadOnly), Data: data, APCs: Refs{}, Towns: Refs{}}
		var add func(...int32)
		v.NPCs, add = c.refs(domain.CategoryNPC)
		for _, n := range data.NPCs {
			add(n.Code)
		}
		v.Monsters, add = c.refs(domain.CategoryMonster)
		for _, m := range data.Monsters {
			add(m.Code)
		}
		v.Objects, add = c.refs(domain.CategoryPassiveObject)
		for _, o := range data.Objects {
			add(o.Code)
		}
		v.Dungeons, add = c.refs(domain.CategoryDungeon)
		add(data.Dungeons...)
		for _, a := range data.APCs {
			v.APCs[a.Code] = c.registered("aicharacter", a.Code)
		}
		for _, g := range data.TownGates {
			v.Towns[g.Town] = c.registered("town", g.Town)
		}
		return nil
	})
	return v, err
}

func (p *Presenter) SaveMap(virtualPath string, data domain.MapData, note string) (*ItemView, error) {
	return saveEditor(p, virtualPath, note, "地图", data, domain.ParseMap, domain.BuildMapPatch,
		func(d *domain.MapData) *[]string { return &d.ReadOnly })
}

type SkillView struct {
	EditorFile
	Data     domain.SkillData
	Code     int32
	Job      string
	JobLabel string
	Skills   Refs
	Items    Refs
}

func (p *Presenter) LoadSkill(virtualPath string) (*SkillView, error) {
	var v *SkillView
	err := p.withSource(virtualPath, func(c *editorSource) error {
		data, err := parseSource(c, domain.ParseSkill)
		if err != nil {
			return err
		}
		v = &SkillView{EditorFile: c.file(EditorSkill, data.ReadOnly), Data: data, Skills: Refs{}}
		reg := c.skillRegistry()
		if reg != nil {
			v.Job, v.JobLabel = skillJob(reg.Key)
			for _, e := range reg.Entries {
				v.Skills[e.Code] = c.registered(reg.Key, e.Code)
				if e.FullPath == c.norm {
					v.Code = e.Code
				}
			}
		}
		items, add := c.refs(itemCategories...)
		if len(data.ConsumeItem) > 0 {
			add(data.ConsumeItem[0])
		}
		v.Items = c.loadIcons(items)
		return nil
	})
	return v, err
}

func (c *editorSource) skillRegistry() *index.Registry {
	if c.idx == nil {
		return nil
	}
	it, ok := c.idx.LookupByPath(c.norm)
	if !ok || it.Category != domain.CategorySkill {
		return nil
	}
	reg, _ := c.idx.Registry(it.Registry)
	return reg
}

func skillJob(registry string) (job, label string) {
	job = strings.TrimSuffix(path.Base(registry), "skill")
	if label = DescribeDir("skill/"+job, job); label == "" {
		label = job
	}
	return job, label
}

func (p *Presenter) SaveSkill(virtualPath string, data domain.SkillData, note string) (*ItemView, error) {
	return saveEditor(p, virtualPath, note, "技能", data, domain.ParseSkill, domain.BuildSkillPatch,
		func(d *domain.SkillData) *[]string { return &d.ReadOnly })
}

type SkillTreeView struct {
	Job      string
	JobLabel string
	Current  int32
	Tree     domain.SkillTreeData
	Icons    map[int32]*image.NRGBA
}

func (p *Presenter) LoadJobSkillTree(virtualPath string) (*SkillTreeView, error) {
	var v *SkillTreeView
	err := p.withSource(virtualPath, func(c *editorSource) error {
		type entry struct {
			code int32
			path string
		}
		var entries []entry
		v = &SkillTreeView{Icons: map[int32]*image.NRGBA{}}
		if reg := c.skillRegistry(); reg != nil {
			v.Job, v.JobLabel = skillJob(reg.Key)
			for _, e := range reg.Entries {
				entries = append(entries, entry{e.Code, e.FullPath})
			}
		} else {
			dir := path.Dir(c.norm)
			v.Job, v.JobLabel = skillJob(dir)
			for _, e := range c.ws.Entries() {
				if path.Dir(e.Path) == dir && path.Ext(e.Path) == ".skl" {

					entries = append(entries, entry{int32(-1 - len(entries)), e.Path})
				}
			}
		}
		st, sv := c.ws.StringTable(), c.ws.StringView()
		nodes := make([]domain.SkillNode, 0, len(entries))
		for _, e := range entries {
			raw, err := c.ws.ReadFile(e.path)
			if err != nil {
				continue
			}
			data, err := domain.ParseSkill(raw, st, sv)
			if err != nil {
				continue
			}
			node := domain.NewSkillNode(e.code, v.Job, e.path, data)
			nodes = append(nodes, node)
			if e.path == c.norm {
				v.Current = e.code
			}
			if node.Icon.Path != "" {
				if img, _, err := p.svc.GetIcon(node.Icon.Path, int(node.Icon.Frame)); err == nil && img != nil && !img.Rect.Empty() {
					v.Icons[e.code] = img
				}
			}
		}
		v.Tree = domain.BuildSkillTree(v.Job, nodes)
		return nil
	})
	return v, err
}

type ANIView struct {
	Path      string
	Anim      *domain.ANIAnimation
	Bounds    image.Rectangle
	HasClient bool
	Note      string
}

func (p *Presenter) LoadANI(virtualPath string) (*ANIView, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	norm := pvf.NormalizePath(virtualPath)
	raw, err := ws.ReadFile(norm)
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败：%w", norm, err)
	}
	anim, err := domain.ParseANI(raw, ws.StringTable(), ws.StringView(), ws.Encoding())
	if err != nil {
		return nil, fmt.Errorf("解析 %s 失败：%w", norm, err)
	}
	packs := p.packs()
	v := &ANIView{Path: norm, Anim: anim, Bounds: domain.MeasureANI(anim, packs), HasClient: packs != nil}
	switch {
	case len(anim.Frames) == 0:
		v.Note = "这个动画没有帧"
	case !v.HasClient:
		v.Note = "未配置客户端 ImagePacks2，只能查看帧参数和判定框"
	case v.Bounds.Empty() && len(anim.ImagePaths) > 0:
		v.Note = "客户端贴图中没有这个动画引用的图片"
	}
	return v, nil
}

func (p *Presenter) packs() *npk.PackSet {
	packs, err := p.svc.Packs()
	if err != nil {
		return nil
	}
	return packs
}

func (p *Presenter) RenderANIFrame(anim *domain.ANIAnimation, frame int) (*domain.ANIRenderedFrame, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	r, err := domain.RenderANIFrame(anim, frame, p.packs())
	switch {
	case errors.Is(err, npk.ErrImageNotFound):
		return nil, fmt.Errorf("客户端贴图中没有 %s", anim.Frames[frame].ImagePath)
	case err != nil:
		return nil, err
	}
	return r, nil
}
