# 技能与特性强化修改（.skl / *ex.skl）

## 1. 工作方式
- 主技能 `xxx.skl` 与特性强化（TP）`xxxex.skl` 是两张独立表，各自维护 `[level info]` / `[static data]`。
- `atgunner` / `atfighter` / `atmage` 是**独立职业分支（女/男对应职业）**，绝不是觉醒、TP 或 EX 阶段。

## 2. 修改顺序
1. `pvf_trace(技能)`：自动检查对应的 `*ex.skl`（`siblings`）及关联 `.obj`/`.atk`/`.nut`。
2. `pvf_read_file(path, view="structured")` 或 `view="outline"` 先看结构，再读取需要修改的段落；查参数列含义可用 `kb_search("技能名 静态数据")` 或 `pvf_tag_info`。
3. 修改全部等级数值时，**整段替换 `[level info]`**（保留段头段尾，不重复写外层 `[dungeon]`），绝不拆成几十条逐行替换。

## 3. 红线
- **同步 `*ex.skl`**：改主技能数值时，检查并同步同名 `*ex.skl`（若列数不同按列号对齐，对不上先问用户）。
- **固伤改百分比禁区**：仅改 `.skl` 数值 + `.atk` `[weapon damage apply]` 在实测中通常不生效，还可能导致技能形态错乱；遇到此类需求先如实告知风险，不要当成稳定方案直接交付。
- **`[level property]` 显示百分号**：模板中写 `%%` 才会显示 `%`，但那只管显示，不改变结算公式。
- **不要重复写外层段头**：替换 `[dungeon]` 内子段时不要多套一层 `[dungeon]`。

## 4. 验收
- 确认主技能与 `*ex.skl` 一致、无重复外层段头、`pvf_validate` 0 error。
