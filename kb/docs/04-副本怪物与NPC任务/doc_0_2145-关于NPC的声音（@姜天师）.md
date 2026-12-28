---
kb_id: "doc_0_2145"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "【6】NPC-商店/商城"
title: "关于NPC的声音（@姜天师）"
author: "斯蒂芬"
pub_time: "2025-10-26 11:19:44"
views: 229
replies: 2
---

关于NPC的声音，在.npc里

[field wav]

[popup wav]

两个标签定位的是根目录audio.xml里面的配置，比如：

<RANDOM ID="R_NPC_AZALEA_YOUNG_TK">

下面的

<ITEM TAG="NPC_AZALEA_YOUNG_FW_01" PROB="33"/>

这种标签里面的NPC_AZALEA_YOUNG_FW_01，还需要添加路径，比如：

<EFFECT ID="NPC_AZALEA_YOUNG_TK_01" FILE="sounds\npc\azalea_young_tk_01.ogg" NPCNO="73"/>

sounds\npc\azalea_young_tk_01.ogg 这个路径就是根目录SoundPacks文件夹里的sounds_npc.npk

里面的ogg文件
