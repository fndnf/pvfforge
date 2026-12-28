---
kb_id: "doc_2_0220"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "21_文件格式参考"
title: "sample-monster-syntax_Monster-syntax-Monster_mob_file_format"
author: ""
pub_time: ""
views: 0
replies: 0
---

//////////////////////////////////////////////////////////
//@ mkjung 创建日期 20120523
//@ 应用用途 怪物基本信息、属性指定脚本语法检查
//////////////////////////////////////////////////////////

{exp}怪物的碰撞检测范围{/exp}[width]
	{must1}{exp}X坐标{/exp}{int(:)}
	{must2}{exp}Y坐标{/exp}{int(:)}
[!width]

{exp}monster.kor.str 文件内的索引{/exp}[name]
	{must1}{exp}名称空间{/exp}{string}
[!name]

{exp}怪物头像信息{/exp}[face image]
	{must1}{exp}图片文件{/exp}{string}
	{must2}{exp}帧索引{/exp}{int(0:)}
[!face image]

{exp}死亡时显示的效果指定{/exp}[die effect]
	{must1}{exp}0-有死亡效果（有[die effect]标签时务必设为0）{/exp}{int(0:)}
	{must2}{exp}血肉颜色编号{/exp}{int(:)}
	{must3}{exp}死亡效果中不显示的内容的位值{/exp}{int(0:)}
[!die effect]

{exp}跟随的能力值表索引（默认值0）{/exp}[ability table]
	{must1}{exp}0:默认, 1:召唤兽, 2:竞技场{/exp}{int(0:2)}
[!ability table]

{exp}召唤技能每级能力值上升率(%){/exp}[summon skill status up rate]
	{must1}{exp}力量{/exp}{float(:)}
	{must2}{exp}体力{/exp}{float(:)}
	{must3}{exp}智力{/exp}{float(:)}
	{must4}{exp}精神{/exp}{float(:)}
	{must5}{exp}HP{/exp}{float(:)}
	{must6}{exp}MP{/exp}{float(:)}
	{must7}{exp}物攻{/exp}{float(:)}
	{must8}{exp}物防{/exp}{float(:)}
	{must9}{exp}魔攻{/exp}{float(:)}
	{must10}{exp}魔防{/exp}{float(:)}
[!summon skill status up rate]

{exp}普通冠军可能拥有的元素属性种类{/exp}[common champion elemental property]
	{opt1}{etc}[fire element]
	{opt2}{etc}[water element]
	{opt3}{etc}[dark element]
	{opt4}{etc}[light element]
	{opt5}{etc}[no element]
[/common champion elemental property]

[ability category]

// mkjung 120618 修改
// tag opt处理 -> line tag处理
// 公式、数值作为参数

	{exp}能力值{exp}[HP MAX]
		{opt1}{exp}加绝对值{/exp}[+]
		{opt1}{exp}乘百分比{/exp}[*]
		{opt2}{exp}数值{/exp}{int(:)}
	[!HP MAX]
	{exp}力量{/exp}[PHYSICAL_ATTACK]
		{opt1}{exp}加绝对值{/exp}[+]
		{opt1}{exp}乘百分比{/exp}[*]
		{opt2}{exp}数值{/exp}{int(:)}
	[!PHYSICAL_ATTACK]
	{exp}体力{/exp}[PHYSICAL_DEFENSE]
		{opt1}{exp}加绝对值{/exp}[+]
		{opt1}{exp}乘百分比{/exp}[*]
		{opt2}{exp}数值{/exp}{int(:)}
	[!PHYSICAL_DEFENSE]

	{exp}智力{/exp}[MAGICAL_ATTACK]
		{opt1}{exp}加绝对值{/exp}[+]
		{opt1}{exp}乘百分比{/exp}[*]
		{opt2}{exp}数值{/exp}{int(:)}
	[!MAGICAL_ATTACK]

	{exp}精神{/exp}[MAGICAL_DEFENSE]
		{opt1}{exp}加绝对值{/exp}[+]
		{opt1}{exp}乘百分比{/exp}[*]
		{opt2}{exp}数值{/exp}{int(:)}
	[!MAGICAL_DEFENSE]

	{exp}物理攻击力{/exp}[EQUIPMENT_PHYSICAL_ATTACK]
		{opt1}{exp}加绝对值{/exp}[+]
		{opt1}{exp}乘百分比{/exp}[*]
		{opt2}{exp}数值{/exp}{int(:)}
	[!EQUIPMENT_PHYSICAL_ATTACK]

	{exp}物理防御力{/exp}[EQUIPMENT_PHYSICAL_DEFENSE]
		{opt1}{exp}加绝对值{/exp}[+]
		{opt1}{exp}乘百分比{/exp}[*]
		{opt2}{exp}数值{/exp}{int(:)}
	[!EQUIPMENT_PHYSICAL_DEFENSE]

	{exp}魔法攻击（我们系统中没有魔法攻击项，不生效）{/exp}[EQUIPMENT_MAGICAL_ATTACK]
		{opt1}{exp}加绝对值{/exp}[+]
		{opt1}{exp}乘百分比{/exp}[*]
		{opt2}{exp}数值{/exp}{int(:)}
	[!EQUIPMENT_MAGICAL_ATTACK]

	// mkjung 120620 添加
	[EQUIPMENT_MAGICAL_DEFENSE],[ATTACK_SPEED],[HP MAX BOSS]
		{opt1}{exp}加绝对值{/exp}[+]
		{opt1}{exp}乘百分比{/exp}[*]
		{opt2}{exp}数值{/exp}{int(:)}
	[!EQUIPMENT_MAGICAL_DEFENSE],[!ATTACK_SPEED],[!HP MAX BOSS]

[/ability category]

{exp}所属分类列表{exp}[category]
	{opt1}{exp}人类{/exp}[human]
	{opt2}{exp}野兽{/exp}[beast]
	{opt3}{exp}植物{/exp}[plant]
	{opt4}{exp}昆虫{/exp}[insect]
	{opt5}{exp}机械{/exp}[machine]
	{opt6}{exp}有机体{/exp}[organic]
	{opt7}{exp}混合体{/exp}[hybrid]
	{opt8}{exp}亡灵{/exp}[undead]
	{opt9}{exp}恶魔{/exp}[devil]
	{opt10}{exp}精灵{/exp}[spirit]
	{opt11}{exp}龙族{/exp}[dragon]
	{opt12}{exp}近战专用怪物{/exp}[melee combat]
	{opt13}{exp}远程专用怪物{/exp}[range combat]
	{opt14}{exp}消极型怪物{/exp}[close-passive]
	{opt15}{exp}谨慎型怪物{/exp}[close-carefully]
	{opt16}{exp}全超级护甲{/exp}[full-superarmor]
	{opt17}{exp}鲁莽型怪物{/exp}[close-tough]
	{opt18}{exp}威胁型怪物{/exp}[close-manace]
	{opt19}{exp}人类护甲（适用杀伤选项）{/exp}[human armor]
	{opt20}{exp}建筑护甲（适用破坏选项）{/exp}[fort armor]
	{opt21}{exp}圣灵护甲（防御力大幅提升）{/exp}[divine armor]
	{opt22}{exp}哥布林{/exp}[goblin]
	{opt23}{exp}牛头怪{/exp}[tau]
	{opt24}{exp}猫妖{/exp}[lugaru]
	{opt25}{exp}固定型{/exp}[fixture]
	{opt26}{exp}不离开初始位置{/exp}[stay]
	{opt27}{exp}PASSIVEOBJECT_TYPE_MELEE{/exp}[melee]
	{opt28}{exp}PASSIVEOBJECT_TYPE_MISSILE{/exp}[missile]
	{opt29}{exp}PASSIVEOBJECT_TYPE_ENERGY{/exp}[energy]
	{opt30}{exp}PASSIVEOBJECT_TYPE_PHYSICAL{/exp}[physical]
	{opt31}{exp}PASSIVEOBJECT_TYPE_MAGICAL{/exp}[magical]
	{opt32}{exp}PASSIVEOBJECT_TYPE_BULLET{/exp}[bullet]
	{opt33}{exp}PASSIVEOBJECT_TYPE_CANON{/exp}[cannon]
	{opt34}{exp}PASSIVEOBJECT_TYPE_EXPLOSION{/exp}[explosion]
	{opt35}{exp}PASSIVEOBJECT_TYPE_INFLAME{/exp}[inflame]
	{opt36}{exp}PASSIVEOBJECT_TYPE_NONINFLAME{/exp}[non inflame]
	{opt37}{exp}PASSIVEOBJECT_TYPE_LIGHT{/exp}[light]
	{opt38}{exp}PASSIVEOBJECT_TYPE_DARK{/exp}[dark]
	{opt39}{exp}PASSIVEOBJECT_TYPE_WATER{/exp}[water]
	{opt40}{exp}PASSIVEOBJECT_TYPE_FIRE{/exp}[fire]
	{opt41}{exp}PASSIVEOBJECT_TYPE_FORT{/exp}[fort]
	// mkjung 120620 添加
	{opt42}{exp}{/exp}[unbeatable]
	// mkjung 120621 添加
	{opt43}{exp}天使{/exp}[angel]
[/category]

{exp}等级{/exp}[level]
	{must1}{exp}最小等级{/exp}{int(:)}
	{must2}{exp}最大等级{/exp}{int(:)}
[!level]

{exp}HP能力值{/exp}[HP MAX]
	{must1}{exp}最小等级能力值{/exp}{int(:)}
	{must2}{exp}最大等级能力值{/exp}{int(:)}
[!HP MAX]

{exp}MP能力值{/exp}[MP MAX]
	{must1}{exp}最小等级能力值{/exp}{int(:)}
	{must2}{exp}最大等级能力值{/exp}{int(:)}
[!MP MAX]

// 元素属性。为0可不写 //
{exp}火属性{/exp}[fire resistance]
	{must1}{int(:)}
	{must2}{int(:)}
[!fire resistance]

{exp}水属性{/exp}[water resistance]
	{must1}{int(:)}
	{must2}{int(:)}
[!water resistance]

{exp}暗属性{/exp}[dark resistance]
	{must1}{int(:)}
	{must2}{int(:)}
[!dark resistance]

{exp}光属性{/exp}[light resistance]
	{must1}{int(:)}
	{must2}{int(:)}
[!light resistance]

// 特殊属性。为0可不写 //
{exp}减速{/exp}[slow resistance]
	{must1}{int(:)}
	{must2}{int(:)}
[!slow resistance]

// mkjung 120618 修改
// etc--> line tag 参数2个
{exp}冰冻{/exp}[freeze resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!freeze resistance]

{exp}中毒{/exp}[poison resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!poison resistance]

{exp}眩晕{/exp}[stun resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!stun resistance]

{exp}诅咒{/exp}[curse resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!curse resistance]

{exp}失明{/exp}[blind resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!blind resistance]

{exp}感电{/exp}[lightning resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!lightning resistance]

{exp}石化{/exp}[stone resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!stone resistance]

{exp}睡眠{/exp}[sleep resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!sleep resistance]

{exp}出血{/exp}[bleeding resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!bleeding resistance]

{exp}贯穿{/exp}[piercing resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!piercing resistance]

{exp}硬直{/exp}[stuck resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!stuck resistance]

{exp}混乱{/exp}[confuse resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!confuse resistance]

{exp}抓取{/exp}[hold resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!hold resistance]

[deelement resistance], [deadlystrike resistance]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!deelement resistance], [!deadlystrike resistance]

// 非公开信息
{exp}HP每秒恢复率{/exp}[HP regen speed]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!HP regen speed]

{exp}MP每秒恢复率{/exp}[MP regen speed]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!MP regen speed]

{exp}移动速度（1000为100%，单位：px/sec）{/exp}[move speed]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!move speed]

{exp}攻击速度（1000为100%）{/exp}[attack speed]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!attack speed]

{exp}施放速度（1000为100%）{/exp}[cast speed]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!cast speed]

[hit recovery]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!hit recovery]

{exp}重量（单位：1g）{/exp}[weight]
	{opt1}{int(0:)}
	{opt2}{int(0:)}
[!weight]

// 怪物讨伐计数
{exp}怪物死亡伤害计数{/exp}[destroy count]
	{must1}{exp}受到?次伤害后死亡{/exp}{int(:)}
[!destroy count]

{exp}无论什么攻击都只受到固定伤害{/exp}[destroy count damage]
	{must1}{exp}伤害计数{/exp}{int(:)}
[!destroy count damage]

{exp}目标选择加成指定{/exp}[targeting bonus]
	{must1}{exp}近距离目标的加成{/exp}{int(:)}
	{must2}{exp}最近攻击我的目标{/exp}{int(:)}
	{must3}{exp}攻击我最多次的目标{/exp}{int(:)}
	{must4}{exp}近战攻击者{/exp}{int(:)}
	{must5}{exp}远程攻击者{/exp}{int(:)}
	{must6}{exp}物理攻击力低的目标{/exp}{int(:)}
	{must7}{exp}物理攻击力高的目标{/exp}{int(:)}
	{must8}{exp}物理防御力低的目标{/exp}{int(:)}
	{must9}{exp}物理防御力高的目标{/exp}{int(:)}
	{must10}{exp}魔法攻击力低的目标{/exp}{int(:)}
	{must11}{exp}魔法攻击力高的目标{/exp}{int(:)}
	{must12}{exp}魔法防御力低的目标{/exp}{int(:)}
	{must13}{exp}魔法防御力高的目标{/exp}{int(:)}
	{must14}{exp}HP低的目标{/exp}{int(:)}
	{must15}{exp}HP高的目标{/exp}{int(:)}
	{must16}{exp}X轴近距离目标的加成{/exp}{int(:)}
	{must17}{exp}Y轴近距离目标的加成{/exp}{int(:)}
	{must18}{exp}可抓取敌人的加成{/exp}{int(:)}
	{must19}{exp}超级护甲状态的加成{/exp}{int(:)}
	{must20}{exp}高度越高的加成{/exp}{int(:)}
	{must21}{exp}根据状态检查给予的加成{/exp}{int(:)}
		{opt1}{exp}特定状态敌人的加成{/exp}[stand]
		{opt2}{exp}特定状态敌人的加成{/exp}[sit]
		{opt3}{exp}特定状态敌人的加成{/exp}[sit forever]
		{opt4}{exp}特定状态敌人的加成{/exp}[damage]
		{opt5}{exp}特定状态敌人的加成{/exp}[down]
		{opt6}{exp}特定状态敌人的加成{/exp}[die]
		{opt7}{exp}特定状态敌人的加成{/exp}[jump]
		{opt8}{exp}特定状态敌人的加成{/exp}[jump attack]
		{opt9}{exp}特定状态敌人的加成{/exp}[attack]
		{opt10}{exp}特定状态敌人的加成{/exp}[hold]
		{opt11}{exp}特定状态敌人的加成{/exp}[throw]
		{opt12}{exp}特定状态敌人的加成{/exp}[dash]
		{opt13}{exp}特定状态敌人的加成{/exp}[dash attack]
		{opt14}{exp}特定状态敌人的加成{/exp}[get item]
		{opt15}{exp}特定状态敌人的加成{/exp}[buff]
		// 结尾的无意义0必须填写（直到0出现前持续检查状态）
	{!int(:)}
	{must22}{exp}根据当前状态变化检查给予的加成{/exp}{int(:)}
		{opt1}{exp}特定状态变化敌人的加成{/exp}[slow]
		{opt2}{exp}特定状态变化敌人的加成{/exp}[freeze]
		{opt3}{exp}特定状态变化敌人的加成{/exp}[poison]
		{opt4}{exp}特定状态变化敌人的加成{/exp}[stun]
		{opt5}{exp}特定状态变化敌人的加成{/exp}[curse]
		{opt6}{exp}特定状态变化敌人的加成{/exp}[blind]
		{opt7}{exp}特定状态变化敌人的加成{/exp}[lightning]
		{opt8}{exp}特定状态变化敌人的加成{/exp}[stone]
		{opt9}{exp}特定状态变化敌人的加成{/exp}[sleep]
		{opt10}{exp}特定状态变化敌人的加成{/exp}[burn]
		{opt11}{exp}特定状态变化敌人的加成{/exp}[weapon break]
		{opt12}{exp}特定状态变化敌人的加成{/exp}[bleeding]
		{opt13}{exp}特定状态变化敌人的加成{/exp}[haste]
		{opt14}{exp}特定状态变化敌人的加成{/exp}[bless]
		{opt15}{exp}特定状态变化敌人的加成{/exp}[element]
		{opt16}{exp}特定状态变化敌人的加成{/exp}[confuse]
		{opt17}{exp}特定状态变化敌人的加成{/exp}[hold]
		{opt18}{exp}特定状态变化敌人的加成{/exp}[armor break]
		// 结尾的无意义0必须填写（直到0出现前持续检查状态变化）
	{!int(:)}
[/targeting bonus]

{exp}怪物的称号{/exp}[monster title]
	{must1}{string}
[!monster title]

{exp}与目标在X轴上保持距离{/exp}[keep distance with target]
	{must1}{exp}X轴保持距离{/exp}{int(:)}
[!keep distance with target]

{exp}与目标保持距离范围{/exp}[keep range distance with target]
	{must1}{exp}X轴保持距离{/exp}{int(:)}
	{must2}{exp}Y轴保持距离{/exp}{int(:)}
	{must3}{exp}X轴随机半径{/exp}{rndint(:)}
	{must4}{exp}Y轴随机半径{/exp}{rndint(:)}
[!keep range distance with target]

{exp}怪物的智力数值{/exp}[intelligence]
	{must1}{exp}触发action list中动作的概率{/exp}{int(:)}
	{must2}{exp}按脚本移动的概率{/exp}{int(:)}
	{must3}{exp}智力计算的时间间隔{/exp}{int(:)}
[!intelligence]

[vision]
	{must1}{exp}怪物视野距离（太短可能无法锁定目标）{/exp}{int(:)}
[!vision]

{exp}是否锁定后方对象{exp}[back vision]
	{must1}{exp}通常0，不锁定时设为-1{/exp}{int(:)}
[!back vision]

{exp}调整物品掉落位置{/exp}[drop item offset]
	{must1}{exp}怪物X坐标 + ?{/exp}{int(:)}
	{must2}{exp}怪物Y坐标 + ?{/exp}{int(:)}
[!drop item offset]

[stuckbonus on damage]
	{must1}{exp}被远程攻击时硬直加成%{/exp}{int(0:)}
	{must2}{exp}最小等级/最大等级{/exp}{int(:)}
	{must3}{exp}被近战攻击时硬直加成%{/exp}{int(0:)}
	{must4}{exp}最小等级/最大等级{/exp}{int(:)}
[!stuckbonus on damage]

[ambient sound]
	{must1}{string}
[!ambient sound]

[attack sound]
	{must1}{string}
[!attack sound]

[appear sound]
	{must1}{string}
[!appear sound]

[damage sound]
	{must1}{string}
[!damage sound]

[die sound]
	{must1}{string}
[!die sound]

{exp}怪物生成时是否固定面对方向{/exp}[fix direction]
	{opt1}{exp}1:固定, 0:不固定{/exp}{int(0:1)}
	{opt2}{exp}固定型怪物始终面向左{/exp}[left]
	{opt2}{exp}固定型怪物始终面向右{/exp}[right]
[!fix direction]

{exp}浮游型怪物下方是否绘制标记{/exp}[flying mark]
	{must1}{exp}1:显示, 0:不显示{/exp}{int(0:1)}
[!flying mark]

{exp}怪物死亡时掉落的指定物品{/exp}[item]
	{exp}物品索引{exp}{int(:)}
		{must1}{exp}概率{/exp}{int(:)}
	{!int(:)}
[/item]

{exp}普通冠军掉落的物品列表{/exp}[common champion drop item]
	{exp}物品索引{/exp}{int(:)}
		{must1}{exp}概率{/exp}{int(:)}
	{!int(:)}
[/common champion drop item]

{exp}怪物死亡时特殊掉落的物品{/exp}[specific gen rate item]
	{opt1}{exp}基准概率{/exp}{int(0:)}
	{exp}物品索引{/exp}{int(:)}
		{must1}{exp}概率{/exp}{int(:)}
	{!int(:)}
[/specific gen rate item]

{exp}死亡之塔中的物品掉落{/exp}[death tower item]
	{opt1}{exp}物品索引{/exp}{int(0:)}
		{must1}{exp}概率{/exp}{int(0:)}
	{!int(0:)}
[/death tower item]

{exp}固定高度设置{/exp}[fixed height]
	{must1}{exp}高度{/exp}{int(0:)}
[!fixed height]

{exp}指定动作文件触发时的视野范围{/exp}[come in action]
	{must1}{exp}使用的动作文件{/exp}{string}
	{must2}{exp}X轴半径{/exp}{int(0:)}
	{must3}{exp}Y轴半径{/exp}{int(0:)}
[!come in action]

{exp}指定动作文件需要特定动画时的视野范围{/exp}[come in action ex]
	{must1}{exp}使用的动作文件{/exp}{string}
	{must2}{exp}指定动画的动作文件{/exp}{string}
	{must3}{exp}X轴半径{/exp}{int(:)}
	{must4}{exp}Y轴半径{/exp}{int(:)}
[!come in action ex]

//////////////////////////////////////////////////////////////////////////////////////////////
// 动作指定（按动作指定）。没有的可不写。或写``视为无
//////////////////////////////////////////////////////////////////////////////////////////////

{exp}等待动作指定{/exp}[waiting action]
	{must1}{exp}等待动作文件路径{/exp}{string}
[!waiting action]

{opt1}{exp}移动动作指定{/exp}[move action]
	{must1}{exp}移动动作文件路径{/exp}{string}
[!move action]

{exp}后退动作指定{/exp}[moveback action]
	{must1}{exp}后退动作文件路径{/exp}{string}
[!move action]

{exp}冲刺动作指定{/exp}[dash action]
	{must1}{exp}冲刺动作文件路径{/exp}{string}
[!dash action]

{exp}冲刺攻击动作指定{/exp}[dashattack action]
	{must1}{exp}冲刺攻击动作文件路径{/exp}{string}
[!dashattack action]

{exp}坐下动作指定{/exp}[sit action]
	{must1}{exp}坐下动作文件路径{/exp}{string}
[!sit action]

{exp}受击动作1指定{/exp}[damage action 1]
	{must1}{exp}受击动作1文件路径{/exp}{string}
[!damage action 1]

{exp}受击动作2指定{/exp}[damage action 2]
	{must1}{exp}受击动作2文件路径{/exp}{string}
[!damage action 2]

{exp}倒地动作指定{/exp}[down action]
	{must1}{exp}倒地动作文件路径{/exp}{string}
[!down action]

{exp}翻转动作指定{/exp}[overturn action]
	{must1}{exp}翻转动作文件路径{/exp}{string}
[!overturn action]

{opt1}{exp}基础动作指定（move和stay动作不可重复使用）{/exp}[basic action]
	{must1}{exp}基础动作文件路径{/exp}{string}
[!basic action]

{exp}Proc动作指定（proc动作不检查动画）{/exp}[proc action]
	{must1}{exp}Proc动作文件路径{/exp}{string}
[!proc action]

{exp}被破坏前必须执行一次的动作指定{/exp}[last action]
	{must1}{exp}Last动作路径{/exp}{string}
[!last action]

{exp}骑乘动作（坐骑专用）{/exp}[mounting action]
	{must1}{exp}动作路径{/exp}{string}
[!mounting action]

{exp}骑乘后动作（坐骑专用）{/exp}[mounted action]
	{must1}{exp}动作路径{/exp}{string}
[!mounted action]

{exp}下马动作（坐骑专用）{/exp}[unmounting action]
	{must1}{exp}动作路径{/exp}{string}
[!unmounting action]
//////////////////////////////////////////////////////////////////////////////////////////////

{exp}主要用于攻击的动作文件列表{/exp}[action list]
	{exp}此处动作触发时被击中会进行反击检查{/exp}{string}
	{!string}
[/action list]

[attack action]
	{string}
	{!string}
[/attack action]

{exp}将动作列表的索引模式化{/exp}[pattern]
	{int(0:)}
	{!int(:)}
[/pattern]

{exp}action list中注册动作的冷却时间指定。按顺序与动作列表1:1匹配{/exp}[cooltime]
	{opt1}{exp}可不写冷却模式！默认设为0{/exp}[Pattern]
		{must1}{int(0:)}
	[!Pattern]
	{exp}按顺序与动作列表1:1匹配{/exp}{int(0:)}
	{!int(:)}
[/cooltime]

{exp}各动作文件的攻击信息{/exp}[attack info]
	{exp}按顺序与动作列表1:1匹配{/exp}{string}
	{!string}
[/attack info]

{exp}非攻击用途的动作列表{/exp}[etc action]
	{string}
	{!string}
[/etc action]

[lie frame]
	{must1}{exp}躺下上升帧{/exp}{int(0:)}
	{must2}{exp}躺下下降帧{/exp}{int(0:)}
	{must3}{exp}躺下弹起帧{/exp}{int(0:)}
	{must4}{exp}弹起后下降帧{/exp}{int(0:)}
	{must5}{exp}躺下帧{/exp}{int(0:)}
[!lie frame]

{exp}是否不被其他队伍怪物选为目标{/exp}[non targeted]
	{must1}{exp}0:被选为目标, 1:不被选为目标{/exp}{int(0:1)}
[!non targeted]

{exp}是否改变目标{/exp}[no change target]
	{must1}{exp}0:不改变目标, 1:改变目标{/exp}{int(0:1)}
[!no change target]

{exp}被动对象用户控制（坐骑专用）{/exp}[control passive object]
	{exp}索引{/exp}[index]
		{must1}{int(0:)}
	[!index]

	{exp}可移动区域左上角的相对X坐标{/exp}[x pos]
		{must1}{int(:)}
	[!x pos]

	{exp}可移动区域左上角的相对Y坐标{/exp}[y pos]
		{must1}{int(:)}
	[!y pos]

	{exp}可移动区域宽度{/exp}[width]
		{must1}{int(0:)}
	[!width]

	{exp}可移动区域高度{/exp}[height]
		{must1}{int(0:)}
	[!height]

	{exp}控制时X轴移动速度{/exp}[velocity x]
		{must1}{float(:)}
	[!velocity x]

	{exp}控制时Y轴移动速度（convert y to z选项时：Z轴移动速度）{/exp}[velocity y]
		{must1}{float(:)}
	[!velocity y]

	{exp}控制时方向固定{/exp}[fix direction]
		{must1}[left]
		{must1}[right]
	[!fix direction]

	{exp}改用Z轴代替Y轴{/exp}[option]
		{must1}{string}
	[!option]

	// mkjung 120626
	[transparency]
		[master]
			{must1}{int(0:)}
		[!master]

		[others]
			{must1}{int(0:)}
		[!others]

		[option]
			{must1}{string}
		[!option]
	[/transparency]

[/control passive object]

////////////////////////////////////////////////////////// 怪物AI文件指定

{exp}以ms为单位设定目标{/exp}[think term]
	{must1}{int(0:)}
[!think term]

{exp}以ms为单位决定移动位置{/exp}[destination change term]
	{must1}{int(0:)}
[!destination change term]

{exp}是否根据目标位置改变方向{/exp}[change direction by target]
	{must1}{exp}0:固定, 1:根据目标位置改变方向{/exp}{int(0:1)}
[!change direction by target]

{exp}是否面向目标移动{/exp}[is direction to move]
	{must1}{exp}0:面向目标移动, 1:朝移动方向看{/exp}{int(0:1)}
[!is direction to move]

{exp}按副本难度指定不同AI{/exp}[ai pattern]
	[normal]
		{string}
		{!string}
	[/normal]

	[master]
		{string}
		{!string}
	[/master]

	[expert]
		{string}
		{!string}
	[/expert]

	[king]
		{string}
		{!string}
	[/king]

	// 120619 [easy],[hard],[medium],[ultimate],[hero] 标签添加
	[easy]
		{string}
		{!string}
	[/easy]

	[hard]
		{string}
		{!string}
	[/hard]

	[medium]
		{string}
		{!string}
	[/medium]

	[ultimate]
		{string}
		{!string}
	[/ultimate]

	[hero]
		{string}
		{!string}
	[/hero]

	// mkjung 120620 添加想不区分难度指定时的情况
	// `ai/Event.ai`        // 事件 - 返回代码中规定的事件模式类型编号
	// `ai/DestinationSelect.ai`  // 目的地决定 - 返回代码中规定的目的地决定方式编号
	// `ai/Action.ai`      // 攻击 - 返回[key stream]中指定.key的编号
	// `ai/MoveMethod.ai`      // 移动方法 - 返回代码中规定的移动方法类型编号

	{string}
	{!string}
[/ai pattern]

{exp}事件触发的超级护甲条件{/exp}[event super on scr]
	[on time],[on hp],[counter]
		{must1}{exp}触发条件索引{/exp}{int(:)}
		{must2}{exp}持续时间{/exp}{int(0:)}
		{must3}{exp}是否重新激活{/exp}{int(0:1)}
	[!on time],[!on hp],[!counter]

	[always]
		{must1}{exp}触发条件索引{/exp}{int(:)}
		{must2}{exp}持续时间{/exp}{int(0:)}
	[!always]

	// mkjung 120621 [breakable] 添加
	[breakable],[unbreakable]
		{must1}{exp}耐久度{/exp}{int(:)}
		{must2}{exp}恢复力{/exp}{int(:)}
		{must3}{exp}近战防御力{/exp}{int(:)}
		{must4}{exp}远程防御力{/exp}{int(:)}
	[!breakable],[!unbreakable]

	// mkjung 120621 添加
	[half]
		{must1}{int(:)}
		{must2}{int(:)}
		{must3}{int(:)}
		{must4}{int(:)}
	[!half]
	{exp}与狂龙之吼一起触发{/exp}{etc}[with blast]
[/event super on scr]

[strong]
	{must1}{exp}受到伤害的值{/exp}{int(0:)}
	{must2}{exp}额外承受%伤害{/exp}{int(0:)}
[!strong]

[weak]
	{must1}{exp}受到伤害的值{/exp}{int(0:)}
	{must2}{exp}额外承受%伤害{/exp}{int(0:)}
[!weak]

////////////////////////////////////////////////////////// 其他信息
[is grabable]
	{must1}{exp}0:不可抓取怪物, 1:可抓取怪物{/exp}{int(0:1)}
[!is grabable]

{exp}战争区域登场的怪物适用值{/exp}[spawn prob]
	{must1}{exp}竞技场生成概率{/exp}{int(0:)}
[!spawn prob]

[hp regen rate]
	{must1}{exp}有目标时恢复率{/exp}{float(:)}
	{must2}{exp}无目标时恢复率{/exp}{float(:)}
[!hp regen rate]

{exp}event.ai中伤害检查间隔{/exp}[set damage check]
	{must1}{exp}间隔{/exp}{int(0:)}
[!set damage check]

{exp}独立掉落系统{/exp}[independent drop]
	{must1}{exp}索引（调用列表时设为1）{/exp}{int(0:)}
	{must2}{exp}普通%{/exp}{int(0:)}
	{must3}{exp}专家%{/exp}{int(0:)}
	{must4}{exp}大师%{/exp}{int(0:)}
	{must5}{exp}王者%{/exp}{int(0:)}
	{must6}{exp}次数（1人）{/exp}{int(0:)}
	{must7}{exp}次数（2人）{/exp}{int(0:)}
	{must8}{exp}次数（3人）{/exp}{int(0:)}
	{must9}{exp}次数（4人）{/exp}{int(0:)}
	{must10}{exp}最大掉落数{/exp}{int(0:)}
	{must11}{exp}是否调用列表（0:不调用, 1:调用）{/exp}{int(0:1)}

	[list]
		{must1}{exp}{/exp}{int(:)}
		{must2}{exp}{/exp}{int(:)}
	[/list]
[/independent drop]

// 代码源中崩溃的部分2
{exp}对象反射{/exp}[reflection object]
	{exp}反射对象的索引{/exp}{int(:)}
		{must1}{exp}概率{/exp}{int(0:)}
	{!int(:)}
[/reflection object]

// 代码源中崩溃的部分2
{exp}空中重力赋予{/exp}[add gravity in aerial]
	{must1}{exp}激活与否（0:禁用, 1:激活）{/exp}{int(:)}
	{must2}{exp}空中伤害触发阈值(%){/exp}{float(:)}
	{must3}{exp}修正后每1%伤害的重力大小{/exp}{float(:)}
[!add gravity in aerial]

{exp}只锁定中了特定附魔的目标{/exp}[target appendage]
	{must1}{exp}例）238（只锁定中了暗黑纹章的目标）{/exp}{int(0:)}
[!target appendage]

{exp}设置初始目标{/exp}[initial target]
	[PASSIVE],[MONSTER],[CHARACTER],[MARKED]
		{must1}{exp}对象索引{/exp}{int(0:)}
	[!PASSIVE],[!MONSTER],[!CHARACTER],[!MARKED]
[/initial target]

{exp}基于难度的物理攻击修正表{/exp}[physical attack besed on diff]
	{exp}等级{/exp}{int(0:)}
		{must1}{exp}普通{/exp}{float(:)}
		{must2}{exp}专家{/exp}{float(:)}
		{must3}{exp}大师{/exp}{float(:)}
		{must4}{exp}王者{/exp}{float(:)}
		{must5}{exp}英雄{/exp}{float(:)}
	{!int(0:)}
[/physical attack besed on diff]

[level of difficulty]
	// mkjung 120619 [easy],[hard],[medium],[ultimate],[expert] 添加
	[easy],[hard],[medium],[ultimate],[expert],[normal],[ex],[master],[king],[hero]
		{must1}{exp}额外好战性{/exp}{int(:)}
		{must2}{exp}额外冷却时间{/exp}{int(:)}
	[!easy],[!hard],[!medium],[!ultimate],[!expert],[!normal],[!ex],[!master],[!king],[!hero]
[/level of difficulty]

// mkjung 120618 添加
[sight],[targeting nearest],[warlike],[attack delay]
	{must1}{int(0:)}
[!sight]

[attack kind]
	{float(:)}
		{must1}{float(:)}
		{must2}{float(:)}
		{must3}{int(:)}
		{must4}{int(:)}
		{must5}{int(:)}
		{must6}{int(:)}
		{must7}{int(:)}
		{must8}{int(:)}
		{must9}{int(:)}
		{must10}{int(:)}
		{must11}{int(:)}
	{!float(:)}
[/attack kind]

[waiting motion],[move motion],[sit motion],[damage motion 1],[damage motion 2],[down motion],[overturn motion]
	{must1}{string}
[!waiting motion],[!move motion],[!sit motion],[!damage motion 1],[!damage motion 2],[!down motion],[!overturn motion]

[attack motion]
	{string}
	{!string}
[/attack motion]

[speech on situation]
	[on revenge],[on etc],[on village],[on attack],[on appear],[on damage],[on go to help],[on disappear],[on die]
		{must1}{string}
		{must2}{int(0:)}
	[!on revenge],[!on etc],[!on village],[!on attack],[!on appear],[!on damage],[!on go to help],[!on disappear],[!on die]
[/speech on situation]

{exp}投掷攻击怪物的额外内容{/exp}[throw attack]
	{exp}攻击索引{/exp}[attack index]
		{must1}{int(0:)}
	[!attack index]

	{exp}粒子文件数量{/exp}[passive object number]
		{must1}{int(0:)}
	[!passive object number]

	{exp}投掷对象文件路径{/exp}[passive object filename]
		{string}
		{!string}
	[/passive object filename]

	{exp}投掷对象类型{/exp}[object type]
		{must1}{exp}0:被动对象, 1:粒子{/exp}{int(0:)}
	[!object type]

	{exp}投掷对象索引{/exp}[passive object index]
		{must1}{int(0:)}
	[!passive object index]

	{exp}魔法等级{/exp}[power]
		{must1}{int(0:)}
	[!power]

	{exp}怪物在第几帧投掷对象{/exp}[throw frame]
		{must1}{int(0:)}
	[!throw frame]

	{exp}投掷对象起点X坐标{/exp}[passive object start x cood]
		{must1}{variableInt(:)}
	[!passive object start x cood]

	{exp}投掷对象起点Y坐标{/exp}[passive object start y cood]
		{must1}{variableInt(:)}
	[!passive object start y cood]

	{exp}投掷对象起点Z坐标{/exp}[passive object start z cood]
		{must1}{variableInt(:)}
	[!passive object start z cood]

	{exp}一次攻击投掷次数{/exp}[attack number]
		{must1}{int(0:)}
	[!attack number]

	{exp}投掷声音{/exp}[throw sound]
		{must1}{string}
	[!throw sound]
[/throw attack]

[equipment]
	{must1}{int(0:)}
	{exp}{/exp}{string}
	{!string}
[/equipment]

[int data]
	{int(:)}
		// mkjung 120620 添加
		// 255 255 0  // 暗属性特效颜色 (RGB)
		{opt1}{int(0:)}
		{opt2}{int(0:)}
	{!int(:)}
[/int data]

[ready action]
	{exp}对应攻击动作索引{/exp}[motion index]
		{must1}{int(0:)}
	[!motion index]

	[effect ani file & layer index]
		{must1}{exp}文件数量{/exp}{int(0:)}
		{string}
			{must1}{int(:)}
		{!string}
	[/effect ani file & layer index]
[/ready action]

[curse resistance]
	{must1}{int(0:)}
	{must2}{int(0:)}
[!curse resistance]

[targeting high level]
	{must1}{int(0:)}
[!targeting high level]

[etc motion]
	{string}
	{!string}
[/etc motion]

[targeting time term]
	{must1}{int(0:)}
[!targeting time term]

[superarmor on attack]
	{must1}{int(0:)}
	{must2}{int(0:)}
[!superarmor on attack]

[floating height]
	{must1}{int(0:)}
[!floating height]

[atk super on scr]
	{int(:)}
		{must1}[breakable]
		{must1}[unbreakable]
		{must1}[half]
		{must2}{int(:)}
		{must3}{int(:)}
		{must4}{int(:)}
		{must5}{int(:)}
	{!int(:)}
[/atk super on scr]

[etc attack info]
	{string}
	{!string}
[/etc attack info]

[dash attack]
	[function index]
		{must1}{int(0:)}
	[!function index]

	[attack index]
		{must1}{int(0:)}
	[!attack index]

	[shakeable]
		{must1}{int(:)}
		{must2}{int(:)}
		{must31}{int(:)}
	[!shakeable]

	[first speed]
		{must1}{int(0:)}
	[!first speed]

	[last speed]
		{must1}{int(0:)}
	[!last speed]

	[dash time]
		{must1}{int(0:)}
	[!dash time]

	[dash ready time]
		{must1}{int(0:)}
	[!dash ready time]

	[animation first index]
		{must1}{int(0:)}
	[!animation first index]
[/dash attack]

[jump power],[jump speed]
	{must1}{int(0:)}
	{must2}{int(0:)}
[!jump power],[!jump speed]

[jump motion]
	{must1}{string}
[!jump motion]

[targeting low level]
	{must1}{int(0:)}
[!targeting low level]

[targeting low HP]
	{must1}{int(0:)}
[!targeting low HP]

[burn resistance]
	{must1}{int(0:)}
	{must2}{int(0:)}
[!burn resistance]

[summon skill status up type]
	{must1}{int(0:1)}
[!summon skill status up type]

[keep distance]
	{must1}{int(0:)}
[!keep distance]

[attack down prob]
	{exp}攻击概率{/exp}{int(0:)}
	{!int(0:)}
[/attack down prob]

{exp}超级冠军掉落的物品列表{/exp}[super champion drop item]
	{exp}物品索引{/exp}{int(:)}
		{must1}{exp}概率{/exp}{int(:)}
	{!int(:)}
[/super champion drop item]

[jumpattack motion]
	{must1}{string}
[!jump motion]

[jumpattack info]
	{must1}{string}
[!jump info]

// mkjung 120619 添加
[jump action]
	{must1}{string}
[!jump action]

{exp}攻击反击{/exp}[counter attack]
	{must1}{exp}攻击反击{/exp}{int(0:)}
	[probability]
		{must1}{exp}反击概率{/exp}{int(0:100)}
	[!probability]

	[attack index]
		{must1}{exp}反击时攻击索引{/exp}{int(0:)}
	[!attack index]

	[damage type]
		{must1}[approach attack]
		{must1}[range attack]
		{must1}[all attack]
	[!damage type]
	// mkjung 120625 添加
	[need hp]
		{must1}{int(0:)}
	[!need hp]
[/counter attack]

{exp}捕获掉落物品{/exp}[catch item]
	{int(0:)}
		{must1}{int(0:)}
		{must2}{int(0:)}
	{!int(:)}
[/catch item]

[hell monster]
	{int(0:)}
	{!int(:)}
[!hell monster]

// mkjung 120620 添加
[weapon break resistance]
	{must1}{int(0:)}
	{must2}{int(0:)}
[!weapon break resistance]

[targeting high HP]
	{must1}{int(0:)}
[!targeting high HP]

[come in motion]
	{must1}{string}
	{must2}{int(0:)}
	{must3}{int(0:)}
[!come in motion]

[out of targetting]
	{must1}{int(0:)}
[!out of targetting]

[jump attack]
	[attack index]
		{must1}{int(0:)}
	[!attack index]

	[start frame index]
		{must1}{int(0:)}
	[!start frame index]

	[end frame index]
		{must1}{int(0:)}
	[!end frame index]

	[jump type]
		{must1}{int(0:)}
	[!jump type]

	[jump height]
		{must1}{int(0:)}
	[!jump height]

	[jump speed]
		{must1}{int(0:)}
	[!jump speed]

	[jump direction]
		{must1}{int(0:)}
	[!jump direction]

	[on collision custom animation index]
		{must1}{int(0:)}
	[!on collision custom animation index]

	[ememy distance rate]
		{must1}{float(:)}
	[!ememy distance rate]

	[limited x cood]
		{must1}{int(:)}
	[!limited x cood]

	[limited y cood]
		{must1}{int(:)}
	[!limited y cood]
[/jump attack]

[targeting downed]
	{must1}{int(0:)}
[!targeting downed]

[targeting low physical defense]
	{must1}{exp}1=锁定物理防御力低的敌人{/exp}{int(0:)}
[!targeting low physical defense]

[targeting attacker]
	{must1}{exp}1=锁定最后攻击自己的敌人{/exp}{int(0:)}
[!targeting attacker]

[overhead gauge type]
	{must1}{int(0:)}
[!overhead gauge type]

[base table]
	{must1}{string}
[!base table]

[can beat index]
	{int(0:)}
	{!int(:)}
[/can beat index]

[damage time balance]
	{must1}{int(0:)}
	{must2}{int(0:)}
	{must3}{int(0:)}
	{must4}{int(0:)}
[!damage time balance]

[stun time balance]
	{must1}{int(0:)}
	{must2}{int(0:)}
	{must3}{int(0:)}
	{must4}{int(0:)}
[!stun time balance]

{exp}与目标保持距离范围{/exp}[keep range distance with target 1]
	{must1}X轴保持距离{int(:)}
	{must2}Y轴保持距离{int(:)}
	{must3}X轴随机半径{rndint(:)}
	{must4}Y轴随机半径{rndint(:)}
[!keep range distance with target 1]

// mkjung 120621 添加
[ridableskill definition]
	[pattern]
		{must1}{int(0:)}
	[!pattern]
	[image path]
		{must1}{string}
	[!image path]
	// 放入热键槽的技能编号，必须全部输入8个条目，无则填-1
	[skill]
		{int(:)}
			{opt1}{int(:)}
			{opt2}{string}
			{opt3}{int(:)}
			{opt4}{int(:)}
		{!int(:)}
	[/skill]
[/ridableskill definition]

[ridableskill explanation]
	[pattern]
		{must1}{int(0:)}
	[!pattern]
	[title]
		{must1}{string}
	[!title]
	[subtitle]
		{must1}{string}
	[!subtitle]
	[category]
		{must1}{string}
	[!category]
	[detail]
		{must1}{string}
	[!detail]
[/ridableskill explanation]

[jumpattack action]
	{string}
	{!string}
[!jumpattack action]

[is on the object]
	{must1}{int(0:)}
	{must2}{int(0:)}
[!is on the object]

{etc}[No Combo Rate Monster]

// 120622 添加
[targeting from direction]
	{must1}{int(0:)}
[!targeting from direction]

[etc sound]
	{must1}{string}
[!etc sound]

// mkjung 120625 添加
[diving sight]
	{must1}{int(0:)}
	{must2}{int(0:)}
[!diving sight]

// mkjung 120625 添加
[hold attack]
	[function index]
		{must1}{int(0:)}
	[!function index]

	[attack index]
		{must1}{int(0:)}
	[!attack index]

	[offset]
		{must1}{int(0:)}
		{must2}{int(0:)}
	[!offset]

	[animation index]
		{must1}{int(0:)}
	[!animation index]

	[min hold]
		{must1}{int(0:)}
	[!min hold]

	[max hold]
		{must1}{int(0:)}
	[!max hold]
[/hold attack]

[warp attack]
	[function index]
		{must1}{variableInt(0:)}
	[!function index]
	[attack index]
		{must1}{int(0:)}
	[!attack index]

	[warp style]
		{must1}{exp}0:无条件移动到角色后方(维斯普),1:以角色方向为基准向后(妙真){/exp}{int(0:1)}
	[!warp style]

	{exp}出现时与目标的距离{/exp}[target offset]
		{must1}{int(0:)}
	[!target offset]

	{exp}瞬移后攻击的索引{/exp}[after attack]
		{must1}{int(0:)}
	[!after attack]

	{exp}消失后出现的时间{/exp}[after appear time]
		{must1}{exp}300以下无效{/exp}{int(0:)}
	[!after appear time]

	{exp}瞬移的冷却时间{/exp}[cool time]
		{must1}{int(0:)}
	[!cool time]
[/warp attack]

[forced knockback]
	{must1}{int(0:)}
[!forced knockback]

// mkjung 120626 添加
[normal dash speed]
	{must1}{int(0:)}
	{must2}{int(0:)}
[!normal dash speed]

[slant dash speed]
	{must1}{int(0:)}
	{must2}{int(0:)}
[!slant dash speed]

[pvp]
	[int data]
		{int(:)}
			// mkjung 120620 添加
			// 255 255 0  // 暗属性特效颜色 (RGB)
			{opt1}{int(0:)}
			{opt2}{int(0:)}
		{!int(:)}
	[/int data]
	{exp}召唤技能每级能力值上升率(%){/exp}[summon skill status up rate]
		{must1}{exp}力量{/exp}{float(:)}
		{must2}{exp}体力{/exp}{float(:)}
		{must3}{exp}智力{/exp}{float(:)}
		{must4}{exp}精神{/exp}{float(:)}
		{must5}{exp}HP{/exp}{float(:)}
		{must6}{exp}MP{/exp}{float(:)}
		{must7}{exp}物攻{/exp}{float(:)}
		{must8}{exp}物防{/exp}{float(:)}
		{must9}{exp}魔攻{/exp}{float(:)}
		{must10}{exp}魔防{/exp}{float(:)}
	[!summon skill status up rate]
[/pvp]

[explain]
	{must1}{string}
[!explain]
