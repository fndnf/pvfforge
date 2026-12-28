---
kb_id: "doc_2_0184"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "06_NPC-商店"
title: "NPC解读"
author: ""
pub_time: ""
views: 0
replies: 0
---

# NPC解读

[role]
`[item shop]`//商店
3 
`[secret shop]`//加百利商店
1002 
`[recover stamina]`//恢复虚弱
0 
`[sera shop]`//跳转商城
0 
`[guild]`//创建工会
0 
`[upgrade item]`//强化装备
0 
`[disjoint item]`//增幅装备
0 
`[product item]`//生产商店
17 
`[item storage]`//仓库
0 
`[post box]`//邮箱
0 
`[move town]`//城镇传送
2 
`[convert avatar]`//分解时装
0 
`[genuine damage upgrade]`//锻造
0 
`[play quest movie]`//重播任务视屏
0 
[/role]   var currentpos,timer; function initialize() { timer=setInterval("scrollwindow()",25); } function sc(){ clearInterval(timer); } function scrollwindow() { currentpos=document.body.scrollTop; window.scroll(0,++currentpos); if (currentpos != document.body.scrollTop) clearInterval(timer); } document.onmousedown=sc document.ondblclick=initialize
