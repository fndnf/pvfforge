---
kb_id: "doc_2_0219"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "21_文件格式参考"
title: "sample-monster-notes_Monster-notes-Monster_mob_file_format"
author: ""
pub_time: ""
views: 0
replies: 0
---

================================================================================
                    DNF 怪物(mob)文件格式官方文档
                        完整翻译版
================================================================================

// 修改后的怪物脚本文件示例
// 080219 初稿

================================================================================
第一部分：怪物基本信息
================================================================================

[width] 40 10                    // 怪物碰撞检测范围，不写此标签则默认 40 10

[name] <7::name_660>             // 写入 monster.kor.str 文件内的索引

[face image] `MonsterFace.img` 0 // 怪物头像图片的文件和帧索引

[die effect] 0 3 2               // 死亡时显示的效果
// param1 : 0 - 有死亡效果（有[die effect]标签时必须设为0）-> 2007.8.22新增：大于0时无视等级强制显示（如冰碎片等）
// param2 : 血肉颜色编号
// param3 : 死亡效果中不显示的内容的位值
// 0 : 全部显示（血肉+血+烟雾+闪光）1 : 不显示血肉 2 : 不显示血 4 : 不显示烟雾 8 : 不显示闪光

[ability table] 0                // 使用的能力值表索引。0为默认，1为召唤兽，竞技场2。默认值0
[summon skill status up rate]    // 召唤技能每级能力值上升率(%)。按能力值表顺序10个召唤兽使用
1.0 2.0 3.0 4.0 5.0 6.0 7.0 8.0 9.0 10.0

[common champion elemental property]  // 普通冠军可能拥有的元素属性种类
[fire element]                     // 不指定任何属性时必定成为随机属性冠军
[water element]                    // 只指定一个属性时必定成为该属性冠军
[dark element]
[light element]
[no element]
[/common champion elemental property]

[ability category]                 // 能力值分类
[HP MAX]
[PHYSICAL_ATTACK]                  // 力量
[PHYSICAL_DEFENSE]                 // 体力
[MAGICAL_ATTACK]                   // 智力
[MAGICAL_DEFENSE]                  // 精神
[EQUIPMENT_PHYSICAL_ATTACK] `+` 10 // 物理攻击力
[EQUIPMENT_PHYSICAL_DEFENSE]       // 物理防御力
[EQUIPMENT_MAGICAL_ATTACK]         // 魔法攻击：项目存在但不起作用 - 系统中没有魔法攻击项
[EQUIPMENT_MAGICAL_DEFENSE]
// 分类名, +或*, +是加绝对值，*是乘以百分比。10表示内部乘以10/100=0.10
[/ability category]

[category]                         // 所属分类列表
[undead]
// 分类列表
// 种族：[human][beast][plant][insect][machine][organic][hybrid][undead][devil][spirit][dragon]
// AI：[melee combat][range combat][close-passive][close-carefully][close-tough][close-manace]
// 护甲：[human armor][fort armor][divine armor]
// 其他：[goblin][tau][lugaru], [fixture], [stay]（[stay]表示不移动）
[/category]


================================================================================
第二部分：怪物属性
================================================================================

[level] 10 30                    // 前为最小等级，后为最大等级

[HP MAX] 1000 3000               // 前为最小等级能力值，后为最大等级能力值，下同
[MP MAX] 2000 3000

// 元素属性。为0可不写 //
[fire resistance] 99 100
[water resistance] 30 43
[dark resistance] -20 -3
[light resistance] -30 -30

// 特殊属性。为0可不写 //
[slow resistance] 100 200        // 减速
[freeze resistance]              // 冰冻
[poison resistance]              // 中毒
[stun resistance]                // 眩晕
[curse resistance]               // 诅咒
[blind resistance]               // 失明
[lightning resistance]           // 感电
[stone resistance]               // 石化
[sleep resistance]               // 睡眠
//* [deelement resistance]       // ？？
//* [deadlystrike resistance]    // ？？
[bleeding resistance]            // 出血
[piercing resistance]            // 贯穿
[stuck resistance]               // 硬直
[confuse resistance]             // 混乱
[hold resistance]                // 抓取

// 非公开信息
[HP regen speed] 30 40           // 每秒恢复率。100表示每秒恢复1
[MP regen speed] 30 40
[move speed] 1000 1200           // 单位：像素/秒
[attack speed] 1020 1050         // 1000为100%。以%为单位调整整个动画的速度
[cast speed] 1000 1100           // 1000为100%。怪物只有波罗丁之类有实际意义
[hit recovery] 1000 1000         // 从2秒中减去该数值。动画帧延迟和超过2秒时动画会被裁剪
[weight] 7000 7000               // 单位：1g

// 怪物讨伐计数
[destroy count] 5                // 受到5次伤害后怪物死亡
[destroy count damage] 1         // 无论什么攻击，怪物受到的伤害固定为1

// 目标选择加成。必须输入全部22个参数。值越高越容易被选为目标
// 必须遵守顺序。与APC方式相同
// 第一个参数为-1时不改变目标
[targeting bonus]
50    // 近距离目标的加成
75    // 最近攻击自己的目标
90    // 攻击自己次数最多的目标
0     // 近战攻击者
95    // 远程攻击者
0     // 物理攻击力低的目标
0     // 物理攻击力高的目标
0     // 物理防御力低的目标
91    // 物理防御力高的目标
0     // 魔法攻击力低的目标
0     // 魔法攻击力高的目标
0     // 魔法防御力低的目标
0     // 魔法防御力高的目标
0     // HP低的目标
0     // HP高的目标
0     // X轴近距离目标的加成
0     // Y轴近距离目标的加成
0     // 可抓取敌人的加成
0     // 超级护甲状态的加成
0     // 高度越高加成越高
100 [stand] [dash] 0
// 特定状态敌人的加成（基于IRDActiveObject::state_）
// [stand], [sit], [sit forever], [damage], [down],
// [die], [jump], [jump attack], [attack], [hold],
// [throw], [dash], [dash attack], [get item], [buff]
// 可指定多个，命中任一即加分
// 结尾的无意义0必须填写

0 0
// 特定状态变化的敌人的加成
// [slow], [freeze], [poison], [stun], [curse],
// [blind], [lightning], [stone], [sleep], [burn],
// [weapon break], [bleeding], [haste], [bless],
// [element], [confuse], [hold], [armor break]
// 可指定多个，命中每个都加分
// 结尾的无意义0必须填写
[/targeting bonus]

[monster title] ``                 // 给怪物添加称号。坐标调整需通过动画进行

[keep distance with target] 300    // 与目标在X轴上保持的距离。`DestinationSelect.ai`返回1时生效

[keep range distance with target] 300 200 10 10  // 与目标保持的距离
                                    // X轴保持距离, Y轴保持距离, X轴随机半径, Y轴随机半径
                                    // `DestinationSelect.ai`返回11时生效

[intelligence] 50 60 5000          // 怪物智力值
                                    // 触发action list中动作的概率, 按脚本移动的概率, 智力计算时间间隔

[vision] 300                        // 怪物视野距离。太短可能无法锁定目标
[back vision] 0                     // 用于不锁定后方对象的标签。通常为0
                                    // 不锁定后方目标时设为-1
[drop item offset] 100 100          // 调整物品掉落位置的标签
                                    // 怪物X坐标+第一参数, 怪物Y坐标+第二参数

[stuckbonus on damage]
5 20        // 被远程攻击时硬直加成%, 最小等级/最大等级
0 5         // 被近战攻击时硬直加成%, 最小等级/最大等级

[ambient sound] ""
[attack sound] ""
[appear sound] ""
[damage sound] ""
[die sound] ""

[fix direction] 1 [left]            // 怪物生成时是否固定面对方向 (1:固定, 0:不固定)
                                    // 选项: 固定时指定怪物始终面对的方向 (固定型怪物常用，左:[left] 右:[right])

[flying mark] 0                     // 浮游型怪物下方是否绘制标记 (1:显示, 0:不显示)


================================================================================
第三部分：怪物物品掉落
================================================================================

[item]                              // 怪物死亡时掉落的指定物品。无特别指定可不写
1 600                               // 依次为物品索引、概率、万分比
27 1300
[/item]                            // 必须以此关闭

[common champion drop item]        // 普通冠军掉落的物品列表
1015 1
[/common champion drop item]

[specific gen rate item]           // 怪物死亡时特殊掉落的物品。有此标签则忽略[item]等
1000000                            // 基准概率
3049 100000                        // 依次为物品索引、概率
3015 100000
[/specific gen rate item]

[death tower item]                 // 死亡之塔物品掉落，万分比
20020 500
[/death tower item]

[fixed height] 200                 // 固定高度设置


================================================================================
第四部分：怪物动作文件指定
================================================================================

// 特殊登场怪物使用的动作文件。无则无登场效果
[come in action] `Action/Magic.act` 300 150  // 使用的动作文件、触发视野范围、X轴半径、Y轴半径

[come in action ex] `Action/Resurrection.act` `Action/Resurrection2.act` 200 100
// 与[come in action]功能相同，但在接近前先执行第二个参数指定的动作
// 因此如果想要特定动画，将其放入第二个参数即可

// 基础动作指定（按动作指定）。没有的可不写或写``视为无
[waiting action] `BodyStay.act`              // 等待动作文件名
[move action] `BodyMove.act`                // 移动动作文件名
[moveback action] `Action/MoveBack.act`     // 后退动作文件名
[dash action] `Dash.act`                    // 冲刺动作（目前仅坐骑对象有效，可扩展）
[dashattack action] `DashAttack.act`        // 冲刺攻击动作（目前仅坐骑对象有效，可扩展）
[sit action] `BodySit.act`                 // 坐下动作文件名
[damage action 1] `BodyDamage1.act`         // 受击动作1文件名
[damage action 2] `BodyDamage2.act`         // 受击动作2文件名
[down action] `BodyDown.act`               // 倒地动作文件名
[overturn action] `BodyOverturn.act`       // 翻转动作文件名

[basic action] `basic.act`                 // 放入动作路径后，move和stay动作都按basic action处理
                                             // 使用[basic action]时不要使用[stay action][move action]

[action list]                               // 主要用于攻击的动作文件列表。触发时被击中会进行反击检查
`Attack1.act`
`Attack2.act`
[/action list]

[attack action]                             // 与[action list]类似
`Attack1.act`
`Attack2.act`
[/attack action]

[pattern]                                   // pattern索引0号，将action list的索引模式化。冷却使用该动作的冷却
1
2
3
[/pattern]

[pattern]                                   // pattern索引1号
2
3
4
[/pattern]

[proc action] `proc.act`                    // proc动作不检查动画
                                             // 建议用事件处理而非循环（如[ON DAMAGE]等）

[cooltime]                                  // action list中动作的冷却时间。按顺序1:1匹配
[Pattern] 0                                  // 可不写冷却模式！默认设为0
2000
1500
6000
[/cooltime]

[reflection object]                         // 指定特定攻击时对远程攻击反射
0 100                                       // 攻击索引, 导弹反射概率
[/reflection object]

[attack info]                               // 各动作文件的攻击信息，按顺序1:1匹配
`AttackInfo/Attack1.atk`
`AttackInfo/Attack1.atk`
[/attack info]

[etc action]                                // 非攻击用途的动作列表
`Magic.act`
`PowerUp.act`
[/etc action]

[last action] `NeverDie.act`                // 被破坏前必须执行一次的动作文件路径

[lie frame] 2 2 2 3 4                      // 躺下上升帧, 躺下下降帧, 躺下弹起帧, 弹起后下降帧, 躺下帧
                                             // 躺下状态被击中时从第三参数开始循环

[non targeted] 1                            // 是否不被其他队伍怪物选为目标 (1:不被选为目标, 0:被选)

[no change target] 0                        // 0:不改变目标, 1:改变目标

[mounting action] `Action/in.act`           // 骑乘动作（坐骑专用）
[mounted action] `Action/stay1.act`         // 骑乘后动作（坐骑专用）
[unmounting action] `Action/out.act`        // 下马动作（坐骑专用）

[int data]
	0	20000	1000	0	200	1	1	205	0	0	80000	90000
[/int data]

第三个参数是变身所需时间；第七个是变身类型，0：Z键乘坐隐藏人物，1：Z键乘坐，2：直接变身，3：黑暗的变身效果


[control passive object]                    // 被动对象用户控制标签（坐骑专用）
    [index] 10503                           // 被动对象索引
    [x pos] -100                            // 被动对象可移动区域左上角相对X坐标（以坐骑为基准）
    [y pos] -200                            // 被动对象可移动区域左上角相对Y坐标（以坐骑为基准）/ 若使用convert y to z则为相对Z坐标
    [width] 200                             // 被动对象可移动区域宽度
    [height] 200                            // 被动对象可移动区域高度
    [velocity x] 200.0                      // 被动对象控制时X轴移动速度
    [velocity y] 200.0                      // 被动对象控制时Y轴移动速度 / convert y to z选项时为Z轴移动速度
    [fix direction] [left]                  // 被动对象控制时方向固定 (左:[left] 右:[right])
    [option] `convert y to z`              // 改用Z轴代替Y轴
[/control passive object]


================================================================================
第五部分：怪物AI文件指定
================================================================================

[think term] 200                           // 决定目标设定、攻击方式、移动方式的思考间隔(ms)
[destination change term] 500              // 决定移动位置的间隔(ms)。太短会乱转

[change direction by target] 0             // 1=根据目标位置改变方向，0=固定方向
[is direction to move] 1                   // 1=朝移动方向看，0=朝目标看(默认0)

[ai pattern]                                // 可按副本难度指定不同AI。全部相同则复制相同内容。相对路径
[normal]
`Monster/Goblin/ai/Event.ai`
`Monster/Goblin/ai/DestinationSelect.ai`
`Monster/Goblin/ai/Action.ai`
`Monster/Goblin/ai/MoveMethod.ai`
`ai/gather pattern.ai`
[/normal]

[master]
`Monster/Goblin/ai/Event.ai`
`Monster/Goblin/ai/DestinationSelect.ai`
`Monster/Goblin/ai/Action.ai`
`Monster/Goblin/ai/MoveMethod.ai`
[/master]

[expert]
`Monster/Goblin/ai/Event.ai`
`Monster/Goblin/ai/DestinationSelect.ai`
`Monster/Goblin/ai/Action.ai`
`Monster/Goblin/ai/MoveMethod.ai`
[/expert]

[king]
`Monster/Goblin/ai/Event.ai`
`Monster/Goblin/ai/DestinationSelect.ai`
`Monster/Goblin/ai/Action.ai`
`Monster/Goblin/ai/MoveMethod.ai`
[/king]

// mkjung 120619 添加
[ai pattern]                                // 副本难度可指定不同AI
[easy]
`ai/Event.ai`
`ai/DestinationSelect.ai`
`ai/Action.ai`
`ai/MoveMethod.ai`
`ai/gather pattern.ai`
[/easy]

[medium]
`ai/Event.ai`
`ai/DestinationSelect.ai`
`ai/Action.ai`
`ai/MoveMethod.ai`
`ai/gather pattern.ai`
[/medium]

[hard]
`ai/Event.ai`
`ai/DestinationSelect.ai`
`ai/Action.ai`
`ai/MoveMethod.ai`
`ai/gather pattern.ai`
[/hard]

[ultimate]
`ai/Event.ai`
`ai/DestinationSelect.ai`
`ai/Action.ai`
`ai/MoveMethod.ai`
`ai/gather pattern.ai`
[/ultimate]

[hero]
`ai/Event.ai`
`ai/DestinationSelect.ai`
`ai/Action.ai`
`ai/MoveMethod.ai`
`ai/gather pattern.ai`
[/hero]
[/ai pattern]

// 事件触发超级护甲条件
[event super on scr]
[on hp] 10 10000 1                    // [on time], [on hp], [always], [counter], 触发条件索引, 持续时间, 是否重新激活
[unbreakable] -1 -1 -1 -1            // 耐久度, 恢复力, 近战防御力, 远程防御力
[with blast]                          // 与狂龙之吼一起触发
[/event super on scr]

[strong] 2000 30                     // 受到2000以上伤害时，额外承受30%伤害。2000以下不受伤害
[weak] 2000 30                       // 受到2000以下伤害时，额外承受30%伤害。2000以上不受伤害


================================================================================
第六部分：其他信息
================================================================================

[is grabable] 1                      // 1=可抓取怪物, 0=不可抓取

[spawn prob] 30                       // 竞技场生成概率，用于战争区域登场的怪物

[hp regen rate] 0.0 0.0              // 有目标时恢复率, 无目标时恢复率
                                     // 默认值0.15f 0.6f

[set damage check] 3000              // event.ai中伤害检查间隔。可在action中开启，也可用此标签在mob文件中设置

[independent drop]                    // 独立掉落系统
4332 3000 3000 3000 3000 1 1 1 1 1 0  // 索引, 普通%, 专家%, 大师%, 王者%, 次数(1人),次数(2人),次数(3人),次数(4人),最大掉落数 0
                                     // 最后写0表示不调用列表

0 100000 0 0 0 1 1 1 1 1 1           // 调用列表时最后写1 //0 普通% 专家% 大师% 王者% 次数(1人) 次数(2人) 次数(3人) 次数(4人) 最大掉落数 1
                                     // 索引处写0
[list]
420374 1
2637210 1
[/list]
0 0 100000 0 0 1 1 1 1 1 1           // 可设置普通、专家、大师、王者概率并调用列表
[list]
2643065 1
[/list]
[/independent drop]

[reflection object]                   // 对象反射
0 0                                  // 动作索引
1 100                                // 反射对象索引, 概率
[/reflection object]

[add gravity in aerial] 1 20.0 -300.0  // 1索引:激活与否(1激活),2索引:空中伤害触发阈值(%),3索引:每1%伤害的重力大小

[target appendage] 238               // 只锁定中了特定附魔的目标（238=中了暗黑之纹章的）

[initial target]                      // 设置初始目标（按优先级顺序）
    [PASSIVE](或[MONSTER], [CHARACTER], [MARKED]) 221  // 对象索引
    [MONSTER] 62134
[/initial target]

// 基于难度的物理攻击力修正表
[physical attack besed on diff]
//等级 普通 专家 大师 王者 英雄
1 32.27 32.27 32.27 32.27 32.27
2 47.43 47.43 47.43 47.43 47.43
3 59.34 59.34 59.34 59.34 59.34
[/physical attack besed on diff]

[level of difficulty]
    [normal] 0 0     // 额外好战性, 额外冷却时间
    [ex] 0 0         // 与AI脚本[intelligence]标签、怪物脚本[cooltime]标签关联
    [master] 0 0
    [king] 0 0
    [hero] 0 0
[/level of difficulty]

// mkjung 120618 添加
[sight] 300
[targeting nearest] 1
[warlike] 60
[attack delay] 1500

[attack kind]
50.000000 0.000000 0.000000 1 70 0 0 0 10 0 10 0
40.000000 0.000000 0.000000 1 50 0 0 0 15 0 15 0
30.000000 0.000000 0.000000 1 55 0 0 0 10 0 10 0
0.000000 0.000000 0.000000 1 55 0 0 0 10 0 10 0  // 乱舞攻击 07.05.11添加，按远程攻击概率触发，所以设为0
[/attack kind]

[waiting motion]  `Animation_Goblin2/Stay.ani`
[move motion]  `Animation_Goblin2/Move.ani`
[sit motion]  `Animation_Goblin2/Sit.ani`
[damage motion 1]  `Animation_Goblin2/Damage1.ani`
[damage motion 2]  `Animation_Goblin2/Damage2.ani`
[down motion]  `Animation_Goblin2/Down.ani`
[overturn motion]  `Animation_Goblin2/Overturn.ani`
[attack motion]
    `Animation_Goblin2/Attack1.ani`
    `Animation_Goblin2/Stay.ani`
[/attack motion]

[speech on situation]
[on revenge] <7::speech_on_situation_610> 0
[on revenge] <7::speech_on_situation_615> 0
[on etc] <7::speech_on_situation_620> 0
[on etc] <7::speech_on_situation_625> 0
[on etc] <7::speech_on_situation_665> 0
[on etc] <7::speech_on_situation_670> 0
[on village] <7::village_goblin_1> 0
[on village] <7::village_goblin_2> 0
[on village] <7::village_goblin_3> 0
[on village] <7::village_goblin_4> 0
[on village] <7::village_goblin_5> 0
[on village] <7::village_goblin_6> 0
[on village] <7::village_goblin_7> 0
[on village] <7::village_goblin_8> 0
[/speech on situation]

[throw attack]                          // 投掷攻击怪物的额外内容
    [attack index] 3                    // 攻击索引
    [passive object number] 1           // 粒子文件数，必须与下面[passive object filename]文件数一致
    [passive object filename]           // 投掷的粒子文件路径
     `Particle/IceBreath1.ptl`
    [/passive object filename]
    [object type] 1                     // 0=被动对象,1=粒子
    [passive object index] 30413        // 投掷对象索引
    [power] 0                           // 魔法等级
    [throw frame] 3                     // 怪物在第几帧投掷对象
    [passive object start x cood] 60    // 投掷对象起点X坐标
    [passive object start y cood] 0     // 投掷对象起点Y坐标
    [passive object start z cood] 70    // 投掷对象起点Z坐标
    [attack number] 1                   // 一次攻击投掷次数
    [throw sound]`AMAZONES_BREATH`      // 投掷声音，无则写``
[/throw attack]

[ready action]
    [motion index] 1                    // 对应攻击动作索引
    [effect ani file & layer index]
        1                               // 文件数
        `Animation_MountainGoblin2/Throw3_Effect.ani` 100
    [/effect ani file & layer index]
[/ready action]

[curse resistance] 100 100
[targeting high level] 1
[targeting time term] 500
[superarmor on attack] 1 50

[atk super on scr]
2 [breakable] 15 5 100 100
[/atk super on scr]

[etc attack info]
    `HarseSeriAttackInfo/MoveAttack.atk`
    `HarseSeriAttackInfo/Bite.atk`
    `HarseSeriAttackInfo/FallingAttack.atk`
    ``
    `HarseSeriAttackInfo/RaisingAttack.atk`
[/etc attack info]

[dash attack]
    [function index] 2
    [attack index] 0
    [shakeable] 0 0 0
    [first speed] 200
    [last speed] 500
    [dash time] 700
    [dash ready time] 1000
    [animation first index] 5
[/dash attack]

[jump power] 900 900
[jump speed] 200 200
[jump motion] `HunterAni/JumpAttack.ani`

[targeting low level] 1
[targeting low HP] 1

[burn resistance] 0 0
[summon skill status up type] 1
// 召唤技能每级能力值上升率(%)。按能力值表顺序10个
[summon skill status up rate] 0.0 0.0 0.0 0.0 2.0 2.0 2.0 0.0 2.0 0.0  // 力,体,智,精,HP,MP,物攻,物防,魔攻,魔防
[keep distance] 50

[attack down prob]
100    // 棒子攻击概率
100    // 移动速度增加攻击概率
100    // 强力重击攻击概率
100    // 投石攻击概率
100    // 连续3发投石攻击概率
100    // 散投5个石头攻击概率
100    // 投炸弹攻击概率
[/attack down prob]

[super champion drop item]              // 超级冠军掉落的物品列表
3166 4000
[/super champion drop item]

[jumpattack motion] `Animation_Skeleton/JumpAttack.ani`
[jumpattack info] `AttackInfo/JumpAttack.atk`

[jump action] `Action/jump.act`

[counter attack]
1
[probability] 5                         // 反击概率 0-100
[attack index] 0                        // 反击时攻击索引
[damage type] [approach attack]         // [approach attack] [range attack] [all attack] 选一
[/counter attack]

[catch item]
3315 1 100                              // 捕获掉落物品
[/catch item]

[hell monster] 1

// mkjung 120620 添加
[weapon break resistance] 0 1

[targeting high HP] 1

[come in motion] `Animation_Goblin/GhoulGravelUp.ani` 300 150

[out of targetting] 1

[jump attack]
    [attack index] 2
    [start frame index] 2
    [end frame index] 6
    [jump type] 0
    [jump height] 5
    [jump speed] 800
    [jump direction] 0                  // 0=只朝面向方向跳跃
    [on collision custom animation index] 2
    [ememy distance rate] 0.6
    [limited x cood] 100
    [limited y cood] 100
[/jump attack]

[targeting downed] 1

[targeting low physical defense] 1      // 1=锁定物理防御力低的敌人

[targeting attacker] 1                  // 1=锁定最后攻击自己的敌人

[overhead gauge type] 1

[base table] `NewMonsters/AdvanceAtlar/table/AdvanceAltarMonsterBaseParameter.tbl`

[can beat index]
61270    // 输入此标签后只受65523号怪物攻击时受伤
61283
61284
61285
[/can beat index]

[damage time balance] 2 4 6 8
[stun time balance] 2 4 6 8


================================================================================
第七部分：骑乘技能定义
================================================================================

// mkjung 120621 添加
[ridableskill definition]
    [pattern] 0
    [image path] `sprite/Monster/impossible_blackearth/icon/pincers.img`
    [skill]
        0 -1 `normal` 0                // 基本攻击
        -1 -1 `normal` 0               // 基本跳跃，技能属性(normal:基本, super:必杀技), 取消技数, 取消技索引
        2 -1 `normal` 0                // 放入热键槽的技能编号，必须输入全部8个条目，无则填-1
        -1 -1 `normal` 0
        -1 -1 `normal` 0
        -1 -1 `normal` 0
        -1 -1 `normal` 0
        -1 -1 `normal` 0
    [/skill]
[/ridableskill definition]

[ridableskill explanation]
    [pattern] 0                        // 说明模式
    [title] <07::ridableskill_05>
    [subtitle] <07::ridableskill_59>
    [category] <07::ridableskill_01>
    [detail] <7::pincers_skill02>
[/ridableskill explanation]

[jumpattack action] `Action/JumpAttack.act`

[is on the object] 1 20

[No Combo Rate Monster]

// 120622 添加
[targeting from direction] 1           // 1=锁定当前面对方向的敌人

[etc sound] `WEAPONM_MEET_02`

[diving sight] 80 100

[hold attack]                          // 抓取攻击
    [function index] 0
    [attack index] 2
    [offset] 80 1
    [animation index] 0
    [min hold] 10
    [max hold] 15
[/hold attack]

[warp attack]                          // 瞬移攻击
    [function index] 0
    [attack index] 4
    [warp style] 1                     // 0=无条件移动到角色后方(维斯普),1=以角色方向为基准向后(妙真)
    [target offset] 50                 // 出现时与目标的距离
    [after attack] 0                   // 瞬移后攻击的索引
    [after appear time] 800            // 消失后出现的时间(300以下无效)
    [cool time] 10000                  // 瞬移冷却时间
[/warp attack]

[forced knockback] 20

[normal dash speed] 450 150

[slant dash speed] 476 228

[pvp]
[int data]
0    // 背击时冰气出现概率

50     // 被动防御读条触发的HP条件概率 (10=体力剩余10%时)
12000  // 冷却时间（防御触发最小冷却）

60000  // 治疗时间间隔
0      // 治疗量 (10=10%)
[/int data]
// 召唤技能每级能力值上升率(%)。按能力值表顺序10个
[summon skill status up rate] 0.0 0.0 0.0 0.0 2.3 2.3 0.0 0.0 0.0 0.0  // 力,体,智,精,HP,MP,物攻,物防,魔攻,魔防
[/pvp]

[pvp]
// 召唤技能每级能力值上升率(%)。按能力值表顺序10个
[summon skill status up rate] 0.0 0.0 0.0 0.0 2.3 2.3 0.0 0.0 0.0 0.0
[/pvp]

[explain] <7::explain_59012>


================================================================================
附录：AI行为方式说明
================================================================================

* AI行为方式
[melee combat]   : 近战专用怪物
[range combat]   : 远程专用怪物
[close-passive]  : 被动型怪物
[close-carefully]: 谨慎型怪物
[close-tough]    : 强硬型怪物
[close-manace]   : 威胁型怪物

1. 根据攻击方式分为 melee、range
   根据行为方式分为 passive、carefully、tough、manace
   未设置时默认设为 melee、passive

2. 受到远程攻击时会向目标移动，
   passive、carefully 随机移动到目标附近位置（左右、上下）
   tough 直接向目标坐标移动
   manace 移动到目标与自身之间的位置

3. 受到远程攻击时，tough、manace 在向目标移动时触发超级护甲

4. 向目标移动结束时，tough、manace 立即攻击目标，
   passive、carefully 在目标附近待机，直到进入普通怪物攻击状态

5. 当前开发中 passive 和 carefully 无区别 (2012.2.21)

================================================================================
                              文档结束
================================================================================
