---
kb_id: "doc_2_0148"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "职业 nut 脚本（Squirrel）速查"
author: ""
pub_time: ""
views: 0
replies: 0
---

# 职业 nut 脚本（Squirrel）速查

来源：`社区资料「GiteeNut 注释」`（17 篇 md + 66 个 API 声明 nut）。

> **路径更正（实测）**：`.nut` 脚本在 **`sqr/`** 目录下，不在 `character/` 下。
> `character/` 只放 ani 等美术资源，`character/` 下 .nut 数量为 0。
> 实际分布（实测 1742 个）：`sqr/character/` 1498、`sqr/ui/` 52、`sqr/appendage/` 22、`sqr/equipment/` 16。
> 深入开发看 `nut-skill.md`（技能脚本）与 `nut-ui.md`（UI/按钮）。

## 回调命名规则

`*` 替换为实际技能名/职业名。带 `on*` / `proc*` 前缀的是客户端回调：

| 前缀 | 时机 |
| --- | --- |
| `onSetState_*` / `onAfterSetState_*` / `onEndState_*` | 状态设置前/后/结束 |
| `onEndCurrentAni_*` | 当前动画播完 |
| `onProc_*` / `onProcCon_*` | 状态持续中（前者组队双方跑，后者仅自己） |
| `onBeforeAttack_*` / `onAttack_*` / `onAfterAttack_*` | 攻击前/时/后 |
| `checkExecutableSkill_*` | 技能是否可执行 |
| `checkCommandEnable_*` | 技能指令是否可用（图标亮不亮） |
| `useSkill_before_*` / `useSkill_after_*` | 用技能前/后（改 MP 消耗率等） |
| `onChangeSkillEffect_*` | 接收技能效果包 |
| `flushCommandEnable_*` | 刷新按键状态 |
| `drawCustomUI_<职业>` / `drawMainCustomUI_<职业>` / `drawAppend_<职业>` | 绘制 UI，详见 `nut-ui.md` |
| `onStartMap_<职业>` / `onStartDungeon_<职业>` / `procAppend_<职业>` | 房间开始 / 进副本 / 被动循环 |

## 数据读写

```squirrel
local skill      = sq_GetSkill(obj, SKILL_ID);          // 技能对象
local lv         = obj.sq_GetSkillLevel(SKILL_ID);      // 等级
local dyn        = obj.sq_GetLevelData(SKILL_ID, idx, lv);   // 动态参数第 idx 列
local stc        = obj.sq_GetIntData(SKILL_ID, idx);         // 静态参数第 idx 列
local state      = obj.sq_GetState();                   // 当前状态
local sub        = obj.getSkillSubState();
```

动态参数对应 PVF 里 `[level info]动态参数`，静态参数对应 `[static data]静态参数`；技能描述文本中 `动态『n』` / `静态『n』` 即引用第 n 列。

## 坐标 / 方向 / 动画

```squirrel
obj.getXPos(); obj.getYPos(); obj.getZPos();
obj.setCurrentPos(x, y, z);                     // 人物直接用会卡墙
obj.sq_SetfindNearLinearMovablePos(x, y, z);    // 不卡墙的写法（人物用这个）
obj.setCurrentDirection(dir);                   // dir: ENUM_DIRECTION_LEFT / RIGHT
sq_GetDirection(obj);
obj.sq_GetCurrentAni(); obj.sq_GetCurrentFrameIndex(); sq_GetCurrentTime(obj);
obj.sq_StopMove();
```

## 场景与角色

```squirrel
local stage   = sq_GetGlobaludpModuleStage();
local dungeon = sq_GetDungeonByStage(stage);
sq_GetDuegonIndex(dungeon);    // 副本 ID（原文档拼写如此）
sq_GetMapIndex(stage);         // 房间 ID
obj.sq_GetTeam(); sq_getJob(obj); sq_getGrowType(obj); obj.getWeaponSubType();
```

## 函数冲突（必看）

同名函数后者覆盖前者 → 功能莫名消失。**新增回调前必须先搜目标职业的 common nut 是否已有同名函数**（如鬼剑士 `character/swordman/swordman_common.nut`）。有则合并：

```squirrel
function aaa_Swordman(obj){ 111(obj); 222(obj); }   // 把两个同名函数体合并，删掉原两个
```

合并要求：参数完全一致、保留全部原有逻辑、确定返回值与执行顺序。

## 加载顺序（`sqr/loadstate.nut`）

所有 `sq_RunScript(...)` 都在 `sqr/loadstate.nut` 里按行顺序执行。**被别人的脚本依赖的文件，必须排在前面**：

- 2026-11-21 新增 `sqr/character/damage_rate_table.nut`（全职业平衡倍率表），
  `state_damagerate.nut` 会读它 → 加载入口必须**插在 `state_damagerate.nut` 那一行之前**：

  ```squirrel
  sq_RunScript("character/damage_rate_table.nut");
  sq_RunScript("character/state_damagerate.nut");
  ```

  顺序反了不报错，伤害入口跑的时候表还不存在 → 倍率静默失效（「改了但没生效」）。
- 删文件时要把 `loadstate.nut` 里对应的 `sq_RunScript` 一起删，否则启动报「未定义/找不到脚本」。

## 新建 `.nut` 文件的编码

新建文件写入中文注释时，编码不对会变成 `??`（编辑器里显示成一串问号，用户会直接说「翻译不正确」）。
2026-11-21 新建 `damage_rate_table.nut` 就踩了：一整段中文注释全是 `??`。

- 写入时显式指定 **UTF-8**，不要依赖默认编码；
- 写完**读回扫一遍** `??` 与 `\uFFFD`（替换字符），有就重写；
- 只改注释也要读回 —— 注释乱码不影响运行，但会让用户以为整个文件是坏的。

## 调试

- 运行时热加载：`dofile("以客户端为根目录的路径")`，不用退游戏即可改脚本。
- 动态调试 UI 与打印：见 `13-调试系统.md`。

## 完整文档索引

`知识库/nut脚本/` 下：`00-基础入门`、`01-角色事件函数`、`02-技能系统`、`03-状态系统`、`04-动画系统`、`05-UI绘制`、`06-附加对象(Appendage)`、`07-属性状态`、`08-对象管理`、`09-数据传输`、`10-攻击系统`、`11-常用函数`、`12-常量定义`、`13-调试系统`、`14-ACT脚本说明`、`15-高级技巧`、`16-API函数参考`。
逐函数声明在 `知识库/nut脚本/资源nut函数声明/`（66 个 `.nut`，`language.dof.*` 为 DNF 对象 API，`fe.*` 为前端框架）。
