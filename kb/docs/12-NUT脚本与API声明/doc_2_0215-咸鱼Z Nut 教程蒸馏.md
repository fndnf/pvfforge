---
kb_id: "doc_2_0215"
domain: "doc"
domain_name: "技术文档"
topic: "12-NUT脚本与API声明"
category: "20_nut深度资料"
title: "咸鱼Z Nut 教程蒸馏"
author: ""
pub_time: ""
views: 0
replies: 0
---

# 咸鱼Z Nut 教程蒸馏

来源范围：`doc/咸鱼Z的nut教程`。

本文件夹只做知识蒸馏，没有改动程序代码。原教程包含 1 到 5 期网页快照、配套 `.c/.nut/.skl` 示例、前言和番外官方注释样例。这里按“实际改 PVF/Nut 时会用到什么”重新整理。

## 阅读顺序

1. `01_总览.md`：先理解 Nut 技能的整体接入链路。
2. `02_技能接入与伤害.md`：新技能最小闭环，技能触发、动作、攻击信息、伤害倍率。
3. `03_多动作_substate_中断.md`：多段动作、循环、计数、按键强制切换。
4. `04_AP抓取与镜头.md`：用 appendage 给怪物挂控制状态，以及镜头拉扯。
5. `05_距离移动_数据传递_帧触发.md`：在 `onSetState` 和 `onProc` 间传数据，做位移、按键 Y 轴调整、帧触发特效。
6. `06_BUFF与被动.md`：主动 BUFF、被动 BUFF、属性变更 appendage。
7. `07_API速查与坑.md`：常用函数、PVF 标签、容易踩的坑。
8. `08_原始资料索引.md`：原文件路径索引，方便回看原始示例。

## 核心结论

Nut 技能的基本模型是：

```text
SKL 定义技能基础数据
    -> header 定义 STATE / SKILL / ANI / ATK 常量
    -> load_state 加载职业脚本
    -> checkExecutableSkill_xxx 判断是否释放
    -> sq_AddSetStatePacket 进入技能 STATE
    -> onSetState_xxx 根据 substate 配动作、攻击信息、伤害、数据
    -> onProc_xxx 每帧处理位移、按键、帧触发、计数判断
    -> onAttack_xxx 处理命中对象
    -> onEndCurrentAni_xxx 串下一段或回站立
```

最有价值的模式有四类：

- 用 `sq_IntVectPush` 和 `sq_GetVectorData` 传入 `substate`，实现多段技能。
- 用 `obj.getVar().setInt/getInt` 做技能内临时计数、标志位。
- 用 `obj.getVar().push_vector/get_vector` 在 `onSetState` 到 `onProc` 间传递坐标等数据。
- 用 `CNSquirrelAppendage` 挂 AP 文件，做抓取、持续 BUFF、被动属性变更。
