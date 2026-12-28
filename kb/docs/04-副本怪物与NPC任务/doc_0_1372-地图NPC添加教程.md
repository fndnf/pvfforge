---
kb_id: "doc_0_1372"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "【6】NPC-商店/商城"
title: "地图NPC添加教程"
author: "学院搬运工"
pub_time: "2023-05-07 21:39:21"
views: 2545
replies: 0
---

by:変熊大叔

http://tieba.baidu.com/p/4101844359

思路是这个样子的。

首先找到town文件夹，打开town.lst文件。

这里以1为例，1是艾尔文防线。然后我们打开该文件夹中Elvengard.twn文件。

由此得到我们所需要的城镇地图文件及路径，Elvengard/Elvengard.map。

进入map\elvengard，打开Elvengard.map文件。找到下图中NPC的代码：

这时我们就得到了8号NPC土罐，坐标为从左边开始1335，高173，0我也不知道。

1号NPC林纳斯，坐标从左边开始445，高186。

因为我没办法使用Decrypt，所以这里使用SuperPVF来更改。

找到MAP项展开

再找到艾尔文防线的文件夹并展开，并双击它。

找到NPC参数，添加红框中想要添加的数据。

添加完毕之后，再往下拉，这里很重要，很重要，很重要

重要的话要说三遍。

在底下还有个NPC参数，数据要与上面一致，不然替换之后会不出五国。

剩下的就只有【编译明文】-【更新封包】了，接着替换两端就完成了。

至此教程结果。
