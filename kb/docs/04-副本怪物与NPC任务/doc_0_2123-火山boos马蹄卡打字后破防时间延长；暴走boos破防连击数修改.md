---
kb_id: "doc_0_2123"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "【3】怪物修改"
title: "火山boos马蹄卡打字后破防时间延长；暴走boos破防连击数修改"
author: "尼古丁"
pub_time: "2025-05-23 16:46:01"
views: 933
replies: 24
---

打开ID63417`全能之玛特伽` 找到[attack action]下的`Action/Attack_9.act` 打开 之后打开attacke-9下面`../Animation/Attack_9_0.ani` 找到[FRAME004]

 [IMAGE]

 `monster/anton/phase3/mateka/mataka.img`

 52

 [IMAGE POS]

 -200 -346

 [DELAY]

 30000 这个30000是我修改过的默认是10000 [attack action]下的`Action/Attack_9_0.act` 文件也要修改同理../Animation/Attack_9_0_0.ani找到[FRAME004]

 [IMAGE]

 `monster/anton/phase3/mateka/mataka.img`

 52

 [IMAGE POS]

 -200 -346

 [DELAY]

 30000 改成一样的就可以了 现在就是打完字破防到boos重新无敌

时间有30秒

打开ID63418`吞噬之厄伽勒` 找到`Action/Proc.act`打开 搜索HIT [TRIGGER]

 [IF]

 `Hit`

 [=>]

 21

 [/IF]

 [DO PROC BEHAVIOR]

 [ME]

 3

[/TRIGGER] 找到这个修改 默认是210连击我这个是修改过的 boos撞墙之后第二次暴走撞人需要的连击数修改

写的不好多担待

 打赏

 点赞

 🎁 打赏记录

 打赏人数 2
