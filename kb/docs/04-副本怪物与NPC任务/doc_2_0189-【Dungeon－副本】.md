---
kb_id: "doc_2_0189"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "08_地图城镇修改"
title: "【Dungeon－副本】"
author: ""
pub_time: ""
views: 0
replies: 0
---

# 【Dungeon－副本】

 var currentpos,timer; function initialize() { timer=setInterval("scrollwindow()",25); } function sc(){ clearInterval(timer); } function scrollwindow() { currentpos=document.body.scrollTop; window.scroll(0,++currentpos); if (currentpos != document.body.scrollTop) clearInterval(timer); } document.onmousedown=sc document.ondblclick=initialize
