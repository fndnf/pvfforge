---
kb_id: "doc_0_2006"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "问题解决列表"
title: "解决服务器炸core问题"
author: "学院搬运工"
pub_time: "2023-12-20 16:10:59"
views: 1664
replies: 2
---

1.双击打开 root/run文件

2.删除以下进程：

gunnersvr

secagent

zergsvr

备注：有的只有这三个其中一个或者两个 有就删了就行。

3.保存并重跑五国。

不确定是否有效。目前结果是没有出现core文件炸频道现象、 dp frida tool 三个插件都挂载运行。
