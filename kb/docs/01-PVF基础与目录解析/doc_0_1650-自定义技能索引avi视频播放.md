---
kb_id: "doc_0_1650"
domain: "doc"
domain_name: "技术文档"
topic: "01-PVF基础与目录解析"
category: "【11】其他PVF杂项"
title: "自定义技能索引avi视频播放"
author: "玲珑"
pub_time: "2023-05-15 18:37:01"
views: 698
replies: 0
---

游戏执行某函数得出此路径：

Video/Swordman/NormalWaveEx123.avi

综上所述：

技能skl文件名称就是视频名称，至于前面的”Video/Swordman“路径不用管它。

例：加男鬼的技能视频，就丢 “Video\Swordman” 里。

路径生成方法："Swordman/NormalWaveEx123.skl" -> Video/Swordman/NormalWaveEx123.avi

宝子们，注意大小写一致喔。

Video/%s.avi
