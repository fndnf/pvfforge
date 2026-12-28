---
kb_id: "doc_0_1407"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "PVF修改思路-地图篇"
title: "worldmap文件夹，以及UI文件夹"
author: "学院搬运工"
pub_time: "2023-05-07 22:16:34"
views: 1746
replies: 0
---

5，worldmap文件夹，以及UI文件夹

该文件夹略复杂点

首先是常规的*.wdm文件，wdm是worldmap的缩写

以powerstation.wdm为例

[map image]

'WorldMap/Lorien.img' 0 （是选图界面的背景图吗？考虑改掉Lorien吧，数字0的意义不明）

[ui path]

'WorldMap/UI/PowerStation.ui' （选图界面的控件，重要）

[dungeon]

（dungeon副本接口的ID和前置任务要求，原文件的此处为空）

[/dungeon]

[name]

Type:9 Str:15 Type:10 Str:366664 （不管是中文名字还是英文名字都不重要了）

[hell dungeon]

1 （深渊副本，1是啥意思呢？）

[hell quest]

4539 （深渊的前置任务要求）

[/hell quest]

[hell freepass item]

8272 1 8376 1 8247 1 （免费深渊的物品ID和数量）

[/hell freepass item]

[item condition]

3330 （深渊门票的ID）

[/item condition]

需要做的就是：

A，添加副本接口的ID，如

[dungeon]

101 -1 102 -1 103 -1 104 -1（101~104就是四大发电厂的dungeon副本接口ID，-1表示无前置任务要求，行末记得空格）

[/dungeon]

B，确认所添加的dungeon副本接口ID，在dungeon/dungeon.lst是存在的

C，修改深渊前置任务要求，如

[hell quest]

101 （此处的任务ID改成了101，也就是出生后的第一个任务）

[/hell quest]

恶趣味的朋友，也可以把深渊门票改成其他物品的ID，如无色

再来就是UI文件夹里面的*.ui文件

还是以powerstation.ui为例

[ui controls]

...

[/ui controls]

（以上部分的意义可以不用深究）

[ui controls]

'[balloon]' 'IDC_WORLDMAP_BUTTON1' 430 61 1'WorldMap/selectdungeon02.img' 3 1 0 101

[common action]

'Action/worldmap_balloon.act'

[/ui controls]

（看最后一个数字101，是不是很熟悉）

[ui controls]

'[balloon]' 'IDC_WORLDMAP_BUTTON2' 608 240 1'WorldMap/selectdungeon02.img' 3 1 13 102

[common action]

'Action/worldmap_balloon.act'

[/ui controls]

（看最后一个数字102，是不是很熟悉）

[ui controls]

'[balloon]' 'IDC_WORLDMAP_BUTTON3' 630 364 1'WorldMap/selectdungeon02.img' 3 1 6 103

[common action]

'Action/worldmap_balloon.act'

[/ui controls]

（看最后一个数字103，是不是很熟悉）

[ui controls]

'[balloon]' 'IDC_WORLDMAP_BUTTON4' 440 400 1'WorldMap/selectdungeon02.img' 3 1 7 104

[common action]

'Action/worldmap_balloon.act'

[/ui controls]

（看最后一个数字104，是不是很熟悉）

[ui controls]

'[balloon]' 'IDC_WORLDMAP_BUTTON5' 330 364 1'WorldMap/selectdungeon02.img' 3 1 6 522

[common action]

'Action/worldmap_balloon.act'

[/ui controls]

（看最后一个数字522，虾米鬼？回去找dungeon/gungeon.lst，没找到。但是有印象的朋友可能会记得，发电站其实还有个隐藏小地图：能量隔离室。不感兴趣的朋友，这部分可以删了）

[ui controls]

'[switchbox]' 'IDC_WORLDMAP_SWITCHBOX' 400 100 1'WorldMap/selectdungeon02.img' 16 1 2 91 24 3 4 5 6 7 8 9 10 96 97 98 99

[/ui controls]

再来讲解下部分结构

[ui controls]

'[balloon]' 'IDC_WORLDMAP_BUTTON1' 430 61 1'WorldMap/selectdungeon02.img' 3 1 0 101

[common action]

'Action/worldmap_balloon.act'

[/ui controls]

430 61 是副本接口图标的坐标

101就是dungeon副本接口的ID。

如果出现选图界面游戏崩溃的，不妨来这找找原因。
