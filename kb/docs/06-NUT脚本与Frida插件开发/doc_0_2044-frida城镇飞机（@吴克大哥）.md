---
kb_id: "doc_0_2044"
domain: "doc"
domain_name: "技术文档"
topic: "06-NUT脚本与Frida插件开发"
category: "frida插件"
title: "frida城镇飞机（@吴克大哥）"
author: "学院搬运工"
pub_time: "2024-04-10 16:40:22"
views: 1594
replies: 0
---

function fly(user){
var town = 1;//艾尔文防线
//var town = CUserCharacInfo_getCurCharacVill(user);//取角色当前城镇
var area = 2;//指定map
var x = 500;
var y = 250;
move_area(G_GameWorld(),user,town,area,x,y,0,0,0,0,0);
}
//----- (086C7192) signed int __cdecl GameWorld::move_area(GameWorld *this, CUser *a2, CHackLog_InvalidAreaMove *a3, int a4, int a5, int a6, int a7, bool a8, int a9, int a10, int a11)
var move_area = new NativeFunction(ptr(0x086C5A84), 'int', ['pointer','pointer','int', 'int', 'int', 'int', 'int', 'bool', 'int', 'int', 'int'], { "abi": "sysv" });
