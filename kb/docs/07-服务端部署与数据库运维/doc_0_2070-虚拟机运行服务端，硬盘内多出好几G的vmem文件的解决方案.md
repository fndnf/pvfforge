---
kb_id: "doc_0_2070"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "服务器部署"
title: "虚拟机运行服务端，硬盘内多出好几G的vmem文件的解决方案"
author: "dofwyk"
pub_time: "2024-04-30 08:36:51"
views: 1564
replies: 0
---

本地单机的水友们，每次虚拟机运行服务端时，VMWare会默认为其创建一个虚拟内存文件*.VMEM, 这个文件会影响系统的磁盘性能和寿命，所以最好关闭它。

打开服务端所在的文件夹，找到后缀是.vmx的文件，右键选择打开方式为文本打开。

在打开的文本文件最后一行加上

mainMem.useNamedFile=FALSE

重新启动虚拟机，此后虚拟内存文件就不会再生成了。

vmem文件是快照的一部分，禁用之后可能影响虚拟机的快照功能。

如果常用快照功能，请慎用。

原贴https://tieba.baidu.com/p/8894562912
