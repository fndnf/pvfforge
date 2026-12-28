---
kb_id: "doc_0_1408"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "PVF修改思路-地图篇"
title: "dungeon文件夹"
author: "学院搬运工"
pub_time: "2023-05-07 22:16:42"
views: 1069
replies: 0
---

dungeon文件夹

分为多个文件夹，每个文件夹又包含多个*.dgn文件，dgn是dungeon的缩写

以kohlepowerstation.dgn为例（摘选部分内容）

[minimum required level]

70 （等级要求，这边已经是改过的）

[size]

5 3 （副本房间的格局，横5竖3，注意排序是从0开始）

[greed]

'IIJJFFNNEE

LLOOAALLMM

CCDDFFHHGG'

（副本房间的连接顺序，请参考http://tieba.baidu.com/p/4069218170）

[map specification]

1 0 18001 （横1竖0，副本房间的ID是18001）

[boss map specification]

4 1 18008（boss的副本房间为横4竖1，副本房间的ID是18008）

[start map]

0 0 0 1 0 2（起始点的副本房间坐标，表明可能是0 0或者0 1或者0 2）

[hell dungeon]

1

[seal door map index]

60067

[seal door pos]

4 0

（深渊boss的副本房间ID 60067和坐标4 0）

请确保各个副本房间ID在map/map.lst是存在的。
