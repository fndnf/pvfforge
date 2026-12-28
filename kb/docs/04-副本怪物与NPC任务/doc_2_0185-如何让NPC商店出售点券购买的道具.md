---
kb_id: "doc_2_0185"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "06_NPC-商店"
title: "如何让NPC商店出售点券购买的道具"
author: ""
pub_time: ""
views: 0
replies: 0
---

# 如何让NPC商店出售点券购买的道具

也非常简单！

把道具主文件中，原来的购买条件代码改为点券出售即可。

例如，金币购买代码是

[price]

    20000

那么改成点券购买，代码就是

[cash]

   20000

就可以了。
var currentpos,timer; function initialize() { timer=setInterval("scrollwindow()",25); } function sc(){ clearInterval(timer); } function scrollwindow() { currentpos=document.body.scrollTop; window.scroll(0,++currentpos); if (currentpos != document.body.scrollTop) clearInterval(timer); } document.onmousedown=sc document.ondblclick=initialize  var currentpos,timer; function initialize() { timer=setInterval("scrollwindow()",25); } function sc(){ clearInterval(timer); } function scrollwindow() { currentpos=document.body.scrollTop; window.scroll(0,++currentpos); if (currentpos != document.body.scrollTop) clearInterval(timer); } document.onmousedown=sc document.ondblclick=initialize
