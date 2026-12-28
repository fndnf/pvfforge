---
kb_id: "doc_0_1505"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "副本"
title: "深渊APC更换"
author: "学院搬运工"
pub_time: "2023-05-11 22:29:06"
views: 1619
replies: 0
---

首先打开副本列表,然后打开副本文件！

[hell dungeon]

 1

[seal door map index]

 60083

[seal door pos]

 3 0

[hit count]

 50 50 50 50 50

[seal door appear rate]

 10

看到这一窜代码！ 60083 就是map列表我们打开！

[special passive object]

 30528 594 301 0 1

 `[hellparty]` 125 25 1 125 25 1 126 25 1 126 25 1 127 25 1 127 25 1 128 25 1 128 25 1 211 20 2 212 20 2 213 20 2 214 20 2 215 20 2

 `[/hellparty]`

[/special passive object]

这一窜代码就是深渊柱子出现得怪物！APC等！

215 20 2 这是一组！三个一组指向目录：etc/hellparty.etc

etc/hellparty.etc

这个是深渊APC控制文件！

 [group index]

 215

 [group]

 `A` 65746 0 65747 0 65750 0 65751 0

 [/group]

这是一组代码。

 [group]

 `A` 65746 0 65747 0 65750 0 65751 0

 [/group]

这里写得是 会出现得APC怪物，不是游戏得APC！

 [group index]

 215

这里就是上面：[hellparty]`

指向得代码段！

这样就OK了！！！ 详细数值直接测试，我没测试！！！
