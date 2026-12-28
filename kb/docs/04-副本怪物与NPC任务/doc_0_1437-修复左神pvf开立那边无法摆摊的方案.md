---
kb_id: "doc_0_1437"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "副本"
title: "修复左神pvf开立那边无法摆摊的方案"
author: "学院搬运工"
pub_time: "2023-05-08 21:44:54"
views: 578
replies: 0
---

例如左神的PVF凱莉那無法擺攤 打開town\hendonmyre.twn

找到[area] 0 'HendonMyre/Hendon.map' '[minimap rect]' 175 201 325 230 '[/minimap rect]' '[dungeon gate]' 141

替換'[dungeon gate]' 141 改成 '[normal]'

很简单吧 替換服務端後就可以擺攤了

normal就是可以摆摊dungeon gate差不多就是进图门口那种无法摆摊的可以自己看着弄
