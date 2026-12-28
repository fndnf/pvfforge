---
kb_id: "doc_2_0209"
domain: "doc"
domain_name: "技术文档"
topic: "12-NUT脚本与API声明"
category: "20_nut深度资料"
title: "多动作、substate 与强制中断"
author: ""
pub_time: ""
views: 0
replies: 0
---

# 多动作、substate 与强制中断

## 核心思路

一个技能可以有多个动作段。教程用 `substate` 表示当前段：

```text
substate 0 -> 动作 0
substate 1 -> 动作 1
substate 2 -> 动作 2
substate 3 -> 动作 3
substate 4 -> 终结动作
```

进入技能时写入第一个 `substate`：

```nut
obj.sq_IntVectClear();
obj.sq_IntVectPush(0);
obj.sq_AddSetStatePacket(STATE_ZSKILL00, STATE_PRIORITY_IGNORE_FORCE, true);
```

在 `onSetState` 读取：

```nut
local substate = obj.sq_GetVectorData(datas, 0);
obj.setSkillSubState(substate);
```

## 根据 substate 播放不同 ANI/ATK

```nut
if (substate == 0) {
    obj.sq_SetCurrentAnimation(CUSTOM_ANI_STAGE_ATTACK_0);
    obj.sq_SetCurrentAttackInfo(CUSTOM_ATK_01);
    local damage = obj.sq_GetBonusRateWithPassive(SKILL_ZSKILL00, STATE_ZSKILL00, 0, 1.0);
    obj.sq_SetCurrentAttackBonusRate(damage);
}
else if (substate == 1) {
    obj.sq_SetCurrentAnimation(CUSTOM_ANI_STAGE_ATTACK_1);
    obj.sq_SetCurrentAttackInfo(CUSTOM_ATK_01);
    local damage = obj.sq_GetBonusRateWithPassive(SKILL_ZSKILL00, STATE_ZSKILL00, 0, 1.5);
    obj.sq_SetCurrentAttackBonusRate(damage);
}
else if (substate == 4) {
    obj.sq_SetCurrentAnimation(CUSTOM_ANI_STAGE_ATTACK_4);
    obj.sq_SetCurrentAttackInfo(CUSTOM_ATK_02);
    local damage = obj.sq_GetBonusRateWithPassive(SKILL_ZSKILL00, STATE_ZSKILL00, 0, 5.0);
    obj.sq_SetCurrentAttackBonusRate(damage);
}
```

## 动作结束后串下一段

`onEndCurrentAni` 是多动作串联的关键：

```nut
function onEndCurrentAni_Zskill00(obj)
{
    local substate = obj.getSkillSubState();

    if (substate == 0) {
        obj.sq_IntVectClear();
        obj.sq_IntVectPush(1);
        obj.sq_AddSetStatePacket(STATE_ZSKILL00, STATE_PRIORITY_IGNORE_FORCE, true);
    }
    else if (substate == 1) {
        obj.sq_IntVectClear();
        obj.sq_IntVectPush(2);
        obj.sq_AddSetStatePacket(STATE_ZSKILL00, STATE_PRIORITY_IGNORE_FORCE, true);
    }
    else if (substate == 2) {
        obj.sq_IntVectClear();
        obj.sq_IntVectPush(3);
        obj.sq_AddSetStatePacket(STATE_ZSKILL00, STATE_PRIORITY_IGNORE_FORCE, true);
    }
    else if (substate == 3) {
        obj.sq_AddSetStatePacket(STATE_STAND, STATE_PRIORITY_USER, true);
    }
}
```

## 用 getVar 计数

初始化：

```nut
obj.getVar().setInt(0, 0);
```

每完成一次 ANI 加一：

```nut
local hitCount = obj.getVar().getInt(0);
obj.getVar().setInt(0, hitCount + 1);
```

从 `.skl` 的 `[static data]` 读取最大次数：

```nut
local maxHitCount = obj.sq_GetIntData(SKILL_ZSKILL00, 0);
if (hitCount >= maxHitCount) {
    obj.sq_AddSetStatePacket(STATE_STAND, STATE_PRIORITY_USER, false);
}
```

用途：

- 限制循环多段攻击次数。
- 做能量槽、连击数、阶段触发条件。
- 避免无限循环。

## 按键强制切换到终结动作

教程用跳跃键中断普通循环，进入 `substate 4`：

```nut
function onProc_Zskill00(obj)
{
    local substate = obj.getSkillSubState();

    if (substate <= 3) {
        if (sq_IsKeyDown(OPTION_HOTKEY_JUMP, ENUM_SUBKEY_TYPE_ALL)) {
            sq_setFullScreenEffect(
                obj,
                "Character/Priest/Effect/Animation/execution/grabEx/finish.ani"
            );
            obj.sq_IntVectClear();
            obj.sq_IntVectPush(4);
            obj.sq_AddSetStatePacket(STATE_ZSKILL00, STATE_PRIORITY_IGNORE_FORCE, true);
        }
    }
}
```

注意：

- 中断目标最好是独立 `substate`，不要在当前段里硬改 ANI。
- 终结段结束时要恢复站立，并重置自定义命中特效等临时状态。
- `STATE_PRIORITY_IGNORE_FORCE` 常用于强制进入技能段，避免被普通优先级拦住。
