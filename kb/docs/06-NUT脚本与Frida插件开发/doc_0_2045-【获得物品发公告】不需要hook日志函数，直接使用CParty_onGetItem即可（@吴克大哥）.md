---
kb_id: "doc_0_2045"
domain: "doc"
domain_name: "技术文档"
topic: "06-NUT脚本与Frida插件开发"
category: "frida插件"
title: "【获得物品发公告】不需要hook日志函数，直接使用CParty::_onGetItem即可（@吴克大哥）"
author: "学院搬运工"
pub_time: "2024-04-10 16:41:42"
views: 1598
replies: 0
---

Interceptor.attach(ptr(0x085B949C), {
onEnter: function(args) {
//char __cdecl CParty::_onGetItem(CParty *this, CUser *a2, unsigned int a3, unsigned int a4)
var user = args[1];
var item_id = args[2].toInt32()
var num = args[3].toInt32()
var charac_name = api_CUserCharacInfo_getCurCharacName(user);
var item_name = api_CItem_getItemName(item_id);
api_GameWorld_SendNotiPacketMessage('恭喜「' + charac_name + '」爆出了传说中的[' + item_name + ']' + num + '个！', 14);

},
onLeave: function(retval) {
}
});
其他的和hook日志的写法一样，这是捡起道具时的，更标准一些。
