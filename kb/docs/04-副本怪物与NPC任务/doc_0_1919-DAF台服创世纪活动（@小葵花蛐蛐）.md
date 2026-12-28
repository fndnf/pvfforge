---
kb_id: "doc_0_1919"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "活动"
title: "DAF台服创世纪活动（@小葵花蛐蛐）"
author: "玲珑"
pub_time: "2023-09-23 12:32:33"
views: 2326
replies: 0
---

DNF台服 创世纪 活动

解析一之开启：

名称：CEcentCreateDnf

活动id：160

参数1：开始时间 - 结束时间（startTime:%2dh AND endTime:%2dh）

参数2：刷新时间（reLoadInterval:%d）

例：如使用GM命令开启 //startevent 160 19 1

则startTime = 19h，endTime = 0h，reLoadInterval = 60 (1分钟)

解析二之数据库参考如下：

奖励：event/tw_creatednf.evt

Tips：若使用部分GM工具开160活动时无法正确填写参数2可到数据库dnf_event_log表里手动操作。

 创世纪活动相关数据库，event_create_charac、event_create_dnf_info、event_create_dnf_user

本活动其他内容交给各位吧友们自行探索研究。

neople官方当初设定参数2为60，即为60*60=3600；1个小时的刷新间隔。

例：如使用GM命令开启 //startevent 160 4864 60则startTime = 0h，endTime = 19h，reLoadInterval = 3600 (1小时)

//startevent 160 4864 60

19:00前无法领取。

大胆尝试，大胆研究。pvf里的奖励day说不定可以7、8、9等等。数据库里的event_day也可以新增多个，只改occtime和rate

综上所诉，

参数1 = 4864（0 - 19点）

参数2 = 60（60 * 60 = 3600；1个小时）

若想与当时neople官方一样开启此活动，就这么填本活动参数1和2即可。

event_day 可以重复写多个，以来自定义时间更新rate，实现实时更新进度条百分比。

附上个小细节

[entry]

[event info]

16024

<23::event_list_tw_130321create_title_01`dnf create event`>

<23::event_list_tw_130321create_title_02`DNF创世纪活动`>

`20130402`

`20130407`

<23::event_list_tw_130321create_text_04`- 与冒险家们一起完成的DNF 6天! 每天都请尽全力达成交付的任务,领取奖励吧。\n- 任务达成时间:每天0点~19点!\n- 任务达成时:每天19点~24点5个小时内会配发当天的奖励！\n- 第1天(4/2)： 今日角色创立总数达1万个\n- 第2天(4/3)： 今日总消耗疲劳度达100万\n- 第3天(4/4)： 今日一般副本总入场数达1万次\n- 第4天(4/5)： 今日总组队游戏次数达4千次\n- 第5天(4/6)： 今日打怪总数达5万次\n- 第6天(4/7)： lucky 7 DAY！ 晚上7点后上线就可领取奖励`>

[/event info]

[link popupwindow type]

`create dnf taiwan event window`02

[/entry]

最终

加完活动重跑五国
