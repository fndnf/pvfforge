# 礼盒与随机池修改（.stk）

## 1. 工作方式
- 礼盒结构用 `pvf_read_file(path, view="structured", kind="gift_box")` 一眼看清。
- **“给几个 / 给哪些”写在父礼盒里**（如父礼盒的 `[package data]` / `[etc]` / `[random list]`），而子道具自己的 `[stack limit]` 只决定背包堆叠上限，不决定开礼盒给几个。

## 2. 修改顺序
1. `pvf_trace(道具或礼盒)`：确认道具是由哪个父礼盒发放的（`incoming.by_kind.giftbox`）。
2. `pvf_read_file(礼盒路径, view="structured")` 查看随机池权重、自选配置与保底结构。
3. 克隆新礼盒时，先找当前 PVF 里**行为完全一致**的礼盒作为模板，审计继承来的 `[usable job]`、`[attach type]`、冷却、过期与活动限制。

## 3. 红线
- **`[booster selection num]` 是可选数量，不是布尔开关**：
  - `0` = 开盒**全部获得**
  - `1` = **自选 1 件**
  把自选礼盒写成 `0` 会变成一次全领！
- **往已有礼盒加道具**：直接追加进原礼盒的随机池并沿用原池权重，不要擅自新建嵌套子礼盒（除非用户明确要求）。
- **改数量别改错层**：用户说「XX 礼包里的门票改为 100 张」，改的是父礼盒里的发放数量，不是门票本体的 `[stack limit]` 或 `[booster info]`。

## 4. 验收
- `pvf_read_file(..., view="structured")` 复核礼盒条目、权重与 `[booster selection num]`；`pvf_validate` 0 error。
