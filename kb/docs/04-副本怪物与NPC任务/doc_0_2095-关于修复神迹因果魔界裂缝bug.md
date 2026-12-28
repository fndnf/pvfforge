---
kb_id: "doc_0_2095"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "【3】怪物修改"
title: "关于修复神迹因果魔界裂缝bug"
author: "伍月"
pub_time: "2024-09-10 17:03:22"
views: 801
replies: 7
---

神迹因果魔界裂缝bug，boss会被鬼泣大招“冥祭之沼” 强行吸附的bug，修复方法。

都知道魔界裂缝红boss是两个，

找到代码是63797（地址。。bariel/bariel.mob）的那个；

`Action/Proc.act`；

前两组是 文档中已经存在的找到，移到文档图中这个位置；

[BEHAVIOR]

[SET DAMAGE BOX]

[OFF]

[/BEHAVIOR]

[BEHAVIOR]

[NAME HIDE ON]

[/BEHAVIOR]

第三组是后加上去的跟在后面放就行。

[BEHAVIOR]

[ADD CATEGORY]

[fixture]

[/BEHAVIOR]
