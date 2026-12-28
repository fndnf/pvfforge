---
kb_id: "doc_2_0134"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: ".apd 声明式附加对象（AP）"
author: ""
pub_time: ""
views: 0
replies: 0
---

# .apd 声明式附加对象（AP）

**装备效果的主力实现方式，绝大多数情况不需要写一行 nut。**

`.apd` 是声明式的附加对象定义：`appendage/` 目录下 832 个，索引在 `appendage/appendage.lst`。
装备（`.equ`）的 `[if]/[then]` 触发块里用 `[appendage] 索引号` 引用它，就能获得
「加技能等级 / 加属性 / 改武器颜色 / 改攻击类型 / 强化技能数据」等效果。

> 与之并列的另一套是 **nut 版 AP**（`sqr/**/ap_xxx.nut` + `CNSquirrelAppendage.sq_AppendAppendage`），
> 见 `nut-skill.md`。**能用 .apd 就别写 nut**——声明式的改起来快、不易出错、不用管函数冲突。

---

## 1. 文件在哪、怎么编号

| 项 | 值 |
| --- | --- |
| 定义文件 | `appendage/**/*.apd`（832 个） |
| 索引文件 | `appendage/appendage.lst` |
| 装备引用 | `.equ` 的 `[then]` 块里写 `[appendage]` + **索引号** |
| **卡片引用** | `.stk` 怪物卡片的 `[enchant]` → `[then]` 里同样写 `[appendage]` + 索引号。**实测可行**，见 `enchant-card.md` |

`appendage.lst` 格式：`索引\t\`路径\``，索引不连续（有跳号）。改 apd 内容不用动 lst；**新增 apd 必须加 lst 条目**。

### 常用索引速查（实测自 appendage.lst）

| 索引 | 路径 | 效果 |
| --- | --- | --- |
| 1 | `changeAttackInfo/basic_attack_type_to_magical.apd` | 基础攻击转魔法 |
| 3 | `changestatus/change_status_survivor.apd` | 四维+三速大幅提升 |
| 5 / 6 | `equipmentattackinfo/equipment_physical_dungeon/pvp.apd` | 物理系（副本/PVP） |
| 7 / 8 | `equipmentattackinfo/equipment_magical_dungeon/pvp.apd` | 魔法系（副本/PVP） |
| 19~22 | `green/green.apd`、`greenwater`、`greendark`、`greenlight` | 四属性强化（火/水/暗/光） |
| 30 | `stat/physical_attack.apd` | 物理攻击力 |
| 31 | `stat/physical_magical.apd` | 物攻+魔攻 |
| 41 / 42 | `critical_hit/*.apd` | 暴击 |
| 105 / 106 | `changeweaponcolor/battleaxe_gold/silver.apd` | 武器染色（金/银） |
| 134~137 | `equipmentAttackInfo/weapon_element_property_dark/fire/light/water.apd` | 武器属性化 |
| 165 | `equipment/80Lv_Unique_katana_color.apd` | 太刀染色 |
| 1001~1004 | `skill_level/skill_levelup_1_30/50/70/85.apd` | 全技能 +1（按等级段） |
| 15000~15001 | `skill_level_new/skill_level_1_85_1/2.apd` | 85 技能 +1 |
| 712~717 | `skilldataup/25_fighter/gunner/mage/priest/swordman/thief.apd` | 各职业技能数据 +25% |
| 3981~4031 | `skilldataup/20_*1.apd` | 各职业技能数据 +20% |
| 109~113 | `avatar/event_arabia_*.apd` | 时装类（物攻/魔攻/三速/暴击/装备攻击） |
| 11008~11053 | `huizhang/*.apd` | 徽章（44 种） |
| 99208~99923 | `gongjili/`、`jiezhi/` 系列 | 攻击力徽章/戒指 |

查全表：`get_file_content("appendage/appendage.lst")`。

---

## 2. 文件结构

```
#PVF_File

[type]
	`change status`

[duration]
	50

[effect animation]
	``

[buff]
	1

[icon image]
	``	0

[max overlap]
	5

[string data]
	`physical attack`
[/string data]

[int data]
	0
[/int data]

[float data]
	5.0
[/float data]
```

| 字段 | 含义 |
| --- | --- |
| `[type]` | **决定后面三个数据区怎么解释**。已实测：`change status` / `skill level` / `skill data up` / `change weapon color` |
| `[duration]` | 持续毫秒。50 这种极小值 = 常驻（靠反复刷新维持） |
| `[effect animation]` | 附加时播放的 ani（空 = 无） |
| `[buff]` | 1 = 显示为 buff 图标，0 = 不显示 |
| `[icon image]` | `img路径` + 帧号，buff 图标用 |
| `[max overlap]` | 最大叠加层数 |
| `[int data]` / `[string data]` / `[float data]` | 三个数据区，**含义由 `[type]` 决定**，可为空但段要保留 |

---

## 3. `[type]` 与数据区格式（实测四种）

### A. `change status` —— 改属性

`[string data]` 写属性名（每行一个），`[int data]` 每属性一个整数（通常为 0），`[float data]` 每属性一个浮点数（数值）。**三者行数必须一一对应。**

```
[type]            `change status`
[string data]     `physical attack` / `magical attack` / `attack speed` / `move speed` / `cast speed`
[int data]        0	0	0	0	0
[float data]      20.0	20.0	20.0	20.0	30.0
```

单属性版本（`stat/physical_attack.apd`）：
```
[string data]  `physical attack`
[int data]     0
[float data]   5.0
```

已实测可用的属性名：`physical attack`、`magical attack`、`attack speed`、`move speed`、
`cast speed`、`separate attack`、`fire element`（武器火属性化）、`physical critical hit` 等。
完整属性表见 `constants.md` 的 `CHANGE_STATUS_TYPE_*`。

### B. `skill level` —— 加技能等级

`[int data]` 每行三个**裸数字**（不带反引号）：**职业代码  技能ID  增量**

```
[type]      `skill level`
[int data]
	6	78	1
	7	121	1
	5	14	1
	...
```

`skill_levelup_1_70.apd` 有数百行，覆盖各职业 1~70 级全部技能各 +1。
**职业代码是数字**（0~10 等，对应 `swordman`/`fighter`/…），不是职业名字符串。

### C. `skill data up` —— 强化技能数据

`[string data]` 每行七个**带反引号**的字段：
**职业  技能ID  范围  字段名  列号  运算符  值**

```
[type]         `skill data up`
[string data]
	`[mage]`	`11`	`[all]`	`[level]`	`0`	`%`	`25`
	`[mage]`	`25`	`[all]`	`[level]`	`13`	`%`	`25`
	`[at mage]`	`1`	`[all]`	`[level]`	`0`	`%`	`25`
	`[creator mage]`	`131`	`[all]`	`[level]`	`0`	`%`	`25`
```

含义：某职业第 11 号技能、所有范围、`[level]`（等级数据）第 0 列，`%`（百分比）`25`。
另一种：`[mp]` 字段名、运算符 `+`：
```
`[swordman]`	`5`	`[all]`	`[mp]`	`100`	`+`	`100`
```

- 职业写 `[mage]` `[at mage]` `[swordman]` `[creator mage]` 等（**带方括号**）
- 范围常见 `[all]` `[dungeon type]`
- 运算符 `%`（百分比）或 `+`（加算）
- 字段名与列号要对照该技能 `.skl` 的 `[level info]` / `[static data]`

**⚠️ 挂在 apd 里（而非装备里）时，职业字段一律写 `` `[common]` ``**——这是卡片场景实测样本
（`appendage/rougebaozhu/rg_ceshi.apd` / `rg_ceshi2.apd`）确认的格式：

```
[type]         `skill data up`
[duration]     40000
[buff]         0
[icon image]   ``	0
[max overlap]  1
[int data]
[/int data]
[string data]
	`[common]`	`181`	`[all]`	`[static]`	`29`	`+`	`35`
[/string data]
[float data]
[/float data]
```

实测结论：
- `181` 列 29 = 技能攻击力 +% → **玩家进图实测确认生效**（曾因所在函数无调用方被怀疑，已证伪）
- `169` 列 1~17 = 附加伤害 / 新版伤害字体通道 → **实测生效**
- `181` 列 0~29 全部可写，均通过实测

总线列号全表见 `bus-169-181-cheatsheet.md`；卡片怎么挂载见 `enchant-card.md`。

### D. `change weapon color` —— 武器染色

```
[type]          `change weapon color`
[int data]      2000
[string data]   `linear dodge`
                `blue`
                `white`
```

`[int data]` 一个值（疑似染色强度/时长参数），`[string data]` 是配色方案名序列。

---

## 4. 装备怎么引用（完整实例）

DAF 教程 10256：攻击时 5% 概率使自身四属性强化 +10，持续 10 秒。

```
[if]
	[attack success]
		1
	[/attack success]
[/if]

[then]
	[target]
		`myself`	-1
	[duration]
		10000
	[probability]
		5
	[appendage]
		19
	[appendage]
		20
	[appendage]
		21
	[appendage]
		22
[/then]
```

- `[appendage]` 可以**写多个**，每个后面跟一个索引号
- `[duration]` 持续时间覆盖 apd 自己的 `[duration]`
- `[probability]` 触发概率（百分比）
- `[target]` `myself` = 自己
- `[if]` 条件块：`[attack success]` 攻击命中；还有 `[equipment upgrade]` 强化增幅、`[change status]` HP/MP 状态等（见 `equipment.md`）

---

## 5. 常见改法对照

| 想要的效果 | 怎么做 |
| --- | --- |
| 加技能等级 | 找个 `skill_level/*.apd` 抄，改 `[int data]` 的职业/技能/增量；或直接在 equ 里用 `[skill levelup]` |
| 加力量/智力/三速 | `change status` 型 apd，改 `[string data]` 属性名 + `[float data]` 数值 |
| 改数值大小 | 只改 `[float data]`（change status）或 `[int data]` 增量（skill level） |
| 改持续时间 | 改 apd 的 `[duration]`，或在 equ 的 `[then]` 里用 `[duration]` 覆盖 |
| 改触发概率 | equ 的 `[then]` 里 `[probability]` |
| 改触发条件 | equ 的 `[if]` 块 |
| 不显示 buff 图标 | apd 的 `[buff]` 改 0 |
| 允许多层叠加 | apd 的 `[max overlap]` |
| 换 buff 图标 | apd 的 `[icon image]` |
| 武器染色 | `change weapon color` 型，改 `[string data]` 配色名 |
| 武器属性化 | `change status` + `[string data]` 写 `fire element` 等 |
| 强化某技能数据 | `skill data up` 型，改职业/技能/列号/运算符/值 |

---

## 6. 改 apd 的注意事项

1. **`.apd` 通常不含多行数据区**（三大数据区除外），但 `[int data]` 可能几百行 → 仍用原文替换法，别走 serialize。
2. 三个数据区的**行数要对齐**（change status 尤其严格：string / int / float 一一对应）。
3. `skill level` 的 `[int data]` 是**裸数字**，`skill data up` 的 `[string data]` 是**带反引号的字符串**——两套写法别混。
4. **改任何 apd 之前，先查它被谁引用** —— apd 是共享资源，不是某件装备的私有文件。
   索引 1003 的 `skill_levelup_1_70`、索引 30 的 `stat/physical_attack.apd` 这类通用件被成百上千处引用，
   就地改会**同时改掉所有引用者**，而保存和加载都不报错。
   - 查引用：`pvf_find_references("appendage/xxx.apd")`，它会把 lst 编号、`[appendage] 编号` 的引用、
     文件名/路径引用一起找出来（扫描截断时不能当"没人引用"）。
   - 引用数 0~1 且不是通用件 → 可以就地改，回答里写清影响谁。
   - 引用数 ≥2 或属于 `stat/`、`skill_level*/`、`green*/`、`equipmentattackinfo/` 这类通用件 →
     **复制一份新 apd**（同目录、文件名带后缀）→ 在 `appendage.lst` **末尾追加**一行
     `<新编号><TAB>\`路径\``（`pvf_patch_lst` 只能改已有 id，新增必须用 `pvf_propose_edit` 追加，
     结尾换行别丢）→ 只把目标装备的 `[appendage]` 改成新号。原 apd 一个字节不动。
   - 完整判定表、新建流程、反向排查见 `references/shared-assets.md`。
5. 新增 apd 必须同步 `appendage/appendage.lst`，且**结尾换行要正确**（lst 是高危区）。
6. 装备本体里往往只有一个 `[appendage] 编号`，真实数值全在 apd 的数据区。用户说"改了装备没反应"时，
   先顺着编号把 apd 读出来 —— 在 `.equ` 里再补一条等价属性只会和 apd 的效果**叠加**。

---

## 7. 排错

| 现象 | 原因 |
| --- | --- |
| 装备效果不触发 | `[if]` 条件没满足；或 `[probability]` 太低；或 `[appendage]` 索引在 lst 里不存在 |
| 触发了但数值不对 | `[float data]` 与 `[string data]` 没对齐；或运算符写成 `%` 却以为是 `+` |
| 加技能等级没生效 | `[int data]` 的职业代码或技能 ID 错；注意是裸数字 |
| 影响了别的装备 | 改了公共 apd，应复制后改 lst |
| buff 图标不显示 | `[buff]` 为 0，或 `[icon image]` 路径/帧号错 |
| 游戏起不来 | `appendage.lst` 格式错或结尾换行缺失 |
