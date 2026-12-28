---
kb_id: "doc_0_134"
domain: "doc"
domain_name: "技术文档"
topic: "02-装备与特效修改"
category: "特效目录"
title: "PVP模块减少几率"
author: "学院搬运工"
pub_time: "2023-04-16 12:50:13"
views: 332
replies: 0
---

[(reduce) （duration） to human armor at （pvp） module]

50

原译：人类防具在PVP模块中减少持续时间

说明：以原本的代码数值为基础，按百分比减少。如下面代码中持续时间为2000毫秒为例，2000-2000/100*50来计算，得出在PVP模式地图下持续时间为1000毫秒。

分析猜测：括号内的内容具有可变性，如：

第一个括号减少可以换成增加increase。

第二个括号持续时间可以换成机率，也可以换成异常状态或属性等。

第三个括号模块可以换成 普通地图 或 死亡之塔 等其他模块。

[then]

[target]

'enemy' -1

[reduce duration to human armor at pvp module]

50

[duration]

2000

[reduce probability to human armor at pvp module]

80

[probability]

2

[active status]

'stun' 62

[/then]
