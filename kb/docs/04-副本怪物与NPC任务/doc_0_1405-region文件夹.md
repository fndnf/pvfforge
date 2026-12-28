---
kb_id: "doc_0_1405"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "PVF修改思路-地图篇"
title: "region文件夹"
author: "学院搬运工"
pub_time: "2023-05-07 22:16:13"
views: 1247
replies: 0
---

3，region文件夹

主要文件都是以rgn作为后缀，也就是region的缩写

以天界的heaven.rgn文件为例

[towns]

6 9 14 （town城镇的ID）

[/towns]

[name]

Type:9 Str:19 'name_0020>天界' （中文名字是啥不重要）

[english name]

Type:9 Str:19 'name_0021>the Heavens' （英文名字是啥不重要）

[minimap]

'MiniMap/heaven.mm'（小地图）

第二行就是town城镇ID，因此要确保

A，ID是正确的。

B，ID在town/town.lst是存在的。

另外还有就是minimap文件夹，里面包含了各大区的小地图（游戏内右上角）。但本人还不确认如何修改！
