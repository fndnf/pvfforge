---
kb_id: "doc_0_2052"
domain: "doc"
domain_name: "技术文档"
topic: "05-时装外观与客户端资源"
category: "ACT"
title: "act简单解析"
author: "玲珑"
pub_time: "2024-04-20 15:06:47"
views: 1652
replies: 0
---

1.修炼场在洛兰
2.如果不显示地图把这两个npk放入impk2

act简单教学
Script\monster\new_goblin\action\Throw.act解压出来

//////////////////////////////////////////////////////投掷的动作
#PVF_File

[MOTION]
 [BASE ANI]
 `../animation/Throw.ani` //调用的ani动画
 [SOUND]
 `THROW_STONE` 0 //音频指向，audio.xml列表
 SOUND]

 [SPEECH] //怪物说话，记得用繁体输入，简体会乱码
 `打死你個白嫖怪！ `1 33
 `嚶嚶嚶` 2 33
 `還不跟我學習？ 3 33
 [/SPEECH]

[/MOTION]

[TRIGGER] //触发器头部
 [FRAME] //帧数检查 第二帧执行
 2 2
 [DO BEHAVIOR]
 [ME] //触发器序列号
 0
[/TRIGGER] //触发器尾部

[BEHAVIOR] //行为头

[CREATE PASSIVEOBJECT] //特效创建头部

[INDEX]
 8636 //特效编号 可以改成其他试试 列表在Script\passiveobject\passiveobject.lst
[PARTICLE FILENAME]
 `../Particle/speed.ptl` //特效移动轨迹文件 不用则删除

[LEVEL] //特效等级 可以无视
 60
[POS]
 100 0 0 //xyz的坐标
[/CREATE PASSIVEOBJECT] //特效创建尾部

 //如果想要多个特效，并排写到里面去

[/BEHAVIOR] ////行为尾
