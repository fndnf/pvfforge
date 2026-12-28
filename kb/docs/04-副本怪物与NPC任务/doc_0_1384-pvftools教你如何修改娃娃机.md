---
kb_id: "doc_0_1384"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "【6】NPC-商店/商城"
title: "pvftools教你如何修改娃娃机"
author: "学院搬运工"
pub_time: "2023-05-07 21:55:33"
views: 881
replies: 0
---

By:mnbv1775

首先打开PVF TOOLS

找到etc/craneminigameitem.etc 这个文件

[item]

102000045

[cnt]

1

[viewRatio]

1.06

[pickRatio]

3

[/item]

可以看到有这么一串代码

代表的是什么呢

[item]

102000045 (出现的物品ID)

[cnt]

1 (不明 应该是是否出现的参数)

[viewRatio]

1.06 (视线比例 应该就是 抓取的范围 就是能不能抓到 而不是能不能抓上来)

[pickRatio]

3 (抓取几率 能不能抓上来)

[/item]

然后大家就可以修改拉
