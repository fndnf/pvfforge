# 装备数值与词条修改（.equ）

## 1. 工作方式与引用链
- 装备属性分三层：**本体 `.equ`**（基础攻防/四维/等级/说明）→ **`[appendage]`（`.apd`）** → **`[passive object]`（`.obj` → `.act/.atk/.ani`）**。
- 很多触发效果、技能加成并不在 `.equ` 本体里，而是挂在下游 `.apd`/`.obj`。

## 2. 修改顺序
1. `pvf_trace(item)`：先看清下游 `.apd`/`.obj`、同目录/跨目录同基名副本（升级版）、以及是否含男女双份标签。
2. `pvf_read_file(path)`：核对真实原文与 `signals`（重点看 `duplicate_sections` 和 `sibling_variants`）。
3. 优先用 `pvf_stage_patch_fields` 精确改段；需要查某字段含义用 `pvf_tag_info(tag, ext=".equ")`。

## 3. 红线
- **本体找不到词条时，禁止在本体硬塞等价词条**：先读下游 `.apd`/`.obj`，否则会和原效果叠成双倍。
- **数据改了，文案必须同批改**：同步 `[basic explain]` / `[detail explain]`，说明里的百分号写 `%%`（单 `%` 会被吞）。
- **男女双份与升级版**：同时存在 `[gunner]`/`[at gunner]`、`[fighter]`/`[at fighter]`、`[mage]`/`[at mage]` 时两边一起改；存在同基名升级版时主动向用户确认是否同步。
- **隐藏产出不删文件**：下架深渊改 `[creation rate] 0`，暂时不可获取改 `[grade] 0`（并核对掉落/罐子/兑换）。
- **台服 Big5 编码**：仅使用繁体可编码字符，禁止写入简体字。

## 4. 验收
- `pvf_diff` 确认仅改动预期段；`pvf_validate` 0 error；确认文案与数值一致。
