---
kb_id: "doc_0_1993"
domain: "doc"
domain_name: "技术文档"
topic: "05-时装外观与客户端资源"
category: "【9】时装修改"
title: "男女鬼武器外观同步（@Faker）"
author: "学院搬运工"
pub_time: "2023-12-20 15:28:25"
views: 966
replies: 0
---

正则方式一键替换即可！

可以同步90%以上的武器 还有10%可以参考这个写法 基本都是同步的 如 成长型武器 写法不一样 单独在重新写一下就好了

女鬼剑武器外观 男女鬼武器同步N++批量 正则表达式 替换 重新撸了一下代码

//光剑

(\[animation job\]\r\n)(`\[swordman\]`\r\n\r\n)(\[variation\]\r\n.*\r\n\r\n)(\[layer variation\]\r\n2791\r\n`beamswdc1`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`\r\n\r\n\[layer variation\]\r\n2792\r\n`beamswdc2`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`\r\n\r\n\[layer variation\]\r\n651\r\n`beamswdb1`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`\r\n\r\n\[layer variation\]\r\n652\r\n`beamswdb2`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`)

(\1)(\2)(\3)(\4)(\r\n\1\r\n`[creator mage]`\r\n)(\r\n\3\r\n[layer variation]\r\n2151\r\n`at_beamswda1`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n2152\r\n`at_beamswda2`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n651\r\n`at_beamswdb1`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n652\r\n`at_beamswdb2`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n1350\r\n`at_beamswdx`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`)

//钝器

(\[animation job\]\r\n)(`\[swordman\]`\r\n\r\n)(\[variation\]\r\n.*\r\n\r\n)(\[layer variation\]\r\n2790\r\n`clubc`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`\r\n\r\n\[layer variation\]\r\n650\r\n`clubb`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`)

(\1)(\2)(\3)(\4)(\r\n\1\r\n`[creator mage]`\r\n)(\r\n\3\r\n[layer variation]\r\n2150\r\n`at_cluba`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n650\r\n`at_clubb`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n1350\r\n`at_clubx`\r\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`)

//巨剑

(\[animation job\]\r\n)(`\[swordman\]`\r\n\r\n)(\[variation\]\r\n.*\r\n\r\n)(\[layer variation\]\r\n2790\r\n`lswdc`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`\r\n\r\n\[layer variation\]\r\n650\r\n`lswdb`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`)

(\1)(\2)(\3)(\4)(\r\n\1\r\n`[creator mage]`\r\n)(\r\n\3\r\n[layer variation]\r\n2150\r\n`at_lswda`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n650\r\n`at_lswdb`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n1350\r\n`at_lswdx`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`)

传承//巨剑

(\[animation job\]\r\n)(`\[swordman\]`\r\n\r\n)(\[variation\]\r\n.*\r\n\r\n)(\[layer variation\]\r\n2790\r\n`mswdc`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`\r\n\r\n\[layer variation\]\r\n650\r\n`mswdb`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`)

(\1)(\2)(\3)(\4)(\r\n\1\r\n`[creator mage]`\r\n)(\r\n\3\r\n[layer variation]\r\n2150\r\n`at_mswda`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n650\r\n`at_mswdb`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n1350\r\n`at_mswdx`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`)

活动//太刀

(\[animation job\]\r\n)(`\[swordman\]`\r\n\r\n)(\[variation\]\r\n.*\r\n\r\n)(\[layer variation\]\r\n2790\r\n`lkatanac`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`\r\n\r\n\[layer variation\]\r\n650\r\n`lkatanab`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`)

(\1)(\2)(\3)(\4)(\r\n\1\r\n`[creator mage]`\r\n)(\r\n\3\r\n[layer variation]\r\n2150\r\n`at_lkatanaa`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n650\r\n`at_lkatanab`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n1350\r\n`at_lkatanax`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`)

//短剑

(\[animation job\]\r\n)(`\[swordman\]`\r\n\r\n)(\[variation\]\r\n.*)(\r\n\r\n\[layer variation\]\r\n2790\r\n`sswdc`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`\r\n\r\n\[layer variation\]\r\n650\r\n`sswdb`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`)

(\1)(\2)(\3)(\4)(\r\n\1\r\n`[creator mage]`\r\n)(\r\n\3\r\n[layer variation]\r\n2150\r\n`at_sswda`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n650\r\n`at_sswdb`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n1350\r\n`at_sswdx`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`)

活动//短剑

(\[animation job\]\r\n)(`\[swordman\]`\r\n\r\n)(\[variation\]\r\n.*)(\r\n\r\n\[layer variation\]\r\n2790\r\n`gemswdc`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`\r\n\r\n\[layer variation\]\r\n650\r\n`gemswdb`\r\n\r\n\[equipment ani script\]\r\n`equipment/character/swordman.lay`)

(\1)(\2)(\3)(\4)(\r\n\1\r\n`[creator mage]`\r\n)(\r\n\3\r\n[layer variation]\r\n2150\r\n`at_gemswda`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n650\r\n`at_gemswdb`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`\r\n\r\n[layer variation]\r\n1350\r\n`at_gemswdx`\r\n\r\n[equipment ani script]\r\n`equipment/character/atswordman.lay`)
