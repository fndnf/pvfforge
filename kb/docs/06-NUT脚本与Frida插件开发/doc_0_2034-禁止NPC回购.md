---
kb_id: "doc_0_2034"
domain: "doc"
domain_name: "技术文档"
topic: "06-NUT脚本与Frida插件开发"
category: "frida插件"
title: "禁止NPC回购"
author: "木青"
pub_time: "2024-03-26 01:13:49"
views: 1475
replies: 1
---

function disable_redeem_item()
{
 Interceptor.attach(ptr(0x85F7C04), {
 onEnter: function (args) {
 //console.log("disable_redeem_item ="+ args)

 },
 onLeave: function (retval) {
 var returnValue = retval.toInt32();
 console.log("Return Value = "+returnValue);
 retval.replace(1);
 }
 });
}

更新：用这个CItem::IsBanRedeemItem(void) 085F7BE0 更对一点 不过不影响 上面这个也能用
