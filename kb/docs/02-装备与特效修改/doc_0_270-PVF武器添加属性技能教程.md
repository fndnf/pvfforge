---
kb_id: "doc_0_270"
domain: "doc"
domain_name: "技术文档"
topic: "02-装备与特效修改"
category: "【2】装备修改"
title: "PVF武器添加属性技能教程"
author: "学院搬运工"
pub_time: "2023-04-16 13:26:32"
views: 2540
replies: 0
---

1：怎么加武器特效，就是跟传承武器一样走路有残影

用notepad++打开解压出来的武器文件，然后找到，

 cool time 是这件装备切换武器时冷却时间，个人是这个么认为的，

把

[spectrum]

50 20 200 200 500

放在 这个下面，然后保存，再用修改器写入到pvf里面，再放到客户端就可以了，

2：怎么给武器加攻击属性

 [elemental property] 把这个复制黏贴到 下面

在 [elemental property] 下面添加攻击属性

'[water element]' 这个是冰属性

'[dark element]' 这个是暗属性

我就找出2个属性，要其他属性，自己找到有那个属性的武器，然后打开找到[elemental property]，下面那个就是属性

 就像这样子添加，

3：怎么给武器添加攻击特效

比如你想要 血光摄魂刃 攻击是出现的那个 十字斩 特效，你就找到这把武器，然后看图

4：武器增加效果 1-65级技能+1

把下面这段代码黏贴到，攻击属性下面就可以了

[all skill item]

[item growtype]

'[swordman]' 0

[skill apply condition]

[skill group]

'[all]'

[lower bound level]

1

[upper bound level]

65

[value]

1

[extra condition]

'[except for ex skill]'

[/extra condition]

[/skill apply condition]

[skill phase]

'[all]'

[/all skill item]

[possible kiri protect]

[all skill item]

[item growtype]

'[demonic swordman]' 0

[skill apply condition]

[skill group]

'[all]'

[lower bound level]

1

[upper bound level]

65

[value]

1

[extra condition]

'[except for ex skill]'

[/extra condition]

[/skill apply condition]

[skill phase]

'[all]'

[/all skill item]

5：添加单独技能等级

找到

[physical critical hit]

10

这个是物理暴击

下面还有一个数字，你填10，就是物理暴击10

在数字下面添加

[skill levelup]

下面这个swordman 是鬼剑士的意思，在框里填写你要的技能的职业， 41是技能的ID， 2是等级，技能ID 职业英语 可以在这个网站查找，把鼠标移到图标上就可以看到，http://cha.17173.com/dnf/list?o=skill&category=swordman&category1=soulbringer

'[swordman]' 41 2

在41跟2中间有一个空格，在2后面也有一个空格，多技能添加是横着多去的，例如

武器的这个不能改，改了进不去的，

要改这个，得解压出这个文件，equipment.kor.str，然后在这个文件里面用繁体字搜索你的装备，装备名称跟游戏一样的，是台服的名称，不是国服的，然后修改就可以了，路径是 \equipment\ equipment.kor.str

这里说的修改器，是

这个，在群共享下载，叫做PVF专业修改工具，具体怎么使用我就不说了，不会就在群里问，基本有了这个，可以自己打造一把武器，贴图路径什么的，修改起来没什么意思，还不如直接用EX修改来的直接，这里就不多做介绍了
