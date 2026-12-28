# 新增 / 克隆物品与编号查重

## 1. 工作方式
- **永远优先 `pvf_clone_item` 克隆同槽位/同族可用样本**，不要从零手写 `.equ`/`.stk`。
- **`equipment` 与 `stackable` 共用物品编号空间**（掉落/商店/礼盒/背包只认裸编号），新增号绝不能在两张表里冲突；其他注册表（如 `quest`/`monster`）有各自编号空间。

## 2. 操作顺序
1. `pvf_search` 找到同职业、同部位、同类型的现成样本，读一次原文核对结构。
2. 如需指定新号或号段，先调 `pvf_lookup_codes(registry="equipment"|"stackable", find_free=N, start_code=...)` 或 `from/to` 查重（自动同时检查 `equipment` 与 `stackable`）。
3. 调用 `pvf_clone_item`（或 `pvf_create_item`）一次原子完成「创建脚本 + 注册 `.lst`」，优先先跑 `dry_run: true`。

## 3. 红线
- **必须改全名与文案**：新建装备/卡片/宝珠/消耗品必须把 `[name]`、`[basic explain]`、`[flavor text]` 改成新内容，绝不残留模板原名。
- **绝不改旧物品的编号**：发现号段冲突时，只平移新物品编号，不动原物品。
- **避免擅自加 `[random option] 1`**：除非用户要求且当前 PVF 同类样本有依据；`[attach type]` 默认 `[free]`。
- **台服编码**：Big5/TW 包中名称与说明必须用繁体中文（否则会被编码校验拒绝）。

## 4. 验收
- `pvf_lookup_codes` 确认新号无跨表冲突；`pvf_validate` 0 error；如涉及图标可用 `pvf_read_icon` 复核。
