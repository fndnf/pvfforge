---
kb_id: "doc_0_1885"
domain: "doc"
domain_name: "技术文档"
topic: "05-时装外观与客户端资源"
category: "UI界面"
title: "浅谈NPK（@贴吧用户_aCQtZJb）"
author: "学院搬运工"
pub_time: "2023-08-05 10:47:55"
views: 1850
replies: 0
---

NPK里的img就是DNF里的各种图片【人物、技能、界面等等，不多赘述】

韩服，美服，国服新版img有分为v6，v5、v4、v2格式，甚至未知格式。由于台服只支持v2老版本，所以需要转换

但是一个NPK里有大量img，img又分好几种格式，

v6转v2、v5转v2、v4转v2，甚至v2转v2，每种互转都是不同的，

【ARPG8888】【ARPG4444】【ARPG1555】三种不同的颜色格式进一步造成差距

乱转换就造成大量数据冗余，甚至图片缺失

贴吧99.9%的提取素材都是批量转换v2，这就是吧内各个版本单机体积那么大的原因

每种格式单独转换即可解决，比如单独勾选全部v6转v2，然后v5....v4..然而工作量巨大

主要是繁琐还容易眼花，跟玩连连看几个月一样

这里顺便分享一下500时装的不渝婚纱（暗夜使者）图标修复正确路径

婚纱帽

`item/avatar/thief/th_acap.img`594

婚纱腰

`item/avatar/thief/th_abelt.img`526

婚纱鞋

`item/avatar/thief/th_ashoes.img`588

婚纱衣

`item/avatar/thief/th_acoat.img`619

婚纱裙

`item/avatar/thief/th_apants.img`579

婚纱颈

`item/avatar/thief/th_aneck.img`522婚纱发

`item/avatar/thief/th_ahair.img`537

婚纱脸

`item/avatar/thief/th_aface.img`507
