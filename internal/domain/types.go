package domain

type Category string

const (
	CategoryEquipment     Category = "equipment"
	CategoryStackable     Category = "stackable"
	CategorySkill         Category = "skill"
	CategoryMonster       Category = "monster"
	CategoryNPC           Category = "npc"
	CategoryQuest         Category = "quest"
	CategoryDungeon       Category = "dungeon"
	CategoryShop          Category = "shop"
	CategoryMap           Category = "map"
	CategoryCreature      Category = "creature"
	CategoryPassiveObject Category = "passiveobject"
	CategoryScript        Category = "script"
	CategoryOther         Category = "other"
)

var AllBusinessCategories = []Category{
	CategoryEquipment,
	CategoryStackable,
	CategorySkill,
	CategoryMonster,
	CategoryNPC,
	CategoryShop,
	CategoryQuest,
	CategoryDungeon,
	CategoryMap,
	CategoryCreature,
}

func CategoryLabel(c Category) string {
	switch c {
	case CategoryEquipment:
		return "装备"
	case CategoryStackable:
		return "道具/礼盒"
	case CategorySkill:
		return "技能"
	case CategoryMonster:
		return "怪物"
	case CategoryNPC:
		return "NPC"
	case CategoryShop:
		return "商店"
	case CategoryQuest:
		return "任务"
	case CategoryDungeon:
		return "副本"
	case CategoryMap:
		return "地图"
	case CategoryCreature:
		return "宠物"
	case CategoryPassiveObject:
		return "被动对象"
	case CategoryScript:
		return "NUT脚本"
	default:
		return "其他"
	}
}

type RarityInfo struct {
	Code  int    `json:"code"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

func RarityMeta(rarity int) RarityInfo {
	switch rarity {
	case 0:
		return RarityInfo{Code: 0, Name: "普通", Color: "#FFFFFF"}
	case 1:
		return RarityInfo{Code: 1, Name: "高级", Color: "#68D5ED"}
	case 2:
		return RarityInfo{Code: 2, Name: "稀有", Color: "#B36BFF"}
	case 3:
		return RarityInfo{Code: 3, Name: "神器", Color: "#FF00FF"}
	case 4:
		return RarityInfo{Code: 4, Name: "史诗", Color: "#FFB400"}
	case 5:
		return RarityInfo{Code: 5, Name: "勇者", Color: "#FF6666"}
	case 6:
		return RarityInfo{Code: 6, Name: "传说", Color: "#FF7800"}
	case 7:
		return RarityInfo{Code: 7, Name: "神话", Color: "#E066FF"}
	default:
		return RarityInfo{Code: rarity, Name: "未知", Color: "#CCCCCC"}
	}
}

type ItemSummary struct {
	Code          int32    `json:"code"`
	Registry      string   `json:"registry"`
	Category      Category `json:"category"`
	Path          string   `json:"path"`
	Name          string   `json:"name"`
	Name2         string   `json:"name2,omitempty"`
	Rarity        int      `json:"rarity"`
	MinLevel      int      `json:"min_level,omitempty"`
	Grade         int      `json:"grade,omitempty"`
	EquipType     string   `json:"equip_type,omitempty"`
	StackableType string   `json:"stackable_type,omitempty"`
	IconPath      string   `json:"icon_path,omitempty"`
	IconIndex     int      `json:"icon_index,omitempty"`
}

type StatField struct {
	Section   string    `json:"section"`
	Label     string    `json:"label"`
	Value     string    `json:"value"`
	RawNums   []int     `json:"raw_nums,omitempty"`
	RawFloats []float32 `json:"raw_floats,omitempty"`
	Color     string    `json:"color,omitempty"`
}

type SkillBonus struct {
	Job     string `json:"job"`
	SkillID int    `json:"skill_id"`
	Delta   int    `json:"delta"`
	Label   string `json:"label,omitempty"`
}

type InfoRow struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type ItemDetail struct {
	Summary       ItemSummary  `json:"summary"`
	UsableJobs    []string     `json:"usable_jobs,omitempty"`
	AttachType    string       `json:"attach_type,omitempty"`
	Price         int          `json:"price,omitempty"`
	RepairPrice   int          `json:"repair_price,omitempty"`
	Value         int          `json:"value,omitempty"`
	Weight        int          `json:"weight,omitempty"`
	Durability    int          `json:"durability,omitempty"`
	CoolTime      int          `json:"cool_time,omitempty"`
	SubType       int          `json:"sub_type,omitempty"`
	ArmorType     string       `json:"armor_type,omitempty"`
	BaseStats     []StatField  `json:"base_stats,omitempty"`
	ExtraStats    []StatField  `json:"extra_stats,omitempty"`
	SkillBonuses  []SkillBonus `json:"skill_bonuses,omitempty"`
	BasicExplain  string       `json:"basic_explain,omitempty"`
	Explain       string       `json:"explain,omitempty"`
	DetailExplain string       `json:"detail_explain,omitempty"`
	FlavorText    string       `json:"flavor_text,omitempty"`
	SetName       string        `json:"set_name,omitempty"`
	SetPartIndex  int           `json:"set_part_index,omitempty"`
	SetItemMaster int32         `json:"set_item_master,omitempty"`
	SetInfo             *SetInfo      `json:"set_info,omitempty"`
	Effects             *EffectBundle `json:"effects,omitempty"`
	Creature            *CreatureInfo `json:"creature,omitempty"`
	CreatureSpecies     int32         `json:"creature_species,omitempty"`
	CreatureSpeciesName string        `json:"creature_species_name,omitempty"`
	CreatureSpeciesPath string        `json:"creature_species_path,omitempty"`
	PackageItems        []PackageRow  `json:"package_items,omitempty"`
	FieldName     string       `json:"field_name,omitempty"`
	QuestSpeech   string       `json:"quest_speech,omitempty"`
	InfoRows      []InfoRow    `json:"info_rows,omitempty"`
	Dialogs       []string     `json:"dialogs,omitempty"`
	SectionNames  []string     `json:"section_names,omitempty"`
}

type PackageRow struct {
	ItemCode int32  `json:"item_code"`
	Count    int32  `json:"count"`
	Name     string `json:"name,omitempty"`
}
