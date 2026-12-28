---
kb_id: "doc_0_2130"
domain: "doc"
domain_name: "技术文档"
topic: "03-技能与职业数据"
category: "appendage相关"
title: "关于APD给装备装载buff的方法"
author: "大大的晓"
pub_time: "2025-07-02 17:17:12"
views: 1223
replies: 16
---

我们都知道，可以在装备写上 [appendage]，词条来让装备者挂载上一个buff，这个buff是通过在APD文件里撰写的，涉及技能、霸体之类的玩法。

那么同样，可以做一个空白的插件apd文件，写法如下：

#PVF_File

[type]

 `dummy`

[duration]

 5000

[buff]

 0

[icon image]

 `` 0

[max overlap]

 1

[int data]

[/int data]

[string data]

[/string data]

[float data]

[/float data]

=================

完成lst的注册后，我们通过 [appendage]代码，实现某种功能。

假设我们要做一个状态插件，举例起名状态为[超频]，APD注册的序号是110，然后条件是未命中敌人时，获得[超频]

就可以这样写：

（触发间隔8秒，持续时间5秒，可以加 [passive object]词条，为触发这个状态做一个特效）

[if]

 [attack condition]

 `stuck`

 [attack success]

 2

 [cooltime]

 8000

[/if]

[then]

 [target]

 `myself` -1

 [probability]

 100

 [equipment duration]

 5000

 [appendage]

 110

[/then]

=====

综上，我们拥有了[超频]这个buff了，但此时装备者虽然能通过条件获得这个buff，但这个buff是什么都没有的，空的

然后我们需要一个词条。[my appendage]，写入[if]里，实现在拥有这个buff时，会触发什么效果

触发的内容千奇百怪，各位可以自己脑补组装。
