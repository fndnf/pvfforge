---
kb_id: "doc_2_0158"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "共享资源（apd / obj / act / atk / ani）：改之前先查引用"
author: ""
pub_time: ""
views: 0
replies: 0
---

# 共享资源（apd / obj / act / atk / ani）：改之前先查引用

`.apd`、`.obj`、`.act`、`.atk`、`.ani` **不是某一件装备的私有文件**，它们是 PVF 里的公共资源。
同一个 `appendage/stat/physical_attack.apd`（索引 30）被成百上千件装备引用；
同一个 `passiveobject/.../xxx.obj` 同时被装备、怪物、技能 nut 引用。

所以：**"用户让我改这件装备的特效/属性" ≠ "改那个 apd"**。
直接改 apd，改的是**所有引用者**的效果，而 PVF 导入、保存、客户端加载**全都不会报错** ——
要等玩家换另一件装备时才发现别的地方也变了。这类事故查起来比改错数值难得多。

---

## 1. 引用关系长什么样

| 引用方式 | 例子 | 编号来自 |
| --- | --- | --- |
| 编号（最主流） | `.equ` 的 `[then]` 里 `[appendage]` → `12446` | `appendage/appendage.lst` |
| 编号 | `.equ` 的 `[then]` 里 `[passive object]` → `1373` | `passiveobject/passiveobject.lst` |
| 编号 | `.cre` / 宠物装备里 `[creature species]` → `10499` | `creature/creature.lst` |
| 直接路径 | `.obj` 里 `[basic motion]` → `passiveobject/xxx/action/a.act` | 无（写死相对/绝对路径） |
| 相对路径 | `.act` 里 `[BASE ANI]` → `../Animation/a.ani` | 无 |
| 脚本裸编号 | nut 里 `sq_SendCreatePassiveObjectPacketPos(obj, 24372, ...)` | `passiveobject.lst` |

**关键点：编号是"在哪张 lst 里登记"决定的，不是文件名。** 同一个文件可能被两张 lst 登记成两个号
（本服实测 `cubepiece_clear.stk` 同时是 `3037` 和 `2022060108`）。改之前要把**所有登记号**都查到。

---

## 2. 查引用：`pvf_find_references`

工具链有专用工具（2026-11-21 起）：

```json
{"path": "appendage/stat/physical_attack.apd"}
{"path": "passiveobject/character/swordman/xxx.obj", "prefix": "equipment/"}
```

它做三件事：

1. 从对应 lst **反查编号**（appendage / passiveobject / equipment / stackable / creature 自动推断，也可用 `registry` 指定）；
2. 全文扫描，认三种命中：完整逻辑路径、文件名（如 `12446.apd`）、引用型段里的编号（`[appendage]` / `[passive object]` / `[creature species]` / `[attack info]` / `[object]`）；nut 里的裸编号标成 `id-in-script`；
3. 返回 `referenceCount` + 每条 `{path, line, kind, snippet}` + 一句 `verdict`。

`.lst` 里的登记行单独标 `kind=registry` —— 那是"它在表里"，**不算别人在用它**。

没有工具时的等价做法：
- `pvf_search(mode="content", query="12446.apd")`（搜文件名最稳）；
- `pvf_resolve_lst_id` 反查编号后再搜编号；
- 看 lst 里有没有**多条条目指向同一个路径**（一个文件多编号 = 多套引用）。

⚠️ 扫描有上限（2 万文件 / 512MB）。返回 `truncated: true` 时**不能**说"没有别人引用"，
要用 `prefix` 缩小范围再查（先 `equipment/`，再 `stackable/`、`creature/`、`passiveobject/`、`sqr/`）。

---

## 3. 判定：能不能就地改

| 引用数 | 结论 | 动作 |
| --- | --- | --- |
| 0 | 只有它自己用 | 可以就地改；回答里写"查过，0 处引用" |
| 1 | 只被目标装备用 | 可以就地改；写清"只影响 `xxx.equ`" |
| ≥2 | 共享 | **必须复制新建**，原文件一个字节都不动 |
| 任意，但文件是系统/职业通用件 | 共享 | 一律新建，哪怕当前只搜到 1 处（别的版本/后续内容还会引用） |

"系统/职业通用件"的经验特征：路径在 `appendage/stat/`、`appendage/skill_level*/`、
`appendage/green*/`、`appendage/equipmentattackinfo/`、`passiveobject/shared_passive_object/`、
`passiveobject/character/<职业>/` 下，且文件名是 `physical_attack` / `skill_levelup_1_70` / `green` 这类通用名。

---

## 4. 复制新建的完整流程

以"只给这一件装备改物理攻击 apd"为例：

1. **读原文**：`pvf_read_file("appendage/stat/physical_attack.apd")`，把全文拿到手。
2. **定新路径**：放同目录、文件名带区分后缀，例如
   `appendage/stat/physical_attack_myequ.apd`。不要放到别的目录（相对引用会断）。
3. **一条提议新建文件**：`pvf_propose_edit`，不给 `find`，`replace` 给完整新内容（首行 `#PVF_File`），
   `reason` 写"给 `<装备路径>` 专用，避免影响原 apd 的 N 个引用者"。
4. **登记 lst**：`pvf_propose_edits` 里加一条改 `appendage/appendage.lst` 的提议，
   在文件末尾插一行 `<新编号><TAB>\`stat/physical_attack_myequ.apd\``。
   新编号取**当前最大号 +1**（先 `pvf_list_lst` 看已有号，别撞号）。
5. **改引用**：把目标装备的 `[appendage]` 从 `30` 改成新编号。**只改这一件**。
6. **核对**：再跑一次 `pvf_find_references("appendage/stat/physical_attack_myequ.apd")`，
   应只看到目标装备 + lst 登记两条。
7. **汇报**：「原 `physical_attack.apd`（编号 30）被 128 处引用，已新建 `physical_attack_myequ.apd`
   （编号 90012），只把 `xxx.equ` 指向 90012，其余 127 处不受影响」。

新建 obj 同理，只是 lst 换成 `passiveobject/passiveobject.lst`，引用换成 `[passive object]`；
新建 act/atk/ani **不需要 lst**，改引用它的 obj 里的路径即可。

---

## 5. 反向排查：怎么知道刚才改的是共享文件

用户反馈"我只想改 A，结果 B 也变了"：

1. 看改动落在哪个文件：如果改的是 `appendage/*.apd`、`passiveobject/*.obj`，几乎一定是共享件；
2. `pvf_find_references` 查该文件，看除了 A 还有谁在用；
3. 回滚：把该文件恢复成改动前的内容（历史版本 / 备份 / 原文）；
4. 按第 4 节新建一份，只给 A 用。

**不要**用"把改动再改小一点"来绕过 —— 只要还改在原文件上，所有引用者都跟着变。

---

## 6. 装备词条不一定写在装备本体（判定链）

装备 / 时装 / 道具 / 宠物的显示词条和实际效果，可能来自三层：

| 层 | 位置 | 特征 |
| --- | --- | --- |
| 1 本体 | `.equ` 的 `[stat]` / `[attack info]` / `[basic explain]` | 编辑器里直接看得到数值 |
| 2 附加对象 | `[appendage]` → `appendage/*.apd` | 本体只有一行编号；apd 里 `[type]` + 数据区才是真实效果 |
| 3 被动对象 / 脚本 | `[passive object]` → `passiveobject/*.obj`（+ act/atk/ani），或 nut | 本体只有编号；特效和伤害都在 obj/act/atk 里 |

用户说"这个属性在装备里找不到""改了装备没反应"时，按这个顺序走：

1. `pvf_read_file` 读装备全文，`grep` 三样：`[appendage]`、`[passive object]`、`[creature species]`；
2. 有编号 → `pvf_resolve_lst_id` 拿到真实路径 → `pvf_read_file` 读 apd/obj；
3. 在 apd 里看 `[type]`（`change status` / `skill level` / `skill data up` / `change weapon color`）和数据区，
   数值在那里，不在装备里；
4. **决定改哪一层**：只改这一件 → 复制 apd 新建（第 4 节）；要让所有用这个 apd 的都变 → 才就地改；
5. 宠物还有第四层：`[creature species]` 指向 `.cre`，宠物技能在 `.cre` 的
   `[all skill item container]` 段里（见 `equipment.md` 宠物节）。

⚠️ 常见错误：本体里没有该属性，就在本体硬塞一个等价词条。原 apd/obj 的效果还在，
结果是**两份效果叠加**（实测表现为"伤害变成两倍""移动速度加了两次"），比不改更难查。

---

## 7. 本服实测样本

| 资源 | 引用情况 | 结论 |
| --- | --- | --- |
| `appendage/new/12446.apd` | 装备 `[appendage]` 12446 + `appendage.lst` 登记 | 改前必须查引用数 |
| `creature/chn_2021_newyear/knight_normal/creature.cre` | 编号 10499，被宠物装备 `[creature species]` 引用 | 同上 |
| `passiveobject/.../*.obj` | 装备 `[passive object]` 编号 + 技能 nut 裸编号 | 一个 obj 常同时被装备和技能用，最容易踩 |

具体的引用数每次都要现查 —— 这份表只说明"哪些类型天然是共享的"，不能当结论用。
