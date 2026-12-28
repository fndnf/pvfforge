---
kb_id: "doc_0_2156"
domain: "doc"
domain_name: "技术文档"
topic: "01-PVF基础与目录解析"
category: "【1】PVF文件解读"
title: "函数用pvf来查重，以手动引爆分身介绍。"
author: "剑十三"
pub_time: "2025-11-17 19:01:10"
views: 829
replies: 10
---

-------passiveobject/passiveobject.lst 这个是特性列表

24333 `character/fighter/illusionbomb.obj`

-------fighter_load_state.nut

IRDSQRCharacter.pushPassiveObj("character/fighter/illusionbomb/illusionbomb.nut", 24333);

-------这一步需要手动导入，下面是详细的教程

function procAppend_Fighter(obj)

{

if(!obj) return 0;

illusionBombAdd(obj);

}

如果没有搜到，就复制进去【sqr/common.nut】

function procAppend_Fighter(obj)

{

if(!obj) return 0;

illusionBombAdd(obj);

}
