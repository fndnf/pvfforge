---
kb_id: "doc_2_0201"
domain: "doc"
domain_name: "技术文档"
topic: "05-时装外观与客户端资源"
category: "12_高级教程"
title: "ANI解读"
author: ""
pub_time: ""
views: 0
replies: 0
---

# ANI解读


最后备注一下：新增称号需要重命名一个ani不要用原来的ani名称来导入。这样就会出现原有ani关联的文件出错。倒是播放出红叉。(原理跟新增装备是一样的。新增不能跟原有的文件名冲突，点到为止。多说无益)
      EQU或者其他格式填写格式理解
     目录\子目录\子目录\子目录\abcdefg.ani（PVF指向填写！！与NPK文件内相对于img文件的ani）
     目录\子目录\abcdefg.img（NPK内与ani文件相对于的img文件）
 导入导出遵循从哪来回哪去的原则。大神们你懂的！ var currentpos,timer; function initialize() { timer=setInterval("scrollwindow()",25); } function sc(){ clearInterval(timer); } function scrollwindow() { currentpos=document.body.scrollTop; window.scroll(0,++currentpos); if (currentpos != document.body.scrollTop) clearInterval(timer); } document.onmousedown=sc document.ondblclick=initialize  var currentpos,timer; function initialize() { timer=setInterval("scrollwindow()",25); } function sc(){ clearInterval(timer); } function scrollwindow() { currentpos=document.body.scrollTop; window.scroll(0,++currentpos); if (currentpos != document.body.scrollTop) clearInterval(timer); } document.onmousedown=sc document.ondblclick=initialize
