# Squirrel（.nut）脚本开发与修改

## 1. 工作方式
- `.nut` 是 DNF 客户端/服务端脚本（Squirrel 语言），位于 `sqr/` 等目录。
- `.nut` 是纯文本文件，不走二进制 token 编译器，语法错误往往到进游戏运行才暴露。

## 2. 修改顺序
1. **写任何引擎函数前先调 `kb_nut_api(query)`** 核对真实函数名、参数顺序与返回值，绝不凭记忆瞎拼。
2. 大文件先用 `pvf_read_file(path, start_line, max_lines)` 分段读，不要整文件反复重读。
3. 查参考写法可用 `kb_search(query, domain="doc", topic="12-NUT")`。

## 3. 红线
- **禁止单行压缩**：不要把整个函数体或多条语句压成一行，保持清晰缩进与换行。
- **花括号必须配平**：`pvf_stage_edit` 护栏会硬拦截新引入的 `{`/`}` 失衡（已正确跳过字符串与注释）。
- **常见 nut 失效根因**：
  - `sq_CreateAnimation` 返回 `null` 导致提前 return；
  - 对象过滤写了 `OBJECTTYPE_MONSTER`（分身/APC 是 `OBJECTTYPE_ACTIVE`）；
  - 对应 `.skl` 缺少 `[seal enable]`；
  - 技能多段/改骨架不要直接重发 state（会重启整段动作并造成双倍伤害）。
- **引用图盲区**：静态引用图暂不解析 `.nut` 内的裸整数物品/技能 ID，删改关联资源时需手动用 `pvf_find_references` 或全文搜索复核 `.nut`。

## 4. 验收
- `pvf_diff` 核对变更上下文与编码；`pvf_validate` 0 error。
