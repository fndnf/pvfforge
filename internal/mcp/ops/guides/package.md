# 散装社区资源包（野包）识别、打包与安全导入指南

社区分享的装备、套装、APC 人偶、礼盒/魔盒与 NUT 特效包通常结构杂乱（缺少 `manifest.json`、目录带中文外层、`说明.txt` 写有手动代码或 `loadstate.nut` 挂载说明、编码为 GBK 简体而目标端为 Big5 繁体、脚本含 `//` 注释等）。

## 标准五步工作流（强烈推荐）

1. **第一步：只读扫描散装目录或压缩包**
   调用 `pvf_pkg_from_loose(input_path="...")`（**不传 `out_path`**）：
   - 获取所有候选 PVF 脚本（`.equ`/`.stk`/`.aic`/`.ai`/`.key`/`.apd`/`.obj`/`.ani`/`.nut`）的自动推断路径、编码与问题标记。
   - **重点阅读返回的 `docs[]`**（`说明.txt` / `教程.txt` / `README.md` / `代码.txt`），提取作者写明的：
     - 物品归属目录（修正 `path_confident=false` 的文件）。
     - 物品之间的编号对应关系（例如「礼盒里的 `88888` 对应这把武器」——必须在 `entries` 中给出原始 `code: 88888`，后续导入引擎会自动把礼盒与武器联动重映射！）。
     - 公共脚本挂载点（例如在 `sqr/loadstate.nut` 末尾追加 `sq_RunScript("...")`——转化为 `text_patches` 而不是整文件覆盖！）。
   - 查看 `client_assets[]` 中的 `.img` 与 `.npk`（默认打包会自动解包 `.npk` 内的 `.img`）。

2. **第二步：组装标准化 `.pvfpkg.zip`**
   再次调用 `pvf_pkg_from_loose(input_path="...", out_path="/tmp/xxx.pvfpkg.zip", ...)`：
   - 通过 `file_overrides` 修正路径不确定的文件或跳过无用文件。
   - 通过 `entries` 补齐或覆盖注册表与原始 `code`（确保礼盒/套装/APC 内部交叉引用的原始编号一致）。
   - 通过 `text_patches` 声明 `sqr/loadstate.nut` 等公共脚本的幂等注入块。
   - 该步骤会自动转 UTF-8、补齐 `#PVF_File` 头并去除 `//` 注释。

3. **第三步：Dry-Run 试装预检**
   调用 `pvf_pkg_import(package_path="...", dry_run=true, auto_convert_zh=true)`：
   - 检查 `entries` 中的冲突避让与 `equipment`↔`stackable` 共享池新编号。
   - 检查 `rewritten_refs` 确认礼盒 `[package data]`/`[random list]`、装备 `[appendage]`、套装 `[set item]`、APC `[summon apc]`/`[equipment]` 是否全部联动改写。
   - **重点排查 `missing_external_refs`**：如果 APC 或礼盒引用了目标端不存在的外部装备/技能 ID，先向用户说明或用目标端存在的 ID 替换。
   - 如果包含 `.nut` 脚本或 `text_patches`，用 `kb_nut_api` 核对关键 API 并向用户展示将要注入的脚本内容。

4. **第四步：正式导入暂存区**
   调用 `pvf_pkg_import(package_path="...", dry_run=false, auto_convert_zh=true, client_patch_out="...")`：
   - `auto_convert_zh=true` 会仅转换目标编码（如台服 Big5）无法表示的简体字，避免乱码报错。
   - 如有附带贴图，可传 `client_patch_out` 输出为独立补丁 `.npk`，绝不修改原版客户端 NPK。

5. **第五步：校验与交付**
   - 调用 `pvf_validate` 确认 0 error；告知用户新分配的物品编号、改动清单与回滚用的 `op_id`。
