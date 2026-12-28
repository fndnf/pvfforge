---
kb_id: "doc_0_2158"
domain: "doc"
domain_name: "技术文档"
topic: "03-技能与职业数据"
category: "【4】技能修改"
title: "关于技能变大的pvf修改"
author: "染子"
pub_time: "2025-11-20 22:21:20"
views: 2332
replies: 29
---

有些技能带的静态技能有变大范围的，有些技能没有变大范围的怎么让他变大呢，

首先 找到他的动画 etc/skillpreload.etc一般在这个路径 搜你技能名字，以魔道的魔道酸雨云为例

etc/skillpreload.etc在此路径搜acidcloud 会出来一下技能ani

 `Character/Mage/Effect/Animation/AcidCloud/fail_d.ani`

 `Character/Mage/Effect/Animation/AcidCloud/fail_n.ani`

 `Character/Mage/Effect/Animation/AcidCloud/great_d.ani`

 `Character/Mage/Effect/Animation/AcidCloud/great_n.ani`

 `Character/Mage/Effect/Animation/AcidCloud/success_d.ani`

 `Character/Mage/Effect/Animation/AcidCloud/success_n.ani`

 `PassiveObject/Character/Mage/Animation/AcidCloud/cloud.ani`

 `PassiveObject/Character/Mage/Animation/AcidCloud/start.ani`

 `PassiveObject/Character/Mage/Animation/AcidCloud/start_cloud.ani`

挨个查看后，找到他的基本，模型 `PassiveObject/Character/Mage/Animation/AcidCloud/cloud.ani`

打开此ani

 [FRAME000]

 [IMAGE]

 `Character/Mage/Effect/AcidCloud/cloud.img`

 0

 [IMAGE POS]

 -196 -102

 [DELAY]

 120

 [ATTACK BOX]

 -175 -60 -437 350 120 480

这是他的指向贴图，在这里随便找到地方加上一个变大词条就行了

 [IMAGE RATE]

 3 3

变成

[FRAME000]

 [IMAGE]

 `Character/Mage/Effect/AcidCloud/cloud.img`

 0

 [IMAGE POS]

 -196 -102

 [IMAGE RATE]

 3 3

 [DELAY]

 120

 [ATTACK BOX]

 -175 -60 -437 350 120 480

这是填几就是几倍大小，我这是3倍大小 ，每个都得加 这样魔道这个酸雨就可以变大了

以下是最初的大小

这是改了三倍的大小

后续不同 欢迎其他人员指正 ，这只针对没有静态，动态范围的技能

 打赏

 点赞

 🎁 打赏记录

 打赏人数 4
