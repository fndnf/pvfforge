---
kb_id: "doc_2_0150"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "nut UI：窗口、按钮、鼠标交互"
author: ""
pub_time: ""
views: 0
replies: 0
---

# nut UI：窗口、按钮、鼠标交互

自定义 UI 全部靠 nut 手绘——PVF 里没有"窗口控件"这种声明式文件，所谓窗口/按钮就是
**在每帧的绘制回调里画 ani 图 + 自己判断鼠标是否落在矩形内**。

本文基于真实 PVF 采样：`sqr/ui/drawcustomui_allgrowjob.nut`、`sqr/ui/onmousebutton_allgrowjob.nut`、
`sqr/ui/dieu_btn.nut`（85KB，画的是技能快捷键栏的图标/冷却/等级数字）。

---

## 1. UI 脚本在哪

| 文件 | 作用 |
| --- | --- |
| `sqr/ui/drawcustomui_allgrowjob.nut` | 副本内 UI，全职业入口 |
| `sqr/ui/drawmaincustomui_allgrowjob.nut` | 城镇 + 副本都画 |
| `sqr/ui/onmousebutton_allgrowjob.nut` | 鼠标按键分发 |
| `sqr/ui/ui.nut` / `ui_function.nut` | UI 公共函数 |
| `sqr/ui/dieu_btn.nut` | 技能按钮（图标 + 冷却 + 等级数字） |
| `sqr/ui/monsterui/` | 怪物血条/名字条 |
| `sqr/ui/damagefont/` | 伤害字体 |
| `sqr/ui/bufficon/` | buff 图标 |
| `sqr/ui/cooltime/skillcooltime.nut` | 冷却显示 |
| `sqr/ui/cutscene/` | 觉醒/三觉 cut-in |
| `sqr/ui/skinstorage/` | 皮肤/伤害字体仓库 |

---

## 2. 四类绘制回调

| 回调 | 生效场景 | 图层 |
| --- | --- | --- |
| `drawMainCustomUI_<职业>(obj)` | 城镇 + 副本 | 低图层（UI 底层） |
| `drawCustomUI_<职业>(obj)` | **仅副本** | 常规 UI 层 |
| `drawAppend_<职业>(obj, isOver)` | 角色所在图层 | `isOver=true` 画在身前，false 身后 |
| `prepareDraw_<职业>(obj)` | 绘制前准备 | 用于提前算好数据 |

`<职业>` 也写 `AllGrowJob` 表示全职业通用。

### 实测：标准分发写法

`sqr/ui/drawcustomui_allgrowjob.nut` 的真实结构——**每个职业各自实现一个函数，内部都先调全职业版**：

```squirrel
function drawCustomUI_AllGrowJob(obj)
{
	nenGuardFollow_Nencharge(obj);
	BuffEquipmentIcon(obj);
	setTimerUIAlljs506807329(obj);
	drawTrainingroomMainUi(obj);
	if(!sq_isPVPMode())
		NewRankSystem(obj);
}

function drawCustomUI_Swordman(obj)
{
	if(!obj) return;
	drawDevilStrikeGauge_Sword2(obj);      // 职业专属
	drawCustomUI_AllGrowJob(obj);          // 通用部分
	if(!sq_isPVPMode())
	{
		if(DRAW_MONSTER_PID != -1)  drawMonsterUI(obj);
		if(ULTIMATE_DRAW_FLAG != -1) drawUltimateCutinUI(obj);
		if(AWAKE_DRAW_FLAG != -1)    drawAwakeCutinUI(obj);
	}
}
// ATFighter / Gunner / Mage / Priest / Thief / DemonicSwordman ... 同样结构
```

**要加自己的 UI**：在 `drawCustomUI_<职业>` 里加一行调用，或者在 `drawCustomUI_AllGrowJob` 里加（全职业生效）。
**不要新建同名函数**——会覆盖掉原来的。

---

## 3. 画一张图的标准流程

```squirrel
local ani = obj.getVar().GetAnimationMap("自定义名", "character/xxx/animation/yyy.ani");
sq_AnimationProc(ani);                       // 推进动画帧（必须，否则不动）
sq_drawCurrentFrame(ani, x, y, isFlip);      // 画当前帧
```

`GetAnimationMap("名字", "路径")` 会把 ani **缓存进 obj 的 Var**，同名复用，不要每帧新建。

### 绘制函数

```squirrel
sq_drawCurrentFrame(ani, x, y, isFlip);                          // 当前帧
sq_DrawSpecificFrame(ani, x, y, isFlip, frameIndex, false, scale);// 指定帧，可缩放
sq_DrawSpecificFrameEffect_SIMPLE(ani, x, y, frameIndex, rgb, alpha);  // 带染色/透明度
sq_drawCurrentFrameEffect_SIMPLE(ani, x, y, rgb, alpha);          // 当前帧带染色
sq_DrawSkillIcon(skill, x, y, alpha);                             // 技能图标（按钮用）
```

### 颜色

```squirrel
local rgb   = sq_RGB(255, 255, 255);
local alpha = sq_ALPHA(128);        // 0 全透 ~ 255 不透
local rgba  = sq_RGBA(r, g, b, a);
```

---

## 4. 实测：完整 UI 组件（能量条 + 数字 + 进度条 + 满值特效）

`drawcustomui_allgrowjob.nut` 里的 `fenglei_ATFighter`，一个函数包含了 UI 所有典型手法：

```squirrel
function fenglei_ATFighter(obj)
{
	if(!obj) return;
	local skillLevel = obj.sq_GetSkillLevel(SKILL_SPIRAL_INHALE);
	if(skillLevel > 0)
	{
		local x = 160, y = 500;
		local maxV  = sq_GetLevelData(obj, SKILL_SPIRAL_INHALE, 0, skillLevel);
		local pV    = getCurrentPower(obj);
		local time  = sq_GetObjectTime(obj);

		// 呼吸闪烁：透明度随时间在 255↔0 之间往返
		local whitetrans = sq_GetShuttleValue(255, 0, time, 1000);
		local rgb   = sq_RGB(whitetrans, 255, 255);
		local alpha = sq_ALPHA(whitetrans);

		// 底图
		local shadow = obj.getVar().GetAnimationMap("spiralinhale_bodyshadow",
			"character/fighter/effect/animation/atspiralinhale/spiralinhale_bodyshadow.ani");
		sq_AnimationProc(shadow);
		sq_drawCurrentFrame(shadow, x, y, false);

		// 按状态换图（未满 / 已满 用不同颜色）
		if(pV >= 0 && pV < maxV)
		{
			local glow = obj.getVar().GetAnimationMap("spiralinhale_glowblue",
				"character/fighter/effect/animation/atspiralinhale/spiralinhale_glowblue.ani");
			sq_AnimationProc(glow);
			sq_drawCurrentFrameEffect_SIMPLE(glow, x-8, y, rgb, alpha);
		}
		else if(pV >= maxV)
		{
			local glow = obj.getVar().GetAnimationMap("spiralinhale_glowyellow", ".../spiralinhale_glowyellow.ani");
			sq_AnimationProc(glow);
			sq_drawCurrentFrame(glow, x-8, y, false);
		}

		// 数字（自己封装的函数画）
		if(pV <= 0)          drawNonePower(x-64, y-4);
		else if(pV < maxV)   drawCurrentPowerNum(pV, x-69, y-4);
		else                 drawMaxPower(x-69, y-4);

		// 进度条：setImageRate 横向裁剪 ani
		local rate = pV.tofloat() / maxV.tofloat();
		if(pV > 0 && pV < maxV)
		{
			local bar = obj.getVar().GetAnimationMap("spiralinhale_gaugebarwhite", ".../spiralinhale_gaugebarwhite.ani");
			bar.setImageRate(rate, 1.0);                     // X 方向按百分比显示
			sq_AnimationProc(bar);
			sq_drawCurrentFrameEffect_SIMPLE(bar, x+31-(82-82*rate).tointeger(), y+21, rgb, alpha);
		}

		// 满值特效
		if(pV >= maxV)
		{
			local eff = obj.getVar().GetAnimationMap("fullgaugeeffect", ".../fullgaugeeffect.ani");
			sq_AnimationProc(eff);
			sq_drawCurrentFrame(eff, x, y, false);
		}
	}
}
```

**进度条的关键**：`ani.setImageRate(rateX, rateY)` —— 传 0.0~1.0 的比例，ani 只画对应部分。
裁掉左半边时要同时把 x 往右推（见上面的 `x+31-(82-82*rate)`）。

**呼吸闪烁**：`sq_GetShuttleValue(最大值, 最小值, 当前时间, 周期ms)`。

---

## 5. 鼠标 / 键盘输入

### 按键回调（实测 `onmousebutton_allgrowjob.nut`）

```squirrel
function onMouseLeftButtonDown_Swordman(obj)
{
	if(!obj) return;
	onMouseLeftButtonDown_AllGrowJob(obj);     // 同样按职业分发
}
// 还有：onMouseLeftButtonUp_<职业>、onMouseRightButtonDown/Up_<职业> ...
```

### 鼠标状态查询

```squirrel
IMouse.GetXPos();                       // 光标 X（UI 坐标）
IMouse.GetYPos();                       // 光标 Y
sq_IsClipCursor();                      // 光标是否被裁剪（用于判断是否在窗口内）
sq_SetVisibleCursor(true/false);        // 显示/隐藏光标
stage.getMainControl().IsRBDown();      // 右键是否按下
```

### 自己做一个按钮

PVF 里**没有现成的按钮控件**。做法是"画 + 命中测试"：

```squirrel
// 绘制
function drawMyButton(obj)
{
	local ani = obj.getVar().GetAnimationMap("btn", "……/button.ani");
	local x = 100, y = 200, w = 60, h = 30;
	local hover = IMouse.GetXPos() >= x && IMouse.GetXPos() <= x + w
	           && IMouse.GetYPos() >= y && IMouse.GetYPos() <= y + h;
	sq_AnimationProc(ani);
	// 悬停高亮：切帧或染色
	sq_drawCurrentFrameEffect_SIMPLE(ani, x, y,
		hover ? sq_RGB(255,255,180) : sq_RGB(255,255,255), sq_ALPHA(255));
}

// 点击
function onMouseLeftButtonDown_AllGrowJob(obj)
{
	local x = 100, y = 200, w = 60, h = 30;
	if(IMouse.GetXPos() >= x && IMouse.GetXPos() <= x + w
	&& IMouse.GetYPos() >= y && IMouse.GetYPos() <= y + h)
	{
		// 触发
	}
}
```

需要"点击瞬间"的状态时，用 `obj.getVar().setBool(0, true)` 在 Down 里置位、Up 里清位。

### 实测：技能按钮（`dieu_btn.nut`）

真实项目里技能按钮是这样画的（画的是一个额外加到快捷栏上的技能键）：

```squirrel
function drawSkillButtonIcon(obj)
{
	local x = 484, y = 533;
	local cdx = 14, cdy = 10;

	if (sq_getJob(obj) == ENUM_CHARACTERJOB_SWORDMAN)
	{
		if(sq_getGrowType(obj) == 0)
		{
			local Level_100 = sq_GetSkillLevel(obj, SKILL_SWORD_GHOST_22);
			if(Level_100 > 0)
			{
				sq_DrawSkillIcon(sq_GetSkill(obj, SKILL_SWORD_GHOST_22), x, y, sq_ALPHA(CTRL_ALPHA));
				drawSkillButtonCoolTime(obj, SKILL_SWORD_GHOST_22, x + cdx, y + cdy); // 冷却遮罩
				DrawSkillLevelImg(obj, x + 9, y);                    // 等级底框
				DrawSkillLevelNumbers(obj, x + 23, y, Level_100);    // 等级数字
				CoolTimeImgAlphaCtrl(obj, SKILL_SWORD_GHOST_22, x, y);
			}
		}
	}
}
```

要点：
- `sq_DrawSkillIcon(skill, x, y, alpha)` 直接画技能图标，不用自己找 img
- 冷却是**另画一层遮罩 ani**，用 `sq_ALPHA()` 控制深浅（`dieu_btn.nut` 里 `sq_ALPHA` 出现 90 次）
- 等级数字是自己用数字 ani 拼的（`DrawSkillLevelNumbers`）
- `sq_GetSkillLevel(obj, 技能ID)` 判是否学过

---

## 6. 图层与坐标系

绘制顺序靠图层常量：

```squirrel
ENUM_DRAWLAYER_BOTTOM    // 0 底层（地板特效）
ENUM_DRAWLAYER_NORMAL    // 1 常规层
ENUM_DRAWLAYER_COVER     // 2 覆盖层
```

只有三级，**没有 `ENUM_DRAWLAYER_TOP`**。完整常量见 `constants.md`。

屏幕坐标：**左上角为 (0,0)，x 向右增，y 向下增**。常见 UI 位置参考实测：快捷栏图标 `x=484, y=533`（约 960×600 分辨率下）。

### UI 坐标 ↔ 地图坐标

要"把 UI 画在怪物头上"或"读取鼠标指向的地图位置"时必须转换：

```squirrel
local om = obj.getObjectManager();
local mapX = om.getFieldXPos(IMouse.GetXPos(), ENUM_DRAWLAYER_NORMAL);
local mapY = om.getFieldYPos(IMouse.GetYPos(), 0, ENUM_DRAWLAYER_NORMAL);
local mapZ = om.getFieldZPos(IMouse.GetYPos(), 目标Y, ENUM_DRAWLAYER_NORMAL);

// 反向：地图坐标 → UI 坐标
local uiX = mapX - (om.getFieldXPos(mapX, ENUM_DRAWLAYER_NORMAL) - mapX);
local uiY = mapY - (om.getFieldYPos(mapY, 0, ENUM_DRAWLAYER_NORMAL) - mapY);
```

---

## 7. 常用判断

```squirrel
sq_isPVPMode()                 // 决斗场里通常不画自定义 UI
sq_GetCurrentModuleType()      // 1 = UI 模块（dieu_btn 用它重置 alpha）
sq_getJob(obj)                 // 职业大类，配合 ENUM_CHARACTERJOB_*
sq_getGrowType(obj)            // 转职分支 0/1/2/3/4
obj.sq_IsMyControlObject()     // 是否本机控制的角色
sq_IsTowerDungeon()            // 塔类副本
```

---

## 8. 常见改法对照

| 想要的效果 | 做法 |
| --- | --- |
| 加一个自定义 HUD | 在 `drawCustomUI_<职业>` 里加一行调用，函数体抄 `fenglei_ATFighter` |
| 全职业生效 | 加进 `drawCustomUI_AllGrowJob` |
| 城镇也显示 | 用 `drawMainCustomUI_<职业>` |
| 画在角色身上（光环/护盾） | 用 `drawAppend_<职业>(obj, isOver)` |
| 加一个可点按钮 | 画 ani + `onMouseLeftButtonDown` 里做矩形命中测试 |
| 换 UI 皮肤 | 换 `GetAnimationMap` 的 ani 路径 |
| 隐藏某个 UI | 注释掉 `drawCustomUI_AllGrowJob` 里对应的调用行 |
| 改 UI 位置 | 改函数里的 `x` `y` 常量 |
| 显示实时数值 | `sq_GetSkillLevel` / `sq_GetLevelData` / `obj.getVar().getInt(0)` 取数，再画数字 |

---

## 9. 排错

| 现象 | 原因 |
| --- | --- |
| 画不出来 | 漏了 `sq_AnimationProc(ani)`；或 ani 路径写错；或画在副本外却只注册了 `drawCustomUI` |
| 图不动 | 没调 `sq_AnimationProc` |
| 卡顿 | 每帧 `GetAnimationMap` 新建而不是复用（实际有缓存，但路径写错会反复加载） |
| 点了没反应 | 回调名写错（`onMouseLeftButtonDown_<职业>`），或坐标算错 |
| UI 在决斗场也显示 | 没包在 `if(!sq_isPVPMode())` 里 |
| 队友看不到 | UI 是纯客户端，本来就只本机可见（正常） |
| 位置错位 | 分辨率适配问题，位置写死像素值，要按分辨率缩放需自己算 |

**注意**：UI nut 是纯客户端脚本，改完只需重启客户端；但 pvfUtility 里改完仍要 `save_pvf`。
