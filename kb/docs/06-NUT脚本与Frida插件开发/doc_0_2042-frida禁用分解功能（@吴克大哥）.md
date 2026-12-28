---
kb_id: "doc_0_2042"
domain: "doc"
domain_name: "技术文档"
topic: "06-NUT脚本与Frida插件开发"
category: "frida插件"
title: "frida禁用分解功能（@吴克大哥）"
author: "学院搬运工"
pub_time: "2024-04-10 16:38:58"
views: 1292
replies: 0
---

Interceptor.attach(ptr(0x081FA0F6),{//禁用分解功能
onLeave: function(retval) {
retval.replace(19)
}
});
