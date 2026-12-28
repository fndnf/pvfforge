---
kb_id: "doc_0_1966"
domain: "doc"
domain_name: "技术文档"
topic: "02-装备与特效修改"
category: "装备附加效果"
title: "使敌人：驱散增益buff"
author: "玲珑"
pub_time: "2023-10-08 22:58:23"
views: 277
replies: 0
---

[basic explain]

攻击时，以2%%的机率使敌人进入眩晕状态。 攻击时，以2%%的机率使出现驱散效果。

[detail explain]

攻击时以2%%的机率让敌人2秒内陷入气绝状态。 (若敌人高于Lv65，则减少进入异常状态的机率和效果；反之，则增加机率和效果。) 攻击时，有2%%的机率驱散敌人身上的所有有益状态和Buff。

[if]
 [cooltime]
 4000
 [attack success]
 1
[/if]

[then]
 [target]
 `enemy` -1
 [duration]
 2000
 [reduce duration to human armor at pvp module]
 50
 [probability]
 2
 [reduce probability to human armor at pvp module]
 80
 [active status]
 `stun` 65
[/then]

[if]
 [cooltime]
 10000
 [attack success]
 1
[/if]

[then]
 [target]
 `enemy` -1
 [probability]
 2
 [disenchant]
 1
[/then]
