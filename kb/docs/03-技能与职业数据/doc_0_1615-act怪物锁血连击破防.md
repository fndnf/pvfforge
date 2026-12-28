---
kb_id: "doc_0_1615"
domain: "doc"
domain_name: "技术文档"
topic: "03-技能与职业数据"
category: "obj/被动对象"
title: "act怪物锁血连击破防"
author: "玲珑"
pub_time: "2023-05-15 16:04:28"
views: 2698
replies: 1
---

#PVF_File

[TRIGGER]
 [LIMIT]
 1
 [WHICH]
 [ME]
 [CHECKUP]
 [HP]
 [<=]
 99999999
 [ POINT]
 [/CHECKUP]
 [ DO BEHAVIOR]
 [ME]
 0
[/TRIGGER]

[BEHAVIOR]
 [VIRTUALHP APPENDAGE]
 699 99999999 2 10
[/BEHAVIOR]

//理论就是当怪物血量小于或者等于99999999的时候触发连击条件 699次之后怪物破防
