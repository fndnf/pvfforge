---
kb_id: "doc_0_1406"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "PVF修改思路-地图篇"
title: "town文件夹"
author: "学院搬运工"
pub_time: "2023-05-07 22:16:23"
views: 1143
replies: 0
---

4，town文件夹

文件都是以twn作为后缀，也就是town的缩写

以史拉乌工业区的slough.twn文件为例

[entering title]

'Title/Slough.ani'

[cutscene image]

'Map/CutScene/Slough.img' 0

[dungeon what must be cleared]

-1 （前置副本要求，-1为无要求）

[area]

0 'Slough/Slough_down_street.map' '[normal]' （城镇地图之一）

[/area]

[area]

1 'Slough/Slough_up_street.map' '[normal]' （城镇地图之一）

[/area]

[area]

2 'Slough/Slough_powerstation.map' '[dungeon gate]' 19 （城镇地图之一，[dungeon gate]表示连接到worldmap选图界面的ID19）

[/area]

[area]

3 'Slough/Gate_Slough.map' '[gate]' 474 234 （城镇地图之一）

[/area]

[name]

Type:9 Str:14 'name_18210>史拉烏工業區' （中文名字是啥不重要）

[limit level]

78（城镇等级要求）

需要做的就是：

A，改等级要求。

B，确认worldmap选图界面的ID是否存在及正确。
