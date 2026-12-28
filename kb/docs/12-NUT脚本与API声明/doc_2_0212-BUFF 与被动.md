---
kb_id: "doc_2_0212"
domain: "doc"
domain_name: "技术文档"
topic: "12-NUT脚本与API声明"
category: "20_nut深度资料"
title: "BUFF 与被动"
author: ""
pub_time: ""
views: 0
replies: 0
---

# BUFF 与被动

## 主动 BUFF 的基本结构

第 5 期把 BUFF 做成 AP appendage。释放技能时挂 AP，然后给 AP 添加属性变更。

```nut
APID_ZSKILL00 <- 243;

local skill = sq_GetSkill(obj, SKILL_ZSKILL00);
local skill_level = sq_GetSkillLevel(obj, SKILL_ZSKILL00);

local appendage = CNSquirrelAppendage.sq_AppendAppendage(
    obj,
    obj,
    SKILL_ZSKILL00,
    false,
    "character/thief/zskill00/ap_buffzskill00.nut",
    false
);

appendage.setAppendCauseSkill(
    BUFF_CAUSE_SKILL,
    sq_getJob(obj),
    SKILL_ZSKILL00,
    skill_level
);

CNSquirrelAppendage.sq_AppendAppendageID(
    appendage,
    obj,
    obj,
    APID_ZSKILL00,
    true
);
```

关键点：

- `setAppendCauseSkill` 让 BUFF 图标/来源和技能绑定。
- `sq_AppendAppendageID` 给 AP 一个独立 ID，避免和其它 BUFF 混淆。
- 主动 BUFF 一般要设置持续时间。

```nut
appendage.sq_SetValidTime(60000);
```

## 属性提升写法

```nut
local PHYSICAL_ATTACK = 500;
local MAGICAL_ATTACK = 500;
local change_appendage = appendage.sq_getChangeStatus("zskill00");

if (!change_appendage) {
    change_appendage = appendage.sq_AddChangeStatusAppendageID(
        obj,
        obj,
        0,
        CHANGE_STATUS_TYPE_PHYSICAL_ATTACK,
        false,
        PHYSICAL_ATTACK,
        APID_COMMON
    );

    change_appendage = appendage.sq_AddChangeStatusAppendageID(
        obj,
        obj,
        0,
        CHANGE_STATUS_TYPE_MAGICAL_ATTACK,
        false,
        MAGICAL_ATTACK,
        APID_COMMON
    );
}

if (change_appendage) {
    change_appendage.clearParameter();
    change_appendage.addParameter(
        CHANGE_STATUS_TYPE_PHYSICAL_ATTACK,
        false,
        PHYSICAL_ATTACK.tofloat()
    );
    change_appendage.addParameter(
        CHANGE_STATUS_TYPE_MAGICAL_ATTACK,
        false,
        MAGICAL_ATTACK.tofloat()
    );
}
```

注意：

- `clearParameter` 后再 `addParameter`，避免重复叠参数。
- 属性类型用 `CHANGE_STATUS_TYPE_*`。
- 具体数值可改为从 `.skl [level info]` 或 `[static data]` 读取。

## 根据是否已有 BUFF 切换技能行为

第 5 期第二阶段演示：

```nut
local isAppendApd = CNSquirrelAppendage.sq_IsAppendAppendage(
    obj,
    "character/thief/zskill00/ap_buffzskill00.nut"
);

if (!isAppendApd) {
    obj.sq_IntVectClear();
    obj.sq_IntVectPush(0); // 释放 BUFF 动作
    obj.sq_AddSetStatePacket(STATE_ZSKILL00, STATE_PRIORITY_IGNORE_FORCE, true);
    return true;
}

if (isAppendApd) {
    obj.sq_IntVectClear();
    obj.sq_IntVectPush(1); // BUFF 存在时释放攻击动作
    obj.sq_AddSetStatePacket(STATE_ZSKILL00, STATE_PRIORITY_IGNORE_FORCE, true);
    return true;
}
```

然后在 `onSetState`：

```nut
if (substate == 0) {
    obj.sq_SetCurrentAnimation(CUSTOM_ANI_STAGE_ATTACK_1);
    // 挂 BUFF AP
}

if (substate == 1) {
    obj.sq_SetCurrentAnimation(CUSTOM_ANI_STAGE_ATTACK_0);
    obj.sq_SendCreatePassiveObjectPacket(24201, 0, 120, 1, 0);
}
```

用途：

- 第一次按技能上 BUFF。
- BUFF 存在时再次按技能触发派生攻击。

## AP 特效文件

BUFF AP 可以自己挂前景/背景特效：

```nut
function sq_AddEffect(appendage)
{
    if (!appendage) return;

    appendage.sq_AddEffectFront(
        "Character/Mage/Effect/Animation/ATManaBurst/00_mana_dodge_loop.ani"
    );
    appendage.sq_AddEffectBack(
        "character/mage/effect/animation/atmagicshield/00_shield_none_dodge.ani"
    );
    appendage.sq_AddEffectFront(
        "character/mage/effect/animation/atmagicshield/01_shield_none_dodge.ani"
    );
}
```

## 被动 BUFF

被动技能入口示例：

```nut
function ProcPassiveSkill_Thief(obj, skill_index, skill_level)
{
    if (skill_index == SKILL_ZSKILL00) {
        if (skill_level > 0) {
            local appendage = CNSquirrelAppendage.sq_AppendAppendage(
                obj,
                obj,
                skill_index,
                false,
                "character/thief/zskill00/ap_buffzskill00.nut",
                true
            );

            if (appendage) {
                // 添加属性变更参数。
            }
        }
    }
}
```

被动和主动的区别：

- 主动：通过释放技能触发，通常有动作、CD、持续时间。
- 被动：通过 `ProcPassiveSkill_<Job>` 按技能等级生效，通常不需要动作，不一定设置有效时间。

## 常用属性类型

原教程的 `BUFF_属性提升.c` 给了一张属性类型表。更常用的先记这些：

```text
CHANGE_STATUS_TYPE_PHYSICAL_ATTACK              0   力量/物攻类示例
CHANGE_STATUS_TYPE_MAGICAL_ATTACK               1   智力/魔攻类示例
CHANGE_STATUS_TYPE_MAGICAL_DEFENSE              2
CHANGE_STATUS_TYPE_PHYSICAL_DEFENSE             3
CHANGE_STATUS_TYPE_ATTACK_SPEED                 10
CHANGE_STATUS_TYPE_MOVE_SPEED                   11
CHANGE_STATUS_TYPE_CAST_SPEED                   12
CHANGE_STATUS_TYPE_HP_MAX                       13
CHANGE_STATUS_TYPE_PHYSICAL_CRITICAL_HIT_RATE   15
CHANGE_STATUS_TYPE_MAGICAL_CRITICAL_HIT_RATE    16
CHANGE_STATUS_TYPE_ELEMENT_TOLERANCE_ALL        24
CHANGE_STATUS_TYPE_STUCK                        33   命中率
CHANGE_STATUS_TYPE_HIT_RECOVERY                 34   硬直恢复
CHANGE_STATUS_TYPE_ELEMENT_ATTACK_FIRE          42
CHANGE_STATUS_TYPE_ELEMENT_ATTACK_WATER         43
CHANGE_STATUS_TYPE_ELEMENT_ATTACK_DARK          44
CHANGE_STATUS_TYPE_ELEMENT_ATTACK_LIGHT         45
CHANGE_STATUS_TYPE_ELEMENT_ATTACK_ALL           46
CHANGE_STATUS_TYPE_COOLTIME_DECLINE             49   冷却减少
CHANGE_STATUS_TYPE_PHYSICAL_CRITICAL_DAMAGE_RATE 50
CHANGE_STATUS_TYPE_MAGICAL_CRITICAL_DAMAGE_RATE  51
CHANGE_STATUS_TYPE_ANTIEVIL                     56
```

原文件里部分中文说明是机翻或错译，使用前最好对照现有项目中同类型装备/BUFF 的写法验证。
