---
kb_id: "doc_2_0213"
domain: "doc"
domain_name: "技术文档"
topic: "12-NUT脚本与API声明"
category: "20_nut深度资料"
title: "API 速查与坑"
author: ""
pub_time: ""
views: 0
replies: 0
---

# API 速查与坑

## 状态与技能触发

```nut
obj.sq_IsUseSkill(SKILL_ID)
obj.sq_GetState()
obj.sq_AddSetStatePacket(STATE_ID, PRIORITY, resetTimer)
obj.sq_StopMove()
```

常用优先级：

```text
STATE_PRIORITY_USER
STATE_PRIORITY_IGNORE_FORCE
STATE_PRIORITY_FORCE
```

经验：

- 普通技能进入状态可用 `STATE_PRIORITY_USER`。
- 多段衔接、强制中断常用 `STATE_PRIORITY_IGNORE_FORCE`。
- 对怪物强制 HOLD 等主动对象状态常见 `STATE_PRIORITY_FORCE`。

## substate 向量

写入：

```nut
obj.sq_IntVectClear();
obj.sq_IntVectPush(0);
obj.sq_AddSetStatePacket(STATE_ZSKILL00, STATE_PRIORITY_IGNORE_FORCE, true);
```

读取：

```nut
local substate = obj.sq_GetVectorData(datas, 0);
obj.setSkillSubState(substate);
local substate = obj.getSkillSubState();
```

坑：

- 忘记 `sq_IntVectClear` 会让旧参数污染新状态。
- `sq_IntVectPush` 的顺序就是 `sq_GetVectorData(datas, index)` 的索引顺序。

## 动作、攻击、伤害

```nut
obj.sq_SetCurrentAnimation(CUSTOM_ANI_ID)
obj.sq_SetCurrentAttackInfo(CUSTOM_ATK_ID)
obj.sq_SetStaticSpeedInfo(...)
obj.sq_GetBonusRateWithPassive(SKILL_ID, STATE_ID, levelInfoIndex, multiplier)
obj.sq_SetCurrentAttackBonusRate(damage)
```

坑：

- 只设 ANI 没有攻击判定。
- 只设 ATK 不设伤害倍率，伤害可能不符合预期。
- 自定义命中特效用完要重置。

## 临时变量

整数：

```nut
obj.getVar().setInt(index, value)
obj.getVar().getInt(index)
```

向量：

```nut
obj.getVar().clear_vector()
obj.getVar().push_vector(value)
obj.getVar().get_vector(index)
```

用途：

- `setInt/getInt`：计数、一次性触发标志、状态标志。
- `push_vector/get_vector`：跨函数保存坐标、距离、速度、目标点。

坑：

- 标志位和计数位建议定义常量，例如 `FLAG_HIT <- 0`。
- 多个功能共用 `index 0` 容易互相覆盖。

## 每帧处理

```nut
function onProc_Zskill00(obj)
{
    local stateTimer = obj.sq_GetStateTimer();
}
```

常用：

```nut
sq_IsKeyDown(OPTION_HOTKEY_JUMP, ENUM_SUBKEY_TYPE_ALL)
sq_IsKeyDown(OPTION_HOTKEY_MOVE_UP, ENUM_SUBKEY_TYPE_ALL)
sq_IsKeyDown(OPTION_HOTKEY_MOVE_DOWN, ENUM_SUBKEY_TYPE_ALL)
```

坑：

- `onProc` 每帧执行，生成特效、发状态包等操作必须有条件和标志位限制。
- 按键检测如果不限制 `substate`，可能在不该触发的阶段也触发。

## 移动与镜头

```nut
sq_GetDistancePos(startX, direction, distance)
sq_GetUniformVelocity(start, end, timer, duration)
sq_MoveToNearMovablePos(...)
obj.sq_SetCameraScrollPosition(x, y, z)
```

坑：

- 坐标在 `onSetState` 算一次，移动在 `onProc` 每帧算。
- `sq_MoveToNearMovablePos` 参数多，建议从已验证示例复制后只改距离、速度、Y 轴偏移。

## 特效、震屏、闪屏

```nut
obj.sq_SendCreatePassiveObjectPacket(passiveObjectId, ...)
obj.sq_SetShake(obj, power, time)
sq_flashScreen(obj, inTime, holdTime, outTime, alpha, color, effect, layer)
sq_setFullScreenEffect(obj, "path/to/effect.ani")
sq_EffectLayerAppendage(damager, sq_RGB(r,g,b), ...)
```

坑：

- 读帧触发特效时必须限制只触发一次。
- 被命中对象光效、命中特效、全屏特效要注意作用对象不同。

## AP appendage

```nut
CNSquirrelAppendage.sq_AppendAppendage(target, source, skillId, unknown, "path/to/ap.nut", ...)
CNSquirrelAppendage.sq_RemoveAppendage(target, "path/to/ap.nut")
CNSquirrelAppendage.sq_IsAppendAppendage(obj, "path/to/ap.nut")
obj.GetSquirrelAppendage("path/to/ap.nut")
appendage.sq_SetValidTime(ms)
appendage.setValid(false)
```

AP 内：

```nut
appendage.getParent()
appendage.getSource()
appendage.sq_AddFunctionName("proc", "proc_name")
appendage.sq_AddEffectFront("path/to/effect.ani")
appendage.sq_AddEffectBack("path/to/effect.ani")
```

坑：

- AP 路径字符串要完全一致，挂载、判断、移除都靠它。
- AP 中要处理 parent/source 为空。
- 对死亡对象、固定对象、非控制对象强制状态容易出问题。

## BUFF 属性变更

```nut
appendage.sq_getChangeStatus("id")
appendage.sq_AddChangeStatusAppendageID(...)
change_appendage.clearParameter()
change_appendage.addParameter(CHANGE_STATUS_TYPE_XXX, false, value.tofloat())
```

坑：

- 属性变更前先 `clearParameter`。
- 主动 BUFF 要考虑持续时间和图标来源。
- 被动 BUFF 不要每帧无限重复追加不同 AP，路径和 ID 要稳定。

## 原教程资料质量说明

有些示例注释存在旧编码或转码乱码，但函数名、PVF 标签、Nut API、路径和代码结构可用。蒸馏时优先采用稳定代码结构，注释含义只在能从上下文确认时整理。
