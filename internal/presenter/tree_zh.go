package presenter

import (
	"path"
	"strings"
)

var topDirLabels = map[string]string{
	"aicharacter":   "APC / 人偶角色",
	"animation":     "动画配置",
	"appendage":     "附加状态 / Buff",
	"aura":          "光环外观与特效",
	"avatar":        "时装外观",
	"cashshop":      "点券商城 / 礼包",
	"character":     "角色职业与动作",
	"chatemoticon":  "聊天表情",
	"clientonly":    "客户端专用配置",
	"common":        "公共动作与通用配置",
	"creature":      "宠物系统",
	"data":          "基础数据表",
	"dungeon":       "副本配置",
	"effect":        "特效配置",
	"equipment":     "装备 / 时装 / 宠物装备",
	"etc":           "杂项配置（掉落/商店/套装）",
	"event":         "活动配置",
	"fighter":       "格斗家专项资源",
	"itemshop":      "NPC 商店配置",
	"map":           "副本房间 / 地图",
	"monster":       "怪物与 Boss",
	"n_quest":       "任务系统（新版）",
	"nexon":         "Nexon 平台配置",
	"npc":           "NPC 角色与对话",
	"passiveobject": "被动对象 / 技能投射物",
	"pet":           "旧版宠物配置",
	"pvp_mission":   "决斗场任务",
	"quest":         "任务系统（旧版）",
	"region":        "区域 / 副本入口",
	"skill":         "全职业技能数据",
	"sound":         "音效索引",
	"sqr":           "NUT 脚本程序",
	"stackable":     "消耗品 / 材料 / 礼盒",
	"stagemap":      "关卡地图表",
	"town":          "城镇与 NPC 坐标",
	"ui":            "界面 UI 配置",
	"worldmap":      "世界地图坐标",
}

var subDirLabels = map[string]string{

	"swordman":        "鬼剑士（男）",
	"demonicswordman": "黑暗武士",
	"fighter":         "格斗家（女）",
	"atfighter":       "格斗家（男）",
	"gunner":          "神枪手（男）",
	"atgunner":        "神枪手（女）",
	"mage":            "魔法师（女）",
	"atmage":          "魔法师（男）",
	"creator":         "缔造者",
	"priest":          "圣职者",
	"thief":           "暗夜使者",
	"knight":          "守护者",
	"common":          "全职业通用",

	"weapon":         "武器",
	"jacket":         "上衣",
	"coat":           "上衣",
	"pants":          "下装",
	"shoulder":       "头肩",
	"waist":          "腰带",
	"shoes":          "鞋",
	"wrist":          "手镯",
	"amulet":         "项链",
	"ring":           "戒指",
	"title":          "称号",
	"support":        "辅助装备（左槽）",
	"magicstone":     "魔法石（右槽）",
	"avatar":         "时装装扮",
	"partset":        "套装属性表",
	"creature":       "宠物装备",
	"artifact_red":   "宠物装备（红）",
	"artifact_blue":  "宠物装备（蓝）",
	"artifact_green": "宠物装备（绿）",
	"hat":            "帽子装扮",
	"hair":           "头发装扮",
	"face":           "脸部装扮",
	"breast":         "胸部装扮",
	"skin":           "皮肤装扮",
	"belt":           "腰部装扮",
	"cap":            "帽子装扮",
	"neck":           "胸部装扮",

	"cloth":   "布甲",
	"leather": "皮甲",
	"larmor":  "轻甲",
	"harmor":  "重甲",
	"plate":   "板甲",

	"ssword":    "短剑",
	"katana":    "太刀",
	"beamswd":   "光剑",
	"lsword":    "巨剑",
	"bludgeon":  "钝器",
	"knuckle":   "手套",
	"gauntlet":  "臂铠",
	"claw":      "爪",
	"tonfa":     "东方棍",
	"glove":     "拳套",
	"revolver":  "左轮枪",
	"auto":      "自动手枪",
	"musket":    "步枪",
	"hcannon":   "手炮",
	"bowgun":    "手弩",
	"staff":     "法杖",
	"rod":       "魔杖",
	"pole":      "棍棒",
	"spear":     "矛",
	"broom":     "扫把",
	"cross":     "十字架",
	"rosary":    "念珠",
	"totem":     "图腾",
	"scythe":    "镰刀",
	"axe":       "战斧",
	"dagger":    "匕首",
	"dualblade": "双剑",
	"wand":      "权杖",
	"chakra":    "苦无",

	"consumable":  "消耗品 / 药剂",
	"material":    "材料",
	"recipe":      "设计图 / 合成书",
	"booster":     "礼盒 / 随机盒",
	"package":     "礼包",
	"card":        "附魔卡片 / 宝珠",
	"emblem":      "徽章",
	"throw":       "投掷道具",
	"quest":       "任务道具",
	"event":       "活动",
	"animation":   "动画（ANI）",
	"atanimation": "男职动画（ANI）",
	"effect":      "特效",
	"attackinfo":  "攻击判定（ATK）",
	"action":      "动作脚本（ACT）",
	"ai":          "AI 行为配置",
	"ancient":     "远古地下城",
	"tower":       "绝望/死亡之塔",
	"hell":        "深渊派对",
	"titlebook":   "称号簿",
}

var knownFileLabels = map[string]string{
	"stringtable.bin":          "字符串总表（二进制）",
	"n_string.lst":             "多语言字符串索引",
	"etc/equipmentpartset.etc": "装备/时装套装散件表",
	"etc/independentdrop.lst":  "独立掉落注册表",
	"etc/newcashshop.etc":      "新版点券商城表",
	"etc/cashshop.etc":         "点券商城表",
	"etc/worlddrop.etc":        "世界掉落表",
	"etc/hellparty.etc":        "深渊派对配置",
	"etc/serverparameter.etc":  "服务端全局参数",
	"etc/upgrade.etc":          "装备强化配置",
	"etc/amplify.etc":          "装备增幅配置",
	"skill/skilllist.lst":      "职业技能总索引",
}

func DescribeDir(dirPath, name string) string {
	lowPath := strings.ToLower(dirPath)
	lowName := strings.ToLower(name)
	if !strings.Contains(lowPath, "/") {
		if label, ok := topDirLabels[lowName]; ok {
			return label
		}
	}
	if label, ok := subDirLabels[lowName]; ok {
		return label
	}
	if strings.HasPrefix(lowName, "act") && len(lowName) <= 5 {
		return "章节 " + strings.ToUpper(lowName)
	}
	return ""
}

func DescribeFile(fullPath, name string) string {
	lowPath := strings.ToLower(fullPath)
	if label, ok := knownFileLabels[lowPath]; ok {
		return label
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".lst":
		return "注册索引表"
	case ".nut":
		return "NUT 脚本"
	case ".str":
		return "本地化文本表"
	case ".shp":
		return "NPC 商店表"
	case ".ani":
		return "帧动画文件"
	case ".atk":
		return "攻击判定文件"
	case ".act":
		return "动作脚本文件"
	case ".als":
		return "动画图层脚本"
	case ".lay":
		return "布局文件"
	case ".etc":
		return "配置文件"
	}
	return ""
}
