# 测试数据与外部资产配置指南

本文档说明在开发与回归测试 `PvfForge` 时，如何通过环境变量挂载真实 PVF、客户端贴图目录、知识库与白名单文件。

> **工程约定**：所有资产路径均通过 CLI 参数、环境变量或应用配置文件传入，代码中不硬编码任何本机绝对路径；未配置真实资产环境变量时，所有单元测试基于合成测试夹具自动运行。

---

## 1. 真实数据集成测试环境变量

| 环境变量 | 说明 | 示例 |
|---|---|---|
| `PVFFORGE_TEST_PVF` | 用于端到端回归测试的未加密 `Script.pvf` 文件路径 | `/path/to/Script.pvf` |
| `PVFFORGE_TEST_NKPI` | 用于读取和保存回归测试的 NKPI 格式（DNF90 等新版客户端）`Script.pvf` 文件路径 | `/path/to/Script.pvf` |
| `PVFFORGE_TEST_CLIENT_DIR` | 包含客户端 `ImagePacks2`（`.NPK` 贴图包）的目录 | `/path/to/client/ImagePacks2` |
| `PVFFORGE_TEST_KB_DIR` | 可选的外部知识库目录（默认优先使用随程序内嵌的 `kb/` 编译产物） | `/path/to/kb` |
| `PVFFORGE_TEST_WHITELIST` | 客户端贴图瘦身基础保护白名单文件（每行一个 `.img` 路径） | `/path/to/client_img_whitelist.txt` |
| `PVFFORGE_TEST_SLIM_OUT` | 可选的空目录，用于在真实集测中验证完整客户端瘦身导出 | `/tmp/pvfforge-slim-out` |

运行方式示例：

```bash
# 仅跑合成夹具单测（无需任何外部资产）
make test

# 挂载本地真实资产跑完整集成回归
PVFFORGE_TEST_PVF="/path/to/Script.pvf" \
PVFFORGE_TEST_CLIENT_DIR="/path/to/ImagePacks2" \
go test -v ./...
```

---

## 2. 内置知识库源码（`kb/`）

`PvfForge` 将可审阅的纯文本知识库源码直接放在仓库根目录 [`kb/`](kb.md) 中：

- `kb/docs/`：按专题分类的 DNF / PVF 技术文档、字段参考与 Nut 脚本说明（Markdown + YAML frontmatter）。
- `kb/qa/`：按主题分卷整理的常见排错与问答记录（JSONL）。
- `kb/nut_api_index.json`：Squirrel（`.nut`）引擎函数声明索引。

构建时通过 `make kb`（即 `go generate ./internal/kb`）由纯 Go 工具 `cmd/kbgen` 编译为压缩的 SQLite FTS5 索引并嵌入单文件可执行程序，运行时无需额外配置外部目录。如需覆盖或扩展，仍可通过 `--kb` 或「设置与 MCP」页面挂载外部知识库目录。

---

## 3. 客户端瘦身白名单说明

执行客户端体检与瘦身时，可传入自定义白名单文本文件（支持 UTF-8 / GBK，每行一条 `.img` 相对路径，自动忽略空行与头部统计说明），用于保护引擎硬编码依赖的基础 UI、字体、角色与登录界面贴图，防止误裁。
