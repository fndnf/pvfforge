---
kb_id: "doc_2_0133"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "ani 动画系统"
author: ""
pub_time: ""
views: 0
replies: 0
---

# ani 动画系统

`.ani` 是 PVF 里**数量最多**的文件类型：`character/` 41996、`passiveobject/` 59728、
`monster/` 49054、`equipment/` 509030、`common/` 8552。改技能特效、UI、装备外观
最终都要落到 ani 上。

本文结构部分来自真实采样，nut 操作部分来自 `知识库/nut脚本/04-动画系统.md`。

---

## 1. 文件在哪

```
character/<职业>/animation/*.ani          角色动作
character/<职业>/effect/animation/*.ani   角色特效
character/<职业>/atanimation/*.ani        另一套动作（AT 系列）
passiveobject/**/animation/*.ani          特效对象动画
monster/**/animation/*.ani                怪物动画
equipment/**/*.ani                        装备外观
ui/**/*.ani                               界面动画
```

配套：`.als`（ani 的辅助/链接文件，character 5154、equipment 19397、passiveobject 3918）、
`.ptl`（粒子）、`.act`（行为脚本，见 `obj-act.md`）。

---

## 2. 真实结构

### 最小形态（`passiveobject/actionobject/spc/laowu/animation/empty.ani`）

```
#PVF_File

[LOOP]
	1
[SHADOW]
	0
[FRAME MAX]
	2

[FRAME000]
	[IMAGE]
		``
		0
	[IMAGE POS]
		-42	-22
	[GRAPHIC EFFECT]
		`LINEARDODGE`
	[DELAY]
		300000

[FRAME001]
	...（同上）
```

### 完整形态（`character/swordman/atanimation/jump_fire.ani`，16 帧）

```
#PVF_File

[FRAME MAX]
	16

[FRAME000]
	[IMAGE]
		`Character/swordman/ATEquipment/Avatar/skin/sg_body%04d.img`
		36
	[IMAGE POS]
		-247	-380
	[DELAY]
		100
	[PLAY SOUND]
		`SW_JUMP_01`
	[DAMAGE BOX]
	-27	-5	12	40	10	40
	[DAMAGE BOX]
	-27	-5	52	58	10	20
	[DAMAGE BOX]
	-27	-5	-4	20	10	16
	[DAMAGE BOX]
	13	-5	-4	18	10	36
	[DAMAGE BOX]
	-7	-5	72	20	10	20

[FRAME001]
	...
```

---

## 3. 字段表

### 头部段（在 `[FRAME MAX]` 之前）

| 字段 | 含义 |
| --- | --- |
| `[FRAME MAX]` | **总帧数**。必须与实际 `[FRAMExxx]` 数量一致 |
| `[LOOP]` | 1 = 循环播放，0 = 播完停止 |
| `[SHADOW]` | 是否绘制阴影（0/1） |

### 帧段（`[FRAME000]` ~ `[FRAME015]`，编号补零到 3 位）

| 字段 | 格式 | 含义 |
| --- | --- | --- |
| `[IMAGE]` | 2 行：路径 + 帧号 | 贴图来源。路径可含 `%04d` 占位符（多部件皮肤） |
| `[IMAGE POS]` | `x	y` | 贴图相对锚点的偏移，**负值居多**（锚点在角色中心） |
| `[DELAY]` | 单个数字 | 本帧停留时长。实测：常规帧 `100`，用于"停顿"的帧 `10000` / `300000`。**单位未完全确认，改之前先对比同类 ani** |
| `[GRAPHIC EFFECT]` | 字符串 | 渲染混合模式，实测 `LINEARDODGE` |
| `[PLAY SOUND]` | 字符串 | 本帧播放的音效名 |
| `[DAMAGE BOX]` | 6 个数字，**可重复多个** | 本帧的伤害/受击判定盒 |
| `SET FLAG` | — | **关键帧标记**，nut 侧 `onKeyFrameFlag_*` 响应（见第 5 节） |

> `[DAMAGE BOX]` 的 6 个数字与 `[DELAY]` 的单位**未在本轮采样中确认**，
> 改动前请在目标 PVF 里找同类 ani 对照，别照抄本文推测。

### 图形效果类型（nut 常量，与 ani 的 `[GRAPHIC EFFECT]` 对应）

```
GRAPHICEFFECT_NONE          = 0   无
GRAPHICEFFECT_DODGE         = 1   减淡
GRAPHICEFFECT_LINEARDODGE   = 2   线性减淡
GRAPHICEFFECT_DARK          = 3   变暗
GRAPHICEFFECT_XOR           = 4   XOR
GRAPHICEFFECT_MONOCHROME    = 5   单色
GRAPHICEFFECT_SPACE_DISTORT = 6   空间扭曲
```

---

## 4. nut 里操作 ani

### 获取与切换

```squirrel
local ani = obj.getCurrentAnimation();          // 当前动画
local ani = sq_GetCurrentAnimation(obj);        // 同上（全局函数写法）
obj.sq_SetCurrentAnimation(128);                // 按动画号切换（技能里最常用）
obj.sq_GetCurrentFrameIndex();                  // 当前帧号
sq_GetCurrentTime(obj);                         // 当前帧已播时间
sq_GetAniFrameNumber(ani, 0);                   // 动画总帧数
ani.getDelaySum(0, 1);                          // 帧延迟累加（做位移插值时用）
```

### 帧控制

```squirrel
sq_SetAnimationFrameIndex(ani, 帧号);   // 跳到指定帧
ani.SetPause(true);                     // true 暂停 / false 继续
```

### 图层与状态层

```squirrel
// 状态层动画（1=身前，2=身后）
obj.sq_AddStateLayerAnimation(1, obj.sq_CreateCNRDAnimation("路径/ani.ani"), x偏移, y偏移);

// 层动画
currentAni.addLayerAnimation(layerIndex, sq_CreateAnimation("", "路径/ani.ani"), true);
pAni.removeLayerAnimation(layerName);
local size = sq_AniLayerListSize(pAni);
local layer = sq_getAniLayerListObject(pAni, index);
```

### 特效层（染色）

```squirrel
local rgb = sq_RGB(255, 0, 0);
local alpha = sq_ALPHA(255);
animation.setEffectLayer(true, GRAPHICEFFECT_LINEARDODGE, true, rgb, alpha, true, false);

local frame = ani.GetCurrentFrame();
local effect = frame.GetGraphicEffect();
```

### UI 用 ani（见 `nut-ui.md`）

```squirrel
local ani = obj.getVar().GetAnimationMap("名字", "路径/ani.ani");  // 带缓存
sq_AnimationProc(ani);                    // 推进帧
sq_drawCurrentFrame(ani, x, y, false);    // 绘制
ani.setImageRate(0.5, 1.0);               // 按比例裁剪（进度条）
```

---

## 5. Key Frame Flag（ani ↔ nut 的关键通道）

ani 的某一帧上打 `SET FLAG` 标记 → 播放到该帧时触发 nut 的
`onKeyFrameFlag_<技能名>(obj, flagIndex)`。

```squirrel
function onKeyFrameFlag_XXX(obj, flagIndex)
{
	if(!obj) return false;
	switch(flagIndex)
	{
	case 1: /* ... */ break;
	case 2: /* ... */ break;
	}
	return true;
}
```

主动查询与清除：

```squirrel
obj.sq_IsKeyFrameFlag(ani, flagIndex);   // 判断某 flag 是否命中
obj.sq_ClearKeyFrameFlag(ani);           // 清除
```

**做"后摇可取消（柔化）"** 就是这个机制：在 ani 后摇段插入一个全局 `SET FLAG`
（ID 要选不冲突的，社区建议用 114514 这类怪号），nut 的 `onProc` 检测到就允许切技能。
老技能的 ani 只要在就能插。

> ⚠️ PVF 文本里 `SET FLAG` 段落的**确切写法本轮未采样到**（教程只说"在 ani 里插入 set flag"）。
> 要改就先 `get_file_content` 读一个**已知带 flag 的同类 ani**，照它的写法加，不要臆造段名。

---

## 6. 常见改法对照

| 想要的效果 | 改哪里 |
| --- | --- |
| 动作变快/变慢 | 各帧 `[DELAY]`（配合同类 ani 确定单位） |
| 动作循环/只播一次 | `[LOOP]` |
| 换贴图 | `[IMAGE]` 的路径与帧号 |
| 调整贴图位置 | `[IMAGE POS]` |
| 换渲染效果（发光等） | `[GRAPHIC EFFECT]` |
| 改受击范围 | `[DAMAGE BOX]`（可增删多个） |
| 加音效 | 帧内加 `[PLAY SOUND]` |
| 在动作中途触发效果 | 该帧加 `SET FLAG` + nut 的 `onKeyFrameFlag` case |
| 加/删帧 | 改 `[FRAME MAX]` 并同步增减 `[FRAMExxx]`（**两者必须一致**） |
| 改特效颜色 | 一般不改 ani，nut 里 `setEffectLayer` / `sq_drawCurrentFrameEffect_SIMPLE` |
| 换 UI 图 | 换 `GetAnimationMap` 的 ani 路径 |
| 进度条 | 不改 ani，nut 里 `setImageRate` |

---

### 6.1 给宠物 / 佣人 / 坐骑改站位：只动 `[IMAGE POS]`，全帧同改

用户说「这个宠物/佣人站的位置不对」「和角色重叠了」「要站到角色身后」时，改的是 ani 每个帧段里的
`[IMAGE POS]` 两个数，**不是** `[IMAGE RATE]`、不是 `[DAMAGE BOX]`、更不是 `.cre` / `.obj` 的坐标。

| 想要的效果 | 怎么改 |
| --- | --- |
| 整体往上挪（图偏高、站到人物身后） | y **变得更负**（`-580` → `-630`） |
| 整体往下挪（脚悬空 / 人像被抬起来） | y **绝对值变小**（`-580` → `-480`） |
| 水平方向左右挪 | 只改 x；**「只调了 Y 没调 X」是最常见的返工原因** |
| 整体缩小 / 放大 | `[IMAGE RATE]` 两个数（实测 `0.5 0.5`），与定位无关 |

硬约束：

1. **一个 ani 有几帧就改几帧。** 只改 `[FRAME000]` 会出现"站着对、一走就飘"，因为行走/攻击是另一个 ani
   （同族通常四个：站立 `*_stand.ani`、行走 `*_walk.ani` / `move.ani`、攻击、待机），必须一起改。
2. **1 个单位 = 1 像素。** 2026-12-02 实测：用户量出「宠物脚到人物脚 Y 差 83」，把 y 减 83 后正好对齐。
   照用户给的像素差直接加减，不要自己换算比例。
3. **用截图比脚底，不要用锚点推算。** 判断"偏高/偏低"的唯一依据是游戏里两只脚的位置差；
   文字描述（"有点偏高""在身后"）不等于坐标方向，改完一轮必须再看图确认。
4. **改完读回逐帧比对。** 帧数多，用原文替换法整段替换（一次覆盖整个 `[FRAME000]`~`[FRAMExxx]` 区间），
   比逐帧 replace 稳；替换后 `[FRAME MAX]` 与帧数必须仍一致。

返工记录（2026-12-02，同一次定位改了 6 轮、559 条）：先是只调 Y 被用户指出「你目前所有的都是调整的 Y 轴，没动 X 轴」，
接着出现"站立对、行走错"（漏改 `move.ani` / `boss_walk.ani`），再出现"位置对但方向/大小不对"（该动 `[IMAGE RATE]`）。
**开工顺序应该是：先确认要动哪几个 ani（同族全列）→ 再确认 x/y 各自的目标值 → 一次性全帧全文件改完 → 再让用户看图。**

---

## 7. 排错

| 现象 | 原因 |
| --- | --- |
| 动画播不出来 | `[FRAME MAX]` 与实际帧数不符；或 ani 路径在 act/obj/nut 里写错 |
| 动画不动 | UI 里漏了 `sq_AnimationProc`；或 `SetPause(true)` 没恢复 |
| 贴图位置偏 | `[IMAGE POS]` 是相对锚点的偏移，负值为主，别当绝对坐标 |
| 加了帧没生效 | `[FRAME MAX]` 没同步加 |
| 特效不触发 | `SET FLAG` 没打上，或 nut 的 `onKeyFrameFlag` 里没有对应 `case` |
| flag 串味 | flag ID 与别的技能冲突，换一个不常用的号 |
| 只在本机看到 | 纯 ani 改动是客户端的，需要同步给服务端的（伤害、判定）才走别的路 |

**写入注意**：ani 帧数多、结构规整但量大，**一律用原文替换法**。
改 `[FRAME MAX]` 时务必同步增删帧段，否则解析异常。
