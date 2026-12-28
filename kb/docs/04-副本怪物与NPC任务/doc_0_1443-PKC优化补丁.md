---
kb_id: "doc_0_1443"
domain: "doc"
domain_name: "技术文档"
topic: "04-副本怪物与NPC任务"
category: "副本"
title: "PKC优化补丁"
author: "学院搬运工"
pub_time: "2023-05-08 21:50:35"
views: 639
replies: 0
---

By：z496834134

研究了很久 现在也只是大概能用用 和谐了几件变态装备的属性 或者取消特效 或者降低几率 或者在PKC里直接扣大量HP

进PKC统一 70CC一套 算首饰 伤害高还可以+12

修改副职业升级经验

character\expertjob 改成 1~11了

修改宠物装备 攻击力 两个攻击上W的装备 我改成了6666

equipment\creature\artifact_blue\bead_sky.equ

equipment\creature\artifact_rede\bead_earth.equ

删除了称号 就是天空套送的 100%异常抗性 改成了1%

equipment--character--cmmon-title

empirehero_red.equ

empirehero_blue.equ

修改怪物血量

4 5 6 8这样改的。。 攻击力增加1 防御力增加 20%

monster--monsterapcdifficultybonus.tbl

金币掉落修改 掉落数据乘五

ect--itemdropinfo_common.etc

修改爆率 因为我的服只有4个人 爆率比较高

ect--itemdropinfo 金币下面

商城物品变价 强化卷 挑战卷

etc/newcashshop.etc

+12的普通卷 我改成了100DB +12的增幅 改成了250 挑战书改成了200DB 500本

就这样感觉还是变态 还吧一个东西删除了 到底是啥给忘了0 0

赛利亚商店 删除无色小

itemshop-equipmentshop7.shp 3037

和谐了剑魂太刀空中连斩的恐怖攻击

进56线PKC等级限制改为65级

其他线没改

导入新手武器礼盒下线消失 补丁

70CC装备首饰套 每件加血1250 防御防御*3 首饰防御*2

和谐 新加入的80SS 惊天破日剑 冰雪公主首饰套 星云迷踪腰带 赫格尼之剑 炎月之魂 在PKC的变态属性
