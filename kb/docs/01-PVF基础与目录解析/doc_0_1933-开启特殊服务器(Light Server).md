---
kb_id: "doc_0_1933"
domain: "doc"
domain_name: "技术文档"
topic: "01-PVF基础与目录解析"
category: "【11】其他PVF杂项"
title: "开启特殊服务器(Light Server)"
author: "学院搬运工"
pub_time: "2023-10-08 11:05:29"
views: 1046
replies: 0
---

路径：etc/serverparameter.etc

修改[light server no]词条下为自己的频道id。

↓例如写为↓

[light server no]
 3
[/light server no]

就是开启希洛克服务器为Light Server。

上传PVF，重新Run。看到打印出 - Light Server Mode start! 即开启成功。

开启后会有回城免虚弱等其他特殊效果。

例如：etc/etcparameter.etc下可单独设定此Light Server服务器怪物强度。

[light server no]
1 2 3 4 5 6 7 8
[/light server no]

这么写可DIY开多个对应id的服务器。

将属性1.0全部上调到5.0后，普通怪物移动速度，平A伤害等等全部明显提高了。碰俺一下就掉了一半的HP！

来自[light server notice]的设定时间提示。

大概是NEOPLE的青少年模式

[light server monster move speed] 1.0// 라이트 서버 몬스터 이동 속도 비율
[light server monster attack speed] 1.0// 라이트 서버 몬스터 공격 속도 비율
[light server monster hitrecovery] 1.0 // 라이트 서버 몬스터 히트 리커버리 비율
[light server monster hpmax] 1.0// 라이트 서버 몬스터 HP Max 비율
[light server monster physical attack] 1.0// 라이트 서버 몬스터 물리 공격력 비율
[light server monster physical defence] 1.0// 라이트 서버 몬스터 물리 방어력 비율
[light server monster magical attack] 1.0// 라이트 서버 몬스터 마법 공격력 비율
[light server monster magical defence] 1.0// 라이트 서버 몬스터 마법 방어력 비율

——————————————————————————-@❀小葵花蛐蛐❀
