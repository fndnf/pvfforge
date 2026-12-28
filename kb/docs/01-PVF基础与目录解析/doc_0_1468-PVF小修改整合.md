---
kb_id: "doc_0_1468"
domain: "doc"
domain_name: "技术文档"
topic: "01-PVF基础与目录解析"
category: "【11】其他PVF杂项"
title: "PVF小修改整合"
author: "学院搬运工"
pub_time: "2023-05-10 12:54:30"
views: 2840
replies: 0
---

--------------------------分割线--------------------------

修改骨戒回收

Script.pvf/etc/tw_deleteinvaliditem.etc

[delete item]

24081 骨戒修复回收很简单这里面有台湾禁止出现装备列表白最上面的骨戒

7113 的代码24081改成任务一个没用的代码即可 我一般改为26

30

[/delete item]

[send mail title]

"tw_halgi_delete_reward_title"

[send mail content]

"tw_halgi_delete_reward_content"

--------------------------分割线--------------------------

修改商店卖的物品

Script.pvf/itemshop

找对应商店修改代码

--------------------------分割线--------------------------

修改天空套时装套装属性

equipment/character/partset/rareset.equ

--------------------------分割线--------------------------

修改特殊罐子 8222 7286

stackable/event/ontime

stackable\event\christmas7286>祝福的袖珍罐

--------------------------分割线--------------------------

宝珠修改

stackabil/monstercard

--------------------------分割线--------------------------

修改出APC人偶

 我先说个例子 就说西岚吧，

关于修改出APC人偶，用pvf工具依次打开stackable-professional-puppet-fighter commonrad，然后将最底下的summon apc里的第一个数值替换为1511，至于下面两个数值为等级，改成90

--------------------------分割线--------------------------

金币上限修改

etc/goldlimibylevel.etc

--------------------------分割线--------------------------

修改流动公告的位置

event/event.kor.str

--------------------------分割线--------------------------

怪物物品掉落文件的地址为\etc\worlddrop.etc

--------------------------分割线--------------------------

副职业经验

character\expertjob

--------------------------分割线--------------------------

蛋糕店在PVF路径

event_dnf6thcake.shp
