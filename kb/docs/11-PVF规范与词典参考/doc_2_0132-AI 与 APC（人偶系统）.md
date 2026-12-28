---
kb_id: "doc_2_0132"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "AI 与 APC（人偶系统）"
author: ""
pub_time: ""
views: 0
replies: 0
---

# AI 与 APC（人偶系统）

两套 AI 系统：

| 系统 | 目录 | 文件 | 数量 |
| --- | --- | --- | --- |
| **怪物 AI** | `monster/<大类>/<怪物>/ai/` | `.ai` | 6924 |
| **APC 人偶** | `aicharacter/<职业>/<人偶>/` | `.aic` 602、`.key` 6449、`.ai` 2529、`.ani` 209、`.act` 173、`.ptl` 175 | 10160 |

APC = AI Character，即"用玩家职业模板、由 AI 操控的人形敌人/友军"（GSD、阿甘左、各种大佬 NPC）。

---

## 1. 目录结构

```
aicharacter/<职业>/<人偶名>/
	<人偶名>.aic          ← 角色卡（等级/属性/技能/装备/AI 引用）
	key/*.key             ← 按键序列（6449 个）
	ai/*.ai               ← AI 决策树（2529 个）
	animation/*.ani       ← 动画

monster/<大类>/<怪物名>/
	<怪物名>.mob          ← 怪物定义
	ai/event.ai           ← 事件响应
	ai/action.ai          ← 行动选择（用什么技能）
	ai/movemethod.ai      ← 移动方式
	ai/destinationselect.ai  ← 目标点选择
	animation/*.ani
	attackinfo/*.atk
```

`.aic` 里通过 `[ai pattern]` 引用 4 个 `.ai`；通过 `[key stream]` 引用 `.key`。

---

## 2. `.aic` —— APC 角色卡（实测完整样本）

`aicharacter/doc/aic_sample_aic.aic`：

```
#PVF_File

[appearance point]
	0

[pvp win point]
	2	3

[minimum info]
	`痛苦的魔皇`	8	0	0	1	80	0	0	1	0	0	0
	`no creature`	0	0	0

[additional character status]
	0	0	0	0	0	0	0	0	0	0	0	0	0	0	0	0	10	10	10	10	30	50	30	150	30	30	60	30	30	30	30	150	30	0	30	30	30
[/additional character status]

[character status rate]
	8	15	1	1	1	1	2	1	1	1	1	1	2	1.2	1.2	1	1	...（41 个）
[/character status rate]

[character status rate special]
	25	30	1	1	3	1	1	1	3	1	1	1	1	1	1	1	2	1	1	1	1	1	1	1	1500	1500	...（41 个）
[/character status rate special]

[attack damage rate]
	0.8
[attack damage rate special]
	1.2

[doll special dungeon]
	1500
[/doll special dungeon]

[add equipment status from level]
	1

[custom skill level]
[/custom skill level]

[quick skill]
	20	1
	26	30
	...
[/quick skill]

[skill]
	33	1
	38	1
	25	30
	...（技能ID	等级）
[/skill]

[quick item]
[/quick item]

[equipment]
	21122400	2	0
	34002	4	0
	...（物品代码	强化	增幅）
[/equipment]

[think term]
	200
[destination change term]
	300
[keep distance with target]
	50
[warlike]
	100
[vision]
	3000

[death tower item]
[/death tower item]

[targeting bonus]
	100	50	0	0	0	...（21 个权重）
	`[stand]`
	`[dash]`	0	0
	`[slow]`
	`[confuse]`	0

[ai pattern]
	`Event.ai`
	`DestinationSelect.ai`
	`Action.ai`
	`MoveMethod.ai`
[/ai pattern]

[key stream]
	`element_exercise`
	`element_exercise.key`
	`mana_runaway`
	`mana_runaway.key`
	...（名字 + 文件，成对）
[/key stream]

[key cooltime]
	`element_exercise`	60000
	`mana_runaway`	20000
	`crystal`	7000
	...（名字	冷却ms）
[/key cooltime]

[speech on situation]
[/speech on situation]
```

### 字段表

| 字段 | 含义 |
| --- | --- |
| `[appearance point]` | 出现点数 |
| `[pvp win point]` | PVP 胜利点数（两个值） |
| `[minimum info]` | 2 行：`名称 + 等级等参数串`；`宠物名 + 0 0 0` |
| `[additional character status]` | 附加属性，**36 个整数** |
| `[character status rate]` | 属性倍率，**41 个值**（含小数） |
| `[character status rate special]` | 特殊模式下的属性倍率（同样 41 个，多用 1500） |
| `[attack damage rate]` / `[... special]` | 攻击伤害倍率（普通 / 特殊模式） |
| `[doll special dungeon]` | 人偶特殊副本参数 |
| `[add equipment status from level]` | 是否按等级补装备属性 |
| `[custom skill level]` | 自定义技能等级覆盖 |
| `[quick skill]` | 快捷栏技能：`技能ID	等级` |
| `[skill]` | 全部技能：`技能ID	等级` |
| `[quick item]` | 快捷道具 |
| `[equipment]` | 装备：`物品代码	强化	增幅`（含武器、防具、首饰、时装） |
| `[think term]` | 思考间隔 ms |
| `[destination change term]` | 换目标点间隔 ms |
| `[keep distance with target]` | 与目标保持距离 |
| `[warlike]` | 攻击性/好战度（0~100） |
| `[vision]` | 视野范围 |
| `[targeting bonus]` | 目标选择权重（21 个数）+ 状态策略（`[stand]` `[dash]` `[slow]` `[confuse]`） |
| `[ai pattern]` | **引用的 4 个 .ai 文件名** |
| `[key stream]` | 按键流：名字 + `.key` 文件，成对出现 |
| `[key cooltime]` | 每个按键流的冷却（ms） |
| `[death tower item]` | 死亡塔道具 |
| `[speech on situation]` | 情景台词 |

---

## 3. `.ai` —— AI 决策树

`monster/newmonsters/powerstation/rockslotor/ai/action.ai`（实测）：

```
#PVF_File

[ai pattern]
	[think]
		[void]
			`is target in attack area()`	120.0	0.0	27.0	27.0
		[true]
			[think]
				[void]
					`is the skill in cooltime()`	0
				[true]
				[think]
					[void]
						`is the skill in cooltime()`	2
					[true]
					[return]
						-1
					[false]
					[return]
						2
				[/think]
		[false]
		[return]
			0
		[/think]
	[false]
	[think]
		[void]
			`is target in attack area()`	300.0	0.0	30.0	30.0
		[true]
			[think]
				[void]
					`is the skill in cooltime()`	1
				[true]
				[return]
					-1
				[false]
				[return]
					1
			[/think]
	[false]
	[return]
		-1
	[/think]
	[/think]
[/ai pattern]
```

### 语法

| 关键字 | 含义 |
| --- | --- |
| `[ai pattern]` … `[/ai pattern]` | 根段 |
| `[think]` … `[/think]` | 一个判断节点，**可嵌套** |
| `[void]` | 后面跟**条件函数**与参数（反引号包裹函数名，含空括号） |
| `[true]` / `[false]` | 条件成立 / 不成立的分支。靠缩进与下一个 `[false]` 分隔，**没有 `[/true]`** |
| `[return]` | 返回值。**技能索引**（0/1/2…）或 **-1 = 不做** |

### 实测到的条件函数

| 函数 | 参数 |
| --- | --- |
| `is target in attack area()` | 4 个数（距离/角度/宽/高之类，如 `120.0 0.0 27.0 27.0`） |
| `is the skill in cooltime()` | 技能索引 |

> 条件函数全集本轮未穷举。要加新判断时，**先从同类怪物的 .ai 里抄一个已存在的函数**，别臆造函数名。

### 四种 .ai 的分工

| 文件 | 职责 |
| --- | --- |
| `event.ai` | 事件响应（被打、队友死亡等） |
| `destinationselect.ai` | 选移动目标点 |
| `action.ai` | 选技能（返回技能索引） |
| `movemethod.ai` | 移动方式（走/跑/跳/瞬移） |

---

## 4. `.key` —— 按键序列

`aicharacter/atmagician/pain_of_warrock/key/element_exercise.key`（实测）：

```
#PVF_File

[input]

[state check]
	`target current direction`	50
	`time`	100

[input]

[state check]
	`skill:5`	50
	`time`	500

[input]
	`down`	150
	`time`	100
```

### 语法

- `[input]` — 一段输入指令，后面跟按键 + 持续 ms。**空 `[input]` = 该段无输入**
- `[state check]` — 状态检查，跟若干 `检查项	值`
- 两者**成对交替**出现，构成"输入 → 等待/检查 → 输入 → …"的序列

### 实测到的指令与检查

| 类别 | 值 |
| --- | --- |
| 输入 | `down`（下方向键）、`skill:5`（第 5 号技能键） |
| 检查 | `target current direction`（目标当前方向）、`time`（时间/持续） |

`.key` 由 `.aic` 的 `[key stream]` 引用，`[key cooltime]` 控制各序列的冷却。

---

## 5. 常见改法对照

| 想要的效果 | 改哪里 |
| --- | --- |
| APC 变强/变弱 | `.aic` 的 `[character status rate]` / `[attack damage rate]` / `[additional character status]` |
| APC 换技能组 | `.aic` 的 `[skill]`（技能ID + 等级） |
| APC 换装备/外观 | `.aic` 的 `[equipment]`（物品代码 + 强化 + 增幅） |
| APC 更/不那么激进 | `[warlike]`（好战度）、`[vision]`（视野）、`[think term]`（反应速度） |
| APC 保持距离/贴身 | `[keep distance with target]` |
| 改 APC 用什么 AI | `.aic` 的 `[ai pattern]` 换 .ai 文件名 |
| 加一套连招 | 写新 `.key` + `[key stream]` 注册 + `[key cooltime]` 给冷却 |
| 怪物只用某几个技能 | `action.ai` 的 `[return]` 值 |
| 怪物攻击距离 | `action.ai` 里 `is target in attack area()` 的参数 |
| 怪物技能 CD 感 | `is the skill in cooltime()` 判断 |
| 怪物移动方式 | `movemethod.ai` |
| 怪物选目标逻辑 | `destinationselect.ai` |

---

## 6. nut 里与 APC/怪物交互

```squirrel
// 判断是不是 APC
local activeObj = sq_GetCNRDObjectToActiveObject(object);
if(sq_IsAiCharacter(activeObj)) { ... }        // APC 人偶
if(sq_IsBoss(activeObj)) { ... }               // BOSS
if(sq_IsNamed(activeObj)) { ... }              // 精英
if(sq_IsHellMonster(activeObj)) { ... }        // 深渊怪

// 转成 APC 对象
local aiChr = sq_GetCNRDObjectToAICharacter(obj);
local monster = sq_GetCNRDObjectToMonster(obj);

// 遍历全场找 APC
local om = obj.getObjectManager();
for(local i = 0; i < om.getCollisionObjectNumber(); i++)
{
	local o = om.getCollisionObject(i);
	if(o && o.isObjectType(OBJECTTYPE_ACTIVE) && obj.isEnemy(o))
	{
		local act = sq_GetCNRDObjectToActiveObject(o);
		if(sq_IsAiCharacter(act)) { /* 是 APC */ }
	}
}
```

---

## 7. 排错

| 现象 | 原因 |
| --- | --- |
| APC 站着不动 | `[ai pattern]` 里的 .ai 文件名与实际不符（注意大小写）；`action.ai` 全返回 -1 |
| APC 不放技能 | `[skill]` 里没该技能或等级为 0；`[key cooltime]` 太长 |
| APC 属性不对 | 改了 `[character status rate]` 但被 `[... special]` 覆盖（特殊模式下用 special 那套） |
| 怪物 AI 改了没生效 | 改的是 `monster/**/ai/` 但 `.mob` 里引用了别的路径；或服务端另有 AI 配置 |
| 加了条件函数报错 | 函数名臆造。只抄同类 .ai 里出现过的 |
| 决策树解析失败 | `[think]` 与 `[/think]` 数量不匹配；`[true]`/`[false]` 顺序错 |
| 按键流不执行 | `[key stream]` 名字与 `[key cooltime]` 对不上；或 .key 路径写错 |

**写入注意**：`.aic` 有 15+ 段、多处长数字行；`.ai` 是嵌套结构缩进敏感。
**一律用原文替换法**，改完 `get_file_content` 读回核对。
