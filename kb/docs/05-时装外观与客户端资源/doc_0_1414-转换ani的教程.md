---
kb_id: "doc_0_1414"
domain: "doc"
domain_name: "技术文档"
topic: "05-时装外观与客户端资源"
category: "ANI"
title: "转换ani的教程"
author: "学院搬运工"
pub_time: "2023-05-07 22:20:18"
views: 1218
replies: 0
---

By:蓝颜情怀

http://tieba.baidu.com/p/4190286513

准备工具：

Uedit32.exe

PVFTool.exe

70版的未解码ANI文件

85版的PVF文件。

这里，我先以简单的ANI为例子：

打开 ui/aura/aura_accepted.ani

我们看见就几行语句，就他吧

同时，我们用工具，解压70版本的二进制文件。用Uedit32.exe 打开

下面，来给大家讲一下，70版次文件这些数字代表的意思

到这里，我们把

[LOOP]

1

[FRAME MAX]

1

还有IMG文件名讲解完成

下面，开始讲

[FRAME000]

[IMAGE]

`Interface2/aura/aura_ui.img`

1

[IMAGE POS]

00

[DELAY]

1000

此文件是算是最简单的文件了。

如果大家对此文件感兴趣，可以移步到 pvfba 与我交流。

伸一次手，attack box和damage box怎么解读，比如

[ATTACK BOX]

21 -15 27 46 30 69

求解答，拜谢拜谢

 蓝颜情怀: [ATTACK BOX] 对应ID为0xF [ATTACK BOX] 21 -15 27 46 30 69 对应数据：0F 00 15 00 00 00 F1 FF FF FF 1B 00 00 00 2E 00 00 00 1e 00 00 00 45 00 00 00

吴克大哥：notepad++装个HEX插件也可以
