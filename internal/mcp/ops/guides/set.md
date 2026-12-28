# 装备套装与 partset 修改（partset / equipmentpartset.etc）

## 1. 工作方式
- 套装由三部分组成：成员 `.equ`（含 `[part set index]`）+ 套装属性文件 `partset/*.equ` + 注册表 `etc/equipmentpartset.etc`（高危、中文密集）。
- 许多版本存在**原版套装 + 升级版套装**（不同目录下同基名文件），各自独立生效。

## 2. 修改顺序
1. `pvf_trace(套装文件或成员)`：检查 `siblings`（是否还有同基名升级版）与套装成员列表。
2. 改套装属性优先用 `pvf_stage_patch_fields` 改 `partset/*.equ`，并同步修改 `[parameter basic explain]` / `[basic explain]`。
3. 涉及新增套装或改 `etc/equipmentpartset.etc`：先用 `pvf_read_file` 读出相邻完整 `[equipment part set] ... [/equipment part set]` 样本，确认新套装 ID 未被占用，只做最小完整块增改。

## 3. 红线
- **升级版同步**：若存在同基名升级版套装，明确列出并确认是否一并修改。
- **文案与数据一致**：改完套装属性必须同批更新说明文字，百分号写 `%%`；如果原说明本身写错，以实际数据为准修正文案，不要反过来硬加数据。
- **高危注册表**：修改 `etc/equipmentpartset.etc` 后必须 `pvf_diff` 逐行核对完整块闭合与路径拼写。

## 4. 验收
- 核对所有成员 `.equ` 的 `[part set index]`、套装 `.equ`、以及 `etc/equipmentpartset.etc` 三处一致；`pvf_validate` 0 error。
