---
kb_id: "doc_0_1383"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "【6】NPC-商店/商城"
title: "如何更改NPC的分页"
author: "学院搬运工"
pub_time: "2023-05-07 21:55:09"
views: 830
replies: 0
---

By:mnbv1775

首先在itemshop/itemshop.kor.str文件下

能找到如此一串代码

tab_name_weapon>武器

tab_name_armor>防具

tab_name_accessory>首飾

tab_name_stackable>消耗品

tab_name_material>材料

tab_name_swordman>鬼劍士

tab_name_fighter>格鬥家

tab_name_gunner>槍手

tab_name_mage>魔法師

tab_name_priest>聖職者

tab_name_at_gunner>女神槍手

tab_name_thief>盜賊

tab_name_etc>其他

tab_name_account>帳號綁定

tab_name_limited>活動1

tab_name_event>活動2

tab_name_unique>獨特

tab_name_shop>商店

这就是商店的分页名称

我们将 tab_name_huanggu>荒古 添加进去

然后ctrl+S保存

然后比如我现在要在歌兰蒂斯这里 添加荒古的分页

打开文件itemshop/equipmentshop15.shp

[tab name]

<5::tab_name_etc`其他`>

<5::tab_name_huanggu``>

[/tab name]

将这一串代码加入到文件如下位置

然后在出售物品的位置 添加-2 就是分页了 -2前面是 是前一页 -2后面是 是后一页

修改成功后 替换服务端 重启 进游戏就能看到效果了
