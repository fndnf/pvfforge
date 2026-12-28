---
kb_id: "doc_0_1432"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "副本"
title: "PKC装逼大法"
author: "学院搬运工"
pub_time: "2023-05-08 21:39:38"
views: 889
replies: 0
---

By:一路悲伤_

下面教你们在PKC装逼大法

昨天一个房间满人乱战 我找了个角落来了个飞天大法 顿时全场不打了、 看着我 ， 那酸爽

根本停不下来

方法很简单，让食人鼠咬住你。然后连发后跳 就可以慢慢起飞了。我是一路悲伤_

下面教你们怎么设置PVF

召唤代码[召唤出来是自己人]

[if]

[cooltime]

120000 冷却时间

[casting]

1 释放技能时

[/if]

[then]

[target]

'myself' -1

[duration]

60000 持续时间

[probability]

100 几率

[summon monster]

62676-11 怪物代码

[/then]

-----------------------------------------------------------------------------

改完后我们去修改食人鼠的信息

路径

monster/event/bluemarble/biterat/attackinfo/attack.atk

monster/event/bluemarble/biterat/attackinfo/bite.atk

monster/event/bluemarble/biterat/attackinfo/jumpattack.atk

-------------------------------------------------------------------------------

[weapon damage apply]

1

↑在这代码下面加上

[attack friend] 就是攻击自己人

1

这个方法大多数老玩家都会 我只是教你们通过修改PVF 在PKC召唤出来的怪物也可以咬自己再改个名字 取名直升飞机 加点特效什么的 那逼格简直了得 0 0
