---
kb_id: "doc_0_1781"
domain: "doc"
domain_name: "技术文档"
topic: "01-PVF基础与目录解析"
category: "【11】其他PVF杂项"
title: "简单四步教你DIY称号图标和动画效果（@绮陌敛香尘）"
author: "学院搬运工"
pub_time: "2023-07-06 16:00:05"
views: 1111
replies: 1
---

工欲善其事，必先利其器。

需要准备的工具有：pvfExtractor v2.0.6 、DNF Extractor

—————————————————————————————

第一步：打开pvfExtractor v2.0.6，寻找你需要修改的称号，楼主这里拿最开始就能获得的称号 —

怪物猎杀者，来进行演示。

怪物猎杀者路径如图，代码为26596。

—————————————————————————————

第二步：在当前页面内找到 [icon] 和 [custom animation] 这两个标签，[icon] 标签指向该物品的图标文件。

[custom animation] 标签指向该称号的动画效果。

如图所示，[iocn] 标签指向了“sprite_item_title.npk”这个文件内的title子文件的编号为95的贴图。

我们打开DNF Extractor，在最下方搜索title。

找到title文件，点开，右侧寻找95号贴图，这个牛头就是怪物猎杀者的图标。

————————————————————————

第三步：知道了 [icon] 标签的指向，照葫芦画瓢，先在pvf内查看怪物猎杀者的[custom animation]

标签指向，就是这一段字符 — ”beast_slayer“，然后我们继续在DNF Extractor刚刚的页面搜索。

找到了怪物猎杀者的称号动画。

————————————————————————

第四步：如何替换称号动画呢？两种办法：

1.在pvf内修改 [custom animation] 标签的指向，比如你想要修改怪物猎杀者这个动画为龙之挑战，

那么你只需要知道龙之挑战的文件名字即可，假设龙之挑战的文件名为kill_dragon.img，在pvf内把

怪物猎杀者的 ”beast_slayer“ 修改为 ”kill_dragon“ 即可。

2.如果你能熟练运用DNFex这个软件，你也可以在ex内替换怪物猎杀者的动画为龙之挑战的动画即可。

教程结束，感谢阅览。
