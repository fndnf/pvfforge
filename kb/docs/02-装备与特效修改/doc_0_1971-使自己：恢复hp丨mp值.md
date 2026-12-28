---
kb_id: "doc_0_1971"
domain: "doc"
domain_name: "技术文档"
topic: "02-装备与特效修改"
category: "装备附加效果"
title: "使自己：恢复hp丨mp值"
author: "玲珑"
pub_time: "2023-10-08 22:59:52"
views: 337
replies: 0
---

[explain]

攻击时，以1%%的机率恢复自身234点HP。 攻击时，以5%%的机率使自身恢复678点MP。

[if]
 [cooltime]
 15000
 [attack success]
 1
[/if]

[then]
 [target]
 `myself` -1
 [probability]
 1
 [restore]
 `hp`
 `+` 234 0
[/then]

[if]
 [cooltime]
 15000
 [attack success]
 1
[/if]

[then]
 [target]
 `myself` -1
 [probability]
 5
 [restore]
 `mp`
 `+` 678 0
[/then]
