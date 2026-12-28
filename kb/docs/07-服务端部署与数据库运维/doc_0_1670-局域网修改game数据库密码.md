---
kb_id: "doc_0_1670"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "数据库相关"
title: "局域网修改game数据库密码"
author: "学院搬运工"
pub_time: "2023-05-16 22:05:17"
views: 2876
replies: 0
---

by:飞起来吧小童

http://tieba.baidu.com/p/4128956448

首先我们打开navicat

右键console

开始输入

复制下面直接粘贴

use mysql;

update user set password=password("你的密码字母+数字")where user="game";

flush privileges;

看路径，这张表上的密码全部改成你修改后的密码，等会我发密码对照表的照片，你们可以下载我们台服架设的修改宝典，里面有

继续，修改服务端里面的文件。

再修改其他文件夹

特别是我们cain里面也要修改噢！开了几个频道修改几个就好了。。。

修改完成后重启服务端。就OK啦。该修改的地方一定要修改！！！
