---
kb_id: "doc_2_0149"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "nut 技能脚本开发"
author: ""
pub_time: ""
views: 0
replies: 0
---

# nut 技能脚本开发

职业脚本在 PVF 里是 **Squirrel（.nut）**，改的是技能"怎么跑"，不是"多少伤害"。
本文所有结论来自真实 PVF 采样（`sqr/` 目录 1742 个 .nut）+ GiteeNut 注释库。

---

## 1. 文件在哪、叫什么

| 用途 | 路径 | 说明 |
| --- | --- | --- |
| 职业技能脚本 | `sqr/character/<职业>/<技能目录>/<技能名>.nut` | 主逻辑 |
| 附加对象（AP） | `sqr/character/<职业>/.../ap_xxx.nut` | buff / 持续效果 |
| 全职业通用 UI | `sqr/ui/*.nut` | `drawcustomui_allgrowjob.nut`、`onmousebutton_allgrowjob.nut` 等 |
| 装备触发脚本 | `sqr/equipment/ap_equipment##.nut` | 装备的 nut 触发 |
| 怪物 UI | `sqr/ui/monsterui/` | 怪物血条/名字条 |

职业目录名：`swordman` `atswordman` `fighter` `atfighter` `gunner` `atgunner` `mage` `atmage` `priest` `atpriest` `thief` `demoniclancer` `creatormage` `newthier` 等（以 `get_file_list(dir_name="sqr")` 实际列出来的为准）。

### ⚠️ 变量名可能已被混淆

实测样本（`sqr/character/mage/lollipopcrush/lollipopcrush.nut`）：

```squirrel
function onSetState_mage_lollipopcrush(Nz7JFZkCizhIjjV6ehwkt6L, yaSdGRXPcsNho6s, spfpvWi3YFRgA9ILQPPz74, OmUe5zbG63a)
{
	if(!Nz7JFZkCizhIjjV6ehwkt6L) return;
	...
}
```

**函数名和字符串字面量保留，局部变量名被替换成随机串。** 含义：

- 定位函数靠 **函数名**（`onSetState_xxx`）和 **数字常量**（技能 ID 133、动画号 128）
- 不要试图从变量名推断语义
- 改这种文件时用**原文替换法**，只动目标行的数字/字符串
- 想新增函数时，照抄相邻同类函数的参数命名风格即可（Squirrel 不关心参数名）

---

## 2. 一个技能 nut 的回调全景

按一次技能释放的执行顺序：

| 回调 | 触发时机 | 典型用途 |
| --- | --- | --- |
| `checkCommandEnable_<技能名>(obj)` | 每帧，决定技能图标亮不亮 | 判断当前状态能否放 |
| `checkExecutableSkill_<技能名>(obj)` | 按下技能键 | `sq_IsUseSkill` → 发状态包 |
| `onSetState_<技能名>(obj, state, datas, isResetTimer)` | 状态包到达 | 选动画、设攻击信息、读参数 |
| `onProc_<技能名>(obj)` | 状态期间每帧 | 位移、持续判定 |
| `onKeyFrameFlag_<技能名>(obj, flagIndex)` | 动画关键帧 flag | 出特效、震屏、闪屏 |
| `onAttack_<技能名>(obj, damager, boundingBox, isStuck)` | 命中目标 | 追加效果、创建 obj |
| `onEndCurrentAni_<技能名>(obj)` | 当前动画播完 | 切下一状态 / 收尾 |
| `onEndState_<技能名>(obj, newState)` | 状态结束 | 清理 |
| `onTimeEvent_<技能名>(obj, flagIndex, ...)` | `setTimeEvent` 到期 | 定时逻辑 |
| `getScrollBasisPos_<技能名>(obj)` | — | 返回 true 才允许镜头移动 |

命名后缀必须是 **`.skl` 里定义的技能名**。查法：`search_pvf` 找技能 → 看文件名。

### 实测完整骨架（可直接抄）

```squirrel
function checkExecutableSkill_XXX(obj)
{
	if(!obj) return false;
	local isUse = obj.sq_IsUseSkill(133);        // 133 = 技能ID，进CD的关键
	if(isUse)
	{
		obj.sq_IntVectClear();
		obj.sq_IntVectPush(0);                    // 传给 onSetState 的参数
		obj.sq_AddSetStatePacket(133, STATE_PRIORITY_USER, true);
		return true;
	}
	return false;
}

function checkCommandEnable_XXX(obj)
{
	if(!obj) return false;
	local state = obj.sq_GetState();
	if(state == STATE_STAND) return true;
	if(state == STATE_ATTACK) return obj.sq_IsCommandEnable(133);
	return true;
}

function onSetState_XXX(obj, state, datas, isResetTimer)
{
	if(!obj) return;
	obj.sq_StopMove();
	obj.sq_ZStop();
	local subState = obj.sq_GetVectorData(datas, 0);
	obj.setSkillSubState(subState);

	switch(subState)
	{
	case 0:
		obj.sq_SetCurrentAnimation(128);          // 动画号，见 skill 的 ani 列表
		break;
	case 1:
		obj.sq_SetCurrentAnimation(129);
		break;
	}

	obj.sq_SetCurrentAttackInfo(49);              // atk 索引（skill 里配的 attack info）
	obj.sq_SetCurrentAttackBonusRate(obj.sq_GetBonusRateWithPassive(133, 133, 0, 1.0));
	obj.sq_SetStaticSpeedInfo(SPEED_TYPE_ATTACK_SPEED, SPEED_TYPE_ATTACK_SPEED,
	                          SPEED_VALUE_DEFAULT, SPEED_VALUE_DEFAULT, 1.0, 1.0);
}
```

`sq_IsUseSkill` 是**唯一会让技能进 CD 的调用**，漏了就无 CD。

---

## 3. 状态与传值

```squirrel
obj.sq_IntVectClear();
obj.sq_IntVectPush(值1);
obj.sq_IntVectPush(值2);
obj.sq_AddSetStatePacket(状态ID, 优先级, isResetTimer);
```

`onSetState` 里读：`obj.sq_GetVectorData(datas, 0)`。

优先级常量（值越大越强制）：

| 常量 | 值 | 用途 |
| --- | --- | --- |
| `STATE_PRIORITY_AUTO` | 0 | 系统自动 |
| `STATE_PRIORITY_USER` | 1 | 玩家操作（**最常用**） |
| `STATE_PRIORITY_HALF_FORCE` | 2 | |
| `STATE_PRIORITY_FORCE` | 3 | 强制 |
| `STATE_PRIORITY_IGNORE_FORCE` | 4 | 无视一切 |

子状态：`obj.setSkillSubState(n)` / `obj.getSkillSubState()`，配合 `switch` 做多段技能。

### ⚠️ 重发 state ≠ 改技能段数

想在 nut 里「加段数 / 换目标 / 改节拍」时，**别用 `sq_AddSetStatePacket(同一状态)` 重发** —— 那是**整段技能重放**：
动作从头再演一遍、伤害再算一遍（实测伤害翻倍），而客户端的目标选择 nut 根本改不了。

要改技能骨架就自建状态接管：

```squirrel
// 职业 load_state 里挂一次；第 5 个参数是技能 ID，状态号自取（别撞现有状态）
IRDSQRCharacter.pushState(ENUM_CHARACTERJOB_AT_FIGHTER,
    "character/atfighter/lightningdance/lightningdance.nut", "lightningdance", 136, 68);
```

状态机里自己「找目标 → 打 → 下一段」，目标去重按对象记（`getVar(...).push_obj_vector(target)`）。
**回滚 = 删 `pushState` 那一行。** 完整案例见 `real-cases-and-root-causes.md` 7.4。

---

## 4. 攻击信息定制（改伤害的真正入口）

```squirrel
// 1. 选中攻击信息（skill 里 attack info 的序号）
obj.sq_SetCurrentAttackInfo(49);
// 或用对象
local atk = obj.sq_GetCurrentAttackInfo();
local atk = sq_GetCustomAttackInfo(obj, 索引);
local atk = sq_GetDefaultAttackInfo(obj);

// 2. 百分比伤害：值 = 技能动态参数列 × 倍率
obj.sq_SetCurrentAttackBonusRate(obj.sq_GetBonusRateWithPassive(技能ID, 状态ID, 动态列号, 倍率));

// 3. 固定伤害
obj.sq_SetCurrentAttackPower(obj.sq_GetPowerWithPassive(技能ID, 状态ID, 固伤列, 倍率列, 倍率));

// 4. 数值直接写死
obj.sq_SetCurrentAttackBonusRate(3500);   // 3500%

// 5. 吃不吃武器攻击力
sq_SetAddWeaponDamage(atk, true);         // true = 吃武器

// 6. 异常状态附加
sq_SetChangeStatusIntoAttackInfo(atk, 0, ACTIVESTATUS_BLEEDING, 100, 10, 3000, 100);
//                                     ↑类型 ↑状态  ↑几率 ↑等级 ↑时间(ms) ↑伤害
```

### 读技能表里的数值

```squirrel
local level = sq_GetSkillLevel(obj, 133);            // 或 obj.sq_GetSkillLevel(133)
local v = obj.sq_GetLevelData(133, 列号, level);     // 动态参数（[level info] 第 N 列）
local s = obj.sq_GetIntData(133, 列号);              // 静态参数（[static data]）
```

> 静态参数是 **`sq_GetIntData`**，不是 `sq_GetStaticData`（后者不存在）。
> 两种写法都行：`obj.sq_GetLevelData(id, col, lv)` 与全局 `sq_GetLevelData(obj, id, col, lv)`。

**列号从 0 开始**。改伤害最省事的办法：直接在 `onSetState` 里把 `sq_SetCurrentAttackBonusRate` 换成固定值，不必动 `.skl`。

### 元素 / 类型 / 方向

```squirrel
ENUM_ELEMENT_NONE   // 4 无属性
ENUM_ELEMENT_FIRE   // 0 火
ENUM_ELEMENT_WATER  // 1 冰
ENUM_ELEMENT_DARK   // 2 暗
ENUM_ELEMENT_LIGHT  // 3 光

ATTACKTYPE_PHYSICAL // 0 物理百分比
ATTACKTYPE_MAGICAL  // 1 魔法百分比
ATTACKTYPE_ABSOLUTE // 2 固伤

ATTACK_DIRECTION_UP     // 0
ATTACK_DIRECTION_HORIZON// 1
ATTACK_DIRECTION_DOWN   // 2
```

---

## 5. 关键帧与特效（onKeyFrameFlag）

实测片段：

```squirrel
function onKeyFrameFlag_XXX(obj, flagIndex)
{
	if(!obj) return false;
	switch(obj.getSkillSubState())
	{
	case 0:
		switch(flagIndex)
		{
		case 5:   // 闪屏
			if(obj.sq_IsMyControlObject())
				sq_flashScreen(obj, 20, 80, 10, 204, sq_RGB(255,255,255),
				               GRAPHICEFFECT_NONE, ENUM_DRAWLAYER_BOTTOM);
			break;
		case 6:   // 震屏
			sq_SetMyShake(obj, 5, 700);
			break;
		case 2:   // 粒子 + 纯绘制对象
			sq_CreateParticle("passiveobject/.../xxx.ptl", obj,
			                  sq_GetDistancePos(0, obj.getDirection(), 180), 0, 0, false, 5, 0, 15);
			local e = sq_CreateDrawOnlyObject(obj, "character/mage/effect/animation/xxx.ani",
			                                  ENUM_DRAWLAYER_BOTTOM, true);
			sq_setCurrentAxisPos(e, 0, 0);
			break;
		}
		break;
	}
	return true;
}
```

flag 编号写在 `.ani` 里（`set flag`）。改 ani 加 flag → nut 里加 `case` 即可扩展。

常用：`sq_flashScreen`、`sq_SetMyShake`、`sq_CreateParticle`、`sq_CreateDrawOnlyObject`、`sq_CreatePooledObject(ani, true)`、`sq_AddParticleObject`。

---

## 6. 命中回调与创建 obj

```squirrel
function onAttack_XXX(obj, damager, boundingBox, isStuck)
{
	if(!obj) return;
	if(!obj.sq_IsMyControlObject()) return;                    // 只在本机跑一次
	if(!damager || isStuck || !damager.isObjectType(OBJECTTYPE_ACTIVE)) return;

	local activeObj = sq_GetCNRDObjectToActiveObject(damager);
	if(!activeObj || activeObj.isDead()) return;

	// 写二进制参数 → 由 obj 的 nut 读取
	obj.sq_StartWrite();
	obj.sq_WriteDword(133);           // 技能ID
	obj.sq_WriteDword(类型);
	obj.sq_WriteDword(伤害值);
	sq_SendCreatePassiveObjectPacketPos(obj, 24372, 0,
	    obj.getXPos(), obj.getYPos(), damager.getZPos() + 10);
}
```

- `24372` = obj 的物品代码（`passiveobject` 索引）。换 obj 就换这个号。
- `sq_SendCreatePassiveObjectPacketPos(obj, objIndex, 0, x, y, z)`
- 不发包的纯本地特效用 `sq_CreatePooledObject` / `sq_CreateDrawOnlyObject`
- 销毁：`sq_SendDestroyPacketPassiveObject(obj)`

---

## 7. AP（Appendage）系统

### 附加

```squirrel
CNSquirrelAppendage.sq_AppendAppendage(parentObj, sourceObj,
    skillIndex,          // 技能ID，用于判同名
    isOverlap,           // true 允许叠加
    "sqr/character/xxx/ap_xxx.nut",
    isBuff);             // true 显示为 buff 图标
```

### ap_xxx.nut 实测结构

```squirrel
function sq_AddFunctionName(appendage)
{
	appendage.sq_AddFunctionName("proc", "proc_appendage_xxx");
	// 可注册：onStart / proc / onEnd / onAttack / onSetHp / isDraw / drawAppend ...
}

function proc_appendage_xxx(appendage)
{
	if(!appendage) return;
	local parentObj = appendage.getParent();     // 挂谁身上
	local sourceObj = appendage.getSource();     // 谁挂的
	if(!sourceObj || !parentObj)
	{
		appendage.setValid(false);               // 失效并移除
		return;
	}
	local obj = sq_GetCNRDObjectToSQRCharacter(parentObj);
	// ...
}
```

### AP 上存取数据

```squirrel
appendage.getVar("名字").clear_vector();
appendage.getVar("名字").push_vector(123);
local v = appendage.getVar("名字").get_vector(0);
appendage.getVar("名字").set_vector(0, 456);

appendage.getVar().setInt(0, v);      // 也支持 int/bool/float/object/appendage
```

### 查找与删除

```squirrel
local ap = obj.sq_GetAppendage("路径/ap_xxx.nut");  // 按脚本路径查
if(ap) { ap.setValid(false); }                       // 推荐删除方式
sq_RemoveAppendage(obj, "路径/ap_xxx.nut");
```

---

## 8. 对象变量（Var）体系

```squirrel
// 普通：随死亡重置
obj.getVar().setInt(0, v);   obj.getVar().getInt(0);
obj.getVar().setBool(0, b);  obj.getVar().getBool(0);
obj.getVar().setFloat(0, f); obj.getVar().getFloat(0);

// 向量
obj.getVar().clear_vector();
obj.getVar().push_vector(v);
obj.getVar().get_vector(i);
obj.getVar().set_vector(i, v);
obj.getVar().size_vector();

// 静态：不因死亡重置
obj.getStaticVar();

// 对象 / 动画 / 时钟
obj.getVar().push_obj_vector(obj);      obj.getVar().get_obj_vector(i);
obj.getVar().push_ani_vector(ani);      obj.getVar().get_ani_vector(i);
obj.getVar().clear_timer_vector();
obj.getVar().push_timer_vector();
local t = obj.getVar().get_timer_vector(0);
t.setParameter(300, -1);   // 间隔ms, 次数(-1无限)
t.resetInstant(0);
if(t.isOnEvent(currentT)) { ... }
```

计时另有两种：

```squirrel
obj.setTimeEvent(索引, 延迟, 次数, 是否重复);      // 触发 onTimeEvent_XXX
local now = sq_GetObjectTime(obj);                  // 毫秒
```

---

## 9. 目标查找与范围判定

```squirrel
// 遍历全场
local om = obj.getObjectManager();
for(local i = 0; i < om.getCollisionObjectNumber(); i++)
{
	local o = om.getCollisionObject(i);
	if(o && o.isObjectType(OBJECTTYPE_ACTIVE)
	     && obj.isEnemy(o)
	     && o.isInDamagableState(obj)
	     && sq_GetDistance(obj.getXPos(), obj.getYPos(), o.getXPos(), o.getYPos(), true) <= 300
	     && sq_Abs(o.getZPos() - obj.getZPos()) <= 300)
	{
		local act = sq_GetCNRDObjectToActiveObject(o);
		if(!act.isDead()) { /* 处理 */ }
	}
}

// 单体快速查找
local t = sq_FindTarget(obj, 起始X, 结束X, Y范围, Z范围);
```

类型转换：`sq_GetCNRDObjectToActiveObject` / `ToSQRCharacter` / `ToAICharacter` / `ToMonster` / `ToCollisionObject`。

怪物类型判断：`sq_IsBoss` `sq_IsNamed` `sq_IsHellMonster` `sq_IsAiCharacter`。

⚠️ **`sq_FindTarget(obj, 起始X, 结束X, Y范围, Z范围)` 的 X 范围只覆盖身前**：敌人在身后 / 侧面时直接返回 null。
需要「前后都能找到」时自己遍历 `om.getCollisionObjectNumber()` 取最近敌对目标兜底（案例：追踪特效只认面前，怪站背后就失效）。

⚠️ **按对象类型过滤要选对常量**：玩家 / 分身 / APC 这类战斗单位是 `OBJECTTYPE_ACTIVE`(17)，**不是**
`OBJECTTYPE_MONSTER`(529)。用 529 过滤时循环体一帧都不会进（既无特效也无判定）。

⚠️ **类型标记不稳的对象（`.mob` 带 `[fixture]` 的分身等）只按 obj 代码认**，别依赖 `isObjectType`。

---

## 10. 常见改法对照

| 想要的效果 | 改哪里 |
| --- | --- |
| 技能无 CD | 删掉 `sq_IsUseSkill` 调用 |
| 伤害翻倍 | `sq_SetCurrentAttackBonusRate(... * 2)` 或直接写死 |
| 百分比转固伤 / 反之 | 换 `sq_SetCurrentAttackBonusRate` ↔ `sq_SetCurrentAttackPower` |
| 改技能特效 | 换 `sq_CreateParticle` / `sq_CreateDrawOnlyObject` 的 ani/ptl 路径 |
| 换 obj | 改 `sq_SendCreatePassiveObjectPacketPos` 的 obj 代码 |
| 加震屏/闪屏 | `onKeyFrameFlag` 加 `sq_SetMyShake` / `sq_flashScreen` |
| 后摇可取消（柔化） | `onProc` 里检测 ani flag，置标记后允许 `sq_AddSetStatePacket` |
| 进图自动开状态 | `onStartDungeon_<职业>` 里发状态包 |
| 改攻击范围 | obj 的 atk 或 skill 的 attack info，不是 nut |
| 加 buff 图标 | AP 附加时 `isBuff = true` |
| 单怪也走多段 / 多怪各踢一个 | 不能重发 state；`pushState` 自建状态 + 自己循环找未打过的目标（§3） |
| 技能形态随攻速走形 | `sq_GetDelaySum(ani,false/true)` 求三速倍率，按系数折算后 `sq_SetAnimationSpeedRate` 固定 |
| 技能按一下只触发、不进 CD（可反复按） | `.skl` 里加 `[seal enable]` + `1` |
| 追踪 / 替换类特效找不到目标就失效 | 加约 60 帧扫描窗口 + 无目标时退回原地引爆（别直接 `return`） |


---

## 11. 排错

| 现象 | 原因 |
| --- | --- |
| 改了没反应 | 函数名后缀与 `.skl` 技能名不一致；或被别的 nut 同名函数覆盖 |
| 技能不放 | `checkExecutableSkill` 返回 false / `sq_IsUseSkill` 未调用 |
| 图标灰 | `checkCommandEnable` 返回 false |
| 只在本机有效 | 缺 `sq_IsMyControlObject()` 判断，或加了但逻辑放错位置 |
| 队友看不到 | 效果写在非同步分支；特效必须用发包式 obj |
| 报错 `the index 'xxx' does not exist` | 函数名拼错或该回调未注册（AP 需在 `sq_AddFunctionName` 注册） |
| 崩溃 | `sq_GetCNRDObjectToActiveObject` 结果未判空就用 |
| 特效整个看不见 | `sq_CreateAnimation` 返回 null 就 `return` 了（`.img` 帧缺失）；补同族回退 ani，并把推进改 `sq_GetObjectTime` |
| 技能一按就进冷却、图标变黑 | `.skl` 缺 `[seal enable] 1`（封印技能「按一下只触发」的标签） |
| 同一位置连续多次爆炸 | 扫描窗口内没清掉分身；引爆后 `setValid(false)` + 发 `STATE_DIE` 送走 |
| 追踪特效不出现、也不原地爆 | 对象类型过滤写成 `OBJECTTYPE_MONSTER`，分身其实是 `OBJECTTYPE_ACTIVE` |
| 加段数后伤害翻倍、动作重播 | 用重发 state 实现的；改 `pushState` 自建状态（§3） |


**函数冲突**：多个 nut 定义同名函数时**后加载覆盖先加载**。扩展功能要打开原函数体合并，不要另建一个同名函数。

---

## 12. 调试

```squirrel
print("x=" + obj.getXPos() + "\n");        // 输出到游戏日志
sq_GetObjectTime(obj);                      // 当前毫秒，做节流
obj.getVar().setInt(0, 调试值);             // 配合 UI 绘制显示出来
```

GiteeNut 注释库里有 `13-调试系统.md`，需要更细的调试手法时去查。

## 技能伤害翻倍：改 `.skl` 的 `[level]` 表，逐级逐行改（2026-12-06 实测 140 处）

- `skill/fighter/poisonmist.skl`「死亡毒雾伤害翻倍」：`[level]` 表每级一行、一行多列，
  **伤害在第 3 格与第 5 格**。实测样例（制表符分隔）：
  `51	10000	1710	1000	428	500	0	0	0	0` → `51	10000	3420	1000	856	500	0	0	0	0`
- 只改首行或只改一列都算没改完：这个文件最终落了 **140 条**替换，等于把每一级都过了一遍。
- 大批量改等级表时**一次算完所有新行再提议**；分多轮拿旧原文去匹配会全部 `failed`（见 `pitfalls.md`）。

## 固伤改百分比：只改 `.skl` / `.atk` 不生效（用户实测否决，2026-12-16 纠正）

- 2026-12-11 把死亡墓碑 / 冥炎之卡洛 / 墓碑三绝阵等改成百分比（`.atk` 加 `[weapon damage apply] 1`、`.skl` `[level property]` 补 `%%`），用户进游戏测试后原话：「你这几个技能 改动是无效的 包括强化技能 我需要你读取参考 pvf 里 把技能还原掉 就是还原成原本的混伤」，12 条改动全部还原。
- 2026-12-16 用户再次明确：**技能固伤改百分比不能只改技能文件，根本就是不生效的，甚至还会导致技能形态发生不可预料的变化。**
- 因此这类需求不要用「改 `.skl` 数值 + `.atk` 开关」直接交付；先说明风险，以参考 PVF 原混伤为准，或另寻真正生效的机制（**待验证**）。
- 可保留的事实：`.skl` 的 `[level property]` 模板缺 `%%` 时，百分比数值显示为裸数字（如 `4` 而不是 `4%`）—— 这只影响显示。

## 段数 / 攻击次数改 `.nut` 多半无效（用户实测否决）

- 用户原话：「不对 这么改 好像是无效的 换另一种方法」（`sqr/character/fighter/fighter_common.nut`）。
- 同一次任务里用户还指出：「他踢多少脚 不是应该根据技能的实际参数来决定的吗 现在好像是 毫无关联」。
- 结论：**段数、攻击次数先找 `.skl` / `.atk` 里的参数**，nut 负责表现层；
  在 nut 里计数或重发 state 不会改变技能实际段数（这条是单例实测，换技能需重新验证）。
