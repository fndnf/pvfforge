# 掉落表修改（worlddrop / independent_drop / 怪物掉落）

## 1. 工作方式
- `etc/worlddrop.etc`：**按等级分段**，同一个物品代码可能散布在十几个等级段里。
- `etc/independent_drop.etc`：**每条规则固定 17 列**（第 4~8 列对应 普通/冒险/勇士/王者/英雄 5 个难度的百万制掉率，`1000000` = 100%；第 9~12 列是组队人数维度，不是等级）。
- 掉落属于服务端结算逻辑，客户端与服务端（未加密 PVF）均需同步。

## 2. 修改顺序
1. 先用 `pvf_read_file(path, view="structured")` 解析掉落表（避免手数裸数字出错）。
2. 修改 `worlddrop.etc` 前，先查清目标物品代码在**全部等级段**共出现几次，不要只改搜索命中的第一段。
3. 修改 `independent_drop.etc` 时，对照当前文件里已有生效行核实列义，保持 17 列对齐。

## 3. 红线
- **改数值前先说后果**：大幅调整掉率/概率/保底时，说明对游戏体验的影响范围，批量改先跑 `dry_run: true`。
- **绝不靠教程猜测列义**：以目标 PVF 现存生效行 + `structured` 视图为准。
- **隐藏某装备全部产出时**：除装备 `[creation rate]`/`[grade]` 外，用 `pvf_trace(装备)` 一并核对是否还挂在罐子、独立掉落或商店兑换里。

## 4. 验收
- 用 `pvf_read_file(..., view="structured")` 读回核对修改结果，确认 `worlddrop` 无残留旧段；`pvf_validate` 0 error。
