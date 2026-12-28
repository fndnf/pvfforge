---
kb_id: "doc_0_1774"
domain: "doc"
domain_name: "技术文档"
topic: "06-NUT脚本与Frida插件开发"
category: "NUT"
title: "新手手把手添加ZateL佬Nut入门技能教程"
author: "学院搬运工"
pub_time: "2023-07-05 12:41:10"
views: 2419
replies: 0
---

（老手请绕过）

此教程使用ZateL脚本添加技能过程

1、添加技能

首先需要编写技能文件

然后添加技能文件加上对应编号

最后在技能树上显示

没有设置NUT的话技能可以学,但是进图是灰色的

第二添加NUT

大部分萌新灰技能，冲突，各种bug就出在这里

ZateL佬的两个文件分别是执行文件和状态数据文件（我的理解）

[zskill00.nut]判断是否执行动作，添加状态等等

[thief_header.nut]申明技能状态、技能编号、ANI指向编号、ATK指向编号

添加到thief_load_state.nut

保存上传跑五国技能可以用了

技能执行文件细节

状态数据文件细节

使用成功

有用的评论

 憨批老王: 楼主有研究过如何在空中放技能吗
 冰泪空: 回复 憨批老王 :最近才研究的，没太深入
 憨批老王: 我目前卡在这了，怎么写都没法在空中点亮技能

 Elesc: 回复 憨批老王 :local skill = sq_GetSkill(obj, 101);//获取技能编号101 skill.setCommandEnable(true);//设置技能点亮101 再加个Z轴判断大于0就行了了，加在 procAppend里

 nut可以本地运行，不需要跑五国的。
