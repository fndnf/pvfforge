---
kb_id: "doc_0_1770"
domain: "doc"
domain_name: "技术文档"
topic: "01-PVF基础与目录解析"
category: "【11】其他PVF杂项"
title: "ahk连发源码（@梦太晓）"
author: "学院搬运工"
pub_time: "2023-07-05 09:53:09"
views: 812
replies: 0
---

今天发个ahk连发源码吧，我自己一边码字和一边游戏开着连发老是给我跳连发，去找到了这个源码，写了个只在dnf.exe生效的连发，切QQ打字的时候不用手动关闭连发
----------------------------------------------分割线以下是源码，黑线是分隔符，已经注释掉了不用删
~Pause::Pause ;//暂停
~End:: ;//挂起热键
Suspend
Return
#IfWinActive ahk_exe DNF.exe ;//只在dnf生效
SetStoreCapslockMode, off ;//忽略大小写生效
;▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂
$j:: ;//j改成你连发的那个键
Loop
{
If Not GetKeyState("j", "P") ;//j改成你连发的那个键
Break
Send {j Down} ;//j改成你连发的那个键
Sleep 20
Send {j Up} ;//j改成你连发的那个键
Sleep 20
}
Return ;
;▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂▂
