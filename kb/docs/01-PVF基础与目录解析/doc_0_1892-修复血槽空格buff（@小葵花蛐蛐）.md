---
kb_id: "doc_0_1892"
domain: "doc"
domain_name: "技术文档"
topic: "01-PVF基础与目录解析"
category: "【11】其他PVF杂项"
title: "修复血槽空格buff（@小葵花蛐蛐）"
author: "学院搬运工"
pub_time: "2023-08-05 12:00:13"
views: 1370
replies: 1
---

Naked void make_buffIcon()
{
_asm {
cmp eax, 153 //sub_4B2CD0 default:153 空白buff 编号
je label1
mov ecx, [ebp + 0xC]
cmp eax, [ecx + 0x8]
push 0x004C895D
ret
label1 :
mov eax, 0x004C89A1
jmp eax
}
}

WriteJmpCode((void*)0x004C8957, &make_buffIcon);

同理，使用大地球仪等消耗品道具或装备等其他行为触发此类空格buff都可以解决。

Tips：本贴及之前所有帖子内容仅作参考
