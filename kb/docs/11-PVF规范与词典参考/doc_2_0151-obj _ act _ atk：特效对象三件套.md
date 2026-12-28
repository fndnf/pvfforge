---
kb_id: "doc_2_0151"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "obj / act / atk：特效对象三件套"
author: ""
pub_time: ""
views: 0
replies: 0
---

# obj / act / atk：特效对象三件套

游戏里所有"会动、会打人"的东西（技能特效、陷阱、召唤物、地图机关）都是
**obj（定义）+ act（行为）+ atk（伤害）+ ani（贴图）** 四件套。

本文全部基于真实 PVF 采样：`passiveobject/` 目录下 10793 个 `.obj`、11672 个 `.act`、
大量 `.atk`/`.ani`。

---

## 1. 目录约定

```
passiveobject/<大类>/<归属>/<对象名>.obj
                    ├── action/<动作名>.act        ← 行为脚本
                    ├── animation/<动画名>.ani     ← 贴图动画
                    ├── attackinfo/<攻击名>.atk    ← 伤害判定
                    └── particle/<粒子名>.ptl
```

大类子目录（实测）：`character/`（职业技能）、`monster/`、`actionobject/`（地图机关/怪物机制）、
`mapobject/`（陷阱）、`equipmentpassiveobject/`（装备触发）、`shared_passive_object/`、`zrr_skill/`、
`new_skill/`、`texiao/`、`script_sqr_nut_qq506807329/`（手写脚本配套）、`raid_anton/`、`yosin_luke/` 等。

**同一个 obj 目录下 act / ani / atk 通常同级**，act 里用相对路径 `../Animation/xxx.ani` 引用 ani。

---

## 2. obj 文件：两种真实形态

### 形态 A —— 有行为的（走 act）

`passiveobject/actionobject/spc/laowu/laowu.obj`：

```
#PVF_File

[width]
	0	0

[floating height]
	0

[layer]
	`[normal]`

[pass type]
	`[pass all]`

[piercing power]
	1000

[basic action]
	`Action/buff.act`
```

### 形态 B —— 纯特效的（直接挂 ani + atk）

`passiveobject/mapobject/trap/entanglevinebranch.obj`：

```
#PVF_File

[width]
	1	1

[floating height]
	0

[layer]
	`[normal]`

[pass type]
	`[pass all]`

[piercing power]
	1000

[basic motion]
	`Animation/EntangleVineGrabBranch.ani`

[etc motion]
	`Animation/EntangleVineReleaseBranch.ani`
[/etc motion]

[attack info]
	`AttackInfo/EntangleVineBranch.atk`

[int data]
	4
[/int data]
```

`passiveobject/character/swordman/waveeye.obj` 也是形态 B，但 `[basic motion]` 为空、
只填 `[etc motion]`：

```
[basic motion]
	``

[etc motion]
	`Animation/WaveEye/FinishHit.ani`
[/etc motion]

[attack info]
	`AttackInfo/WaveEye.atk`
```

> ⚠️ 社区教程里说 obj 的行为字段叫 `[basic action]`，也有说 `[basic motion]` 的。
> **两个都真实存在**，取决于 obj 类型：走 act 的用 `[basic action]`，纯特效的用 `[basic motion]`。
> 改之前一定先读目标 obj，照它已有的字段改，不要跨类型套。

---

## 3. obj 字段表

| 字段 | 含义 |
| --- | --- |
| `[name]` | 名称（可空） |
| `[width]` | 碰撞宽（成对高低值，如 `1	1`） |
| `[floating height]` | 浮空高度 |
| `[layer]` | 图层。实测只有 `[bottom]` 与 `[normal]` 两种写法 |
| `[pass type]` | `[pass all]` 可穿过 / `[impassable]` 阻挡 |
| `[piercing power]` | 穿透力（1000 = 几乎无限穿透） |
| `[basic action]` | 绑定的 act 路径（形态 A） |
| `[basic motion]` | 主 ani 路径（形态 B） |
| `[etc motion]` … `[/etc motion]` | 附加 ani，可多行 |
| `[attack info]` | atk 路径 |
| `[object destroy condition]` | 销毁条件 |
| `[int data]` … `[/int data]` | 自定义整数参数（nut 里读） |
| `[speed]` / `[gravity]` 等 | 移动参数（按 obj 类型出现） |

---

## 4. act 文件：行为脚本

### 实测完整样本

`passiveobject/actionobject/spc/laowu/action/buff.act`：

```
#PVF_File

[MOTION]
	[BASE ANI]
		`../Animation/buff_normal_front.ani`
	[SUB ANI]
		`../Animation/buff_front.ani`	0	0
	[/SUB ANI]
	[SUB ANI WITH XYZ]
		`../Animation/buff_back.ani`	0	-5	0	-10	0
		`../Animation/buff_normal_back.ani`	0	-5	0	-10	0
	[/SUB ANI WITH XYZ]
[/MOTION]

[TRIGGER]
	[CHECK TIME]
		500
	[WHICH]
	[AI CHARACTER]
	[CHECKUP]
		[IS INDEX]
			21401
		[/IS INDEX]
	[/CHECKUP]
	[CHECKED NO]
	[<=]
		0
	[DO BEHAVIOR]
	[ME]
		0
[/TRIGGER]

[BEHAVIOR]
	[DESTROY]
[/BEHAVIOR]
```

最小形态（`character/common/action/booster_particle.act`）只有 `[MOTION]`：

```
[MOTION]
	[BASE ANI]
		`../Animation/booster_particle_0.ani`
	[SUB ANI]
		`../Animation/booster_particle_1.ani`	0	1
		... 每行：路径  起始帧  索引
	[/SUB ANI]
[/MOTION]
```

### 结构

| 段 | 作用 |
| --- | --- |
| `[MOTION]` | 动画编排。`[BASE ANI]` 主体；`[SUB ANI]` 附加（路径 + 起始帧 + 索引）；`[SUB ANI WITH XYZ]` 附加并给偏移（路径 + 帧 + x + y + z + ?） |
| `[TRIGGER]` | 触发条件。**满足 → 执行 `[DO BEHAVIOR]` 指向的行为** |
| `[BEHAVIOR]` | 行为序列，顺序执行 |

### `[TRIGGER]` 内部语法

| 关键字 | 含义 |
| --- | --- |
| `[CHECK TIME]` | 检查时间点（毫秒） |
| `[WHICH]` | 检查对象类型：`[AI CHARACTER]` / `[MONSTER]` / `[ME]` / `[PARTY]` |
| `[CHECKUP]` … `[/CHECKUP]` | 检查内容，常含 `[IS INDEX]` 对象编号 |
| `[IS INDEX]` n `[/IS INDEX]` | 指定对象编号（怪物编号 / APC 编号） |
| `[SET PARTY SYMBOL]` / `[CHECK PARTY SYMBOL]` | 队伍标记变量（存/查） |
| `[CHECKED NO]` | 上面计数的结果 |
| `[<=]` `[>=]` `[==]` | 比较运算符，下一行是阈值 |
| `[DO BEHAVIOR]` + `[ME]` n | 满足条件就执行第 n 号 `[BEHAVIOR]` |

### `[BEHAVIOR]` 常用指令

| 指令 | 作用 |
| --- | --- |
| `[DESTROY]` | 销毁自身 |
| `[SET DAMAGE BOX] [ON/OFF]` | 开/关伤害判定盒（**做"无敌阶段"必用**） |
| `[CENTER MSG]` | 屏幕中央提示文字 |
| `[SET PARTY SYMBOL]` | 设置队伍标记 |
| `[CREATE OBJECT]` | 生成子对象 |
| `[MOVE]` / `[SET POS]` | 移动 / 定位 |
| `[CHANGE MOTION]` | 切换动画段 |

> act 的语法细节（如 `[LIMIT]` `[FRAME]`）在不同 PVF 版本有差异，**以读到的真实 act 为准**。
> 想学完整机制去看 `知识库/nut脚本/14-ACT脚本说明.md`，里面有两个完整实例
> （封印石机制、守护宝箱机制），照着改最稳。

---

## 5. atk 文件：伤害判定

实测 `passiveobject/character/swordman/attackinfo/waveeye.atk`：

```
#PVF_File

[attack type]

[magic]

[attack enemy]
	1

[elemental property]

[no element]

[damage reaction]

[down]

[push aside]
	200

[lift up]
	300

[hit info]

[blow]

[no blood]
	40	1.0
```

注意：**很多字段是"标志位"，后面不跟数值**（`[attack type]` 空 + 换行后的 `[magic]` 才是它的值）。
这是 PVF 里典型的"枚举段"写法。

### 常用字段

| 字段 | 含义 |
| --- | --- |
| `[attack type]` | 后跟 `[physical]` / `[magical]` / `[absolute]` |
| `[attack enemy]` | 是否攻击敌人（1/0） |
| `[elemental property]` | 后跟 `[fire]` `[water]` `[dark]` `[light]` `[no element]` |
| `[damage reaction]` | 受击反应，后跟 `[down]` `[blow]` `[knockback]` 等 |
| `[push aside]` | 击退距离 |
| `[lift up]` | 挑空高度 |
| `[damage bonus]` | 伤害倍率 |
| `[weapon damage apply]` | 是否吃武器攻击力 |
| `[hit wav]` | 命中音效 |
| `[no blood]` | 数值 概率（如 `40	1.0`） |
| `[hit info]` | 命中信息段 |

---

## 6. 怎么调用 obj

### 装备里触发

装备（`.equ`）里写：

```
[passive object]
	35881
```

数字是 obj 的物品代码。

### 技能 / nut 里创建

```squirrel
obj.sq_StartWrite();
obj.sq_WriteDword(参数1);
obj.sq_WriteDword(参数2);
sq_SendCreatePassiveObjectPacketPos(obj, 24372, 0, x, y, z);
```

`24372` = obj 代码。`sq_WriteDword` 写的值在 obj 的 nut 里读（对应 obj 的 `[int data]`）。

销毁：`sq_SendDestroyPacketPassiveObject(obj)`。

### 查找已有 obj

```squirrel
local cnt  = obj.getMyPassiveObjectCount(24233);
local ball = obj.getMyPassiveObject(24233, i);
sq_GetPassiveObjectByState(obj, 24250, state);
```

### ⚠️ 改 obj / act / atk 之前必须查引用

obj 是**共享资源**：同一个 `.obj` 常被装备 `[passive object]` 编号、怪物、技能 nut 三方同时引用。
改它的属性（伤害、持续时间、特效、`[pass type]`）等于改所有引用者，而且**保存不报错**。

流程：

1. `pvf_find_references("passiveobject/xxx/yyy.obj")` —— 会按 lst 编号、路径、文件名、nut 裸编号一起找；
2. 引用数 0~1（且不是 `shared_passive_object/`、`character/<职业>/` 这类通用件）→ 可就地改；
3. 引用数 ≥2 或通用件 → 复制新 `.obj`（同目录新文件名）→ 在 `passiveobject/passiveobject.lst`
   登记新编号 → 只把目标装备的 `[passive object]` 改成新号；
4. act / atk / ani **不登记 lst**，改引用它的 obj 里的路径即可（`[basic motion]`、`[attack info]`）；
5. 反向排查：用户说"别的装备特效也变了" → 说明改到了共享 obj，回滚后按第 3 步新建。

判定表与完整流程见 `references/shared-assets.md`。

---

## 7. 常见改法对照

| 想要的效果 | 改哪里 |
| --- | --- |
| 换特效外观 | obj 的 `[basic motion]` / act 的 `[BASE ANI]` 路径 |
| 特效不消失 | act 的 `[BEHAVIOR]` 里去掉 `[DESTROY]`，或改 `[CHECK TIME]` |
| 加伤害 | 换/改 obj 的 `[attack info]` 指向的 atk |
| 改伤害倍率 | atk 的 `[damage bonus]` |
| 改击退/浮空 | atk 的 `[push aside]` / `[lift up]` |
| 改属性 | atk 的 `[elemental property]` |
| 做无敌阶段 | act 里 `[SET DAMAGE BOX] [OFF]` + 到时 `[ON]` |
| 加屏幕提示 | act 的 `[BEHAVIOR]` 里加 `[CENTER MSG]` |
| 让陷阱可穿过 | obj 的 `[pass type]` |
| 改特效图层 | obj 的 `[layer]` |
| 改 obj 持续时间 | act 的 `[CHECK TIME]` 或动画帧数 |
| 换 obj 调用 | 改 equ 的 `[passive object]` 代码 / nut 里 `sq_SendCreatePassiveObjectPacketPos` 的代码 |

---

## 8. 排错

| 现象 | 原因 |
| --- | --- |
| 特效出现但不伤人 | obj 没配 `[attack info]`，或 atk 里 `[attack enemy]` 为 0 |
| 特效秒消失 | act 的 `[TRIGGER]` `[CHECK TIME]` 设太短，或 `[BEHAVIOR]` 里有 `[DESTROY]` |
| 改了 ani 路径没变 | 改的是 obj 但 act 里也写死了 ani（两处都要改） |
| 攻击判定范围不对 | 在 atk 或 skill 的 attack info，**不在 obj** |
| 报错起不来 | ani/atk 路径写错（PVF 内路径区分大小写，相对路径 `../Animation/` 别漏） |
| obj 在地面穿模 | `[floating height]` / `[layer]` |

---

## 9. ⚠️ 知识库污染警告

本地 `知识库/nut脚本/资源nut函数声明/` 下有一批 `fe.*` 开头的 nut
（`fe.nut`、`fe.input.mouse.nut`、`fe.class.Display.nut`、`fe.class.ListBox.nut` 等）。

**这些不是 DNF 的 API**，是开源前端框架 **Attract-Mode** 的脚本，被误打包进资料包。
写 DNF nut 时**绝对不要**参考 `fe.*`、`language.library.*`、`language.basic.nut` 这些文件。

真正可用的声明文件是 `language.dof.*` 系列（`language.dof.character.nut`、
`language.dof.AttackInfo.nut`、`language.dof.appendage.nut`、`language.dof.globalFunction.nut` 等）。
