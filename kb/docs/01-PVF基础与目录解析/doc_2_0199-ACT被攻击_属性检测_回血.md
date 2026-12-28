---
kb_id: "doc_2_0199"
domain: "doc"
domain_name: "技术文档"
topic: "01-PVF基础与目录解析"
category: "11_其他PVF杂项"
title: "ACT被攻击_属性检测_回血"
author: ""
pub_time: ""
views: 0
replies: 0
---

[TRIGGER]  //[条件控制/筛选条件/判断条件/触发器/目标]

    [ON DAMAGE]  //    [被攻击时检查]

    [WHICH]  //    [目标条件检查部分]

    [ME]  //    [自己]

    [IS WATER DAMAGE]  //    [是否是水属性攻击]

    [DO PROC BEHAVIOR]

    [ME]  //    [自己]

        0

[/TRIGGER]

[BEHAVIOR]  //[行为控制者。在触发器中运行的命令。按从上到下的顺序从0开始索引]

    [RESTORE]  //    [恢复：仅当目标是怪物或角色时才起作用。]

    [HP]  //    [血量]

        99999999

    [POINT]

[/BEHAVIOR]
