---
kb_id: "doc_2_0216"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "21_文件格式参考"
title: "sample-action-notes_Action-notes-ACT_action_file_format"
author: ""
pub_time: ""
views: 0
replies: 0
---

================================================================================
                    DNF ACT 文件格式官方注释文档
                        完整翻译版
================================================================================

================================================================================
第一部分：动作标签 [MOTION]
================================================================================

[MOTION]	// 动作部分
	[BASE ANI] `../Animation_Kinol/throw.ani`	// 基础动画

	[SUB ANI]	// 子动画
	`路径` 起始帧 图层	// 路径, 起始帧, 图层
	[/SUB ANI]

	// mkjung 120516 添加 [SUB ANI WITH XY]
	[SUB ANI WITH XY]	// 带XY坐标的子动画
		`动画路径` 起始帧 图层 X坐标 Y坐标
	[/SUB ANI WITH XY]

	[SUB ANI WITH XYZ]	// 带XYZ坐标的子动画
		`动画路径` 起始帧 图层 X坐标 Y坐标 Z坐标
	[/SUB ANI WITH XYZ]

	[SPEECH]	// 台词
	`台词文本` 起始帧 说话概率(%)	// 台词, 起始帧, 说话概率
	[/SPEECH]

	[SPEECH POS]	// 带位置的台词
	`台词文本` 起始帧 说话概率(%) X坐标 Y坐标
	[/SPEECH POS]

	[SOUND]	// 音效
	`音效标签` 起始帧	// 音效, 起始帧
	[/SOUND]

	[SOUND PROBABILITY]	// 带概率的音效
	`音效标签` 起始帧 概率(%)
	[/SOUND PROBABILITY]
[/MOTION]	// 运动部分结束

// 注意！[SPEECH]和[SOUND]必须放在[MOTION]标签内！


================================================================================
第二部分：全局设置标签
================================================================================

[HOLD POSITION]	// 动作执行期间不移动（用于AI角色）

[DEFAULT ATTACKINFO] `../AttackInfo/sample.atk`	// 当前动作使用的默认攻击信息

// 以下三个标签可以在behavior中替代数字使用。某些地方可能不支持，使用前请咨询开发者。
// [RANDOM] x y		// 在x~y之间随机生成
// [RANDOM SELECT] x1 x2 x3 x4... [/RANDOM SELECT]	// 从给定值中随机选择一个
// [RANDOM INDIVIDUAL] x1 y1 x2 y2 x3 y3 ... [/RANDOM INDIVIDUAL]	// 按概率比值随机选择


================================================================================
第三部分：触发器 [TRIGGER] - 开关控制
================================================================================

// 条件控制部分
[TRIGGER]
	// 触发器开关控制
	[LIMIT] 1			// 执行总次数。0表示无限次。
					// 注意：用[CHANGE ACTION FILE]切换动作后返回原动作时会被重置！
	[ENABLE] [ON](或[OFF]) 		// 决定触发器初始是否启用
	[CHECK TIME] 1000		// 每隔一段时间检查（单位：毫秒）

	// 与其他触发器配合使用的标签
	[FRAME] 2 2			// 指定帧编号范围

	[CHECK GHOST]		// 检查是否有幽灵系列技能
	[CHECK BUFF]		// 检查是否有增益效果
	[CHECK SPECIFIC BUFF] [APPENDAGE_STRING_ID]	// 检查特定ID的附魔效果（ID请咨询客户端开发者）
	[CHECK SPECIFIC BUFF] [ANGER] 2 200	// 检查是否附加了"愤怒"效果，且第2层图层的透明度超过200时才通过


================================================================================
第四部分：触发器 [TRIGGER] - 事件触发条件
================================================================================

	// 事件触发的触发器（以ON开头的标签不能重叠使用）
	[ON DAMAGE] 			// 受到攻击时检查
	[ON ATTACKSUCCESS]		// 攻击成功时检查
	[IS MEET PROB] 60		// 触发器检查概率
	[CHECK STUCK] 1			// 检查是否硬直，必须配合[ON DAMAGE]或[ON ATTACKSUCCESS]使用（1:硬直, 0:非硬直）
	[IS STUCK]			// 功能已删除，整合到[CHECK STUCK]
	[NOT STUCK]			// 功能已删除，整合到[CHECK STUCK]
	[IS MOUNT] 1			// 是否骑乘坐骑（1:骑乘中, 0:未骑乘）
	[ON CREATE OBJECT]		// 某对象被创建时
	[ON DESTROY OBJECT]		// 某对象被销毁时
	[ON DESTROY ME]			// 自身被销毁时：会触发，但销毁时发送消息的话，消息到达时对象已销毁，无法正常动作
	[ON REMOVE ACTION]		// 动作结束时：会触发，但动作切换时发送消息的话，消息到达时动作已改变，无法正常动作
	[ON SET ACTION]			// 动作开始时
	[ON SHAKE INPUT]		// 摇晃输入发生时
	[ON MOVE COLLISION]		// 撞到无法前进的地方时
	[IF] `变量` [=] `变量` [+] 数字 [/IF]	// IF语句。可使用变量和表达式。可用[GET TIME]获取时间
	[IS AI TARGET] 1		// 检查AI当前是否有目标（1:有则true, 0:无则true）


================================================================================
第五部分：触发器 [TRIGGER] - 目标选择 [WHICH]
================================================================================

	// 目标条件检查部分（大分类）
	[WHICH] 	 [ME]				// 自身
			 [SUMMON MASTER]		// 召唤者
			 [SUMMON OBJECT]		// 召唤的对象（被动对象、怪物）
			 [TARGET]			// AI上锁定的目标
			 [LAST ATTACKER]		// 最后攻击自己的攻击者
			 [LAST ACTIVE ATTACKER]		// 最后攻击自己的攻击者（活动对象）
			 [LAST ATTACKSUCCESS]		// 自己最后造成伤害的对象
			 [LAST ATTACKSUCCESSES]		// 自己最后造成伤害的对象们
			 [LAST ACTIVE ATTACKSUCCESS]	// 自己最后造成伤害的活动对象
			 // mkjung 120515 添加
			 [CHARACTER ATTACKSUCCESS]	// 最后攻击成功的角色
			 [LAST ATTACKERS] 1000 0	// 最近几秒内攻击自己的攻击者们（第一参数：时间，第二参数：0=攻击者,1=活动对象）
			 [ALL OUR TEAM]			// 我方队伍
			 [ALL ENEMY]			// 除我方外所有
			 [ALL MONSTER TEAM]		// 怪物队伍
			 [ALL CHARACTER TEAM]		// 角色队伍
			 [CHARACTER]			// 所有角色
			 [MONSTER]			// 所有怪物
			 // mkjung 120514 修改
			 [PASSIVE]			// 所有被动对象
			 [AI CHARACTER]			// 所有AI角色
			 [CREATE OBJECT]		// 被创建的对象（仅用于ON CREATE OBJECT）
			 [DESTROY OBJECT]		// 被销毁的对象（仅用于ON DESTROY OBJECT）
			 [LOAD TARGET] 0		// 调用保存的对象。0是保存时使用的索引
			 [PARTY TARGET]			// 选择特定队伍成员
				[INDEX] 0		// 队伍成员索引(0~3)（必需参数）
				[CHECK NEXT] 1		// 不存在时是否选择下一个位置的成员（1:切换, 0:不切换）（参数可省略）
				[INCLUDE DEAD] 1	// 是否检查死亡的队员（1:检查, 0:不检查）（参数可省略）
			 [/PARTY TARGET]
			 [PLAYER]			// 所有角色（不包括AI角色，仅实际队员）


================================================================================
第六部分：触发器 [TRIGGER] - 条件筛选 [CHECKUP]
================================================================================

	// 目标条件检查部分（小分类）
	[CHECKUP]
		[IS NAME] `고블린` `호도르` [/IS NAME]	// 检查名称是否相同
		[IS CATEGORY] `야수` `로봇` `등등` [/IS CATEGORY]	// 检查分类是否相同

		// 种族分类
		    [human],		// 人类
		    [beast],		// 野兽
 		    [plant],		// 植物
    		    [insect],		// 昆虫
    		    [machine],		// 机械
		    [organic],		// 有机体
		    [hybrid],		// 混合体
		    [undead],		// 亡灵
		    [devil],		// 恶魔
    		    [spirit],		// 精灵
                    [dragon],		// 龙族

		// AI行为分类
		    [melee combat],		// 近战攻击型
	            [range combat],		// 远程攻击型
	            [close-passive],	// 被动型
	            [close-carefully],	// 谨慎型
	            [full-superarmor],	// 全程霸体
	            [close-tough],		// 强硬型
	            [close-manace],		// 威胁型

		// 护甲分类
		    [human armor],            // 人类护甲
    		    [fort armor],            // 建筑护甲
    		    [divine armor],          // 神圣护甲

		// 特殊分类
    		    [goblin], 		// 哥布林
                    [tau], 			// 牛头怪
    		    [lugaru], 		// 猫妖
		    [fixture],		// 固定装置
		    [stay],			// 不离开初始位置

		// 被动对象类型分类
		    [melee],		// 近战型被动对象
	            [missile],		// 投掷型被动对象
	            [energy],		// 能量体被动对象
	            [physical],		// 物理型
	            [magical],		// 魔法型
	            [bullet],		// 子弹型
	            [cannon],		// 炮弹型
	            [explosion],	// 爆炸型
	            [inflame],		// 燃烧型
	            [non inflame],	// 非燃烧型
	            [light],		// 光属性
	            [dark],		// 暗属性
	            [water],		// 冰属性
	            [fire],		// 火属性
	            [fort],		// 建筑型

		[IS INDEX] 1 2 3 [/IS INDEX]			// 检查索引
		[IS NOT INDEX] 1 2 3 [/IS NOT INDEX]		// 检查不是指定索引的对象

		[IS OBJECT TYPE] [PASSIVE OBJECT] [CHARACTER] [/IS OBJECT TYPE]	// 检查对象类型
		[IS TEAM] [MY TEAM] [ENEMY TEAM] [MONSTER TEAM] [CHARACTER TEAM] [/TEAM]	// 检查队伍
		[CHECKED NO] [<] 1 	// 检查筛选出的对象数量。可使用<、>、=、>=、<=等比较符


================================================================================
第七部分：触发器 [TRIGGER] - 位置/状态检查
================================================================================

		[IS END MAP]			// 判断是否到达地图左右边缘
		[IS END MAP VERTICALLY] 	// 判断是否到达地图上下边缘
		[IS IN POS] 100 200 0		// 检查目标是否在指定坐标
		[IS IN AREA]			// 检查目标是否在指定区域内
			[POS] 100 200 0		// (基准坐标X,基准坐标Y,基准坐标Z)
			[RANGE] 10 10 10	// (X范围, Y范围, Z范围)
			[COORDINATE] `RELATIVE`	// `RELATIVE`(相对坐标), `ABSOLUTE`(绝对坐标)(省略时默认ABSOLUTE)
		[/IS IN AREA]
		[IS TARGET STATE] 3		// 检查目标状态
						// 0.站立/移动 1.坐下动作 2.坐姿 3.受击 4.倒地 5.死亡 6.跳跃
						// 7.跳跃攻击 8.攻击 9.抓取 10.召唤开始 11.召唤完成
						// 12.投掷 13.冲刺 14.冲刺攻击 15.拾取物品 16.增益 17.快速起身
		[IS NOT TARGET STATE] 4	// 检查目标是否不是指定状态（与IS TARGET STATE相反）
		[X SPEED] [比较符] 0	// X轴速度（粒子控制移动的部分不支持）
		[Y SPEED] [比较符] 0	// Y轴速度（粒子控制移动的部分不支持）
		[Z SPEED] [比较符] 0	// Z轴速度（粒子控制移动的部分不支持）
		[CHARGED TIME] [比较符] 0 	// 蓄力时间
		[ZPOS] [>]([=], [<], [>=], [<=], [=>], [=<]) 0	// Z坐标检查
		[HP] [>] 50 [%](或[POINT])	// HP检查
		[MP] [>] 100 [%](或[POINT])	// MP检查
		[DISTANCE] [<=] 500	// 检查目标与自身的距离
		[CHECK DISTANCE] 400 400  // 检查敌人接近程度 x轴, y轴


================================================================================
第八部分：触发器 [TRIGGER] - 触发器/动作状态检查
================================================================================

		[TRIGGER CHECK] [STAY] 1 [ON] (或[OFF])	// 检查待机动作的1号触发器是否可用
				[MOVE] 0 [ON] (或[OFF])	// 检查移动动作的0号触发器是否可用
				[SIT] 触发器编号 [ON] (或[OFF])
				[DOWN] 触发器编号 [ON] (或[OFF])
				[DAMAGE] 1 3 [ON] (或[OFF])	// 检查1号受击动作的3号触发器是否可用
				[ATTACK] 3 2 [ON] (或[OFF])	// 检查3号攻击动作的2号触发器是否可用
				[CUSTOM] 动作编号 触发器编号 [ON] (或[OFF])
				[DEFAULT] 触发器编号 [ON] (或[OFF])
				[PROC] 触发器编号 [ON] (或[OFF])
		[CHECK THREAT] 200  		// 检查范围内是否有地面效果和各种带有攻击框的对象（参数：范围）
		[AXIS INDEX] 0  - 配合ON MOVE COLLISION使用，省略时自动检查X,Y轴碰撞
				- 0=X轴, 1=Y轴, 2=Z轴碰撞检查
				- 碰撞持续期间会持续触发ON MOVE COLLISION
		[IS OURTEAMATTACKED]  		// 是否被队友攻击


================================================================================
第九部分：触发器 [TRIGGER] - 异常状态检查
================================================================================

		// 异常状态枚举
		// ACTIVESTATUS_SLOW = 0,          // 减速
		// ACTIVESTATUS_FREEZE = 1,        // 冰冻
		// ACTIVESTATUS_POISON = 2,        // 中毒
		// ACTIVESTATUS_STUN = 3,          // 眩晕
		// ACTIVESTATUS_CURSE = 4,         // 诅咒
		// ACTIVESTATUS_BLIND = 5,         // 失明
		// ACTIVESTATUS_LIGHTNING = 6,     // 感电
		// ACTIVESTATUS_STONE = 7,         // 石化
		// ACTIVESTATUS_SLEEP,             // 睡眠
		// ACTIVESTATUS_BURN,		     // 灼烧
		// ACTIVESTATUS_WEAPON_BREAK,	     // 武器破坏
		// ACTIVESTATUS_BLEEDING,          // 出血
		// ACTIVESTATUS_HASTE,             // 加速
		// ACTIVESTATUS_BLESS,             // 祝福
		// ACTIVESTATUS_ELEMENT,           // 元素
		// ACTIVESTATUS_CONFUSE,	     // 混乱
		// ACTIVESTATUS_HOLD,		     // 抓取
		// ACTIVESTATUS_ARMOR_BREAK,	     // 护甲破坏
		[IS TARGETACTIVESTATUS] 3 		// 检查目标异常状态，示例中3表示眩晕时通过
		[FRONTSIDE]		// 筛选正面对着自己的怪物和被动对象
		[BACKSIDE]		// 筛选背对着自己的怪物和被动对象
		[IS LEFT]		// 是否在左侧
		[IS RIGHT]		// 是否在右侧
		[WITHIN SIGHT]		// 筛选自己面对方向的怪物和被动对象
		[OUT OF SIGHT]		// 筛选自己背对方向的怪物和被动对象
		[CHECK SYMBOL] 1 1	// 符号检查 0(假检查)/1(真检查) 1(检查符号是否为1)
		[IS CHILD] 1		// 检查是否为子对象（1:子对象, 0:非子对象）


================================================================================
第十部分：触发器 [TRIGGER] - 队员/优先级检查
================================================================================

		[CHECK PLAYER NUM]		// 检查队员数量
			[COUNT] 1		// 指定队员数量
			[INCLUDE DEAD] 0	// 是否包含死亡队员（1:包含, 0:不包含），省略时默认0
		[/CHECK PLAYER NUM]

		// mkjung 120511 添加
		[LAST TARGET PRIORITY] [LOW]	// 最后目标的优先级（LOW或HIGH或NEVER或ALWAYS）

		// mkjung 120514 添加
		[IS FRONTPOS]		// 是否在正面位置
		[FACE TO FACE]		// 面对面
		[IS GRABABLE] 10	// 是否可抓取

		// mkjung 120517 添加
		[CHECK AREA] 0 100 0 0	// 检查目标范围（X轴前, X轴后, Y轴上, Y轴下）
		[IS DAMAGE ENABLE]	// 筛选可攻击的对象（跳过无敌状态的对象）
		[IS DAMAGEBOX ENABLE] 0	// 筛选没有伤害框的对象
	[/CHECKUP]


================================================================================
第十一部分：触发器 [TRIGGER] - 目标获取/行为执行
================================================================================

	// mkjung 120511 添加
	[MOVE TO] [TARGET] 500		// 移动到目标，距离500

	[GET TARGET] 2 [HP] [LOW] 		// 按HP从低到高排序，取2个
	[GET TARGET] 1 [MP] [HIGH] 		// 按MP从高到低排序，取1个
	[GET TARGET] 3 [LEVEL] [HIGH] 		// 按等级从高到低排序，取3个
	[GET TARGET] 1 [DISTANCE] [LOW] 	// 按距离从近到远排序，取1个（已实现）
	[GET TARGET] 5 [RANDOM] 		// 随机取5个（RANDOM不需要HIGH/LOW参数）
	[GET TARGET] 1 [LAST ATTACKSUCCESS] [HIGH]	// 按最近攻击成功顺序取1个，HIGH=最近，LOW=最早

	// 行为执行控制部分
	[DO BEHAVIOR]	[目标]	0		// 对某目标执行指定行为
			[ME]				// 自身
			[CHECKUP OBJECT]		// 通过条件检查的对象
			[DROPOUT OBJECT]		// 未通过条件检查的对象
			[TARGET]			// 通过条件检查的对象的目标
			[LAST ATTACKER]			// 最后攻击通过条件检查的对象的目标
			[LAST ACTIVE ATTACKER]		// 最后攻击自己的攻击者（活动对象）
			[LAST ATTACKSUCCESS]		// 通过条件检查的对象攻击的对象
			[SUMMON MASTER]			// 通过条件检查的对象的召唤者
			[LOAD TARGET] %x 		// 通过条件检查的对象保存的x号目标

	[DO PROC BEHAVIOR]	[目标]	0	// 执行被动行为（同上）


================================================================================
第十二部分：触发器 [TRIGGER] - 直接/延迟执行
================================================================================

	// 直接执行行为控制部分
	[DIRECT DO BEHAVIOR]	[ME]		0
				[CHECKUP OBJECT]	0
				[DROPOUT OBJECT]	0
				[TARGET]		0
				[LAST ATTACKER]		0
				[LAST ACTIVE ATTACKER]	0
				[LAST ATTACKSUCCESS]	0
				[SUMMON MASTER]		0
				[LAST ATTACKSUCCESSES]	0
				[LAST ACTIVE ATTACKSUCCESS]	0
				[CHARACTER ATTACKSUCCESS]	0
				[LOAD TARGET] 0 0

	// 延迟执行行为控制部分
	[DELAY DO BEHAVIOR]	[目标]	0  1000	// 对某目标延迟指定毫秒后执行行为
				[ME]
				[CHECKUP OBJECT]
				[DROPOUT OBJECT]
				[TARGET]
				[LAST ATTACKER]
				[LAST ACTIVE ATTACKER]
				[LAST ATTACKSUCCESS]
				[SUMMON MASTER]
				[LOAD TARGET] %x
				[LAST ATTACKSUCCESSES]	// mkjung 120516 添加


================================================================================
第十三部分：触发器 [TRIGGER] - 保存目标/属性检查
================================================================================

	[SAVE TARGET OBJECT] 0	// 将筛选对象中的第一个保存到指定编号

	[IS MISSILE DAMAGE] 	// 是否是远程攻击
	[IS PHYSICAL DAMAGE] 	// 是否是物理攻击
	[IS MAGICAL DAMAGE] 	// 是否是魔法攻击
	[IS ABSOLUTE DAMAGE] 	// 是否是无视防御攻击
	[IS FIRE DAMAGE] 	// 是否是火属性攻击
	[IS WATER DAMAGE] 	// 是否是水属性攻击
	[IS DARK DAMAGE] 	// 是否是暗属性攻击
	[IS LIGHT DAMAGE] 	// 是否是光属性攻击
	[IS NONE DAMAGE] 	// 是否是无属性攻击

	[IS DIRECTION LEFT] 	// 是否面向左
	[IS DIRECTION RIGHT] 	// 是否面向右

	[RANDOM CHECK] 1 10  	// 按左侧/右侧数字概率随机通过的条件

	[CHECK PARTYMEMBERS STATE][ALL ALIVE]		// 所有队员存活时通过
	[CHECK PARTYMEMBERS STATE][EVEN ONE DEATH]	// 有一名队员死亡时通过

[/TRIGGER]	// 触发器结束

// 触发器可以写多个，多个触发器各自独立触发


================================================================================
第十四部分：行为标签 [BEHAVIOR] - 创建对象/召唤
================================================================================

// 行为控制部分。触发器执行的行为。从上到下依次编号，从0开始。

[BEHAVIOR]

	// ==================== 创建被动对象 ====================
	[CREATE PASSIVEOBJECT]	// 创建被动对象
		[INDEX] 30001		// 索引编号
		[PARTICLE FILENAME] `../Particle/ThrowStone.ptl`	// 创建时粒子效果
		[LEVEL] 0		// 魔法等级
		[POS] 20 0 60		// 相对父对象的坐标 x y z
		[USE ANGLE] 40 350 550 2	// 角度, Z推力, 速度, 碰撞地面处理(0:贯穿,1:滑动,2:停止,3:消失)
		//[USE NEUTRAL TEAM]	// 以中立队伍出现（不能与USE TARGET TEAM同时使用）
		//[USE TARGET TEAM]	// 以目标的队伍出现（默认是主人的队伍）
		//[USE MY DIRECTION]	// X轴移动是否使用自身面对方向（默认是目标方向）
		//[USE MY BASEPOS]	// 是否以自身坐标作为相对坐标基准（默认是目标坐标）
		//[FIX DIRECTION] [LEFT] [RIGHT] [RANDOM] [NEUTRAL]	// 指定创建时的面对方向
		//[USE MAP POS]		// 使用地图绝对坐标
		//[WARNING MARK] 330 0 100 2	// 警告标记 X偏移, Y偏移, 延迟, 类型(1:红普通,2:红大型,3:红普通仅友军可见,4:红大型仅友军可见,5:绿普通,6:绿大型)
		//[USE OBJECT ZPOS]	// Z坐标跟随对象坐标
		[FOLLOWING TARGET]	// 跟随目标（BEHAVIOR调用时传入的目标）
		[MOVABLE POS ONLY]	// 检查生成位置是否可移动（不可移动则不生成）
		[NO EFFECT]		// 无召唤效果
	[/CREATE PASSIVEOBJECT]


	// ==================== 召唤怪物 ====================
	[SUMMON MONSTER]		// 召唤怪物
		[INDEX] 30001		// 索引编号
		[LEVEL] 0		// 等级
		[POS] 20 0 60		// 坐标 x y z
		[NO EFFECT]		// 无召唤效果
		//[MAGIC CIRCLE]	// 魔法阵效果（默认）
		//[JUMP OUT] 0 0 0 [LEFT] [UP]	// 跳跃出现
						// x速度, y速度, 高度
						// [NEUTRAL]或[LEFT]或[RIGHT]或[RANDOM] 水平方向
						// [NEUTRAL]或[UP]或[DOWN]或[RANDOM] 垂直方向
		//[USE TARGET TEAM]	// 使用目标的队伍
		//[USE MY DIRECTION]	// 使用自身方向
		//[USE MY BASEPOS]	// 使用自身坐标
		//[NOT USE OBJECT DIRECTION]	// 不使用对象方向
		//[USE MAP POS]		// 使用地图绝对坐标
		//[TEAM] 100 		// 队伍指定 0~角色队 100~怪物队 200~中立
		//[USE OBJECT ZPOS]	// 使用对象的Z坐标
		//[SUMMON TIME] 1000	// 召唤物存活时间（毫秒）
		[SUMMON MARK] 0		// 隐藏地面召唤标记（需写在[SUMMON TIME]后面）
		[FIX DIRECTION] [LEFT] [RIGHT] [RANDOM] [NEUTRAL]	// 指定面对方向
	[/SUMMON MONSTER]


	// ==================== 召唤APC ====================
	[SUMMON APC]			// 召唤APC
		[INDEX] 30001		// 索引编号
		[LEVEL] 0		// 等级
		[POS] 20 0 60		// 坐标 x y z
		[NO EFFECT]		// 无召唤效果
		//[MAGIC CIRCLE]	// 魔法阵效果
		//[JUMP OUT] 0 0 0 [LEFT] [UP]	// 跳跃出现
		//[USE TARGET TEAM]	// 使用目标的队伍
		//[USE MY DIRECTION]	// 使用自身方向
		//[USE MY BASEPOS]	// 使用自身坐标
		//[NOT USE OBJECT DIRECTION]	// 不使用对象方向
		//[USE MAP POS]		// 使用地图绝对坐标
		//[USE OBJECT ZPOS]	// 使用对象的Z坐标（APC不支持）
		//[SUMMON TIME] 1000	// 召唤物存活时间
		//[FOLLOW SUMMONER]	// 跟随召唤者过图
		//[SUMMON TYPE] ([WITHOUT SUMMONER NONE] - 召唤者死亡无变化, [WITHOUT SUMMONER NEUTRAL] - 召唤者死亡变中立, [WITHOUT SUMMONER DIE] - 召唤者死亡消失)
	[/SUMMON APC]

// 注意：APC和怪物召唤脚本基本相同，但部分功能不支持。魔法阵和跳跃出现功能即使脚本写了也不会生效。


================================================================================
第十五部分：行为标签 [BEHAVIOR] - 附魔/光环
================================================================================

	// ==================== 助推器附魔（飞行/滑翔系统）====================
	[BOOSTER APPENDAGE]		// 助推器附魔（各子标签可省略）
		[ZPOS CAMERA VIEW]		// 是否根据高度跟踪相机（省略时默认：不跟踪）
		[BOOSTER ACCEL] 0		// 助推器加速度（省略时默认：0）
		[BOOSTER VELOCITY] 1000		// 助推器初速度（省略时默认：0）
		[BOOSTER USING TIME] 5000	// 助推器能量消耗时间（ms，省略时默认：5000）
		[BOOSTER RECOVERY TIME] 10000	// 助推器能量恢复时间（ms，省略时默认：10000）
		[EVADE ACCEL] 1500		// 回避加速度（>0，省略时默认：0）
		[GRAVITY] 1500			// 重力加速度（>=0，省略时默认：10）
		[FALLING INIT VELOCITY] 1000	// 下落初速度（>=0）
		[TERMINAL VELOCITY] 3000	// 终端速度（>0，省略时默认：0）
		[HEIGHT] 200000			// 下落初始高度（>0，省略时默认：0）
		[LIMIT HEIGHT] 2000		// 下落时相机停止跟随的高度（>0，省略时默认：0）
		[INIT POS] 400 120 200000	// 初始位置（X, Y, Z）
		[LINE GAP] 200			// 移动时各线段间距（省略时默认：200）
		[DISABLE KEYINPUT]		// 是否禁用键盘输入（省略时可输入）
		[DEFAULT ANI] `Character/Common/Animation/fallingeffect_default.ani`
		[BOOSTING ANI] `Character/Common/Animation/fallingeffect_boost.ani`
	[/BOOSTER APPENDAGE]

	// ==================== 设置可移动区域 ====================
	[SET MOVABLE AREA]		// 以[POS]为中心，[RANGE]各值的1/2为范围
		[POS] 600 120 150	// 中心坐标（省略时默认：0 0 0）
		[RANGE] 400 200 200	// 范围（省略时默认：0 0 0，值须>=0，偶数时可能有1px误差）
		[COORDINATE] `RELATIVE` // 相对坐标`RELATIVE`或绝对坐标`ABSOLUTE`（省略时默认绝对坐标）
	[/SET MOVABLE AREA]

	// ==================== 改变重力 ====================
	[CHANGE GRAVITY] 0	// 将重力值改为指定值（每帧调用才能保持）

	// ==================== 显示受击血条 ====================
	[SHOW HITGAUGE]
		[COUNT] 12		// 受击时分割显示的数量（省略时按实际HP和伤害显示）
		[POS] 0 0		// 相对坐标（X, Y）
		[TIME] 0		// 显示时间限制
	[/SHOW HITGAUGE]


================================================================================
第十六部分：行为标签 [BEHAVIOR] - 移动/传送
================================================================================

	// ==================== 传送 ====================
	[TELEPORT]			// 传送
		[POS] 0 0 0			// 移动到的坐标（中心点）
		//[USE MY DIRECTION]		// X轴移动是否使用自身面对方向
		//[USE MY BASEPOS]		// 是否以自身坐标作为基准
		//[NOT USE OBJECT DIRECTION]	// 不使用对象方向
		//[USE MAP POS]			// 使用地图绝对坐标
		//[NOT USE OBJECT ZPOS]		// 不使用对象的Z坐标
		//[MOVE ME]			// 自身移动到坐标
		//[MOVE TARGET]			// 目标移动到坐标（默认）
		[ALLOW FIXTURE]			// 允许固定型怪物传送
		[USE EFFECT]			// 使用传送效果
	[/TELEPORT]

	// ==================== 变量操作 ====================
	[DIM] `time1` [=] [GET TIME] [/DIM]			// 变量赋值
	[DIM] `position` [=] 0 [/DIM]				// 变量赋值
	[DIM] `count2` [=] 60 [-] `count1` [/DIM]		// 变量运算
	[DIM] `count1` [=] `count1` [+] 1 [/DIM]		// 变量自增

	// ==================== 更改攻击信息 ====================
	[CHANGE ATTACKINFO] `../AttackInfo/Attack2.atk`	// 更换攻击信息文件
	[CHANGE ATTACKINFO] [DEFAULT]			// 恢复为[DEFAULT ATTACKINFO]指定的攻击信息

	// ==================== 设置速度 ====================
	[SET SPEED]			// 设置速度
		[X AXIS] 500		// X轴速度（可选）
		[Y AXIS] 2000		// Y轴速度
		[Z AXIS] 300		// Z轴速度
		//[NOT USE DIRECTION]	// 不使用方向，绝对方向默认右下
		[USE MY DIRECTION]	// 使用自身方向
	[/SET SPEED]

	// ==================== 设置加速度 ====================
	[SET ACCEL]			// 设置加速度（当前未使用 2010.9.2）
		[X AXIS] 0		// X轴加速度
		[Y AXIS] 0		// Y轴加速度
		[USE MY DIRECTION]	// 使用自身方向
	[/SET ACCEL]

	// ==================== 粒子效果 ====================
	[PARTICLE] `../particle/sample.ptl` 0 0 0 	// 粒子文件路径，相对坐标(x,y,z)


================================================================================
第十七部分：行为标签 [BEHAVIOR] - 控制/状态
================================================================================

	// ==================== 触发器控制 ====================
	[TRIGGER] 1 [ON] (或[OFF]或[RESET])	// 开启/关闭/重置触发器
						// 注意：用[CHANGE ACTION FILE]切换动作后返回原动作时会被重置！
	[TRIGGER] [STAY] 1 [ON]			// 开启待机动作的1号触发器
		  [MOVE] 0 [OFF]			// 关闭移动动作的0号触发器
		  [SIT] 触发器编号 [ON] (或[OFF]或[RESET])
		  [DOWN] 触发器编号 [ON] (或[OFF]或[RESET])
		  [DAMAGE] 1 3 [RESET]		// 重置1号受击动作的3号触发器
		  [ATTACK] 3 2 [RESET]		// 重置3号攻击动作的2号触发器
		  [CUSTOM] 动作编号 触发器编号 [ON] (或[OFF]或[RESET])
		  [PROC] 触发器编号 [ON] (或[OFF]或[RESET])

	// ==================== 改变浮空高度 ====================
	[CHANGE FLOATING HEIGHT] 10	// 改变浮空型对象的高度

	// ==================== 恢复/销毁 ====================
	[RESTORE] [HP] (或[MP]) 100 [POINT](或[%])	// 恢复，目标为怪物或角色时有效
	[DESTROY]				// 销毁，直接消失无碎片效果
	[DESTROY BY FORCE]			// 强制销毁，与[DESTROY]相同但可对非主人执行
							// 可能引起异常，使用前需咨询客户端开发

	// ==================== 发送行为 ====================
	[SEND DO BEHAVIOR] [CHECKUP OBJECT] 1	// 让目标执行行为

	// ==================== 攻击框控制 ====================
	[ATTACKRECT] [RESET] (或[ON]或[OFF])	// 开启/关闭/重置攻击框

	// ==================== 保存目标/移动到目标 ====================
	[SET SAVED TARGET] 0	// 设置保存的目标
	[MOVE TO TARGET] 500	// 向目标移动到指定距离

	// ==================== 设置HP ====================
	[SET HP] 1000		// 强制设置HP为指定数值

	// ==================== 设置方向 ====================
	[SET DIRECTION] [LEFT] (或[RIGHT]或[TO TARGET]或[RANDOM]或[REVERSE]或[MY DIRECTION]或[MY OPPOSITE DIRECTION]或[MY CURRENT DIRECTION])

	// ==================== 读条 ====================
	[CASTING] 5000 2	// 读条持续时间(ms)，读条后执行的行为索引
	[ABS CASTING] 5000 2	// 绝对读条（动作切换也继续），执行读条时动作的行为

	[CASTING EX]
		2000			// 读条时间
		3			// 读条后执行的行为索引
		[NORMAL]		// 普通读条（动作切换时中断）
		[DISPLAY TARGET] 	// (或[DISPLAY ME]) // 读条显示在目标身上
		[DISPLAY SCREEN]	// 读条显示在屏幕中央下方
		[DO ME]			// 读条后对自身执行行为
	[/CASTING EX]


================================================================================
第十八部分：行为标签 [BEHAVIOR] - 动作切换
================================================================================

	// ==================== 切换动作 ====================
	[SET ACTION]	[STAND]			 [NOW] (或[END])
			[DAMAGE]   
				[DIRECTION] [LEFT]		// 或[RIGHT]或[RANDOM]或[REVERSE]等
				[HIT DELAY] 10
				[DAMAGE MOTION] 0 		// 受击动作文件索引
				[HIT TYPE] [KNOCK]		// 或[SLASH]或[BURN]或[CUSTOM]或[MANA BURN]
				[RIGIDITY] 0			// 僵硬值
		 		[FORCE HIT STUN TIME] 0
				[KNOCK BACK TYPE] [NORMAL]	// 或[KNOCK BACK]或[SHORT KNOCK BACK]等
		 		[KNOCK BACK PIXEL] 0
			[/DAMAGE]		
			[HOLD]
			[DOWN] ([DEFAULT], [LEFT], [RIGHT], [RANDOM], [MY DIRECTION], [MY OPPOSITE DIRECTION]) 参数1 ([FORCE], [BOUNCE], [VALUE]) 参数2, 参数3
			[SIT]
			[DIE]
			[ATTACK] 索引
			[CUSTOM] 索引
			[PATTERN] 索引	// 执行mob文件中注册的pattern索引

	[SET FRAME] 0 				// 强制跳转到指定帧

	// ==================== 说话 ====================
	[SAY SPEECH] `speech`			// 输出台词
	[SAY SPEECH WITH POSITION] `speech` 10 20	// 输出台词，带X,Y坐标

	// ==================== 屏幕震动 ====================
	[SHAKING] 1 1000			// 震动强度，持续时间(ms)

	// ==================== 摇晃输入 ====================
	[SHAKE INPUT] [ON] 			// [OFF]也可用，是否显示摇晃输入

	// ==================== 抓取动画翻转 ====================
	[FLIP HOLD ANIMATION] 			// 替换抓取中的动画为受击动画

	// ==================== 强制攻击 ====================
	[APPEND HIT] 0 0 0 			// 不检查攻击框和伤害框碰撞，强制攻击指定坐标上的对象


================================================================================
第十九部分：行为标签 [BEHAVIOR] - 位置操作
================================================================================

	// ==================== 保存/设置位置 ====================
	[SAVE POSITION]				// 保存当前位置，配合[LOAD POSITION]使用
	[SET POS FORCE] 			// 强制设置目标位置。帧单位使用。无END则固定位置
		[X START] 0  				// X起点
		[X END] 0 				// X终点
		[Y START] 0 				// Y起点
		[Y END] 0 				// Y终点
		[Z START] 0 				// Z起点
		[Z END] 0 				// Z终点
		// 也可使用[LOAD POSITION]或[LASTATTACK POSITION]（需先[SAVE POSITION]）
		//[USE MY DIRECTION]		// 使用自身方向
		//[USE MY BASEPOS]		// 使用自身坐标
		//[USE TARGET POS]		// 使用目标坐标（默认）
		//[NOT USE OBJECT DIRECTION]	// 不使用对象方向
		//[USE MAP POS]			// 使用地图绝对坐标
		//[MOVE UNIFORM]		// 线性移动到目标坐标
		//[MOVE ACCELATE]		// 加速移动到目标坐标
		//[MOVE REDUCE]			// 减速移动到目标坐标
		//[MOVE ME]			// 移动自身（必须配合USE TARGET POS或不用USE MY BASEPOS）
		//[MOVE TARGET]			// 移动目标（默认）
	[/SET POS FORCE]


================================================================================
第二十部分：行为标签 [BEHAVIOR] - 消息/类别
================================================================================

	// ==================== 发送消息 ====================
	[SEND MESSAGE]	[ATTACK_COMMAND] 0		// 攻击命令，参数：攻击索引
			[MOVE_COMMAND] 			// 移动命令（未完成）
			[ETC_COMMAND] 1 1 5000		// 其他命令(命令索引, 目标指定(1:发送者的目标,0:接收者的目标), 持续时间)
			[DIE_COMMAND] 0			// 死亡命令(0:不播死亡动作直接死,1:播死亡动作后死)

	// ==================== 类别控制 ====================
	[REMOVE CATEGORY] [FIXTURE] 		// 移除类别
	[ADD CATEGORY] [FIXTURE] 		// 添加类别


================================================================================
第二十一部分：行为标签 [BEHAVIOR] - 异常状态
================================================================================

	// ==================== 异常状态 ====================
	[ACTIVE STATUS] [blind] 100 20 3000 10 100	// 失明(概率,等级,持续时间,视野缩小%,硬直率增加%)
	[ACTIVE STATUS] [freeze] 100 20 3000		// 冰冻(概率,等级,持续时间)
	[ACTIVE STATUS] [stun] 100 20 3000		// 眩晕(概率,等级,持续时间)
	[ACTIVE STATUS] [slow] 100 20 10000 50 50	// 减速(概率,等级,持续时间,移动速度%,攻击速度%)
	[ACTIVE STATUS] [haste] 100 20 3000 50 50	// 加速(概率,等级,持续时间,移动速度%,攻击速度%)
	[ACTIVE STATUS] [stone] 100 20 3000 50		// 石化(概率,等级,持续时间,伤害值)
	[ACTIVE STATUS] [sleep] 100 20 3000		// 睡眠(概率,等级,持续时间)
	[ACTIVE STATUS] [confuse] 100 20 3000 1		// 混乱(概率,等级,持续时间,1=怪物混乱时攻击队友)
	[ACTIVE STATUS] [hold] 100 20 3000		// 抓取(概率,等级,持续时间)
	[ACTIVE STATUS] [element] 100 20 50		// 元素(概率,等级,伤害减少比例，按剩余HP计算)
	[ACTIVE STATUS] [armor break] 100 20 10000 15	// 护甲破坏(概率,等级,持续时间,耐久消耗检查次数)
	[ACTIVE STATUS] [weapon break] 100 20 10000 15	// 武器破坏(概率,等级,持续时间,耐久消耗检查次数)
	[ACTIVE STATUS] [poison] 100 10 20000 1000 	// 中毒(概率,等级,持续时间,伤害)
	[ACTIVE STATUS] [lightning] 100 10 2000 100 	// 感电(概率,等级,持续时间,伤害)
	[ACTIVE STATUS] [bleeding] 100 10 5000 10 	// 出血(概率,等级,持续时间,伤害)
	[ACTIVE STATUS] [burn] 100 10 20000 1000 10 1 3000	// 灼烧(概率,等级,持续时间,伤害,范围伤害,范围伤害仅敌人,范围伤害间隔)
	[ACTIVE STATUS] [bless] 100 10 5000 10 10 10 10	// 祝福(概率,等级,持续时间,力量,体力,智力,精神)
	[ACTIVE STATUS] [curse] 100 10 5000 20 20 20 20	// 诅咒(概率,等级,持续时间,力量,体力,智力,精神)


================================================================================
第二十二部分：行为标签 [BEHAVIOR] - 属性附魔
================================================================================

	// ==================== 自身属性附魔 ====================
	[APPENDAGE] 5000			// 持续时间(0=无限)
		[physical attack] [+] 100.0 		// 力量（增加方式:数值）
		[magical attack] [%] 100.0		// 智力（百分比）
		[physical defense] [%] 100.0		// 体力（百分比）
		[magical defense] [%] 100.0		// 精神（百分比）
		[equipment physical attack] [%] 100.0	// 物理攻击力
		[equipment physical defense] [%] 100.0	// 物理防御力
		[jump power] [%] 100.0			// 跳跃力
		[attack speed] [%] 100.0		// 攻击速度
		[move speed] [%] 100.0			// 移动速度
		[cast speed] [%] 100.0			// 施放速度
		[hp max] [%] 100.0			// HP最大值
		[hp regen rate] [%] 100.0		// HP恢复率
		[magical critical hit rate] [%] 100.0	// 魔法暴击率
		[physical critical hit rate] [%] 100.0	// 物理暴击率
		[physical back attack critical rate] [%] 100.0	// 物理背击暴击率
		[magical back attack critical rate] [%] 100.0	// 魔法背击暴击率
		[fire element] [%] 100.0		// 火属性攻击
		[water element] [%] 100.0		// 水属性攻击
		[dark element] [%] 100.0		// 暗属性攻击
		[light element] [+] 100.0		// 光属性攻击（数值增加）
		[stuck] [%] 100.0			// 硬直率（被击时）
		[good hit] [%] 100.0			// 硬直率（攻击时）
		[mp regen rate] [%] 100.0		// MP恢复率
		[hit recovery] [%] 100.0		// 受击恢复
		[equipment magical attack] [%] 100.0	// 魔法攻击力
		[equipment magical defense] [%] 100.0	// 魔法防御力
		[all active status resistance] [%] 100.0	// 所有异常状态抗性
		[all element] [%] 100.0			// 所有属性抗性

		[fire element attack] [+] 100.0		// 火属性强化
		[water element attack] [+] 100.0	// 水属性强化
		[dark element attack] [+] 100.0		// 暗属性强化
		[light element attack] [+] 100.0	// 光属性强化
		[all element attack] [+] 100.0		// 所有属性强化
		[separate physical attack] [+] 100.0	// 独立物理攻击力
		[separate magical attack] [+] 100.0	// 独立魔法攻击力
		[separate all attack] [+] 100.0		// 所有独立攻击力
		[antievil] [+] 100.0			// 实际抗魔值
		[physical absolute damage] [+] 100.0	// 物理绝对伤害/无视防御伤害
		[village moving speed] [+] 100.0	// 城镇移动速度
	[/APPENDAGE]

	// ==================== 范围光环附魔 ====================
	[MASTER APPENDAGE] 0 300 [ENEMY TEAM]  		// 顺序：持续时间(0=无限), 范围, [MY TEAM]或[ENEMY TEAM]
		// 子标签与APPENDAGE完全相同
	[/MASTER APPENDAGE]

	// ==================== 删除附魔 ====================
	[DELETE APPENDAGE] 0
		[equipment physical defense] [%] 5000.0
		[equipment magical defense] [%] 5000.0
		[stuck] [%] 30.0
	[/DELETE APPENDAGE]


================================================================================
第二十三部分：行为标签 [BEHAVIOR] - 特效/颜色
================================================================================

	// ==================== 设置颜色 ====================
	[SET COLOR] 255 255 255 			// RGB颜色值

	// ==================== 冰/诅咒/精神控制/念力 ====================
	[ICE APPENDAGE] 1000 1000 1000    		// 伤害, 范围, 伤害间隔
	[CURSE APPENDAGE] 1000 1000 1000 1000 		// 伤害, 范围, 伤害间隔, 诅咒间隔
	[MIND CONTROL APPENDAGE] 10 1000 1000		// 等级, 定向移动时间, 持续时间
	[TELEKINESIS APPENDAGE] 25000 1000 30 50 80 100 4000	// 持续时间, 操控失误时间, 升力变化量, 落地伤害

	// ==================== 感染附魔 ====================
	// 0. 对象索引, 1. 被击增加量, 2. 满5格后下次伤害, 3. 每格下降时间, 4. 持续时间
	[INFECTION APPENDAGE] 2123 1 200 4000 10000

	// ==================== 方向/疾病 ====================
	[CHANGE DIRECTION BY TARGET] 0    		// 是否面向目标(0:创建时方向,1:面向目标)
	[DISEASE APPENDAGE] 30000 300 100 1000 		// 疾病持续时间, 伤害, 感染范围, 暴露后感染时间

	// ==================== 移动方向 ====================
	[IS DIRECTION TO MOVE] 1 			// 1=朝移动方向看,0=朝目标看(默认0)

	// ==================== 翻倒/抓取动画 ====================
	[SET OVERTURN]					// 将抓取目标的动画改为翻倒动画
	[SET HOLD DAMAGEANI] 索引			// 将抓取目标的动画改为受击动画(0或1)
	[SET HOLD DOWNANI]				// 将抓取目标的动画改为倒地动画

	// ==================== 风/拉扯附魔 ====================
	[WIND APPENDAGE] 5.0 0.0 2 0 5000   // X轴速度, Y轴速度, X方向(0:无,1:右,2:左), Y方向(0:无,1:上,2:下), 时间

	[PULL APPENDAGE] 			// 拉扯目标
	// 2.0 0.0 2000  // X强度, Y强度, 时间
	// 注意：时间设负数时进入速度WIND模式，速度模式必须设6以上

	[PULL APPENDAGE EX] 			// 扩展拉扯
		[SPEED] 2.0 0.0			// X强度, Y强度
		[VALIDTIME] 2000		// 有效时间
		[USE TARGET] 1			// 拉力原点(1:目标,0:动作父对象)
		[OFFSET POS] 0 0 		// 偏移坐标
		[MIN DISTANCE] 30		// 最小距离
	[/PULL APPENDAGE EX]

	// ==================== 颜色变化特效 ====================
	[COLOR CHANGE EFFECT]
		[EFFECT BLUE START] 255		// 蓝色起始值
		[EFFECT BLUE END]		// 蓝色结束值
		[EFFECT RED START]		// 红色起始值
		[EFFECT RED END] 255		// 红色结束值
		[EFFECT GREEN START]		// 绿色起始值
		[EFFECT GREEN END]		// 绿色结束值
		[EFFECT ALPHA START]		// 透明度起始值
		[EFFECT ALPHA END] 255		// 透明度结束值
		[CHANGE SIZE START] 100		// 缩放起始百分比
		[CHANGE SIZE END] 100		// 缩放结束百分比
		[CHANGE TIME] 1000		// 变化时间(ms)
		[LIFE TIME] 2000		// 持续时间(0=永久)
	[/COLOR CHANGE EFFECT]


================================================================================
第二十四部分：行为标签 [BEHAVIOR] - 范围光环/屏幕特效
================================================================================

	// ==================== HP光环 ====================
	[HP APPENDAGE]
		5000 				// 时间
		300 				// 范围
		[ALL] 				// 目标[MY TEAM],[ENEMY TEAM],[ALL]
		[%]   				// 应用方式[%]或[+]
		[HP MAX] 			// 基准HP[HP MAX]或[HP]
		-10 				// 应用量（负数=伤害，正数=治疗）
		500 				// 应用间隔
	[/HP APPENDAGE]

	// ==================== 屏幕闪烁 ====================
	[FLASH SCREEN] 1000 2000 1000 150 0 0 0  		// 变到目标色的时间, 保持时间, 恢复时间, 最大透明度, R, G, B
	[FLASH SCREEN EX] 1000 2000 1000 150 0 0 0 0 	// 同上，额外参数：图层(0=近景,1=中景,2=远景,3=背景)

	// ==================== 抓取设置 ====================
	[SET GRABABLE] 1  		// 1=可抓取, 0=不可抓取

	// ==================== 伤害检查 ====================
	[SET DAMAGE CHECK] 1 1000	// 1=开始检查,0=停止检查，检查时间(ms)

	// ==================== 图层添加/移除 ====================
	[ADD LAYER] 100 0 0 0    		// 图层索引, [etc motion]中的动画索引, X, Y
	[REMOVE LAYER] 0 			// [etc motion]中的动画索引

	// ==================== 轮廓线 ====================
	[SET OUTLINE] 1 255 255 255 2 	// 1=绘制0=清除, R, G, B, 深度(默认2)

	// ==================== 通行类型 ====================
	[SET PASSTYPE]  [pass all] 		// 全部可通过
			[pass only float type] 	// 仅浮空型可通过
			[do not pass] 		// 不可通过
			[pass only red team] 	// 仅红队可通过
			[pass only blue team] 	// 仅蓝队可通过

	// ==================== 设置宽度 ====================
	[SET WIDTH] %d %d 			// X宽度, Y宽度

	// ==================== 随机目标 ====================
	[SET RANDOM TARGET]			// 随机更改目标

	// ==================== 设置队伍目标 ====================
	[SET PARTY TARGET] 1 1 		// 队伍索引(0~3), 不存在时是否选下一个(1=是,0=否)

	// ==================== 地狱治疗附魔 ====================
	[HELLOFHEAL APPENDAGE] 200 1000 	// 倍数(200=2倍), 间隔(ms)

	// ==================== 荆棘附魔 ====================
	[THORNS APPENDAGE] 3000 70 6 2000 99 4 600000
		// 愤怒等级变化间隔, 火焰伤害反弹%, 连续攻击次数触发愤怒炸弹,
		// 愤怒炸弹攻击间隔, 愤怒炸弹等级, 等级下降所需攻击数, 持续时间

	// ==================== 沉默/技能限制 ====================
	[MUCU LIMIT CONTROL] 10000 		// 沉默时间(ms)，期间无法使用技能


================================================================================
第二十五部分：行为标签 [BEHAVIOR] - 跳跃/目标/反弹/隐身
================================================================================

	// ==================== 跳向目标 ====================
	[JUMP TO TARGET] -1 500 -1500 1.2 1000 600 0 1 2
		// 速度, 跳跃高度, 自定义重力, 目标距离保持比例, 最大X, 最大Y,
		// 上升帧, 下降帧, 落地帧
		// 注意：mob文件必须注册[jump action]！

	// ==================== 改变目标 ====================
	[CHANGE MY TARGET] 		// 将行为主体设为新目标

	// ==================== 吞噬/吐出 ====================
	[TAKE IT] 10086 -1 -1 -1 -1 	// 吞噬对象（5个索引，无则-1）
	[THROW ITS OWN]  		// 吐出吞噬的对象

	// ==================== 归位 ====================
	[SET USE HOMING] 0 		// 0=不使用, 1=使用

	// ==================== 墙壁反弹 ====================
	[BOUNCE FROM THE WALL] 1 30 	// 0=上下,1=左右, 反弹角度(水平线逆时针)

	// ==================== 可见性 ====================
	[SET VISIBLITY] 1 		// 0=不可见,1=可见
					// 注意：仅用于纯粹隐藏效果！
					// 不可见时动作检查等功能可能异常！

	// ==================== 震动 ====================
	[MAKE VIBRATION] 0.2 6.0 `CHAR1_VIBRATION` 	// 持续时间(秒), 振幅, 震动ID

	// ==================== 冷却重置 ====================
	[CHARACTER COOLTIME RESET] 0 	// 0=全部,1=无色技能,2=觉醒技能

	// ==================== 插值 ====================
	[SET INTERPOLATION] 0  		// 0=停止,1=使用

	// ==================== 增益消除/反射 ====================
	[DEBUFF]			// 移除目标增益效果
	[DEBUFF GHOST]			// 吞噬幽灵系列技能
	[REFLECTBUFF APPENDAGE]	1000 	// 状态异常反射附魔，持续时间(ms)

	// ==================== 镜头缩放 ====================
	[ZOOM IT] 2000 150		// 持续时间(ms), 缩放比例(如200%=2倍)

	// ==================== 光环机器 ====================
	[AURA] 1  			// 使用光环机器，索引号

	// ==================== 中央消息 ====================
	[CENTER MSG] `消息` 5000 	// 中央显示消息，显示时间(ms)


================================================================================
第二十六部分：行为标签 [BEHAVIOR] - 高级附魔
================================================================================

	// ==================== 暗黑附魔 ====================
	[DARKSCALP APPENDAGE] 15000 20 500 56721 0 1000 2 3 10000 300
		// 总时间, 伤害反射%, 恢复%, 目标怪物索引, 初始伤害值(未用),
		// 伤害间隔, 伤害增量, 伤害增量临界点, 附魔前间隔, 附魔前范围

	// ==================== 绝望痛苦附魔 ====================
	[DESOLATEPAIN APPENDAGE] 3000 3000 60000 200 60 40 20 61232
		// 有效时间, 检查间隔, 绝对伤害, 伤害分摊距离, 2人队%, 3人队%, 4人队%, 爆炸对象索引

	// ==================== 子动画标记 ====================
	[SUB ANI FLAG] 0 1 		// 动画索引, 1=使用 0=不使用

	// ==================== 虚拟HP ====================
	[VIRTUALHP APPENDAGE] 10 50 10 1
		// 移除所需击数, 移除所需伤害, 移除条件(0:击数,1:伤害,2:都满足), 每击扣除HP
	[REMOVE VIRTUALHP]		// 移除虚拟HP

	// ==================== 恐惧附魔 ====================
	[TERROR APPENDAGE] 60 5000 10000 	// 等级, 变硬时间, 持续时间

	// ==================== 摇晃计量 ====================
	[SHAKING GAGE] 50000 10000 5 10 500
		// 状态维持时间, 满充时间, 每秒需摇晃次数, 成功扣除百分比, 失败伤害

	// ==================== 改变队伍 ====================
	[CHANGE TEAM] 1 5000 100	// 目标队伍号(1~4), 变化时间, HP比例(%)
	[DEFAULT TEAM]			// 恢复原队伍

	// ==================== 视野交换 ====================
	[CHANGE SIGHT]			// 队员间随机交换视野
	[DEFAULT SIGHT]			// 恢复视野

	// ==================== 节奏动作 ====================
	[RHYTHM ACTION] 4 5000 1021	// 总命令数, 总输入时间, 生成被动对象索引
		[PATTERN] [RIGHT] 1000 0	// 命令方向, 等待时间, 对象帧号
		[PATTERN] [UP] 500 0
		[PATTERN] [LEFT] 800 0
		[PATTERN] [DOWN] 1200 0
		[IF SUCCESS] 1 0 0 0		// 成功时生成对象索引, X,Y,Z
		[IF FAIL] 2 0 0 10		// 失败时生成对象索引, X,Y,Z
	[/RHYTHM ACTION]

	// ==================== 伤害框控制 ====================
	[SET DAMAGE BOX][OFF]		// 关闭伤害框（透明状态）

	// ==================== 愤怒附魔 ====================
	[ANGER APPENDAGE] 1 10000 3000 2 20 50000
		// 识别图层索引, 满5格后伤害, 每格下降时间, 被击增加格数, 透明度减少量, 持续时间

	// ==================== 透明度/伤害类型 ====================
	[SET WHOLE ALPHA] 150		// 修改目标透明度
	[SET WHOLE DAMAGETYPE] 0  	// 伤害类型(0=普通,1=超级护甲,2=无敌)

	// ==================== 攻击区域附魔 ====================
	[ATTACKABLEAREA APPENDAGE] 0 200 1000 -1 0
		// 模式(0=近战,1=远程), 基准距离, 显示有效距离, 反射伤害%, 持续时间

	// ==================== 移动信息刷新 ====================
	[REFRESH MOVEINFO]		// 刷新移动信息

	// ==================== 绝望附魔 ====================
	[DESPAIR APPENDAGE] 500 5000 123 600 50
		// 互相伤害值, 互相攻击时间, 失败生成对象, 失败炸弹伤害, 失败伤害%

	// ==================== 变身 ====================
	[CHANGE DISGUISER] 63500 10000	// 变身怪物索引（需源码注册）, 变身时间

	// ==================== 移除状态/复活位置 ====================
	[REMOVE ACTIVE STATUS] `ID` 	// 移除指定异常状态（ID咨询客户端开发）
	[REMOVE APPENDAGE] `ID` 	// 移除指定附魔（ID咨询客户端开发）
	[SET RESPAWN POS] 100 200	// 设置复活位置 X,Y（-1=初始化）

	// ==================== 读条位置/技能模式 ====================
	[SET CASTING GAUGEPOS] 100 0 100	// 读条位置（基准对象位置）
	[CHANGE RIDABLESKILL PATTERN] 1		// 变身怪物技能模式切换
	[RESTART COOLTIME]			// 重新开始当前动作冷却

	// ==================== 名字隐藏 ====================
	[NAME HIDE ON] 			// 隐藏名称
	[NAME HIDE OFF]			// 显示名称

	// ==================== 恢复目标 ====================
	[RESTORE TARGET]		// 恢复初始目标


================================================================================
第二十七部分：行为标签 [BEHAVIOR] - 高级特效/AI/符号
================================================================================

	// ==================== 受击附魔 ====================
	[HIT APPENDAGE] `Common/CommonEffect/Animation/Blast1.ani` 0 100 0 0 0 50 5 100 0 50
		// 动画路径, X, Y, R, G, B, 被击透明度减少值, 被击次数, 最终伤害, 触发最小HP, 触发最大HP

	// ==================== 更改AI ====================
	[CHANGE AI][NORMAL] 2 `aaa2.ai`		// AI难度, 替换索引, AI文件路径
	[CHANGE AI] [EXPERT] 2 `Action2.ai`
	[CHANGE AI] [MASTER] 2 `Action2.ai`
	[CHANGE AI] [KING] 2 `Action2.ai`
	[CHANGE AI] [HERO] 2 `Action2.ai`

	// ==================== 设置保存对象/符号 ====================
	[SET SAVED OBJECT] 0 		// 将目标设为[SAVE TARGET OBJECT]保存的对象
	[SET SYMBOL] 1			// 设置符号

	// ==================== 伤害附魔 ====================
	[DAMAGE APPENDAGE] 10000 1000 10 100 100 100 255 255 255 5 100 100 100 250
		// 读条时间, 间隔, 减少量(0-100%), 外框色R,G,B, 可攻击时外框色R,G,B,
		// 最大外框粗细, 攻击力增加, 攻速增加, 移速增加, 减少速度

	// ==================== 分辨率附魔 ====================
	[RESOLUTION APPENDAGE] 
		2 		// 对象数量
		221 		// 对象索引
		10,10,30 	// X,Y,Z
		221 		// 对象索引
		-10,50,30 	// X,Y,Z
		20 		// RPM
		50 		// 最大RPM
		500,500 	// RPM变化时间,RPM恢复时间
		10 		// HP每减1% RPM增加量
		20,500 		// 最小半径,最大半径
		250 		// 距离修正系数
		0.5f 		// 半径变化灵敏度

	// ==================== 直线移动 ====================
	[STRAIGHT MOVE]
		[AXIS] [X]		// 移动轴 [X],[Y],[Z]
		[MOVING MOTION] [JUMP]	// 移动中动作 [STAND],[JUMP],[DAMAGE],[SIT],[OVERTURN],[DOWN]
		[RELEASE MOTION]	// 结束动作（同上）
		[TIME] 3000		// 移动时间(ms)
		[DISTANCE] 1000		// 移动距离（负数可指定反向）
		[DAMAGE HP] 50		// 移动后伤害(%)
		[RETURN XPOS] 100	// 返回X坐标
		[RETURN YPOS] 200	// 返回Y坐标
		[RETURN ZPOS] 300	// 返回Z坐标
		[ACCELERATE] 100	// 加速度
	[/STRAIGHT MOVE]


================================================================================
第二十八部分：行为标签 [BEHAVIOR] - 陷阱/随机生成/移动模式
================================================================================

	// ==================== 移动附魔 ====================
	[MOVE APPENDAGE] 200 500 1 20000 -1
		// 不动触发时间, HP减少间隔, 减少HP%, 附魔持续时间, 生成被动对象索引
	[FREEZE APPENDAGE] 1 500 1 20000 -1
		// 限制类型(0=全部,1=跳允许), HP减少间隔, 减少HP%, 附魔持续时间, 生成对象索引
	[TRAP APPENDAGE] 		// 困住目标直到陷阱消失

	// ==================== 随机生成被动对象 ====================
	[RANDOM GENERATE PASSIVE OBJECT]
		[GENERATE AREA] -100 100 -100 100 0 0	// 生成区域 X始X终 Y始Y终 Z始Z终
		[CREATE FREQUENCE] 0 500		// 类型(0=固定间隔,1=随机间隔), 时间(ms)
		[PASSIVE OBJECT INDEX]			// 生成对象列表(索引, 个数)
			10334 100
			10335 30
			10336 20
		[/PASSIVE OBJECT INDEX]
		[USE TARGET X POS]		// 使用目标X坐标
		[USE TARGET Y POS]		// 使用目标Y坐标
		[USE TARGET Z POS]		// 使用目标Z坐标
	[/RANDOM GENERATE PASSIVE OBJECT]

	// ==================== HP比例交换 ====================
	[EXCHANGE HP RATE] 		// 与目标交换HP比例（多个目标时取血量最高的）

	// ==================== 移动模式 ====================
	[MOVE PATTERN]
		[TYPE] 0			// 0,1:按POS点直线/曲线移动; 2,3:按AREA区域直线/曲线移动
		[LOOP] 1			// 是否循环
		[VELOCITY] 400			// 移动速度
		[STAY TIME] 1000		// 停留时间
		[AREA] 100 0 0 800 400 0	// 移动区域
		[POS] 30 50 20			// 移动点
		[POS] 440 40 40
		[MIN MOVE DISTANCE]		// 最小移动距离
	[/MOVE PATTERN]

	[MOVE PATTERN OFF]			// 结束移动模式

	// ==================== 窒息附魔 ====================
	[SUFFOCATION APPENDAGE]
		[LEVEL] 70			// 等级
		[APPEND DELAY TIME] 10000	// 延迟时间
		[FREQUENCY TIME] 1000		// 伤害间隔
		[DAMAGE] 100			// 伤害
	[/SUFFOCATION APPENDAGE]

	// ==================== 防御附魔 ====================
	[GUARD APPENDAGE]
		[DAMAGE]
			[PHYSICAL] 25.0		// 物理防御百分比
			[MAGICAL] 25.0  	// 魔法防御百分比
		[/DAMAGE]
		[TIME] 1000			// 持续时间(0=无限)
		[KNOCK BACK] 1000		// 击退值
		[BACK ATTACK] 1			// 是否适用背击(0=否,1=是)
	[/GUARD APPENDAGE]


================================================================================
第二十九部分：行为标签 [BEHAVIOR] - 团队/过场/隐藏
================================================================================

	// ==================== 设置队伍 ====================
	[SET TEAM] 1000

	// ==================== 过场动画 ====================
	[CUT SCENE]
		[FLIP TYPE]   1		// 0=无,1=按角色方向,2=按角色位置
		[START POSITION] -400 600	// 开始位置
		[ANI FILE] `动画路径.ani`
		[MOVE DIR]
			  -5 600 500	// 目标位置X,Y, 速度(1/10秒移动距离)
			   7 600 50
			  -5 600 50
			  -5 600 800	// 停留时间
			   7 600 50
			-400 600 500
			-400 600 2000
		[/MOVE DIR]
	[/CUT SCENE]

	// ==================== 伪装 ====================
	[CAMOUFLAGE] 0 0

	// ==================== 任务事件 ====================
	[TRIGGER QUESTEVENT] 0

	// ==================== 按键模式 ====================
	[START KEYSTROKE MODE] 8 9 0 0 1
		// 附属攻击索引, 终止攻击索引, 连击模式(0=瞬间,1=累积),
		// 触发所需按键次数, 附属动作循环限制
	[END KEYSTROKE MODE]

	// ==================== 任务锁定 ====================
	[LOCK QUEST UNTIL][CHANGE MODULE] 6650

	// ==================== 移动速度设置 ====================
	[SET MOVEVELS]
		[X NORMAL] 0
		[X SLANT] 0
		[Y NORMAL] 0
		[Y SLANT] 0
	[/SET MOVEVELS]

	// ==================== 强制销毁 ====================
	[DESTROY BY FORCE]

[/BEHAVIOR] 	// 行为结束


================================================================================
附录：常用方向/状态标签
================================================================================

* 方向相关标签
[DEFAULT] : 中立方向
[LEFT] : 向左
[RIGHT] : 向右
[RANDOM] : 随机（左右中选一）
[MY DIRECTION] : 当前施法者方向
[MY OPPOSITE DIRECTION] : 当前施法者相反方向

* 倒地状态
0 : 第一次倒地
1 : 弹起状态（弹起高度1/4减少）
2 : 躺地状态（X移动及弹起高度为0）

================================================================================
                              文档结束
================================================================================
