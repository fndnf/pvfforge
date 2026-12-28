# 商店与兑换条件修改（.shp / [price] / [need material]）

## 1. 工作方式
- 商店 `.shp` 决定「卖什么物品/物品组」；**购买价格与兑换材料写在道具本体（`.equ` / `.stk`）** 的 `[price]` 与 `[need material]` 段里。
- 很多商店存在 `xxx.shp` 和 `(r)xxx.shp` 两份独立文件，务必确认哪份在游戏里生效。

## 2. 修改顺序
1. `pvf_trace(目标商店或道具)`：检查是否存在 `(r)` 同名变体，以及道具被哪些商店引用。
2. `pvf_read_file(path, view="structured")` 查看商店上架列表；读道具本体时重点看 `signals.duplicate_sections`。
3. 修改 `[need material]` / `[price]` 时，若文件里该段重复出现（`count > 1`），**必须传 `duplicates: "collapse"`** 给 `pvf_stage_patch_fields`（将多段合并为唯一生效段）。

## 3. 红线
- **同名段“后者覆盖前者”**：DNF 客户端只认最后一段 `[need material]` / `[price]`，只改第一段在游戏中毫无变化；护栏会拒绝未指定 `duplicates`/`occurrence` 的重复段 patch。
- **区分 `(r)` 商店**：上架/下架前先确认目标是 `equipmentshop7.shp` 还是 `(r)equipmentshop7.shp`。
- **双端同步**：涉及商店购买与价格校验的改动，客户端与服务端（未加密）PVF 需同步更新。

## 4. 验收
- 读回目标道具确认 `[need material]` / `[price]` 只剩 1 段且数值准确；`pvf_validate` 0 error。
