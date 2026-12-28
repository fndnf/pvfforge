---
kb_id: "doc_2_0187"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "07_任务修改"
title: "任务段成对闭合与 tab 分隔（写任务必查）"
author: ""
pub_time: ""
views: 0
replies: 0
---

# 任务段成对闭合与 tab 分隔（写任务必查）

> 来源：2026-11-12 三档「赞助累计」自定义任务事故（`n_quest/自定义任务/202611/20260001~20260003.qst`）。
> 写任务时漏写闭合标签，任务在游戏里直接不生效，而 PVF 导入 / 保存**全程不报错**。

## 一、铁规：每个 `[段名]` 都要有配对的 `[/段名]`

`.qst` 里所有带内容的段都是「开标签 + 内容 + 闭标签」三段式：

- 有内容的段：内容写在开闭标签之间；
- **没有内容的段也必须留空壳**，不能整段省略。
  最典型的是 `[reward selection int data]`（任选奖励）：只发固定奖励时它没有内容，但**必须**写成：

```
[reward selection int data]

[/reward selection int data]
```

漏掉闭标签 `[/reward selection int data]`（或整段不写）→ 后面的 `[name]`、`[event]` 等段会被吞进这个未闭合段，
任务在游戏里不显示 / 不生效，**PVF 导入和保存都不会报错**，非常容易漏。

## 二、铁规：段内多个数字之间必须是制表符（tab）

`[level]`、`[int data]`、`[reward int data]` 这一类段，同一行里的多个数字用 **tab** 分隔：

```
[level]
	1	85

[int data]
	2021459015	1
[/int data]

[reward int data]
	2019017	1
	2021458930	100
[/reward int data]
```

tab 被编辑器吃掉、或误用空格，会粘成一个数字：

| 正确 | 坏掉 | 后果 |
| --- | --- | --- |
| `1<TAB>85` | `185` | 任务等级变成 185，1~85 的角色接不到 |
| `2021459015<TAB>1` | `20214590151` | 任务条件指向不存在的物品 |
| `2019017<TAB>1` | `20190171` | 奖励发错物品 / 发不出来 |

写完**必须逐行读回**，确认 `[level]` 是「1 + tab + 85」而不是 `185`。

## 三、模板：三档累计类任务

一档 `n_quest/_custom/202611/20260001.qst`（无前置任务）：

```
#PVF_File

[grade]
	`[achievement]`

[ignore quest level 4 exp]
	1

[difficulty]
	`D`

[gold multiple]
	200

[npc index]
	2

[complete npc index]
	-1

[job]
	`[all]`

[grow type]
	-1

[level]
	1	85

[type]
	`[seeking]`

[sub type]
	-1

[int data]
	2021459015	1
[/int data]

[reward type]
	`[item]`

[reward int data]
	2019017	1
	2021458930	100
[/reward int data]

[reward selection int data]

[/reward selection int data]

[name]
	`一档赞助累计`

[depend message]
	`感谢你对本服的支持与赞助！`

[condition message]
	`感谢你对本服的支持与赞助！`

[solve message]
	`感谢你对本服的支持与赞助！`

[event]
	1
```

二档 `20260002.qst`：在一档基础上，`[level]` 之后插入前置任务段，`[name]` 改「二档赞助累计」：

```
[level]
	1	85

[pre required quest]
	22231
[/pre required quest]

[type]
	`[seeking]`
```

三档 `20260003.qst`：同二档，前置写 `22232`，`[name]` 写「三档赞助累计」。

> 只发固定奖励（`[reward int data]`）时，`[reward selection int data]` 保持空段即可，不要删。

## 四、写完自检（4 条全过再说「好了」）

1. **段配对**：每个带内容的 `[xxx]` 都能找到 `[/xxx]`；`[grade]`、`[type]`、`[name]` 这类单值段本身没有闭标签（照模板抄）。
2. **空段在位**：`[reward selection int data]` + `[/reward selection int data]` 一定存在，哪怕中间是空的。
3. **tab 检查**：`[level]` / `[int data]` / `[reward int data]` 行内是 tab，读回时数字个数对得上（`[level]` 2 个、其余每行 2 个）。
4. **编号与前缀**：文件注册进 `n_quest/quest.lst` 拿到编号（如 22231/22232/22233），`[pre required quest]` 里写的必须是**编号**，不是文件名。

## 五、本次事故的编号对应

| 编号 | 文件 | 名称 | 前置任务 |
| --- | --- | --- | --- |
| 22231 | `n_quest/_custom/202611/20260001.qst` | 一档赞助累计 | 无 |
| 22232 | `n_quest/_custom/202611/20260002.qst` | 二档赞助累计 | 22231 |
| 22233 | `n_quest/_custom/202611/20260003.qst` | 三档赞助累计 | 22232 |

## 六、为什么容易漏

- 任务文件不像 `.equ` / `.stk` 那样有固定字段校验，`ImportFile` 只当纯文本接收，**写错了照样 IsError=false**。
- 段名长短不一，`[reward selection int data]` 是任务里最长的段名之一，手写时最容易只写开标签。
- 只有进游戏实测才会发现「任务没出来」，所以**写完必须读回逐段数开闭标签**，不要凭印象。
