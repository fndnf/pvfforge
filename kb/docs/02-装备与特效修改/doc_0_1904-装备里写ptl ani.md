---
kb_id: "doc_0_1904"
domain: "doc"
domain_name: "技术文档"
topic: "02-装备与特效修改"
category: "【2】装备修改"
title: "装备里写ptl ani"
author: "学院搬运工"
pub_time: "2023-09-12 15:37:52"
views: 1277
replies: 0
---

效果在地图中触发
[particle]
`same position`
`Character/Common/Particle/rare5.ptl`
0 0 100
[/particle]

效果在城镇中触发，跟随角色并且转身
增加一个ani
[attach target]
`delegator`
[attach target]
`target`

//效果
[option]
`floor`
`apply custom color`
`sync speed`
`copy horizon`
`copy vertical`
`resize`

[/option]

坐标
[attach pos]//最上
`middle`
[attach pos]//中间
`top`
[attach pos]//最底下
`bottom`

图层 -1身后 1身前
[index]
1

完整ani
[effect]

[type]
`animation`

[attach pos]
`top`

[index]
1
[option]
`apply custom color`
`sync speed`

[/option]

[module]
`[room list]`

[/module]

[file name]
`Character/Common/Animation/go2.ani`

[/effect]
