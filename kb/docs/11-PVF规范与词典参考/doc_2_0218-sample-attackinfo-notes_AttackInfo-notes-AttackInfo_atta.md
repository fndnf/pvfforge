---
kb_id: "doc_2_0218"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "21_文件格式参考"
title: "sample-attackinfo-notes_AttackInfo-notes-AttackInfo_attack_file_format"
author: ""
pub_time: ""
views: 0
replies: 0
---

// 攻击信息脚本示例 //

[damage] 100                    // 伤害值
[absolute damage] 30            // 无视防御的绝对伤害
[damage bonus] 10               // 伤害奖励。百分比数值
[attack type] [physic]          // 攻击类型。从 [physic] [magic] [ignore defense] 中选择一个
[weapon damage apply] 1         // 是否应用武器伤害。默认值 0。如果是 [ignore defense]，则应用物理伤害。
// 攻击对象判定。默认情况下（仅攻击敌人），可以不写以下选项 //
[attack myself] 0               // 是否攻击自身。默认值 0
[attack friend] 0               // 是否攻击友军。默认值 0
[attack enemy] 1                // 是否攻击敌人（除自身和友军以外的所有对象）。默认值 1
[elemental property] [no element] // 攻击的元素属性。从 [no element] [fire element] [water element] [dark element] [light element] 中选择一个。不写则默认为 [no element]
[damage reaction] [damage]      // 被攻击时的反应 [none] [damage] [down] [damage except human] 中选一个
[push aside] 200                // 击退力量（向后推的力量）
[lift up] 30                    // 击飞力量（向上推的力量）
[knuck back] 1                  // 击退类型。0:普通 1:大幅击退 -1:不击退
// 以下数值为 1 或 0
[weakness] 3.0 5.5              // 3.0% 的概率造成相当于目标 HP 5.5% 的伤害。
[bounce] 1                      // 是否弹跳。设为 1，则 [lift up] 的力量会在弹跳时生效。
[HP drain] 0                    // 未实现
[MP drain] 1                    // 未实现
[ignore defense] 1              // 无视防御
[human damage rate] 100.0       // 对人形（Human Armor）的伤害比率。可为小数，百分比数值，100 为基准
[fort damage rate] 100.0        // 对建筑（Fort Armor）的伤害比率。可为小数，百分比数值，100 为基准

[monster damage rate] 100.0     // 对怪物（没有护甲分类的家伙们的）伤害比率。可为小数，百分比数值，100 为基准

[critical hit] +2.7             // 暴击率变化值
[stuck] +2.2                    // 硬直率变化值
[stuck prob increase] 1         // 攻击命中时是否增加硬直概率。默认值 0
[hit wav] `HIT_SOUND`           // 命中时播放的音效标签
[attack direction] [hit lift up] // 攻击方向。从 [hit lift up] [hit horizon] [hit down] 中选择一个
[hit info] [cut] [blood] 50 1.0 // 第一个参数是打击类型。从 [cut] [blow] [burn] [etc] [mana burn] 中选择一个，若要跟随武器子类型则写 ``
                                // [mana burn] 表示不减少HP而是消耗MP
                                // 第二个参数是是否溅血。从 [blood] [no blood] 中选择一个
                                // 第三个参数是命中时的暂停时间。若要跟随武器子类型则写 -1
                                // 第四个参数是命中延迟时间倍率。若要跟随武器子类型则写 -1


[active status] [curse] 37 100  // 最前面的是攻击后附加的异常状态种类。
                                // 从下面中择一
                                // 第二个是附加的概率 (`[none]` 时填任意值)
                                // 第三个是附加的等级 (`[none]` 时填任意值)

[active status] [blind] 100 20 3000 10 100      // 概率, 等级, 持续时间, 视野(%), 硬直率增加(+)
[active status] [freeze] 100 20 3000             // 概率, 等级, 持续时间
[active status] [stun] 100 20 3000               // 概率, 等级, 持续时间
[active status] [slow] 100 20 10000 50 50        // 概率, 等级, 持续时间, 移速(%), 攻速(%)
[active status] [haste] 100 20 3000 50 50        // 概率, 等级, 持续时间, 移速(%), 攻速(%)
[active status] [stone] 100 20 3000 50            // 概率, 等级, 持续时间, 伤害值(+)
[active status] [sleep] 100 20 3000              // 概率, 等级, 持续时间
[active status] [confuse] 100 20 3000 1          // 概率, 等级, 持续时间, 1=怪物混乱时会攻击同队。
[active status] [hold] 100 20 3000               // 概率, 等级, 持续时间
[active status] [weakness] 100 20 50             // 概率, 等级, 伤害减少比例（按剩余HP计算）
[active status] [armor break] 100 20 10000 15    // 概率, 等级, 持续时间, 耐久度消耗检查次数
[active status] [weapon break] 100 20 10000 15   // 概率, 等级, 持续时间, 耐久度消耗检查次数
[active status] [poison] 100 10 20000 1000       // 概率, 等级, 持续时间, 伤害
[active status] [lightning] 100 10 2000 100      // 概率, 等级, 持续时间, 伤害
[active status] [bleeding] 100 10 5000 10        // 概率, 等级, 持续时间, 伤害
[active status] [burn] 100 10 20000 1000 10 1 3000 // 概率, 等级, 持续时间, 伤害, 范围伤害, 范围伤害选项(1=范围伤害仅对敌人), 范围伤害应用间隔(时间)
[active status] [bless] 100 10 5000 10 10 10 10  // 概率, 等级, 持续时间, 力量, 体力, 智力, 精神力
[active status] [curse] 100 10 5000 20 20 20 20  // 概率, 等级, 持续时间, 力量, 体力, 智力, 精神力


///// 攻击信息 (.atk) /////
[active status] [curse] 100 10 5000 20 20 20 20
- 用法与 .equ 文件相同，但在 .atk 文件中不包含 target（目标）信息。

/// 为决斗场状态平衡补偿而添加的选项.
[human active status rate] 70.0 // 对人形护甲（Human Armor）造成 70.0% 的弱化状态变化效果。数值的 1/10

[is hit number increasing] 0    // 1 表示命中次数增加，0 表示不增加。

[ignore diehard] 1              // 是否无视不屈（Diehard）被动。默认值 0

//mkissue 120531 add
[max target hit number] 1
[ignore super armor] 1
[ignore weight] 1

[pvp]
    [damage bonus] -10          // 技能固有的攻击力
[/pvp]

//mkissue 120601 add
[hit direction] [front]
