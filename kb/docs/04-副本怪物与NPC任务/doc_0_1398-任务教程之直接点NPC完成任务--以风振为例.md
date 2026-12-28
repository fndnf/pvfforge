---
kb_id: "doc_0_1398"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "【7】任务修改"
title: "任务教程之直接点NPC完成任务--以风振为例"
author: "学院搬运工"
pub_time: "2023-05-07 22:10:18"
views: 1992
replies: 0
---

By:压杆由

任务教程之直接点npc完成任务--以风振为例

 之前考虑不周，疏忽了抱歉了。下面上教程：

我们先稍微了解下，任务结构：

#PVF_File

[grade]

`[epic]`

[difficulty]

`O`

[gold multiple]

10

[npc index]

1

[complete npc index]

6

[job]

`[all]`

[grow type]

-1

[level]

3 99

[pre required quest]

4301

[/pre requiredquest]

[job message]

1

[quest point]

2

[go guide]

2 0 6 -1 `[bottom]`

[type]

`[meetnpc]`完成任务方式

[sub type]

-1

int data]任务需求

6 对话的npc

[/int data]

上面得就是直接找风振完成人物的代码了：

上图是风振任务的路径，以防万一 最好用工具直接复制里面的语句就好 复制

[type]

`[meetnpc]`

[sub type]

-1

int data]

6

[/int data]

这一段就好了

 简单来说呢，就是替换语句，把任务语句替换成可直接完成的语句就行了。

再简单点就是复制粘贴，没什么技巧可言。

 但是由于任务文件比较多，所以这种工做还是适合有耐心的人去做的。所以嘛，看看就好 不喜勿喷 我只是给你们一个思路罢了 也许会有更好的办法。

 由于写教程也要花时间的，要截图要整理，所以，以后的话，一天最多出一到两个教程。明天可能出个改觉醒任务 直接一个无色就完成觉醒任务的教程 不知道有没有人出过了

 另外，教程如果有什么不妥的地方可以指出来，我会努力改进的，或者对教程有什么建议的也可以说出来，我写的东西只是基于我自己个人的理解，有时候难免也会出错，所以教程也不一定会有多好，这点还请大家谅解！
