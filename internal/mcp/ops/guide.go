package ops

import (
	"embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed guides/*.md
var guideFS embed.FS

type guideCard struct {
	Key     string
	Title   string
	Aliases []string
	File    string
	Summary string
}

var guideCards = []guideCard{
	{Key: "equipment", Title: "装备数值与词条修改", Aliases: []string{"equ", "equip", "武器", "防具", "装备", "词条"}, File: "guides/equipment.md", Summary: "修改装备基础属性、文案同步、双性别与多副本检查"},
	{Key: "effects", Title: "触发特效与共享资产 (.apd/.obj/.act/.atk)", Aliases: []string{"effect", "apd", "obj", "act", "atk", "特效", "触发"}, File: "guides/effects.md", Summary: "追踪 [appendage]/[passive object] 引用链，用 pvf_fork_asset 避免连坐改坏"},
	{Key: "set", Title: "装备套装与 partset 注册", Aliases: []string{"partset", "套装"}, File: "guides/set.md", Summary: "套装本体、升级版同族文件、etc/equipmentpartset.etc 校验与文案同步"},
	{Key: "skill", Title: "技能与特性强化 (*ex.skl)", Aliases: []string{"skl", "技能", "特性强化", "ex"}, File: "guides/skill.md", Summary: "主技能与 *ex.skl 同步、男女独立职业分支、固伤/百分比禁区"},
	{Key: "quest", Title: "任务修改与组队通关 (.qst)", Aliases: []string{"qst", "任务", "组队"}, File: "guides/quest.md", Summary: "sub type 5 单行 3 列铁律、多副本拆任务、成对闭合与空段要求"},
	{Key: "shop", Title: "商店与兑换条件 (.shp / [need material])", Aliases: []string{"shp", "商店", "兑换", "价格", "price"}, File: "guides/shop.md", Summary: "区分 (r) 前缀商店、道具本体定价与同名段去重合并"},
	{Key: "giftbox", Title: "礼盒与随机池 (.stk)", Aliases: []string{"box", "package", "booster", "礼盒", "礼包", "自选"}, File: "guides/giftbox.md", Summary: "父礼包决定给几个、booster selection num 0/1 含义、向原池追加"},
	{Key: "drop", Title: "掉落表 (worlddrop / independent_drop)", Aliases: []string{"worlddrop", "independent_drop", "掉落", "爆率"}, File: "guides/drop.md", Summary: "worlddrop 全等级段去重、independent_drop 17 列结构、双端同步"},
	{Key: "new_item", Title: "新增/克隆物品与编号查重", Aliases: []string{"create", "clone", "new", "新增", "克隆", "编号"}, File: "guides/new_item.md", Summary: "克隆同类样本、equipment↔stackable 共享编号空间查重、改全名与文案"},
	{Key: "nut", Title: "Squirrel (.nut) 脚本开发与修改", Aliases: []string{"sqr", "squirrel", "脚本"}, File: "guides/nut.md", Summary: "先查 kb_nut_api 函数签名、禁止单行压缩、花括号配平与裸编号盲区"},
	{Key: "package", Title: "散装野包识别、打包与智能导入", Aliases: []string{"pkg", "loose", "import", "散装", "野包", "导入", "商店", "打包"}, File: "guides/package.md", Summary: "扫描散装目录/ZIP 读说明.txt、转为标准 .pvfpkg.zip、自动重映射 ID 与繁简适配导入"},
}

type GuideRequest struct {
	Task string `json:"task,omitempty" doc:"Task topic: equipment, effects, set, skill, quest, shop, giftbox, drop, new_item, nut, package (or Chinese keyword). Omit to list all available guides."`
}

type GuideTopic struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
}

type GuideResult struct {
	Task    string       `json:"task,omitempty"`
	Title   string       `json:"title,omitempty"`
	Content string       `json:"content,omitempty"`
	Topics  []GuideTopic `json:"topics,omitempty"`
}

func (s *Session) Guide(req GuideRequest) (*GuideResult, error) {
	q := strings.ToLower(strings.TrimSpace(req.Task))
	if q == "" {
		return &GuideResult{Topics: listGuideTopics()}, nil
	}
	for _, c := range guideCards {
		if c.Key == q {
			return loadGuideCard(c)
		}
		for _, a := range c.Aliases {
			if strings.ToLower(a) == q {
				return loadGuideCard(c)
			}
		}
	}

	for _, c := range guideCards {
		if strings.Contains(strings.ToLower(c.Title+" "+c.Summary), q) || strings.Contains(q, c.Key) {
			return loadGuideCard(c)
		}
		for _, a := range c.Aliases {
			if strings.Contains(q, strings.ToLower(a)) {
				return loadGuideCard(c)
			}
		}
	}
	return &GuideResult{
		Task:    req.Task,
		Content: fmt.Sprintf("No exact guide matched %q. Choose one of the topics below.", req.Task),
		Topics:  listGuideTopics(),
	}, nil
}

func loadGuideCard(c guideCard) (*GuideResult, error) {
	data, err := guideFS.ReadFile(c.File)
	if err != nil {
		return nil, fmt.Errorf("load guide %q: %w", c.Key, err)
	}
	return &GuideResult{
		Task:    c.Key,
		Title:   c.Title,
		Content: string(data),
	}, nil
}

func listGuideTopics() []GuideTopic {
	out := make([]GuideTopic, 0, len(guideCards))
	for _, c := range guideCards {
		out = append(out, GuideTopic{Key: c.Key, Title: c.Title, Summary: c.Summary})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
