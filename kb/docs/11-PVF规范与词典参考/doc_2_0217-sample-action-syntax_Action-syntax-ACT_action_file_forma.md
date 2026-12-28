---
kb_id: "doc_2_0217"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "21_文件格式参考"
title: "sample-action-syntax_Action-syntax-ACT_action_file_format"
author: ""
pub_time: ""
views: 0
replies: 0
---

================================================================================
                    DNF ACT 文件格式官方语法文档
                  (actionsamplebytool.txt - 完整翻译版)
================================================================================

{exp}动作部分{/exp}[MOTION]
	[BASE ANI]
		{must1}{string}
	[!BASE ANI]

	// 字符串标签添加
	[SUB ANI]
		{exp}路径{/exp}{string}
			{must1}{exp}起始帧{/exp}{int(0:)}
			{must2}{exp}图层{/exp}{int(0:)}
		{!string}
	[/SUB ANI]

	// mkjung 120516 添加
	[SUB ANI WITH XY]
		{exp}路径{/exp}{string}
			{must1}{exp}起始帧{/exp}{int(0:)}
			{must2}{exp}图层{/exp}{int(0:)}
			{must3}{exp}X坐标{/exp}{int(:)}
			{must4}{exp}Y坐标{/exp}{int(:)}
		{!string}
	[/SUB ANI WITH XY]

	// mkjung 120517 添加
	[SUB ANI WITH XYZ]
		{exp}路径{/exp}{string}
			{must1}{exp}起始帧{/exp}{int(0:)}
			{must2}{exp}图层{/exp}{int(0:)}
			{must3}{exp}X坐标{/exp}{int(:)}
			{must4}{exp}Y坐标{/exp}{int(:)}
			{must5}{exp}Z坐标{/exp}{int(:)}
		{!string}
	[/SUB ANI WITH XYZ]


	// [SPEECH]和[SOUND]必须放在[MOTION]标签内！
	[SPEECH]
		{exp}对话标签{/exp}{string}
			{must1}{exp}起始帧{/exp}{int(0:)}
			{opt1}{exp}说话概率(%){/exp}{int(0:)}
		{!string}
	[/SPEECH]

	[SPEECH POS]
		{exp}对话标签{/exp}{string}
			{must1}{exp}起始帧{/exp}{int(0:)}
			{must2}{exp}说话概率(%){/exp}{int(0:)}
			{must3}{exp}对话输出的X坐标{/exp}{int(:)}
			{must4}{exp}对话输出的Y坐标{/exp}{int(:)}
		{!string}
	[/SPEECH POS]

	[SOUND]
		{exp}音效标签{/exp}{string}
			{must1}{exp}起始帧{/exp}{int(0:)}
		{!string}
	[/SOUND]

	[SOUND PROBABILITY]
		{exp}音效标签{/exp}{string}
			{must1}{exp}起始帧{/exp}{int(0:)}
			{must2}{exp}概率{/exp}{int(0:)}
		{!string}
	[/SOUND PROBABILITY]
[/MOTION]

{exp}在此动作执行期间不移动时添加{/exp}[HOLD POSITION]
	{must1}{string}
[!HOLD POSITION]

{exp}当前动作使用的默认攻击信息{/exp}[DEFAULT ATTACKINFO]
	{must1}{string}
[!DEFAULT ATTACKINFO]

// mkjung 120516 添加
[AUTOEND]
	{must1}{int(:)}
[!AUTOEND]

{exp}条件控制部分，通过添加各种条件来过滤要执行行为的目标{/exp}[TRIGGER]
	{exp}执行检查的总次数，可以通过BEHAVIOR的[TRIGGER]标签重置计数{/exp}[LIMIT]
		{must1}{exp}0表示无限检查{/exp}{int(:)}
	[!LIMIT]

	{exp}决定初始触发器的启用状态{/exp}[ENABLE]
		{must1}{exp}触发器运行(默认){/exp}[ON]
		{must1}{exp}触发器不运行{/exp}[OFF]
	[!ENABLE]

	{exp}要检查的帧编号，每个帧只检查一次，不使用则持续检查{/exp}[FRAME]
		{must1}{exp}起始帧索引{/exp}{int(0:)}
		{must2}{exp}结束帧索引{/exp}{int(0:)}
	[!FRAME]


	// 选项标签开始 //////////////////////////////////////////

	// 通过事件触发的触发器（以ON开头的标签不能重叠）
	{opt1}{exp}只有在受到攻击时才检查{/exp}[ON DAMAGE]
	{opt1}{exp}只有在攻击成功时才检查{/exp}[ON ATTACKSUCCESS]
	{opt1}{exp}当某个对象创建时检查{/exp}[ON CREATE OBJECT]
	{opt1}{exp}当某个对象被销毁时检查{/exp}[ON DESTROY OBJECT]
	{opt1}{exp}当自身被销毁时检查{/exp}[ON DESTROY ME]
	{opt1}{exp}当动作结束时检查{/exp}[ON REMOVE ACTION]
	{opt1}{exp}当动作开始时检查{/exp}[ON SET ACTION]
	{opt1}{exp}当摇晃输入发生时检查{/exp}[ON SHAKE INPUT]
	{opt1}{exp}当撞到无法通过的地方时检查{/exp}[ON MOVE COLLISION]

	{opt2}{exp}只有远程攻击时通过{/exp}{etc}[IS MISSILE DAMAGE]
	{opt2}{exp}只有物理攻击时通过{/exp}{etc}[IS PHYSICAL DAMAGE]
	{opt2}{exp}只有魔法攻击时通过{/exp}{etc}[IS MAGICAL DAMAGE]
	{opt2}{exp}只有无视防御攻击时通过{/exp}{etc}[IS ABSOLUTE DAMAGE]
	{opt2}{exp}只有火属性攻击时通过{/exp}{etc}[IS FIRE DAMAGE]
	{opt2}{exp}只有水属性攻击时通过{/exp}{etc}[IS WATER DAMAGE]
	{opt2}{exp}只有暗属性攻击时通过{/exp}{etc}[IS DARK DAMAGE]
	{opt2}{exp}只有光属性攻击时通过{/exp}{etc}[IS LIGHT DAMAGE]
	{opt2}{exp}只有无属性攻击时通过{/exp}{etc}[IS NONE DAMAGE]

	{opt3}{exp}检查是否面向左{/exp}{etc}[IS DIRECTION LEFT]
	{opt3}{exp}检查是否面向右{/exp}{etc}[IS DIRECTION RIGHT]

	// 选项标签结束 ////////////////////////////////////////////

	{exp}每隔时间检查{/exp}[CHECK TIME]
		{must1}{exp}检查时间间隔(ms){/exp}{int(0:)}
	[!CHECK TIME]

	{exp}只有存在幽灵系列技能时通过{/exp}{etc}[CHECK GHOST]
	{exp}只有存在增益效果时通过{/exp}{etc}[CHECK BUFF]

	{exp}检查特定附魔{/exp}[CHECK SPECIFIC BUFF]
		{must1}{exp}特定ID{/exp}{string}
		{must1}{exp}愤怒附魔{/exp}[ANGER]
		// mkjung 120516 添加
		{must1}[DARKSCALP]
		// mkjung 120518 添加
		{must1}[AGAMEMNON TELEKINESIS]
		{prereq}[ANGER]{/prereq}{must2}{exp}索引{/exp}{int(:)}
		{prereq}[ANGER]{/prereq}{must3}{exp}图层的Alpha值{/exp}{int(:)}
	[!CHECK SPECIFIC BUFF]

	{exp}触发器检查概率{/exp}[IS MEET PROB]
		{must1}{exp}概率(%){/exp}{int(0:)}
	[!IS MEET PROB]

	// 必须存在[ON DAMAGE]或[ON ATTACKSUCCESS]标签才能触发
	{prereq}[ON DAMAGE]|[ON ATTACKSUCCESS]{/prereq}{exp}检查是否硬直{/exp}[CHECK STUCK]
		{must1}{exp}1:硬直时通过, 0:非硬直时通过{/exp}{int(0:1)}
	[!CHECK STUCK]

	{exp}检查是否硬直的标签{/exp}{etc}[IS STUCK]
	{exp}检查是否未硬直的标签{/exp}{etc}[NOT STUCK]

	{exp}是否骑乘坐骑{/exp}[IS MOUNT]
		{must1}{exp}1:骑乘中, 0:未骑乘{/exp}{int(0:1)}
	[!IS MOUNT]

	// mkjung 120511 修改. {}是必需的
	{exp}IF语句。可以使用变量和表达式。可用[GET TIME]获取时间{/exp}[IF]
		// {`变量` 表达式 数字} 表达式([GET TIME]或数字)
		{must1}{exp}ID字符串{/exp}{string}
		{must2}{exp}加法运算符{/exp}[+]
		{must2}{exp}减法运算符{/exp}[-]
		{must2}{exp}乘法运算符{/exp}[*]

		// 添加
		{must2}[/]
		{must2}[>]
		{must2}[=]
		{must2}[<]
		{must2}[>=]
		{must2}[<=]
		{must2}[=>]
		{must2}[=<]

		{must3}{exp}应用数值{/exp}{int(:)}

		//
		{opt1}[+]
		{opt1}[-]
		{opt1}[*]
		{opt1}[/]
		{opt1}[>]
		{opt1}[=]
		{opt1}[<]
		{opt1}[>=]
		{opt1}[<=]
		{opt1}[=>]
		{opt1}[=<]
		{opt2}{exp}获取当前时间(ms){/exp}[GET TIME]
		{opt2}{exp}时间功能{/exp}{int(0:)}

		// {must4}{exp}ID大于等于后参数?{/exp}[>=]
		// {must4}{exp}ID小于等于后参数?{/exp}[<=]
		// {must4}{exp}是否相等{/exp}[=]
		// {must5}{exp}获取当前时间(ms){/exp}[GET TIME]
		// {must5}{exp}时间功能{/exp}{int(:)}
	[!IF][/IF]

	{exp}检查我是否有AI目标{/exp}[IS AI TARGET]
		{must1}{exp}1:有目标时通过, 0:无目标时通过{/exp}{int(0:1)}
	[!IS AI TARGET]

	{exp}检查X号触发器是否可用(触发器可以通过BEHAVIOR的[TRIGGER]标签开关){/exp}[TRIGGER CHECK]
		{must1}{exp}触发器编号{/exp}{int(0:)}
		{must2}{exp}可用{/exp}[ON]
		{must2}{exp}不可用{/exp}[OFF]
	[!TRIGGER CHECK]

	{exp}指定要检查的触发目标范围{/exp}[WHICH]
		{must1}{exp}自身{/exp}[ME]
		{must1}{exp}召唤者{/exp}[SUMMON MASTER]
		{must1}{exp}召唤的对象(被动对象,怪物){/exp}[SUMMON OBJECT]
		{must1}{exp}所有被动对象{/exp}[PASSIVE]
		{must1}{exp}所有AI角色{/exp}[AI CHARACTER]
		{must1}{exp}被创建的对象{/exp}[CREATE OBJECT]	//{prereq}[ON CREATE OBJECT]{/prereq}
		{must1}{exp}被销毁的对象{/exp}[DESTROY OBJECT]	//{prereq}[ON DESTROY OBJECT]{/prereq}
		{must1}{exp}AI上锁定的目标{/exp}[TARGET]
		{must1}{exp}几秒内攻击自己的攻击者{/exp}[LAST ATTACKER]
		{must1}{exp}几秒内攻击自己的攻击者们{/exp}[LAST ATTACKERS]
		{must1}{exp}自己最后造成伤害的对象{/exp}[LAST ATTACKSUCCESS]
		{must1}{exp}自己最后造成伤害的对象们{/exp}[LAST ATTACKSUCCESSES]
		{must1}{exp}最后攻击自己的攻击者(活动对象){/exp}[LAST ACTIVE ATTACKER]
		{must1}{exp}自己最后造成伤害的活动对象{/exp}[LAST ACTIVE ATTACKSUCCESS]
		// mkjung 120515 添加
		{must1}{exp}自己最后造成伤害的角色(包括APC){/exp}[CHARACTER ATTACKSUCCESS]

		{must1}{exp}我方队伍{/exp}[ALL OUR TEAM]
		{must1}{exp}除我方外所有{/exp}[ALL ENEMY]
		{must1}{exp}怪物队伍{/exp}[ALL MONSTER TEAM]
		{must1}{exp}角色队伍{/exp}[ALL CHARACTER TEAM]
		{must1}{exp}所有角色{/exp}[CHARACTER]
		{must1}{exp}所有怪物{/exp}[MONSTER]
		// mkjung 120512 添加
		{must1}{exp}通过CHECKUP条件检查的对象{/exp}[CHECKUP OBJECT]
		{must1}{exp}未通过CHECKUP条件检查的对象{/exp}[DROPOUT OBJECT]

		{must1}{exp}所有角色(不包括AI角色的实际队员){/exp}[PLAYER]
		{must1}{exp}调用保存的对象使用{/exp}[LOAD TARGET]

		// 几秒内攻击自己的攻击者们。第一参数时间，第二参数0=攻击者1=活动对象
		{prereq}[LAST ATTACKERS]{/prereq}{must2}{exp}时间{/exp}{int(0:)}
		{prereq}[LAST ATTACKERS]{/prereq}{must3}{exp}0-攻击者 1-活动对象{/exp}{int(0:1)}
		// 调用保存的对象使用。0是保存时使用的索引
		{prereq}[LOAD TARGET]{/prereq}{must2}{exp}使用的索引{/exp}{int(:)}

		{must1}{exp}选择特定队员{/exp}[PARTY TARGET]
		[!PARTY TARGET][/PARTY TARGET]
		//[!PARTY TARGET]
		{prereq}[PARTY TARGET]{/prereq}{must2}{exp}索引{/exp}[INDEX]
		{prereq}[INDEX]{/prereq}{must3}{exp}索引{/exp}{int(0:3)}
		{prereq}[PARTY TARGET]{/prereq}{opt1}{exp}队员索引{/exp}[CHECK NEXT]
		{prereq}[CHECK NEXT]{/prereq}{must5}{exp}(0 ~ 3){/exp}{int(0:3)}
		{prereq}[PARTY TARGET]{/prereq}{opt2}{exp}是否检查死亡的队员{/exp}[INCLUDE DEAD]
		{prereq}[INCLUDE DEAD]{/prereq}{must7}{exp}0:不检查, 1:检查{/exp}{int(0:1)}
	[!WHICH]

	{prereq}[WHICH]{/prereq}{exp}利用条件标签，从[WHICH]设置的目标中过滤{/exp}[CHECKUP]
		{exp}检查名称是否相同{/exp}[IS NAME]
			{variableString}
		[!IS NAME][/IS NAME]

		{exp}检查分类是否相同{/exp}[IS CATEGORY]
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
			{opt12}{exp}近战型怪物{/exp}[melee combat]
			{opt13}{exp}远程型怪物{/exp}[range combat]
			{opt14}{exp}被动型怪物{/exp}[close-passive]
			{opt15}{exp}谨慎型怪物{/exp}[close-carefully]
			{opt16}{exp}全程霸体{/exp}[full-superarmor]
			{opt17}{exp}强硬型怪物{/exp}[close-tough]
			{opt18}{exp}威胁型怪物{/exp}[close-manace]
			{opt19}{exp}人类护甲{/exp}[human armor]
			{opt20}{exp}建筑护甲{/exp}[fort armor]
			{opt21}{exp}神圣护甲{/exp}[divine armor]
			{opt22}{exp}哥布林{/exp}[goblin]
			{opt23}{exp}牛头怪{/exp}[tau]
			{opt24}{exp}猫妖{/exp}[lugaru]
			{opt25}{exp}固定型{/exp}[fixture]
			{opt26}{exp}不离开初始位置{/exp}[stay]
			{opt27}{exp}近战型被动对象{/exp}[melee]
			{opt28}{exp}投掷型被动对象{/exp}[missile]
			{opt29}{exp}能量型被动对象{/exp}[energy]
			{opt30}{exp}物理型{/exp}[physical]
			{opt31}{exp}魔法型{/exp}[magical]
			{opt32}{exp}子弹型{/exp}[bullet]
			{opt33}{exp}炮弹型{/exp}[cannon]
			{opt34}{exp}爆炸型{/exp}[explosion]
			{opt35}{exp}燃烧型{/exp}[inflame]
			{opt36}{exp}非燃烧型{/exp}[non inflame]
			{opt37}{exp}光属性{/exp}[light]
			{opt38}{exp}暗属性{/exp}[dark]
			{opt39}{exp}水属性{/exp}[water]
			{opt40}{exp}火属性{/exp}[fire]
			{opt41}{exp}建筑型{/exp}[fort]
			// mkjung 120620 添加
			{opt42}{exp}无敌{/exp}[unbeatable]
			// mkjung 120621 添加
			{opt43}{exp}天使{/exp}[angel]
		[!IS CATEGORY][/IS CATEGORY]

		{exp}只检查指定索引的对象{/exp}[IS INDEX]
			{variableInt(:)}
		[!IS INDEX][/IS INDEX]

		{exp}只检查不是指定索引的对象{/exp}[IS NOT INDEX]
			{variableInt(:)}
		[!IS NOT INDEX][/IS NOT INDEX]

		{exp}检查对象类型{/exp}[IS OBJECT TYPE]
			{opt1}{exp}自身{/exp}[ME]
			{opt2}{exp}召唤者{/exp}[SUMMON MASTER]
			{opt3}{exp}召唤的对象{/exp}[SUMMON OBJECT]
			// mkjung 120514 [PASSIVE--> PASSIVE OBJECT] 修改
			{opt4}{exp}所有被动对象{/exp}[PASSIVE OBJECT]
			{opt5}{exp}所有AI角色{/exp}[AI CHARACTER]
			{opt6}{exp}被创建的对象{/exp}[CREATE OBJECT]		//{prereq}[ON CREATE OBJECT]{/prereq}
			{opt7}{exp}被销毁的对象{/exp}[DESTROY OBJECT]		//{prereq}[ON DESTROY OBJECT]{/prereq}
			{opt8}{exp}AI目标{/exp}[TARGET]
			{opt9}{exp}几秒内攻击自己的攻击者{/exp}[LAST ATTACKER]
			{opt10}{exp}几秒内攻击自己的攻击者们{/exp}[LAST ATTACKERS]
			{opt11}{exp}自己最后造成伤害的对象{/exp}[LAST ATTACKSUCCESS]
			{opt12}{exp}自己最后造成伤害的对象们{/exp}[LAST ATTACKSUCCESSES]
			{opt13}{exp}最后攻击自己的攻击者(活动对象){/exp}[LAST ACTIVE ATTACKER]
			{opt14}{exp}自己最后造成伤害的活动对象{/exp}[LAST ACTIVE ATTACKSUCCESS]
			// mkjung 120515 [CHARACTER ATTACKSUCCESS] 添加
			{opt15}{exp}自己最后造成伤害的角色(包括APC){/exp}[CHARACTER ATTACKSUCCESS]
			{opt16}{exp}我方队伍{/exp}[ALL OUR TEAM]
			{opt17}{exp}敌方{/exp}[ALL ENEMY]
			{opt18}{exp}怪物队伍{/exp}[ALL MONSTER TEAM]
			{opt19}{exp}角色队伍{/exp}[ALL CHARACTER TEAM]
			{opt20}{exp}所有角色{/exp}[CHARACTER]
			{opt21}{exp}所有怪物{/exp}[MONSTER]
			// mkjung 120512 [CHECKUP OBJECT] 添加
			{opt22}{exp}通过CHECKUP条件检查的对象{/exp}[CHECKUP OBJECT]
			{opt23}{exp}未通过CHECKUP条件检查的对象{/exp}[DROPOUT OBJECT]
			{opt24}{exp}所有角色(不包括AI角色的实际队员){/exp}[PLAYER]
		[!IS OBJECT TYPE][/IS OBJECT TYPE]

		{exp}检查队伍是否相同{/exp}[IS TEAM]
			{opt1}[MY TEAM]
			{opt2}[ENEMY TEAM]
			{opt3}[MONSTER TEAM]
			{opt4}[CHARACTER TEAM]
		[!IS TEAM][/IS TEAM]

		{exp}检查是否在地图左右边缘{/exp}{etc}[IS END MAP]
		{exp}检查是否在地图上下边缘{/exp}{etc}[IS END MAP VERTICALLY]

		{exp}检查当前目标是否在指定坐标{/exp}[IS IN POS]
			{must1}{exp}X坐标{/exp}{int(:)}
			{must2}{exp}Y坐标{/exp}{int(:)}
			{must3}{exp}Z坐标{/exp}{int(:)}
		[!IS IN POS]

		{exp}检查当前目标是否在指定区域内{/exp}[IS IN AREA]
			{opt1}{exp}基准坐标{/exp}[POS]
				{must1}{exp}基准X坐标{/exp}{int(:)}
				{must2}{exp}基准Y坐标{/exp}{int(:)}
				{must3}{exp}基准Z坐标{/exp}{int(:)}
			[!POS]
			{opt2}{exp}区域范围{/exp}[RANGE]
				{must1}{exp}基准X范围{/exp}{int(:)}
				{must2}{exp}基准Y范围{/exp}{int(:)}
				{must3}{exp}基准Z范围{/exp}{int(:)}
			[!RANGE]
			{opt3}{exp}坐标系{/exp}[COORDINATE]
				{must1}{exp}`RELATIVE`(相对), `ABSOLUTE`(绝对)(省略时默认ABSOLUTE){/exp}{string}
			[!COORDINATE]
		[/IS IN AREA]

		{exp}检查目标状态{/exp}[IS TARGET STATE]
			{must1}{exp}0.站立/移动 1.坐下动作 2.坐姿 3.受击 4.倒地 5.死亡 6.跳跃 7.跳跃攻击 8.攻击 9.抓取 10.召唤开始 11.召唤完成 12.投掷 13.冲刺 14.冲刺攻击 15.拾取物品 16.增益 17.快速起身{/exp}{int(0:17)}
		[!IS TARGET STATE]

		{exp}检查目标不是指定状态{/exp}[IS NOT TARGET STATE]
			{must1}{exp}0.站立/移动 1.坐下动作 2.坐姿 3.受击 4.倒地 5.死亡 6.跳跃 7.跳跃攻击 8.攻击 9.抓取 10.召唤开始 11.召唤完成 12.投掷 13.冲刺 14.冲刺攻击 15.拾取物品 16.增益 17.快速起身{/exp}{int(0:17)}
		[!IS NOT TARGET STATE]

		{exp}X轴速度比较{/exp}[X SPEED]
			{must1}[>]
			{must1}[=]
			{must1}[<]
			{must1}[>=]
			{must1}[<=]
			{must1}[=>]
			{must1}[=<]
			{must2}{exp}检查的X速度(像素/s){/exp}{int(0:)}
		[!X SPEED]

		{exp}Y轴速度比较{/exp}[Y SPEED]
			{must1}[>]
			{must1}[=]
			{must1}[<]
			{must1}[>=]
			{must1}[<=]
			{must1}[=>]
			{must1}[=<]
			{must2}{exp}检查的Y速度(像素/s){/exp}{int(0:)}
		[!Y SPEED]

		{exp}Z轴速度比较{/exp}[Z SPEED]
			{must1}[>]
			{must1}[=]
			{must1}[<]
			{must1}[>=]
			{must1}[<=]
			{must1}[=>]
			{must1}[=<]
			{must2}{exp}检查的Z速度(像素/s){/exp}{int(0:)}
		[!Z SPEED]

		{exp}检查蓄力时间{/exp}[CHARGED TIME]
			{must1}[>]
			{must1}[=]
			{must1}[<]
			{must1}[>=]
			{must1}[<=]
			{must1}[=>]
			{must1}[=<]
			{must2}{exp}检查的时间(ms){/exp}{int(0:)}
		[!CHARGED TIME]

		{exp}检查目标与自身的距离{/exp}[DISTANCE]
			{must1}[>]
			{must1}[=]
			{must1}[<]
			{must1}[>=]
			{must1}[<=]
			{must1}[=>]
			{must1}[=<]
			{must2}{exp}检查的距离(像素){/exp}{int(0:)}
		[!DISTANCE]

		{exp}按左/右数字概率随机通过的条件{/exp}[RANDOM CHECK]
			{must1}{exp}左边{/exp}{int(0:)}
			{must2}{exp}右边{/exp}{int(0:)}
		[!RANDOM CHECK]

		{exp}检查目标的Z坐标{/exp}[ZPOS]
			{must1}[>]
			{must1}[=]
			{must1}[<]
			{must1}[>=]
			{must1}[<=]
			{must1}[=>]
			{must1}[=<]
			{must2}{exp}检查的数值{/exp}{int(:)}
		[!ZPOS]

		[HP],[MP]
			{must1}[>]
			{must1}[=]
			{must1}[<]
			{must1}[>=]
			{must1}[<=]
			{must1}[=>]
			{must1}[=<]
			{must2}{exp}检查的数值{/exp}{int(:)}
			{must3}{exp}百分比{/exp}[%]
			{must3}{exp}数值{/exp}[POINT]
		[!HP],[!MP]

		{exp}检查敌人是否在我范围内{/exp}[CHECK DISTANCE]
			{must1}{exp}X轴范围{/exp}{int(:)}
			{must2}{exp}Y轴范围{/exp}{int(:)}
		[!CHECK DISTANCE]

		{exp}检查特定动作的特定触发器{/exp}[TRIGGER CHECK]
			{must1}[STAY]
			{must1}[MOVE]
			{must1}[SIT]
			{must1}[DOWN]
			{must1}[DAMAGE]
			{must1}[ATTACK]
			{must1}[CUSTOM]
			{must1}[DEFAULT]
			{must1}[PROC]

			// [动作]的[X号]触发器 on/off/reset
			{prereq}[STAY]|[MOVE]|[SIT]|[DOWN]|[DEFAULT]|[PROC]{/prereq}{must2}{exp}触发器编号{/exp}{int(0:)}
			{prereq}[STAY]|[MOVE]|[SIT]|[DOWN]|[DEFAULT]|[PROC]{/prereq}{must3}[ON]
			{prereq}[STAY]|[MOVE]|[SIT]|[DOWN]|[DEFAULT]|[PROC]{/prereq}{must3}[OFF]
			{prereq}[STAY]|[MOVE]|[SIT]|[DOWN]|[DEFAULT]|[PROC]{/prereq}{must3}[RESET]
			// [X号][动作]的[X号]触发器 on/off/reset
			{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must2}{exp}动作编号{/exp}{int(0:)}
			{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must3}{exp}触发器编号{/exp}{int(0:)}
			{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must4}[ON]
			{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must4}[OFF]
			{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must4}[RESET]
		[!TRIGGER CHECK]

		{exp}检查范围内是否有威胁(攻击框){/exp}[CHECK THREAT]
			{must1}{exp}检查距离(像素){/exp}{int(:)}
		[!CHECK THREAT]

		{exp}碰撞检查：碰撞期间持续检查ON MOVE COLLISION{/exp}[AXIS INDEX]
			{must1}{exp}0:X轴 1:Y轴 2:Z轴{/exp}{int(0:2)}
		[!AXIS INDEX]

		{exp}检查队友是否被攻击{/exp}{etc}[IS OURTEAMATTACKED]

		{exp}检查目标异常状态{/exp}{etc}[IS TARGETACTIVESTATUS]
			{must1}{exp}SLOW(0), FREEZE(1), POISON(2), STUN(3), CURSE(4), BLIND(5), LIGHTNING(6), STONE(7), SLEEP(8), BURN(9), WEAPON_BREAK(10), BLEEDING(11), HASTE(12), BLESS(13), ELEMENT(14), CONFUSE(15), HOLD(16), ARMOR_BREAK(17){/exp}{int(0:)}
		[!IS TARGETACTIVESTATUS]

		{opt1}{exp}筛选面对我的对象{/exp}{etc}[FRONTSIDE]
		{opt1}{exp}筛选背对我的对象{/exp}{etc}[BACKSIDE]
		{opt2}{exp}筛选我视野内的对象{/exp}{etc}[WITHIN SIGHT]
		{opt2}{exp}筛选我视野外的对象{/exp}{etc}[OUT OF SIGHT]
		{opt3}{exp}筛选我左边的对象{/exp}[IS LEFT]
		{opt3}{exp}筛选我右边的对象{/exp}[IS RIGHT]

		{exp}检查自定义符号([SET SYMBOL]设置的对象){/exp}[CHECK SYMBOL]
			// mkjung 120704 说明修改
			// 符号值可以是任意int值，不限于0,1
			{must1}{exp}符号值{/exp}{int(0:)}
			{must2}{exp}0(检查),1(不检查){/exp}{int(0:1)}
		[!CHECK SYMBOL]

		// mkjung 120511 CHECKUP 添加
		{prereq}[CHECKUP]{/prereq}{exp}检查通过筛选的对象数量{/exp}[CHECKED NO]
			{must1}[>]
			{must1}[=]
			{must1}[<]
			{must1}[>=]
			{must1}[<=]
			{must1}[=>]
			{must1}[=<]
			{must2}{exp}检查的数值{/exp}{int(:)}
		[!CHECKED NO]

		// mkjung 120511 添加
		{exp}最后攻击优先级{/exp}[LAST TARGET PRIORITY]
			{must1}[LOW]
			{must1}[HIGH]
			{must1}[NEVER]
			{must1}[ALWAYS]
		[!LAST TARGET PRIORITY]

		// mkjung 120514 添加
		{exp}{/exp}{etc}[IS FRONTPOS]
		{exp}{/exp}{etc}[FACE TO FACE]
		[IS GRABABLE]
			{must1}{int(:)}
		[!IS GRABABLE]

		// mkjung 120517 添加
		{exp}检查目标范围{/exp}[CHECK AREA]
			{must1}{exp}X轴前方{/exp}{int(:)}
			{must2}{exp}X轴后方{/exp}{int(:)}
			{must3}{exp}Y轴上方{/exp}{int(:)}
			{must4}{exp}Y轴下方{/exp}{int(:)}
		[!CHECK AREA]

		// mkjung 120517 添加
		{exp}检查是否可攻击{/exp}{etc}[IS DAMAGE ENABLE]

		{exp}伤害框检查{/exp}[IS DAMAGEBOX ENABLE]
			{must1}{exp}0:无伤害框, 1:有伤害框{/exp}{int(0:1)}
		[!IS DAMAGEBOX ENABLE]

		// mkjung 120518 添加
		[IS CHILD]
			{must1}{exp}0:不是子对象, 1:是子对象{/exp}{int(0:1)}
		[!IS CHILD]
	[/CHECKUP]

	// mkjung 120511 添加
	[MOVE TO]
		{must1}[TARGET]
		{must2}{int(:)}
	[!MOVE TO]

	// mkjung 120512 TRIGGER except
	{prereq}[CHECKUP]{/prereq}{exp}检查通过筛选的对象数量{/exp}[CHECKED NO]
		{must1}[>]
		{must1}[=]
		{must1}[<]
		{must1}[>=]
		{must1}[<=]
		{must1}[=>]
		{must1}[=<]
		{must2}{exp}检查的数值{/exp}{int(:)}
	[!CHECKED NO]

	{exp}将目标按条件排序并选取{/exp}[GET TARGET]
		{must1}{exp}选取数量{/exp}{int(0:)}
		{must2}[HP]
		{must2}[MP]
		{must2}[LEVEL]
		{must2}[DISTANCE]
		{must2}[RANDOM]
		{must2}[LAST ATTACKSUCCESS]
		// [RANDOM]不需要HIGH/LOW
		{prereq}[HP]|[MP]|[LEVEL]|[DISTANCE]|[LAST ATTACKSUCCESS]{/prereq}{must3}{exp}升序(低优先){/exp}[LOW]
		{prereq}[HP]|[MP]|[LEVEL]|[DISTANCE]|[LAST ATTACKSUCCESS]{/prereq}{must3}{exp}降序(高优先/最近优先){/exp}[HIGH]
	[!GET TARGET]

	// mkjung 120511 添加
	{etc}[ON END BEHAVIOR]

	// mkjung 120518 [DO BEHAVIOR],[DO PROC BEHAVIOR],[DIRECT DO BEHAVIOR]目标参数范围修改
	// mkjung 120518 [DIRECT DO BEHAVIOR]目标参数范围,参数修改
	// mkjung 120521 [DIRECT DO BEHAVIOR]目标参数恢复
	{exp}命令执行控制部分{/exp}[DO BEHAVIOR],[DO PROC BEHAVIOR],[DIRECT DO BEHAVIOR]
		{must1}[ME]
		{must1}[LAST ATTACKER]
		{must1}[LAST ACTIVE ATTACKER]
		{must1}[LAST ATTACKSUCCESS]
		{must1}[CHARACTER ATTACKSUCCESS]
		{must1}[LAST ATTACKSUCCESSES]
		{must1}[LAST ACTIVE ATTACKSUCCESS]
		{must1}[SUMMON MASTER]
		{must1}[TARGET]
		{must1}[CHECKUP OBJECT]
		{must1}[DROPOUT OBJECT]
		{must1}[LOAD TARGET]
		{prereq}[ME]|[LAST ATTACKER]|[LAST ACTIVE ATTACKER]|[LAST ATTACKSUCCESS]|[CHARACTER ATTACKSUCCESS]|[LAST ATTACKSUCCESSES]|[LAST ACTIVE ATTACKSUCCESS]|[SUMMON MASTER]|[TARGET]|[CHECKUP OBJECT]|[DROPOUT OBJECT]{/prereq}{must2}{rndint(:)}
		{prereq}[LOAD TARGET]{/prereq}{must2}{rndint(:)}
		{prereq}[LOAD TARGET]{/prereq}{must3}{int(:)}
	[!DO BEHAVIOR],[!DO PROC BEHAVIOR],[!DIRECT DO BEHAVIOR]

	{exp}经过指定时间后调用BEHAVIOR{/exp}[DELAY DO BEHAVIOR]
		{must1}[ME]
		{must1}[SUMMON MASTER]
		{must1}[CHECKUP OBJECT]
		{must1}[DROPOUT OBJECT]
		{must1}[TARGET]
		{must1}[LAST ATTACKER]
		{must1}[LAST ACTIVE ATTACKER]
		{must1}[LAST ATTACKSUCCESS]
		{must1}[LOAD TARGET]
		// mkjung 120516 [LAST ATTACKSUCCESSES] 添加
		{must1}[LAST ATTACKSUCCESSES]

		// 行为索引
		{prereq}[ME]|[SUMMON MASTER]|[CHECKUP OBJECT]|[DROPOUT OBJECT]|[TARGET]|[LAST ATTACKER]|[LAST ACTIVE ATTACKER]|[LAST ATTACKSUCCESS]|[LAST ATTACKSUCCESSES]{/prereq}{must2}{exp}行为索引{/exp}{rndint(:)}
		// 延迟时间
		{prereq}[ME]|[SUMMON MASTER]|[CHECKUP OBJECT]|[DROPOUT OBJECT]|[TARGET]|[LAST ATTACKER]|[LAST ACTIVE ATTACKER]|[LAST ATTACKSUCCESS]|[LAST ATTACKSUCCESSES]{/prereq}{must3}{exp}延迟时间(ms){/exp}{int(0:)}

		{prereq}[LOAD TARGET]{/prereq}{must2}{exp}目标索引{/exp}{int(:)}
		{prereq}[LOAD TARGET]{/prereq}{must3}{exp}行为索引{/exp}{int(:)}
		{prereq}[LOAD TARGET]{/prereq}{must4}{exp}延迟时间(ms){/exp}{int(0:)}
	[!DELAY DO BEHAVIOR]

	// mkjung 120517 {must1 int}-->must2 修改
	{exp}保存特定对象。之后可用[LOAD TARGET]标签调用{/exp}[SAVE TARGET OBJECT]
		{must1}{exp}将筛选对象中的第一个保存到X号{/exp}{int(0:)}
		{must1}[TARGET]
		{must1}[LAST ATTACKER]
		{must1}[LAST ACTIVE ATTACKER]
		{must1}[LAST ATTACKSUCCESS]
		{must1}[SUMMON MASTER]
		// mkjung 120516 [LAST ATTACKSUCCESSES] 添加
		{must1}[LAST ATTACKSUCCESSES]
		{opt1}{exp}将对象保存到X号{/exp}{int(0:)}
	[!SAVE TARGET OBJECT]

	// mkjung 120516 添加
	{exp}快速通关-闪电检查{/exp}[REALDUNGEON CHECKUP]
		{must1}{int(:)}
		{must2}{int(:)}
		{must3}{int(:)}
	[!REALDUNGEON CHECKUP]

	// mkjung 120516 添加
	[CHECK PARTYMEMBERS STATE]
		{must1}{exp}全体存活时通过{/exp}[ALL ALIVE]
		{must1}{exp}有一人死亡时通过{/exp}[EVEN ONE DEATH]
	[!CHECK PARTYMEMBERS STATE]
[/TRIGGER]

{exp}行为控制部分，控制从[TRIGGER]传递过来的目标{/exp}[BEHAVIOR]

	{exp}召唤被动对象{/exp}[CREATE PASSIVEOBJECT]
		// INDEX, PARTICLE FILENAME, LEVEL, POS 必须按顺序填写
		{must1}{exp}被动对象索引{/exp}[INDEX]
			// mkjung 120516 int->rndint 修改
			{must1}{exp}索引{/exp}{rndint(:)}
		[!INDEX]
		{must2}{exp}粒子路径设置{/exp}[PARTICLE FILENAME]
			{must1}{exp}粒子路径{/exp}{string}
		[!PARTICLE FILENAME]
		{must3}{exp}被动对象等级{/exp}[LEVEL]
			{must1}{exp}等级{/exp}{int(0:)}
		[!LEVEL]
		{must4}{exp}坐标设置{/exp}[POS]
			{must1}{exp}X坐标{/exp}{rndint(:)}
			{must2}{exp}Y坐标{/exp}{rndint(:)}
			{must3}{exp}Z坐标{/exp}{rndint(:)}
		[!POS]
		{opt1}{exp}使用下落模式{/exp}[USE ANGLE]
			{must1}{exp}下落角度(度){/exp}{int(0:360)}
			{must2}{exp}初始Z坐标{/exp}{int(0:)}
			{must3}{exp}下落速度(像素/s){/exp}{int(0:)}
			{must4}{exp}碰撞地面处理(0:贯穿,1:滑动,2:停止,3:消失){/exp}{int(0:3)}
		[!USE ANGLE]
		// mkjung 120517 添加
		{opt2}{etc}[USE MY TEAM]
		{opt2}{exp}以中立队伍出现{/exp}{etc}[USE NEUTRAL TEAM]
		{opt2}{exp}以目标队伍出现(默认是主人的队伍){/exp}[USE TARGET TEAM]
		{opt3}{exp}使用自身方向{/exp}{etc}[USE MY DIRECTION]
		// mkjung 120517 添加
		{opt3}{exp}不进行方向修正{/exp}{etc}[NOT USE OBJECT DIRECTION]
		{opt4}{exp}以自身为基准设置坐标(相对坐标){/exp}{etc}[USE MY BASEPOS]
		{opt4}{exp}以地图为基准设置坐标(绝对坐标){/exp}{etc}[USE MAP POS]
		{opt5}{exp}指定创建时的面对方向{/exp}[FIX DIRECTION]
			{must1}[NEUTRAL]
			{must1}[LEFT]
			{must1}[RIGHT]
			{must1}[RANDOM]
		[!FIX DIRECTION]
		{opt6}{exp}警告标记修正{/exp}[WARNING MARK]
			{must1}{exp}X位置修正{/exp}{int(:)}
			{must2}{exp}Y位置修正{/exp}{int(:)}
			// mkjung 120517 int-->rndint
			{must3}{exp}延迟{/exp}{rndint(:)}
			{must4}{exp}警告标记种类(1:红普通,2:红大型,3:红普通仅友军可见,4:红大型仅友军可见,5:绿普通,6:绿大型){/exp}{int(1:6)}
		[!WARNING MARK]
		{opt7}{exp}是否以目标Z坐标为基准{/exp}{etc}[USE OBJECT ZPOS]
		{opt8}{exp}设置为跟随目标{/exp}{etc}[FOLLOWING TARGET]
		{opt9}{exp}检查是否可移动位置{/exp}{etc}[MOVABLE POS ONLY]
		// mkjung 120514 添加
		{opt10}{exp}无召唤效果{/exp}{etc}[NO EFFECT]
	[/CREATE PASSIVEOBJECT]

	{exp}召唤怪物{/exp}[SUMMON MONSTER]
		// INDEX, LEVEL, POS 必须按顺序填写
		{must1}{exp}索引{/exp}[INDEX]
		// mkjung 120515 int->rndint 修改
			{must1}{rndint(:)}
		[!INDEX]
		{must2}{exp}魔法等级{/exp}[LEVEL]
			{must1}{int(0:)}
		[!LEVEL]
		{must3}{exp}相对父对象的坐标{/exp}[POS]
			{must1}{exp}X坐标{/exp}{rndint(:)}
			{must2}{exp}Y坐标{/exp}{rndint(:)}
			{must3}{exp}Z坐标{/exp}{rndint(:)}
		[!POS]
		{opt1}{exp}无召唤效果{/exp}{etc}[NO EFFECT]
		{opt2}{exp}魔法阵效果{/exp}{etc}[MAGIC CIRCLE]
		{opt3}{exp}跳跃出现{/exp}[JUMP OUT]
			{must1}{exp}X速度{/exp}{rndint(:)}
			{must2}{exp}Y速度{/exp}{rndint(:)}
			// mkjung 120515 int->rndint 修改
			{must3}{exp}高度{/exp}{rndint(:)}
			{must4}[NEUTRAL]
			{must4}[LEFT]
			{must4}[RIGHT]
			{must4}[RANDOM]
			{must5}[NEUTRAL]
			{must5}[UP]
			{must5}[DOWN]
			{must5}[RANDOM]
		[!JUMP OUT]
		{opt4}{exp}以目标队伍出现(默认是主人的队伍){/exp}{etc}[USE TARGET TEAM]
		{opt5}{exp}X轴移动使用自身面对方向{/exp}{etc}[USE MY DIRECTION]
		{opt6}{exp}以自身坐标作为相对坐标基准{/exp}{etc}[USE MY BASEPOS]
		{opt7}{exp}不进行方向修正{/exp}{etc}[NOT USE OBJECT DIRECTION]
		{opt8}{exp}使用地图绝对坐标{/exp}{etc}[USE MAP POS]
		{opt9}{exp}队伍指定{/exp}[TEAM]
			{must1}{exp}0~:角色队 100~:怪物队 200~:中立{/exp}{int(0:)}
		[!TEAM]
		{opt10}{exp}Z坐标跟随对象坐标{/exp}{etc}[USE OBJECT ZPOS]
		{opt11}{exp}召唤物存活时间设置{/exp}[SUMMON TIME]
			{must1}{exp}存活时间(ms){/exp}{int(0:)}
		[!SUMMON TIME]

		// mkjung 120518 添加
		{opt12}[SUMMON MARK]
			{must1}{exp}召唤标记显示值{/exp}{int(0:)} // 隐藏地面召唤标记
		[!SUMMON MARK]

		// mkjung 120518 添加
		{exp}指定面对方向{/exp}[FIX DIRECTION]
			{must1}[NEUTRAL]
			{must1}[LEFT]
			{must1}[RIGHT]
			{must1}[RANDOM]
		[!FIX DIRECTION]
	[/SUMMON MONSTER]

	{exp}召唤APC{/exp}[SUMMON APC]
		// INDEX, LEVEL, POS 必须按顺序填写
		{must1}{exp}索引{/exp}[INDEX]
			{must1}{int(0:)}
		[!INDEX]
		{must2}{exp}魔法等级{/exp}[LEVEL]
			{must1}{int(0:)}
		[!LEVEL]
		{must3}{exp}相对父对象的坐标{/exp}[POS]
			{must1}{exp}X坐标{/exp}{int(:)}
			{must2}{exp}Y坐标{/exp}{int(:)}
			{must3}{exp}Z坐标{/exp}{int(:)}
		[!POS]
		{opt1}{exp}无召唤效果{/exp}{etc}[NO EFFECT]
		{opt2}{exp}魔法阵效果{/exp}{etc}[MAGIC CIRCLE]
		{opt3}[JUMP OUT]
			{must1}{exp}x速度{/exp}{int(:)}
			{must2}{exp}y速度{/exp}{int(:)}
			{must3}{exp}高度{/exp}{int(:)}
			{must4}[NEUTRAL]
			{must4}[LEFT]
			{must4}[RIGHT]
			{must4}[RANDOM]
			{must5}[NEUTRAL]
			{must5}[UP]
			{must5}[DOWN]
			{must5}[RANDOM]
		[!JUMP OUT]
		{opt4}{exp}以目标队伍出现{/exp}{etc}[USE TARGET TEAM]
		{opt5}{exp}使用自身方向{/exp}{etc}[USE MY DIRECTION]
		{opt6}{exp}以自身坐标为基准{/exp}{etc}[USE MY BASEPOS]
		{opt7}{exp}不进行方向修正{/exp}{etc}[NOT USE OBJECT DIRECTION]
		{opt8}{exp}使用地图绝对坐标{/exp}{etc}[USE MAP POS]
		{opt9}{exp}Z坐标跟随对象坐标{/exp}{etc}[USE OBJECT ZPOS]
		{opt10}{exp}召唤物存活时间设置{/exp}[SUMMON TIME]
			{must1}{exp}时间{/exp}{int(0:)}
		[!SUMMON TIME]
		{opt11}{exp}跟随召唤者过图{/exp}{etc}[FOLLOW SUMMONER]
		{opt12}{etc}[SUMMON TYPE]
			{must1}[WITHOUT SUMMONER NONE]
			{must1}[WITHOUT SUMMONER DIE]
		[!SUMMON TYPE]
	[/SUMMON APC]

	{exp}助推器附魔{/exp}[BOOSTER APPENDAGE]
		{opt1}{exp}是否根据高度跟踪相机(省略:不跟踪){/exp}{etc}[ZPOS CAMERA VIEW]
		{opt2}{exp}助推器加速度{/exp}[BOOSTER ACCEL]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[!BOOSTER ACCEL]
		{opt3}{exp}助推器初速度{/exp}[BOOSTER VELOCITY]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[!BOOSTER VELOCITY]
		{opt4}{exp}助推器能量消耗时间(ms){/exp}[BOOSTER USING TIME]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[!BOOSTER USING TIME]
		{opt5}{exp}助推器能量恢复时间(ms){/exp}[BOOSTER RECOVERY TIME]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[!BOOSTER RECOVERY TIME]
		{opt6}{exp}回避加速度(>0){/exp}[EVADE ACCEL]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[!EVADE ACCEL]
		{opt7}{exp}重力加速度(>=0){/exp}[GRAVITY]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[!GRAVITY]
		{opt8}{exp}下落初速度(>=0){/exp}[FALLING INIT VELOCITY]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[![FALLING INIT VELOCITY]
		{opt9}{exp}终端速度(>0){/exp}[TERMINAL VELOCITY]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[!TERMINAL VELOCITY]
		{opt10}{exp}下落初始高度(>0){/exp}[HEIGHT]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[!HEIGHT]
		{opt11}{exp}下落时相机停止跟随的高度(>0){/exp}[LIMIT HEIGHT]
			{must1}{exp}省略时:0{/exp}{int(0:)}
		[!LIMIT HEIGHT]
		{opt12}{exp}初始位置{/exp}[INIT POS]
			{must1}{exp}初始X坐标{/exp}{int(:)}
			{must2}{exp}初始Y坐标{/exp}{int(:)}
			{must3}{exp}初始Z坐标{/exp}{int(:)}
		[!INIT POS]
		{opt13}{exp}移动时各线段间距(>0){/exp}[LINE GAP]
			{must1}{exp}省略时:200{/exp}{int(0:)}
		[!LINE GAP]
		{opt14}{exp}是否禁用键盘输入{/exp}{etc}[DISABLE KEYINPUT]
		{opt15}[DEFAULT ANI]
			{must1}{exp}路径{/exp}{string}
		[!DEFAULT ANI]
		{opt16}[BOOSTING ANI]
			{must1}{exp}路径{/exp}{string}
		[!BOOSTING ANI]
	[/BOOSTER APPENDAGE]

	{exp}中心坐标{/exp}[SET MOVABLE AREA]
		{exp}基准坐标(省略:0 0 0){/exp}[POS]
			{must1}{exp}基准X坐标{/exp}{int(:)}
			{must2}{exp}基准Y坐标{/exp}{int(:)}
			{must3}{exp}基准Z坐标{/exp}{int(:)}
		[!POS]
		{exp}各值的1/2确定范围(>=0,非偶数时有1px误差){/exp}[RANGE]
			{must1}{exp}X范围{/exp}{int(0:)}
			{must2}{exp}Y范围{/exp}{int(0:)}
			{must3}{exp}Z范围{/exp}{int(0:)}
		[!RANGE]
		{exp}设置是相对坐标还是绝对坐标{/exp}[COORDINATE]
			{must1}{exp}相对:`RELATIVE` 绝对:`ABSOLUTE`{/exp}{string}
		[!COORDINATE]
	[/SET MOVABLE AREA]

	{exp}将重力值改为指定值{/exp}[CHANGE GRAVITY]
		{must1}{int(0:)}
	[!CHANGE GRAVITY]

	{exp}传送目标或自身{/exp}[TELEPORT]
		{must1}{exp}移动坐标(中心轴){/exp}[POS]
			{must1}{exp}移动X坐标{/exp}{rndint(:)}
			{must2}{exp}移动Y坐标{/exp}{rndint(:)}
			{must3}{exp}移动Z坐标{/exp}{rndint(:)}
		[!POS]
		{opt1}{exp}是否使用自身方向{/exp}{etc}[USE MY DIRECTION]
		{opt1}{exp}不进行方向修正(强制向右){/exp}{etc}[NOT USE OBJECT DIRECTION]
		{opt2}{exp}以自身坐标为基准移动{/exp}{etc}[USE MY BASEPOS]
		{opt2}{exp}以地图绝对坐标为基准移动{/exp}{etc}[USE MAP POS]
		{opt3}{exp}不使用基准对象的Z位置{/exp}{etc}[NOT USE OBJECT ZPOS]
		{opt4}{exp}传送自身{/exp}{etc}[MOVE ME]
		{opt4}{exp}传送目标{/exp}{etc}[MOVE TARGET]
		{opt5}{exp}允许传送固定型怪物{/exp}{etc}[ALLOW FIXTURE]
		// mkjung 120518 添加
		{opt6}[USE EFFECT]
	[/TELEPORT]

	// mkjung 120511 添加
	// mkjung 120516 修改
	{exp}变量赋值，可进行运算或获取对象当前时间{/exp}[DIM]
		// {`变量` [=] 数字 or `变量`} [+] 数字
		{must1}{exp}变量名{/exp}{string}
		{must2}{exp}赋值运算符{/exp}[=]

		{must3}{exp}获取当前时间(ms){/exp}[GET TIME]
		{must3}{exp}应用数值{/exp}{int(:)}
		{must3}{exp}变量名{/exp}{string}

		{opt1}[+]
		{opt1}[-]
		{opt1}[*]
		{opt1}[/]
		{opt1}[>]
		{opt1}[<]
		{opt1}[>=]
		{opt1}[<=]
		{opt1}[=>]
		{opt1}[=<]
		{opt2}{exp}变量名{/exp}{string}
		{opt2}{exp}应用数值{/exp}{int(:)}
	[!DIM][/DIM]

	{exp}更改attackInfo文件{/exp}[CHANGE ATTACKINFO]
		{must1}{exp}文件路径{/exp}{string}
		{must1}{exp}恢复为[DEFAULT ATTACKINFO]指定的攻击信息{/exp}[DEFAULT]
	[!CHANGE ATTACKINFO]

	{exp}设置目标速度{/exp}[SET SPEED]
		{opt1}{exp}X轴速度{/exp}[X AXIS]
			{must1}{rndint(0:)}
		[!X AXIS]
		{opt2}{exp}Y轴速度{/exp}[Y AXIS]
			{must1}{rndint(0:)}
		[!Y AXIS]
		{opt3}{exp}Z轴速度{/exp}[Z AXIS]
			{must1}{rndint(0:)}
		[!Z AXIS]
		{opt4}{exp}不使用方向，绝对方向默认右下{/exp}{etc}[NOT USE DIRECTION]
		{opt4}{exp}使用自身方向{/exp}{etc}[USE MY DIRECTION]
	[/SET SPEED]

	{exp}设置目标加速度{/exp}[SET ACCEL]
		{exp}{/exp}[X AXIS]
			{must1}{int(0:)}
		[!X AXIS]
		{exp}{/exp}[Y AXIS]
			{must1}{int(0:)}
		[!Y AXIS]
		{exp}使用自身方向{/exp}{etc}[USE MY DIRECTION]
	[/SET ACCEL]

	{exp}创建粒子{/exp}[PARTICLE]
		{must1}{exp}粒子文件相对路径{/exp}{string}
		// mkjung 120518 must-->opt 修改
		{opt1}{exp}粒子X坐标{/exp}{int(:)}
		{opt2}{exp}粒子Y坐标{/exp}{int(:)}
		{opt3}{exp}粒子Z坐标{/exp}{int(:)}
	[!PARTICLE]

	{exp}控制特定动作的触发器开关{/exp}[TRIGGER]
		{must1}{exp}触发器编号{/exp}{int(0:)}
		{must1}[STAY]
		{must1}[MOVE]
		{must1}[SIT]
		{must1}[DOWN]
		{must1}[DAMAGE]
		{must1}[ATTACK]
		{must1}[CUSTOM]
		{must1}[DEFAULT]
		{must1}[PROC]

		// [X号]触发器 on/off/reset
		{prereq}{int}{/prereq}{must2}[ON]
		{prereq}{int}{/prereq}{must2}[OFF]
		{prereq}{int}{/prereq}{must2}[RESET]
		// [动作]的[X号]触发器 on/off/reset
		{prereq}[STAY]|[MOVE]|[SIT]|[DOWN]|[DEFAULT]|[PROC]{/prereq}{must2}{exp}触发器编号{/exp}{int(0:)}
		{prereq}[STAY]|[MOVE]|[SIT]|[DOWN]|[DEFAULT]|[PROC]{/prereq}{must3}[ON]
		{prereq}[STAY]|[MOVE]|[SIT]|[DOWN]|[DEFAULT]|[PROC]{/prereq}{must3}[OFF]
		{prereq}[STAY]|[MOVE]|[SIT]|[DOWN]|[DEFAULT]|[PROC]{/prereq}{must3}[RESET]
		// [X号][动作]的[X号]触发器 on/off/reset
		{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must2}{exp}动作编号{/exp}{int(0:)}
		{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must3}{exp}触发器编号{/exp}{int(0:)}
		{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must4}[ON]
		{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must4}[OFF]
		{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must4}[RESET]
	[!TRIGGER]

	{exp}改变浮空型对象的高度{/exp}[CHANGE FLOATING HEIGHT]
		{must1}{exp}浮空高度(像素){/exp}{int(0:)}
	[!CHANGE FLOATING HEIGHT]

	{exp}恢复HP或MP。负数可造成伤害。有特效输出{/exp}[RESTORE]
		{must1}[HP]
		{must1}[MP]
		{must2}{exp}正:恢复,负:减少{/exp}{int(:)}
		{must3}{exp}数值{/exp}[POINT]
		{must3}{exp}百分比{/exp}[%]
	[!RESTORE]

	{exp}直接销毁目标{/exp}{etc}[DESTROY]

	{exp}执行行为{/exp}[SEND DO BEHAVIOR]
		{must1}[ME]
		{must1}[CHECKUP OBJECT]
		{must1}[DROPOUT OBJECT]
		{must1}[TARGET]
		{must1}[LAST ATTACKER]
		{must1}[LAST ACTIVE ATTACKER]
		{must1}[LAST ATTACKSUCCESS]
		{must1}[SUMMON MASTER]
		{must1}[LOAD TARGET]
		{must2}{exp}行为索引{/exp}{int(:)}
	[!SEND DO BEHAVIOR]

	// mkjung 120511 修改
	{exp}开启/关闭/重置攻击框{/exp}[ATTACKRECT]
		{must1}[ON]
		{must1}[OFF]
		// mkjung 120511 添加
		{must1}[RESET]
	[!ATTACKRECT]

	// mkjung 120511 添加
	[SET SAVED TARGET]
		{must1}{int(:)}
	[!SET SAVED TARGET]

	// mkjung 120511 添加
	[MOVE TO TARGET]
		{must1}{int(:)}
	[!MOVE TO TARGET]

	{exp}强制设置HP为指定数值{/exp}[SET HP]
		{must1}{exp}HP数值{/exp}{int(0:)}
	[!SET HP]

	{exp}改变目标方向{/exp}[SET DIRECTION]
		{must1}[LEFT]
		{must1}[RIGHT]
		{must1}{exp}面向当前AI目标{/exp}[TO TARGET]
		{must1}[RANDOM]
		{must1}{exp}反向{/exp}[REVERSE]
		{must1}{exp}面向自身方向{/exp}[MY DIRECTION]
		{must1}{exp}面向自身反方向{/exp}[MY OPPOSITE DIRECTION]
		// mkjung 120518 添加
		{must1}[MY CURRENT DIRECTION]
	[!SET DIRECTION]

	{exp}读条后自动执行指定行为{/exp}[CASTING]
		{must1}{exp}读条持续时间{/exp}{int(:)}
		{must2}{exp}行为索引{/exp}{int(:)}
	[!CASTING]

	{exp}动作切换也继续读条{/exp}[ABS CASTING]
		{must1}{exp}读条时间{/exp}{rndint(0:)}
		{must2}{exp}行为索引{/exp}{int(:)}
	[!ABS CASTING]

	{exp}显示读条并读条{/exp}[CASTING EX]
		{must1}{exp}读条时间{/exp}{int(0:)}
		{must2}{exp}读条后执行的行为索引{/exp}{int(:)}
		{must3}[NORMAL]
		{must3}[ABSOLUTE]
		{must4}[DISPLAY TARGET]
		{must4}[DISPLAY ME]
		{must5}[DISPLAY SCREEN]
		{must6}[DO ME]
	[/CASTING EX]

	{exp}切换当前动作。可立即切换或等待动画结束{/exp}[SET ACTION]
		{must1}[STAND]
		{must1}[DAMAGE]
		{must1}[HOLD]
		{must1}[DOWN]
		{must1}[SIT]
		{must1}[DIE]
		{must1}[ATTACK]
		{must1}[CUSTOM]
		{must1}[PATTERN]

		{prereq}[STAND]|[HOLD]|[SIT]|[DIE]{/prereq}{must2}[NOW]
		{prereq}[STAND]|[HOLD]|[SIT]|[DIE]{/prereq}{must2}[END]

		{prereq}[DAMAGE]{/prereq}{must2}[DIRECTION]
		{prereq}[DAMAGE]{/prereq}{must2}[HIT DELAY]
		{prereq}[DAMAGE]{/prereq}{must2}[DAMAGE MOTION]
		{prereq}[DAMAGE]{/prereq}{must2}[HIT TYPE]
		{prereq}[DAMAGE]{/prereq}{must2}[RIGIDITY]
		{prereq}[DAMAGE]{/prereq}{must2}[FORCE HIT STUN TIME]
		{prereq}[DAMAGE]{/prereq}{must2}[KNOCK BACK TYPE]
		{prereq}[DAMAGE]{/prereq}{must2}[KNOCK BACK PIXEL]

		{prereq}[DIRECTION]{/prereq}{must3}[LEFT]
		{prereq}[DIRECTION]{/prereq}{must3}[RIGHT]
		{prereq}[DIRECTION]{/prereq}{must3}[RANDOM]
		{prereq}[DIRECTION]{/prereq}{must3}[REVERSE]
		{prereq}[DIRECTION]{/prereq}{must3}[MY DIRECTION]
		{prereq}[DIRECTION]{/prereq}{must3}[MY OPPOSITE DIRECTION]
		{prereq}[DIRECTION]{/prereq}{must4}[NOW]
		{prereq}[DIRECTION]{/prereq}{must4}[END]

		{prereq}[HIT DELAY]|[DAMAGE MOTION]|[RIGIDITY]|[FORCE HIT STUN TIME]|[KNOCK BACK PIXEL]{/prereq}{must3}{int(:)}
		{prereq}[HIT DELAY]|[DAMAGE MOTION]|[RIGIDITY]|[FORCE HIT STUN TIME]|[KNOCK BACK PIXEL]{/prereq}{must4}[NOW]
		{prereq}[HIT DELAY]|[DAMAGE MOTION]|[RIGIDITY]|[FORCE HIT STUN TIME]|[KNOCK BACK PIXEL]{/prereq}{must4}[END]

		{prereq}[HIT TYPE]{/prereq}{must3}[KNOCK]
		{prereq}[HIT TYPE]{/prereq}{must3}[SLASH]
		{prereq}[HIT TYPE]{/prereq}{must3}[BURN]
		{prereq}[HIT TYPE]{/prereq}{must3}[CUSTOM]
		{prereq}[HIT TYPE]{/prereq}{must3}[MANA BURN]

		{prereq}[KNOCK BACK TYPE]{/prereq}{must3}[NORMAL]
		{prereq}[KNOCK BACK TYPE]{/prereq}{must3}[KNOCK BACK]
		{prereq}[KNOCK BACK TYPE]{/prereq}{must3}[SHORT KNOCK BACK]
		{prereq}[KNOCK BACK TYPE]{/prereq}{must3}[PIXEL WITHOUT DAMAGE TIME]
		{prereq}[KNOCK BACK TYPE]{/prereq}{must3}[NOT BACK]
		{prereq}[HIT TYPE]|[KNOCK BACK TYPE]{/prereq}{must4}[NOW]
		{prereq}[HIT TYPE]|[KNOCK BACK TYPE]{/prereq}{must4}[END]

		{prereq}[DOWN]{/prereq}{must2}[DEFAULT]
		{prereq}[DOWN]{/prereq}{must2}[LEFT]
		{prereq}[DOWN]{/prereq}{must2}[RIGHT]
		{prereq}[DOWN]{/prereq}{must2}[RANDOM]
		{prereq}[DOWN]{/prereq}{must2}[MY DIRECTION]
		{prereq}[DOWN]{/prereq}{must2}[MY OPPOSITE DIRECTION]

		{prereq}[DOWN]{/prereq}{must3}{int(0:2)}
		{prereq}[DOWN]{/prereq}{must4}[FORCE]
		{prereq}[DOWN]{/prereq}{must4}[BOUNCE]
		{prereq}[DOWN]{/prereq}{must4}[VALUE]
		{prereq}[FORCE]|[BOUNCE]|[VALUE]{/prereq}{must5}{int(:)}
		{prereq}[FORCE]|[BOUNCE]|[VALUE]{/prereq}{must6}{int(:)}
		{prereq}[FORCE]|[BOUNCE]|[VALUE]{/prereq}{must7}[NOW]
		{prereq}[FORCE]|[BOUNCE]|[VALUE]{/prereq}{must7}[END]

		{prereq}[ATTACK]|[CUSTOM]|[PATTERN]{/prereq}{must2}{rndint(:)}
		{prereq}[ATTACK]|[CUSTOM]|[PATTERN]{/prereq}{must3}[NOW]
		{prereq}[ATTACK]|[CUSTOM]|[PATTERN]{/prereq}{must3}[END]
	[!SET ACTION]

	{exp}强制设置动画帧{/exp}[SET FRAME]
		{must1}{exp}动画帧索引{/exp}{int(0:)}
	[!SET FRAME]

	{exp}输出台词{/exp}[SAY SPEECH]
		{must1}{exp}台词{/exp}{string}
	[!SAY SPEECH]

	{exp}在指定位置输出台词{/exp}[SAY SPEECH WITH POSITION]
		{must1}{exp}台词{/exp}{string}
		{must2}{exp}X坐标{/exp}{int(:)}
		{must3}{exp}Y坐标{/exp}{int(:)}
	[!SAY SPEECH WITH POSITION]

	{exp}屏幕震动{/exp}[SHAKING]
		{must1}{exp}强度{/exp}{int(0:)}
		{must2}{exp}持续时间(ms){/exp}{int(0:)}
	[!SHAKING]

	{exp}是否显示摇晃输入{/exp}[SHAKE INPUT]
		{must1}[ON]
		{must1}[OFF]
	[!SHAKE INPUT]

	{exp}抓取中替换动画为受击动画{/exp}{etc}[FLIP HOLD ANIMATION]
	{exp}强制攻击指定坐标上的对象{/exp}[APPEND HIT]
		{must1}{exp}X坐标{/exp}{int(:)}
		{must2}{exp}Y坐标{/exp}{int(:)}
		{must3}{exp}Z坐标{/exp}{int(:)}
	[!APPEND HIT]

	{exp}保存当前位置，配合[LOAD POSITION]使用{/exp}{etc}[SAVE POSITION]

	// mkjung 120511 修改 (END标签 opt处理)
	// mkjung 120516 修改 (所有标签 opt处理)
	{exp}强制设置目标位置(帧单位)。无END:固定位置。有END:起点到终点移动{/exp}[SET POS FORCE]
		{opt1}{exp}X起点{/exp}[X START]
			{must1}{exp}可随机{/exp}{rndint(:)}
		[!X START]

		{opt2}{exp}X终点{/exp}[X END]
			{must1}{exp}可随机{/exp}{rndint(:)}
		[!X END]

		{opt3}{exp}Y起点{/exp}[Y START]
			{must1}{exp}可随机{/exp}{rndint(:)}
		[!Y START]

		{opt4}{exp}Y终点{/exp}[Y END]
			{must1}{exp}可随机{/exp}{rndint(:)}
		[!Y END]

		{opt5}{exp}Z起点{/exp}[Z START]
			{must1}{exp}可随机{/exp}{rndint(:)}
		[!Z START]

		{opt6}{exp}Z终点{/exp}[Z END]
			{must1}{exp}可随机{/exp}{rndint(:)}
		[!Z END]

		{opt7}{exp}是否使用自身方向{/exp}{etc}[USE MY DIRECTION]

		// 三选一
		{opt8}{exp}以自身坐标为基准{/exp}{etc}[USE MY BASEPOS]
		{opt8}{exp}以目标坐标为基准{/exp}{etc}[USE TARGET POS]
		{opt8}{exp}使用地图绝对坐标{/exp}{etc}[USE MAP POS]

		{opt9}{exp}不参考对象方向{/exp}{etc}[NOT USE OBJECT DIRECTION]

		// 三选一
		{opt10}{exp}线性移动{/exp}{etc}[MOVE UNIFORM]
		{opt10}{exp}加速移动{/exp}{etc}[MOVE ACCELATE]
		{opt10}{exp}减速移动{/exp}{etc}[MOVE REDUCE]

		// 二选一
		{opt11}{exp}移动自身{/exp}{etc}[MOVE ME]
		{opt11}{exp}移动目标{/exp}{etc}[MOVE TARGET]
	[/SET POS FORCE]

	{exp}发送消息{/exp}[SEND MESSAGE]
		{must1}[ATTACK_COMMAND]
		{must1}[MOVE_COMMAND]
		{must1}[ETC_COMMAND]
		{must1}[DIE_COMMAND]
		{must2}{exp}索引{/exp}{int(:)}
		{opt1}{exp}目标(1:发送者,0:接收者){/exp}{int(0:1)}
		{opt2}{exp}命令持续时间{/exp}{int(0:)}
	[!SEND MESSAGE]

	{exp}删除怪物指定类别属性{/exp}[REMOVE CATEGORY]
		// mkjung 120703 仅使用FIXTURE
		// {must1}索引{int(0:)}
		// mkjung 120514 添加
		{must1}{exp}固定型怪物开始移动{/exp}[FIXTURE]
	[!REMOVE CATEGORY]

	{exp}插入怪物指定类别属性{/exp}[ADD CATEGORY]
		// mkjung 120703 仅使用FIXTURE
		// {must1}索引{int(0:)}
		// mkjung 120511 添加
		{must1}{exp}固定型怪物停止移动{/exp}[FIXTURE]
	[!ADD CATEGORY]

	{exp}异常状态{/exp}[ACTIVE STATUS]
		// mkjung 120521 ActionScript脚本格式统一修改 -->('[x]' => [x])
		// 减速
		{must1}[slow]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}移速(%){/exp}{int(0:)}
			{must5}{exp}攻速(%){/exp}{int(0:)}
		[!slow]

		// 冰冻
		{must1}[freeze]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
		[!freeze]

		// 中毒
		{must1}[poison]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}伤害{/exp}{int(0:)}
		[!poison]

		// 眩晕
		{must1}[stun]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}伤害{/exp}{int(0:)}
		[!stun]

		// 诅咒
		{must1}[curse]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}力量{/exp}{int(0:)}
			{must5}{exp}体力{/exp}{int(0:)}
			{must6}{exp}智力{/exp}{int(0:)}
			{must7}{exp}精神{/exp}{int(0:)}
		[!curse]

		// 失明
		{must1}[blind]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}视野(%){/exp}{int(0:)}
			{must5}{exp}硬直率增加(+) {/exp}{int(0:)}
		[!blind]

		// 感电
		{must1}[lightning]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}伤害{/exp}{int(0:)}
		[!lightning]

		// 石化
		{must1}[stone]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}伤害{/exp}{int(0:)}
		[!stone]

		// 睡眠
		{must1}[sleep]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
		[!sleep]

		// 灼烧
		{must1}[burn]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}伤害{/exp}{int(0:)}
			{must5}{exp}范围伤害{/exp}{int(0:)}
			{must6}{exp}范围伤害仅对敌人{/exp}{int(0:)}
			{must7}{exp}范围伤害间隔{/exp}{int(0:)}
		[!burn]

		// 武器破坏
		{must1}[weapon break]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}耐久消耗检查次数{/exp}{int(0:)}
		[!weapon break]

		// 出血
		{must1}[bleeding]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}伤害{/exp}{int(0:)}
		[!bleeding]

		// 加速
		{must1}[haste]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}移速(%){/exp}{int(0:)}
			{must5}{exp}攻速(%){/exp}{int(0:)}
		[!haste]

		// 祝福
		{must1}[bless]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}力量{/exp}{int(0:)}
			{must5}{exp}体力{/exp}{int(0:)}
			{must6}{exp}智力{/exp}{int(0:)}
			{must7}{exp}精神{/exp}{int(0:)}
		[!bless]

		// mkjung 120704 [weakness]-->[element] 修改
		// 元素
		{must1}[element]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}伤害减少比例(按剩余HP){/exp}{int(0:)}
		[!element]

		// 混乱
		{must1}[confuse]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}1=怪物混乱时攻击队友{/exp}{int(0:)}
		[!confuse]

		// 抓取
		{must1}[hold]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
		[!hold]

		// 护甲破坏
		{must1}[armor break]
			{must1}{exp}概率{/exp}{int(0:)}
			{must2}{exp}等级{/exp}{int(0:)}
			{must3}{exp}持续时间{/exp}{int(0:)}
			{must4}{exp}耐久消耗检查次数{/exp}{int(0:)}
		[!armor break]
	[!ACTIVE STATUS]

	// mkjung 120413 修改 (childdata标签添加)
	// mkjung 120511 [DELETE APPENDAGE] 标签添加
	[APPENDAGE],[MASTER APPENDAGE],[DELETE APPENDAGE]
		{childdata1}{exp}时间{/exp}{int(0:)}
		{prereq}[MASTER APPENDAGE]{/prereq}{childdata2}{exp}范围{/exp}{int(0:)}
		{prereq}[MASTER APPENDAGE]{/prereq}{childdata3}[MY TEAM]
		{prereq}[MASTER APPENDAGE]{/prereq}{childdata3}[ENEMY TEAM]
		{prereq}[MASTER APPENDAGE]{/prereq}{childdata3}[MONSTER TEAM]
		{prereq}[MASTER APPENDAGE]{/prereq}{childdata3}[CHARACTER TEAM]

		{opt1}[physical attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!physical attack]

		{opt2}[magical attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!magical attack]

		{opt3}[physical defense]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!physical defense]

		{opt4}[magical defense]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!magical defense]

		{opt5}[equipment physical attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!equipment physical attack]

		{opt6}[equipment physical defense]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!equipment physical defense]

		{opt7}[jump power]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!jump power]

		{opt8}[attack speed]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!attack speed]

		{opt9}[move speed]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!move speed]

		{opt10}[cast speed]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!cast speed]

		{opt11}[hp max]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!hp max]

		{opt12}[hp regen rate]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!hp regen rate]

		{opt13}[magical critical hit rate]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!magical critical hit rate]

		{opt14}[physical critical hit rate]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!physical critical hit rate]

		{opt15}[physical back attack critical rate]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!physical back attack critical rate]

		{opt16}[magical back attack critical rate]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!magical back attack critical rate]

		{opt17}[fire element]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!fire element]

		{opt18}[water element]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!water element]

		{opt19}[dark element]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!dark element]

		{opt20}[light element]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!light element]

		{opt21}[stuck]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!stuck]

		{opt22}[good hit]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!good hit]

		{opt23}[mp regen rate]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!mp regen rate]

		{opt24}[hit recovery]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!hit recovery]

		{opt25}[equipment magical attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!equipment magical attack]

		{opt26}[equipment magical defense]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!equipment magical defense]

		{opt27}[all active status resistance]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!all active status resistance]

		{opt28}[all element]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!all element]

		{opt29}[fire element attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!fire element attack]

		{opt30}[water element attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!water element attack]

		{opt31}[dark element attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!dark element attack]

		{opt32}[light element attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!light element attack]

		{opt33}[all element attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!all element attack]

		{opt34}[separate physical attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!separate physical attack]

		{opt35}[separate magical attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!separate magical attack]

		{opt36}[separate all attack]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!separate all attack]

		{opt37}[antievil]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!antievil]

		{opt38}[physical absolute damage]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!physical absolute damage]

		{opt39}[village moving speed]
			{must1}[+]
			{must1}[%]
			{must2}{float(:)}
		[!village moving speed]
	[/APPENDAGE],[/MASTER APPENDAGE],[/DELETE APPENDAGE]

	{exp}设置对象颜色{/exp}[SET COLOR]
		{must1}{exp}红色{/exp}{int(0:255)}
		{must2}{exp}绿色{/exp}{int(0:255)}
		{must3}{exp}蓝色{/exp}{int(0:255)}
	[!SET COLOR]

	[ICE APPENDAGE]
		{must1}{exp}伤害{/exp}{int(0:)}
		{must2}{exp}范围{/exp}{int(0:)}
		{must3}{exp}伤害间隔{/exp}{int(0:)}
	[!ICE APPENDAGE]

	[CURSE APPENDAGE]
		{must1}{exp}伤害{/exp}{int(0:)}
		{must2}{exp}范围{/exp}{int(0:)}
		{must3}{exp}伤害间隔{/exp}{int(0:)}
		{must4}{exp}诅咒间隔{/exp}{int(0:)}
	[!CURSE APPENDAGE]

	[MIND CONTROL APPENDAGE]
		{must1}{exp}等级{/exp}{int(0:)}
		{must2}{exp}定向移动时间{/exp}{int(0:)}
		{must3}{exp}持续时间{/exp}{int(0:)}
	[!MIND CONTROL APPENDAGE]

	{exp}念动力附魔，极限祭坛阿伽门农使用{/exp}[TELEKINESIS APPENDAGE]
		{must1}{exp}伤害{/exp}{int(0:)}
		{must2}{exp}范围{/exp}{int(0:)}
		{must3}{exp}伤害间隔{/exp}{int(0:)}
		{must4}{exp}附魔持续时间(ms){/exp}{int(0:)}
		{must5}{exp}操控失误时持续时间(ms){/exp}{int(0:)}
		{must6}{exp}升力变化量0~3(像素/s^2){/exp}{int(0:)}
		{must7}{exp}落地伤害{/exp}{int(0:)}
		{must8}{exp}成功时调用攻击动作索引{/exp}{int(0:)}
		{must8}{exp}失败时调用攻击动作索引{/exp}{int(0:)}
	[!TELEKINESIS APPENDAGE]

	{exp}感染附魔，异界的缝隙因森特使用{/exp}[INFECTION APPENDAGE]
		{must1}{exp}识别对象索引{/exp}{int(:)}
		{must2}{exp}被击增加量{/exp}{int(0:)}
		{must3}{exp}满5格后下次伤害{/exp}{int(:)}
		{must4}{exp}每格下降时间{/exp}{int(0:)}
		{must5}{exp}附魔持续时间{/exp}{int(0:)}
	[!INFECTION APPENDAGE]

	{exp}怪物是否面向AI目标{/exp}[CHANGE DIRECTION BY TARGET]
		{must1}{exp}0:保持创建时方向{/exp}{int(0:)}
	[!CHANGE DIRECTION BY TARGET]

	{exp}疾病附魔，痛苦之村列瑟芬的狄瑞吉使用{/exp}[DISEASE APPENDAGE]
		{must1}{exp}疾病持续时间{/exp}{int(0:)}
		{must2}{exp}疾病伤害{/exp}{int(:)}
		{must3}{exp}感染范围{/exp}{int(:)}
		{must4}{exp}暴露后感染时间{/exp}{int(0:)}
	[!DISEASE APPENDAGE]

	{exp}1=朝移动方向看,0=朝目标看(默认0){/exp}[IS DIRECTION TO MOVE]
		{must1}{exp}(默认0){/exp}{int(0:)}
	[!IS DIRECTION TO MOVE]

	{exp}更改特定动作匹配的动作文件{/exp}[CHANGE ACTION FILE]
		{must1}[STAY]
		{must1}[DOWN]
		{must1}[DAMAGE]
		{must1}[ATTACK]
		{must1}[CUSTOM]
		{must1}[DEFAULT]
		{must1}[PROC]
		// mkjung 120511 添加
		{must1}[MOVE]
		{must1}[LAST]
		{must1}[MOVEBACK]
		{must1}[DASH]
		{must1}[DASHATTACK]
		{must1}[JUMP]
		{must1}[JUMPATTACK]
		// mkjung 120515 [OVERTURN], [SIT] 添加
		{must1}[OVERTURN]
		{must1}[SIT]
		{prereq}[OVERTURN]|[SIT]|[MOVE]|[LAST]|[MOVEBACK]|[DASH]|[DASHATTACK]|[JUMP]|[JUMPATTACK]|[STAY]|[DOWN]|[DEFAULT]|[PROC]{/prereq}{must2}{exp}动作文件名{/exp}{string}
		{prereq}[DAMAGE]{/prereq}{must2}{exp}受击动作索引{/exp}{int(0:1)}
		{prereq}[ATTACK]|[CUSTOM]{/prereq}{must2}{exp}索引{/exp}{int(:)}
		{prereq}[DAMAGE]|[ATTACK]|[CUSTOM]{/prereq}{must3}{exp}动作文件名{/exp}{string}
	[!CHANGE ACTION FILE]

	{exp}创建并附加动画{/exp}[ADD LAYER ANIMATION]
		{must1}{exp}动画路径(Script/之后路径){/exp}{string}
		{must2}{exp}图层索引{/exp}{int(0:)}
	[!ADD LAYER ANIMATION]

	{exp}将抓取目标动画改为翻倒动画{/exp}{etc}[SET OVERTURN]

	{exp}将抓取目标动画改为受击动画{/exp}[SET HOLD DAMAGEANI]
		{must1}{exp}0=0号受击动作,1=1号受击动作{/exp}{int(0:1)}
	[!SET HOLD DAMAGEANI]

	{exp}将抓取目标动画改为倒地动画{/exp}{etc}[SET HOLD DOWNANI]

	[WIND APPENDAGE]
		{must1}{exp}X轴移动速度(小数){/exp}{float(:)}
		{must2}{exp}Y轴移动速度(小数){/exp}{float(:)}
		{must3}{exp}X方向(0:无,1:右,2:左){/exp}{int(0:2)}
		{must4}{exp}Y方向(0:无,1:上,2:下){/exp}{int(0:2)}
		{must5}{exp}时间{/exp}{int(0:)}
	[!WIND APPENDAGE]

	{exp}拉取目标{/exp}[PULL APPENDAGE]
		{must1}{exp}X强度{/exp}{float(:)}
		{must2}{exp}Y强度{/exp}{float(:)}
		{must3}{exp}时间(负数时进入速度WIND模式，速度模式必须设6以上){/exp}{int(0:)}
	[!PULL APPENDAGE]

	{exp}拉取目标(扩展版){/exp}[PULL APPENDAGE EX]
		{opt1}[SPEED]
			{must1}{exp}X强度{/exp}{float(:)}
			{must2}{exp}Y强度{/exp}{float(:)}
		[!SPEED]
		{opt2}[VALIDTIME]
			{must1}{exp}时间{/exp}{int(:)}
		[!VALIDTIME]
		{opt3}[USE TARGET]
			{must1}{exp}(1:目标,0:动作父对象){/exp}{int(0:1)}
		[!USE TARGET]
		{opt4}[OFFSET POS]
			{must1}{int(:)}
			{must2}{int(:)}
		[!OFFSET POS]
		{opt5}[MIN DISTANCE]
			{must1}{int(0:)}
		[!MIN DISTANCE]
	[/PULL APPENDAGE EX]

	[COLOR CHANGE EFFECT]
		{opt1}{exp}蓝色起始值{/exp}[EFFECT BLUE START]
			{must1}{exp}不填则为0{/exp}{int(0:255)}
		[!EFFECT BLUE START]
		// mkjung 120516 [EFFECT BLUE END] 添加
		{opt2}{exp}蓝色结束值{/exp}[EFFECT BLUE END]
			{must1}{exp}不填则为0{/exp}{int(0:255)}
		[!EFFECT BLUE END]

		// mkjung 120516 [EFFECT RED START] 添加
		{opt3}{exp}红色起始值{/exp}[EFFECT RED START]
			{must1}{exp}不填则为0{/exp}{int(0:255)}
		[!EFFECT RED START]
		{opt4}{exp}红色结束值{/exp}[EFFECT RED END]
			{must1}{exp}不填则为0{/exp}{int(0:255)}
		[!EFFECT RED END]

		// mkjung 120516 [EFFECT GREEN START], [EFFECT GREEN END] 添加
		{opt5}{exp}绿色起始值{/exp}[EFFECT GREEN START]
			{must1}{exp}不填则为0{/exp}{int(0:255)}
		[!EFFECT GREEN START]
		{opt6}{exp}绿色结束值{/exp}[EFFECT GREEN END]
			{must1}{exp}不填则为0{/exp}{int(0:255)}
		[!EFFECT GREEN END]

		// mkjung 120516 [EFFECT ALPHA START] 添加
		{opt7}{exp}透明度起始值{/exp}[EFFECT ALPHA START]
			{must1}{exp}不填则为0{/exp}{int(0:255)}
		[!EFFECT ALPHA START]
		{opt8}{exp}透明度结束值{/exp}[EFFECT ALPHA END]
			{must1}{exp}不填则为0{/exp}{int(0:255)}
		[!EFFECT ALPHA END]

		{opt9}{exp}缩放起始百分比(%){/exp}[CHANGE SIZE START]
			{must1}{exp}不填则从上一次值开始{/exp}{int(0:100)}
		[!CHANGE SIZE START]
		{opt10}{exp}缩放结束百分比(%){/exp}[CHANGE SIZE END]
			{must1}{int(0:100)}
		[!CHANGE SIZE END]

		{opt10}{exp}变化时间(1/1000秒，例4000=4秒){/exp}[CHANGE TIME]
			{must1}{int(0:)}
		[!CHANGE TIME]

		{opt11}{exp}变形效果维持时间{/exp}[LIFE TIME]
			{must1}{exp}0=永久维持{/exp}{int(0:)}
		[!LIFE TIME]
	[/COLOR CHANGE EFFECT]

	{exp}对特定目标附加HP调整附魔{/exp}[HP APPENDAGE]
		{must1}{exp}时间{/exp}{int(0:)}
		{must2}{exp}范围{/exp}{int(0:)}
		{must3}[MY TEAM]
		{must3}[ENEMY TEAM]
		{must3}[MONSTER TEAM]
		{must3}[CHARACTER TEAM]
		{must3}[ALL]
		{must4}[%]
		{must4}[+]
		{must5}[HP]
		{must5}[HP MAX]
		{must6}{exp}应用量{/exp}{int(:)}
		{must7}{exp}应用间隔{/exp}{int(:)}
	[/HP APPENDAGE]

	{exp}屏幕闪烁{/exp}[FLASH SCREEN],[FLASH SCREEN EX]
		{must1}{exp}变到目标色时间{/exp}{int(0:)}
		{must2}{exp}保持时间{/exp}{int(0:)}
		{must3}{exp}恢复时间{/exp}{int(0:)}
		{must4}{exp}最大透明度{/exp}{int(0:)}
		{must5}{exp}红色{/exp}{int(0:255)}
		{must6}{exp}绿色{/exp}{int(0:255)}
		{must7}{exp}蓝色{/exp}{int(0:255)}
		{prereq}[FLASH SCREEN EX]{/prereq}{must8}{exp}图层(0:近景,1:中景,2:远景,3:背景){/exp}{int(0:3)}
	[!FLASH SCREEN],[!FLASH SCREEN EX]

	{exp}设置是否可抓取{/exp}[SET GRABABLE]
		{must1}{exp}1:可抓取,0:不可抓取{/exp}{int(0:1)}
	[!SET GRABABLE]

	{exp}伤害检查开始(action文件){/exp}[SET DAMAGE CHECK]
		{must1}{exp}1:开始,0:停止{/exp}{int(0:1)}
		{must2}{exp}检查时间{/exp}{int(0:)}
	[!SET DAMAGE CHECK]

	{exp}将[etc motion]中的动画附加为当前动作的子动画{/exp}[ADD LAYER]
		{must1}{exp}图层索引{/exp}{int(0:)}
		{must2}{exp}[etc motion]中的动画索引{/exp}{int(0:)}
		// mkjung 120516 X,Y坐标 int->rndint 修改
		{must3}{exp}X坐标{/exp}{rndint(:)}
		{must4}{exp}Y坐标{/exp}{rndint(:)}
	[!ADD LAYER]

	{exp}移除附加的子动画{/exp}[REMOVE LAYER]
		{must1}{exp}[ADD LAYER]附加的[etc motion]动画索引{/exp}{int(0:)}
	[!REMOVE LAYER]

	{exp}设置目标轮廓线{/exp}[SET OUTLINE]
		{must1}{exp}1:绘制,0:清除{/exp}{int(0:1)}
		{must2}{exp}红色{/exp}{int(0:255)}
		{must3}{exp}绿色{/exp}{int(0:255)}
		{must4}{exp}蓝色{/exp}{int(0:255)}
		{must5}{exp}轮廓粗细(默认2){/exp}{int(0:)}
	[!SET OUTLINE]

	// mkjung 0521 修改
	{exp}更改通行类型(仅被动对象){/exp}[SET PASSTYPE]
		{opt1}[pass all]
		{opt2}[pass only float type]
		{opt3}[do not pass]
		{opt4}[pass only red team]
		{opt5}[pass only blue team]
	[!SET PASSTYPE]

	{exp}设置对象宽度{/exp}[SET WIDTH]
		{must1}{exp}X宽度{/exp}{int(0:)}
		{must2}{exp}Y宽度{/exp}{int(0:)}
	[!SET WIDTH]

	{exp}随机更改AI目标{/exp}{etc}[SET RANDOM TARGET]

	// mkjung 120704 修改
	{exp}将AI目标改为特定队员{/exp}[SET PARTY TARGET]
		{must1}{exp}队伍索引(0~3){/exp}{int(0:3)}
		{must2}{exp}不存在时是否选下一个(0:不选,1:选,2:绝对不选,3:绝对选){/exp}{int(0:3)}
	[!SET PARTY TARGET]

	{exp}范围内恢复时造成伤害{/exp}[HELLOFHEAL APPENDAGE]
		{must1}{exp}倍数(200=2倍){/exp}{int(0:)}
		{must2}{exp}间隔(1000=1秒){/exp}{int(0:)}
	[!HELLOFHEAL APPENDAGE]

	[THORNS APPENDAGE]
		{must1}{exp}愤怒等级变化间隔{/exp}{int(0:)}
		{must2}{exp}火焰伤害反射率(%){/exp}{int(0:)}
		{must3}{exp}愤怒炸弹触发连续攻击次数{/exp}{int(0:)}
		{must4}{exp}愤怒炸弹攻击间隔{/exp}{int(0:)}
		{must5}{exp}愤怒炸弹等级{/exp}{int(0:)}
		{must6}{exp}等级下降所需攻击数{/exp}{int(0:)}
		{must7}{exp}持续时间{/exp}{int(0:)}
	[!THORNS APPENDAGE]

	{exp}沉默(技能使用限制){/exp}[MUCU LIMIT CONTROL]
		{must1}{exp}时间(期间无法使用技能){/exp}{int(0:)}
	[!MUCU LIMIT CONTROL]

	{exp}跳向目标(可调整抛物线，mob文件必须注册[jump action]){/exp}[JUMP TO TARGET]
		{must1}{exp}速度{/exp}{int(:)}
		{must2}{exp}跳跃高度{/exp}{int(:)}
		{must3}{exp}自定义重力{/exp}{int(:)}
		{must4}{exp}目标距离保持比例{/exp}{float(:)}
		{must5}{exp}最大X{/exp}{int(:)}
		{must6}{exp}最大Y{/exp}{int(:)}
		{must7}{exp}上升帧{/exp}{int(0:)}
		{must8}{exp}下降帧{/exp}{int(0:)}
		{must9}{exp}落地帧{/exp}{int(0:)}
	[!JUMP TO TARGET]

	{exp}将目标设为AI目标{/exp}{etc}[CHANGE MY TARGET]

	{exp}吞噬目标(需指定5个索引，无则-1){/exp}[TAKE IT]
		{must1}{exp}无则-1{/exp}{int(:)}
		{must2}{exp}无则-1{/exp}{int(:)}
		{must3}{exp}无则-1{/exp}{int(:)}
		{must4}{exp}无则-1{/exp}{int(:)}
		{must5}{exp}无则-1{/exp}{int(:)}
	[!TAKE IT]

	{exp}吐出吞噬的对象{/exp}{etc}[THROW ITS OWN]

	{exp}归位使用{/exp}[SET USE HOMING]
		{must1}{exp}0:不使用,1:使用{/exp}{int(0:1)}
	[!SET USE HOMING]

	{exp}墙壁反弹设置{/exp}[BOUNCE FROM THE WALL]
		{must1}{exp}0:上下,1:左右{/exp}{int(0:1)}
		{must2}{exp}反弹角度(水平线逆时针){/exp}{int(0:)}
	[!BOUNCE FROM THE WALL]

	{exp}设置对象可见性{/exp}[SET VISIBLITY]
		{must1}{exp}0:不可见,1:可见{/exp}{int(0:1)}
	[!SET VISIBLITY]

	{exp}创建震动进程{/exp}[MAKE VIBRATION]
		{must1}{exp}震动持续时间(秒){/exp}{float(:)}
		{must2}{exp}振幅(像素){/exp}{float(:)}
		{must3}{exp}震动ID{/exp}{string}
	[!MAKE VIBRATION]

	{exp}重置目标角色的冷却时间{/exp}[CHARACTER COOLTIME RESET]
		{must1}{exp}0:全部,1:无色技能,2:觉醒技能{/exp}{int(0:2)}
	[!CHARACTER COOLTIME RESET]

	{exp}设置是否使用插值{/exp}[SET INTERPOLATION]
		{must1}{exp}0:停止,1:使用{/exp}{int(0:1)}
	[!SET INTERPOLATION]

	{exp}移除目标增益效果{/exp}{etc}[DEBUFF]
	{exp}吞噬幽灵系列技能{/exp}{etc}[DEBUFF GHOST]

	{exp}附加状态异常反射附魔{/exp}[REFLECTBUFF APPENDAGE]
		{must1}{exp}持续时间(ms){/exp}{int(0:)}
	[!REFLECTBUFF APPENDAGE]

	{exp}以目标为中心缩放镜头{/exp}[ZOOM IT]
		{must1}{exp}缩放持续时间(ms){/exp}{int(0:)}
		{must2}{exp}缩放比例(%){/exp}{int(0:)}
	[!ZOOM IT]

	{exp}加载ora脚本创建光环机器{/exp}[AURA]
		{must1}{exp}索引{/exp}{int(:)}
	[!AURA]

	{exp}中央消息输出{/exp}[CENTER MSG]
		{must1}{exp}消息{/exp}{string}
		{must2}{exp}显示时间(ms){/exp}{int(0:)}
	[!CENTER MSG]

	{exp}黑暗纹章附魔，巴卡尔之城使用{/exp}[DARKSCALP APPENDAGE]
		{must1}{exp}总时间{/exp}{int(0:)}
		{must2}{exp}伤害反射%{/exp}{int(0:)}
		{must3}{exp}恢复%{/exp}{int(0:)}
		{must4}{exp}目标怪物索引{/exp}{int(:)}
		{must5}{exp}初始伤害值(未使用){/exp}{int(:)}
		{must6}{exp}伤害间隔{/exp}{int(0:)}
		{must7}{exp}伤害增量{/exp}{int(:)}
		{must8}{exp}伤害增量临界点{/exp}{int(:)}
		{must9}{exp}附魔前间隔{/exp}{int(0:)}
		{must10}{exp}附魔前范围{/exp}{int(:)}
	[!DARKSCALP APPENDAGE]

	[DESOLATEPAIN APPENDAGE]
		{must1}{exp}有效时间{/exp}{int(0:)}
		{must2}{exp}检查间隔{/exp}{int(:)}
		{must3}{exp}绝对伤害{/exp}{int(:)}
		{must4}{exp}伤害分摊距离{/exp}{int(:)}
		{must5}{exp}2人队%{/exp}{int(0:)}
		{must6}{exp}3人队%{/exp}{int(0:)}
		{must7}{exp}4人队%{/exp}{int(0:)}
		{must8}{exp}爆炸对象索引{/exp}{int(:)}
	[!DESOLATEPAIN APPENDAGE]

	{exp}设置子动画是否绘制{/exp}[SUB ANI FLAG]
		{must1}{exp}动画索引{/exp}{int(:)}
		{must2}{exp}1:使用,0:不使用(默认使用){/exp}{int(0:1)}
	[!SUB ANI FLAG]

	[VIRTUALHP APPENDAGE]
		{must1}{exp}虚拟HP移除所需击数{/exp}{int(:)}
		{must2}{exp}虚拟HP移除所需伤害{/exp}{int(:)}
		{must3}{exp}移除条件(0:击数,1:伤害,2:都满足){/exp}{int(0:2)}
		{must4}{exp}每击扣除HP{/exp}{int(:)}
	[!VIRTUALHP APPENDAGE]

	{exp}移除虚拟HP{/exp}{etc}[REMOVE VIRTUALHP]

	[TERROR APPENDAGE]
		{must1}{exp}等级{/exp}{int(0:)}
		{must2}{exp}变硬时间{/exp}{int(0:)}
		{must3}{exp}持续时间{/exp}{int(0:)}
	[!TERROR APPENDAGE]

	{exp}摇晃动作{/exp}[SHAKING GAGE]
		{must1}{exp}状态维持时间{/exp}{int(0:)}
		{must2}{exp}满充时间{/exp}{int(0:)}
		{must3}{exp}每秒需摇晃次数{/exp}{int(0:)}
		{must4}{exp}成功扣除百分比{/exp}{int(0:)}
		{must5}{exp}失败伤害{/exp}{int(:)}
	[!SHAKING GAGE]

	{exp}临时改变队伍{/exp}[CHANGE TEAM]
		{must1}{exp}目标队伍号{/exp}{int(1:4)}
		{must2}{exp}变化时间(ms){/exp}{int(0:)}
		// mkjung 120517 修改 添加遗漏参数
		{must3}{exp}HP比例(%){/exp}{int(0:)}
	[!CHANGE TEAM]

	{exp}恢复原队伍{/exp}{etc}[DEFAULT TEAM]
	{exp}视野交换{/exp}{etc}[CHANGE SIGHT]
	{exp}恢复视野{/exp}{etc}[DEFAULT SIGHT]

	{exp}节奏动作{/exp}[RHYTHM ACTION]
		{childdata1}{exp}总命令数{/exp}{int(0:)}
		{childdata2}{exp}总输入时间{/exp}{int(0:)}
		{childdata3}{exp}生成被动对象索引{/exp}{int(:)}

		{exp}命令方向{/exp}[PATTERN]
			{must1}[RIGHT]
			{must1}[UP]
			{must1}[LEFT]
			{must1}[DOWN]
			{must2}{exp}等待时间{/exp}{int(0:)}
			{must3}{exp}对象帧号{/exp}{int(0:)}
		[!PATTERN]
		{opt1}[IF SUCCESS]
			{must1}{exp}索引{/exp}{int(:)}
			{must2}{exp}X坐标{/exp}{int(:)}
			{must3}{exp}Y坐标{/exp}{int(:)}
			{must4}{exp}Z坐标{/exp}{int(:)}
		[!IF SUCCESS]
		{opt2}[IF FAIL]
			{must1}{exp}索引{/exp}{int(:)}
			{must2}{exp}X坐标{/exp}{int(:)}
			{must3}{exp}Y坐标{/exp}{int(:)}
			{must4}{exp}Z坐标{/exp}{int(:)}
		[!IF FAIL]
	[/RHYTHM ACTION]

	{exp}控制伤害框开关{/exp}[SET DAMAGE BOX]
		{must1}[ON]
		{must1}[OFF]
	[!SET DAMAGE BOX]

	{exp}愤怒附魔{/exp}[ANGER APPENDAGE]
		{must1}{exp}识别图层索引{/exp}{int(:)}
		{must2}{exp}满5格后伤害{/exp}{int(:)}
		{must3}{exp}每格下降时间{/exp}{int(0:)}
		{must4}{exp}被击增加量{/exp}{int(0:)}
		{must5}{exp}透明度减少量{/exp}{int(0:)}
		{must6}{exp}附魔持续时间{/exp}{int(0:)}
	[!ANGER APPENDAGE]

	{exp}修改目标透明度{/exp}[SET WHOLE ALPHA]
		{must1}{exp}透明度值{/exp}{int(0:255)}
	[!SET WHOLE ALPHA]

	{exp}设置伤害类型{/exp}[SET WHOLE DAMAGETYPE]
		{must1}{exp}0:普通,1:超级护甲,2:无敌{/exp}{int(0:2)}
	[!SET WHOLE DAMAGETYPE]

	{exp}攻击区域附魔{/exp}[ATTACKABLEAREA APPENDAGE]
		{must1}{exp}模式(0:近战,1:远程){/exp}{int(0:1)}
		{must2}{exp}基准距离{/exp}{int(0:)}
		{must3}{exp}显示有效距离{/exp}{int(0:)}
		{must4}{exp}反射伤害%(-1=秒杀){/exp}{int(:)}
		{must5}{exp}持续时间(0=无限){/exp}{int(0:)}
	[!ATTACKABLEAREA APPENDAGE]

	{exp}刷新移动信息{/exp}{etc}[REFRESH MOVEINFO]

	[DESPAIR APPENDAGE]
		{must1}{exp}互相伤害值{/exp}{int(:)}
		{must2}{exp}互相攻击时间{/exp}{int(0:)}
		{must3}{exp}失败生成对象{/exp}{int(:)}
		{must4}{exp}失败炸弹伤害{/exp}{int(:)}
		{must5}{exp}失败伤害%{/exp}{int(0:)}
	[!DESPAIR APPENDAGE]

	{exp}变身功能{/exp}[CHANGE DISGUISER]
		{must1}{exp}变身怪物索引(需客户端预注册){/exp}{int(:)}
		{must2}{exp}变身时间(ms){/exp}{int(0:)}
	[!CHANGE DISGUISER]

	{exp}移除活动状态{/exp}[REMOVE ACTIVE STATUS]
		// mkjung 120521 ActionScript脚本格式统一修改
		// mkjung 120704 DNF Client Source 参考
		{must1}[slow]
		{must1}[freeze]
		{must1}[poison]
		{must1}[stun]
		{must1}[curse]
		{must1}[blind]
		{must1}[lightning]
		{must1}[stone]
		{must1}[sleep]
		{must1}[burn]
		{must1}[weapon break]
		{must1}[bleeding]
		{must1}[haste]
		{must1}[bless]
		{must1}[element]
		{must1}[confuse]
		{must1}[hold]
		{must1}[armor break]
		{must1}[ALL]
	[!REMOVE ACTIVE STATUS]

	{exp}删除附魔ID{/exp}[REMOVE APPENDAGE]
		{must1}[ALL]
		{must1}[AGAMEMNON TELEKINESIS]
		{must1}[ANGER]
		{must1}[DARKSCALP]
		{must1}[CHANGE GRAVITY]
		{must1}[ICE APPENDAGE]
		{must1}[SUFFOCATION APPENDAGE]
		{must1}[physical attack]
		{must1}[magical attack]
		{must1}[physical defense]
		{must1}[magical defense]
		{must1}[equipment physical attack]
		{must1}[equipment physical defense]
		{must1}[jump power]
		{must1}[attack speed]
		{must1}[move speed]
		{must1}[cast speed]
		{must1}[hp max]
		{must1}[hp regen rate]
		{must1}[magical critical hit rate]
		{must1}[physical critical hit rate]
		{must1}[physical back attack critical rate]
		{must1}[magical back attack critical rate]
		{must1}[fire element]
		{must1}[water element]
		{must1}[dark element]
		{must1}[light element]
		{must1}[stuck]
		{must1}[mp regen rate]
		{must1}[hit recovery]
		{must1}[equipment magical attack]
		{must1}[equipment magical defense]
		{must1}[good hit]
		{must1}[all active status resistance]
		{must1}[all element]
		{must1}[fire element attack]
		{must1}[water element attack]
		{must1}[dark element attack]
		{must1}[light element attack]
		{must1}[all element attack]
		{must1}[mp max]
		{must1}[separate attack]
		{must1}[separate physical attack]
		{must1}[separate magical attack]
		{must1}[separate all attack]
		{must1}[antievil]
		{must1}[physical absolute damage]
		{must1}[village moving speed]
	[!REMOVE APPENDAGE]

	{exp}设置复活位置{/exp}[SET RESPAWN POS]
		{must1}{exp}X坐标{/exp}{int(:)}
		{must2}{exp}Y坐标{/exp}{int(:)}
	[!SET RESPAWN POS]

	{exp}设置读条位置{/exp}[SET CASTING GAUGEPOS]
		{must1}{exp}基准对象X{/exp}{int(:)}
		{must2}{exp}基准对象Y{/exp}{int(:)}
		{must3}{exp}基准对象Z{/exp}{int(:)}
	[!SET CASTING GAUGEPOS]

	{exp}变更变身怪物技能模式{/exp}[CHANGE RIDABLESKILL PATTERN]
		{must1}{exp}模式索引{/exp}{int(:)}
	[!CHANGE RIDABLESKILL PATTERN]

	{exp}重新开始当前动作冷却{/exp}{etc}[RESTART COOLTIME]
	{exp}隐藏名称{/exp}{etc}[NAME HIDE ON]
	{exp}显示名称{/exp}{etc}[NAME HIDE OFF]
	{exp}恢复初始AI目标{/exp}{etc}[RESTORE TARGET]

	{exp}被击时屏幕变色，超过被击次数时触发{/exp}[HIT APPENDAGE]
		{must1}{exp}.ani文件路径{/exp}{string}
		{must2}{exp}动画X坐标{/exp}{int(:)}
		{must3}{exp}动画Y坐标{/exp}{int(:)}
		{must4}{exp}红色{/exp}{int(0:255)}
		{must5}{exp}绿色{/exp}{int(0:255)}
		{must6}{exp}蓝色{/exp}{int(0:255)}
		{must7}{exp}被击透明度减少值{/exp}{int(0:)}
		{must8}{exp}被击次数{/exp}{int(0:)}
		{must9}{exp}最终伤害{/exp}{int(:)}
		{must10}{exp}触发最小HP{/exp}{int(:)}
		{must11}{exp}触发最大HP{/exp}{int(:)}
	[!HIT APPENDAGE]

	{exp}更改AI文件{/exp}[CHANGE AI]
		{must1}[EASY]
		{must1}[MEDIUM]
		{must1}[HARD]
		{must1}[ULTIMATE]
		// mkjung 120518 添加
		{must1}[NORMAL]
		{must1}[EXPERT]
		{must1}[MASTER]
		{must1}[KING]
		{must1}[HERO]

		{must2}{exp}替换索引(0.Event,1.DestinationSelect,2.Action,3.MoveMethod){/exp}{int(:)}
		{must3}{exp}AI文件路径{/exp}{string}
	[!CHANGE AI]

	{exp}设置[SAVE TARGET OBJECT]保存的对象为当前目标{/exp}[SET SAVED OBJECT]
		{must1}{exp}保存的对象索引{/exp}{int(:)}
	[!SET SAVED OBJECT]

	{exp}设置符号{/exp}[SET SYMBOL]
		// mkjung 120704 说明修改
		// 符号值可以是任意int值
		{must1}{exp}符号值{/exp}[{int(0:)}
	[!SET SYMBOL]

	{exp}伤害附魔{/exp}[DAMAGE APPENDAGE]
		{must1}{exp}读条时间{/exp}{int(0:)}
		{must2}{exp}间隔{/exp}{int(:)}
		{must3}{exp}减少量(0-100%){/exp}{int(0:)}
		{must4}{exp}外框色R{/exp}{int(0:255)}
		{must5}{exp}外框色G{/exp}{int(0:255)}
		{must6}{exp}外框色B{/exp}{int(0:255)}
		{must7}{exp}可攻击时外框色R{/exp}{int(0:255)}
		{must8}{exp}可攻击时外框色G{/exp}{int(0:255)}
		{must9}{exp}可攻击时外框色B{/exp}{int(0:255)}
		{must10}{exp}最大外框粗细{/exp}{int(0:)}
		{must11}{exp}攻击力增加{/exp}{int(:)}
		{must12}{exp}攻速增加{/exp}{int(:)}
		{must13}{exp}移速增加{/exp}{int(:)}
		{must14}{exp}减少速度{/exp}{int(0:)}
	[!DAMAGE APPENDAGE]

	{exp}公转附魔{/exp}[RESOLUTION APPENDAGE]
		{must1}{exp}对象数量{/exp}{int(0:)}
		{must2}{exp}对象索引{/exp}{int(:)}
		{must3}{exp}X坐标{/exp}{int(:)}
		{must4}{exp}Y坐标{/exp}{int(:)}
		{must5}{exp}Z坐标{/exp}{int(:)}
		{must6}{exp}RPM{/exp}{int(:)}
		{must7}{exp}最大RPM{/exp}{int(0:)}
		{must8}{exp}RPM变化时间{/exp}{int(0:)}
		{must9}{exp}RPM恢复时间{/exp}{int(0:)}
		{must10}{exp}HP每减1% RPM增加量{/exp}{int(0:)}
		{must11}{exp}最小半径{/exp}{int(0:)}
		{must12}{exp}最大半径{/exp}{int(0:)}
		{must13}{exp}距离修正系数{/exp}{int(:)}
		{must14}{exp}半径变化灵敏度{/exp}{float(:)}
	[!RESOLUTION APPENDAGE]

	[STRAIGHT MOVE]
		{exp}移动轴{/exp}[AXIS]
			{must1}[X]
			{must1}[Y]
			{must1}[Z]
		[!AXIS]

		{exp}移动中动作{/exp}[MOVING MOTION]
			{must1}[STAND]
			{must1}[JUMP]
			{must1}[DAMAGE]
			{must1}[SIT]
			{must1}[OVERTURN]
			{must1}[DOWN]
		[!MOVING MOTION]

		{exp}结束后动作{/exp}[RELEASE MOTION]
			{must1}[STAND]
			{must1}[JUMP]
			{must1}[DAMAGE]
			{must1}[SIT]
			{must1}[OVERTURN]
			{must1}[DOWN]
		[!RELEASE MOTION]

		{exp}移动时间{/exp}[TIME]
			{must1}{exp}单位:ms{/exp}{int(0:)}
		[!TIME]

		{exp}移动距离{/exp}[DISTANCE]
			{must1}{exp}单位:像素{/exp}{int(:)}
		[!DISTANCE]

		{exp}移动后伤害{/exp}[DAMAGE HP]
			{must1}{exp}单位:%{/exp}{int(0:)}
		[!DAMAGE HP]

		{exp}返回坐标(不指定则停留在移动位置){/exp}[RETURN XPOS],[RETURN YPOS],[RETURN ZPOS]
			{must1}{int(:)}
		[!RETURN XPOS],[!RETURN YPOS],[!RETURN ZPOS]

		{exp}加速度{/exp}[ACCELERATE]
			{must1}{int(0:)}
		[!ACCELERATE]
	[/STRAIGHT MOVE]

	[MOVE APPENDAGE]
		{must1}{exp}不动触发时间{/exp}{int(0:)}
		{must2}{exp}HP减少间隔{/exp}{int(0:)}
		{must3}{exp}减少HP%{/exp}{int(0:)}
		{must4}{exp}附魔持续时间{/exp}{int(0:)}
		{must5}{exp}生成被动对象索引{/exp}{int(:)}
	[!MOVE APPENDAGE]

	[FREEZE APPENDAGE]
		{must1}{exp}0:全部限制,1:跳跃允许{/exp}{int(0:1)}
		{must2}{exp}HP减少间隔{/exp}{int(0:)}
		{must3}{exp}减少HP%{/exp}{int(0:)}
		{must4}{exp}附魔持续时间{/exp}{int(0:)}
		{must5}{exp}生成被动对象索引{/exp}{int(:)}
	[!FREEZE APPENDAGE]

	{exp}陷阱附魔{/exp}{etc}[TRAP APPENDAGE]

	{exp}区域内随机生成被动对象{/exp}[RANDOM GENERATE PASSIVE OBJECT]
		{exp}生成区域{/exp}[GENERATE AREA]
			{must1}{exp}X起始{/exp}{int(:)}
			{must2}{exp}X结束{/exp}{int(:)}
			{must3}{exp}Y起始{/exp}{int(:)}
			{must4}{exp}Y结束{/exp}{int(:)}
			{must5}{exp}Z起始{/exp}{int(:)}
			{must6}{exp}Z结束{/exp}{int(:)}
		[!GENERATE AREA]

		{exp}生成频率{/exp}[CREATE FREQUENCE]
			{must1}{exp}类型{/exp}{int(0:)}
			{must2}{exp}时间{/exp}{int(0:)}
		[!CREATE FREQUENCE]

		{exp}生成对象列表{/exp}[PASSIVE OBJECT INDEX]
			{must1}{exp}编号{/exp}{int(0:)}
			{must2}{exp}个数{/exp}{int(0:)}
		[!PASSIVE OBJECT INDEX]

		{exp}同步目标X坐标{/exp}{etc}[USE TARGET X POS]
		{exp}同步目标Y坐标{/exp}{etc}[USE TARGET Y POS]
		{exp}同步目标Z坐标{/exp}{etc}[USE TARGET Z POS]
	[/RANDOM GENERATE PASSIVE OBJECT]

	{exp}HP比例交换{/exp}{etc}[EXCHANGE HP RATE]

	{exp}移动模式{/exp}[MOVE PATTERN]
		{exp}类型{/exp}[TYPE]
			{must1}{exp}[POS]点直线/曲线(0/1) [AREA]区域直线/曲线(2/3){/exp}{int(0:3)}
		[!TYPE]

		{exp}是否循环{/exp}[LOOP]
			{must1}{int(0:1)}
		[!LOOP]

		{exp}移动速度{/exp}[VELOCITY]
			{must1}{int(0:)}
		[!VELOCITY]

		{exp}停留时间{/exp}[STAY TIME]
			{must1}{int(0:)}
		[!STAY TIME]

		{exp}移动区域{/exp}[AREA]
			{must1}{exp}X起始{/exp}{int(:)}
			{must2}{exp}X结束{/exp}{int(:)}
			{must3}{exp}Y起始{/exp}{int(:)}
			{must4}{exp}Y结束{/exp}{int(:)}
			{must5}{exp}Z起始{/exp}{int(:)}
			{must6}{exp}Z结束{/exp}{int(:)}
		[!AREA]

		{exp}移动点坐标{/exp}[POS]
			{must1}{exp}X坐标{/exp}{int(:)}
			{must2}{exp}Y坐标{/exp}{int(:)}
			{must3}{exp}Z坐标{/exp}{int(:)}
		[!POS]
		{exp}最小移动距离{/exp}{etc}
		// mkjung 120521 etc-->line tag 修改
		[MIN MOVE DISTANCE]
			{must1}{exp}距离{/exp}{int(0:)}
		[!MIN MOVE DISTANCE]
	[/MOVE PATTERN]

	{exp}结束移动模式{/exp}{etc}[MOVE PATTERN OFF]

	// mkjung 120425 添加
	{exp}窒息附魔{/exp}[SUFFOCATION APPENDAGE]
		[LEVEL]
			{must1}{exp}等级{/exp}{int(0:)}
		[!LEVEL]

		[APPEND DELAY TIME]
			{must1}{exp}伤害延迟时间{/exp}{int(0:)}
		[!APPEND DELAY TIME]

		[FREQUENCY TIME]
			{must1}{exp}伤害间隔{/exp}{int(:)}
		[!FREQUENCY TIME]

		[DAMAGE]
			{must1}{exp}伤害{/exp}{int(:)}
		[!DAMAGE]
	[/SUFFOCATION APPENDAGE]

	// mkjung 120517 添加
	[GUARD APPENDAGE]
		[DAMAGE]
			{opt1}[PHYSICAL]
				{must1}{exp}物理伤害{/exp}{int(:)}
				{must2}{exp}防御比例(%){/exp}{int(:)}
			[!PHYSICAL]
			{opt2}[MAGICAL]
				{must1}{exp}魔法伤害{/exp}{int(:)}
				{must2}{exp}防御比例(%){/exp}{int(:)}
			[!MAGICAL]
		[/DAMAGE]

		// mkjung 120518 添加
		{exp}附魔时间{/exp}[TIME]
			{must1}{exp}0=无限{/exp}{int(0:)}
		[!TIME]

		[KNOCK BACK]
			{must1}{exp}击退值{/exp}{int(0:)}
		[!KNOCK BACK]

		[BACK ATTACK]
			{must1}{exp}背击适用(0:否,1:是){/exp}{int(0:1)}
		[!BACK ATTACK]
	[/GUARD APPENDAGE]

	// mkjung 120514 添加
	[SET TEAM]
		{must1}{int(0:)}
	[!SET TEAM]

	// mkjung 120514 添加
	[CUT SCENE]
		{exp}翻转类型{/exp}[FLIP TYPE]
			{must1}{exp}0:无,1:按角色方向,2:按角色位置{/exp}{int(0:2)}
		[!FLIP TYPE]
		{exp}起始位置{/exp}[START POSITION]
			{must1}{exp}X坐标{/exp}{int(:)}
			{must2}{exp}Y坐标{/exp}{int(:)}
		[!START POSITION]
		[ANI FILE]
			{must1}{exp}动画路径{/exp}{string}
		[!ANI FILE]
		[MOVE DIR]
			{exp}目标位置X{/exp}{int(:)}
				{must1}{exp}目标位置Y{/exp}{int(:)}
				{must2}{exp}速度(1/10秒移动距离){/exp}{int(:)}
			{!int(:)}
		[/MOVE DIR]
	[/CUT SCENE]

	// mkjung 120516 添加
	[CAMOUFLAGE]
		{must1}{int(:)}
		{must2}{int(:)}
	[!CAMOUFLAGE]

	// mkjung 120516 添加
	[TRIGGER QUESTEVENT]
		{must1}{int(:)}
	[!TRIGGER QUESTEVENT]

	// mkjung 120516 添加
	[START KEYSTROKE MODE]
		{must1}{exp}附属攻击索引{/exp}{int(:)}
		{must2}{exp}终止攻击索引{/exp}{int(:)}
		{must3}{exp}连击模式(0:瞬间,1:累积){/exp}{int(:)}
		{must4}{exp}触发所需按键次数{/exp}{int(:)}
		{must5}{exp}附属动作循环限制{/exp}{int(:)}
	[!START KEYSTROKE MODE]

	// mkjung 120516 添加
	[UNLOCK QUEST]
		{must1}{int(:)}
	[!UNLOCK QUEST]

	// mkjung 120516 添加
	{exp}锁定任务{/exp}[LOCK QUEST UNTIL]
		{must1}[CHANGE MODULE]
		{must2}{int(:)}
	[!LOCK QUEST UNTIL]

	// mkjung 120517 添加
	// mkjung 120518 修改 [Y NORMAL],[Y SLANT] 添加
	[SET MOVEVELS]
		[X NORMAL]
			{must1}{int(:)}
		[!X NORMAL]
		[Y NORMAL]
			{must1}{int(:)}
		[!Y NORMAL]
		[X SLANT]
			{must1}{int(:)}
		[!X SLANT]
		[Y SLANT]
			{must1}{int(:)}
		[!Y SLANT]
	[/SET MOVEVELS]

	// mkjung 120518 添加
	{etc}[END KEYSTROKE MODE]
	{etc}[DESTROY BY FORCE]
[/BEHAVIOR]

================================================================================
                              文档结束
================================================================================
