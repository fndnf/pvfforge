# PvfForge 内置知识库源码（KB Source）

本目录保存 `PvfForge` 内置知识库的**纯文本可维护源码**，所有条目均可直接阅读、审阅 Diff 与提交 PR：

- `docs/<专题>/*.md`：DNF / PVF 技术文档、字段注释词典、安全编辑规范与技能参数参考（带 YAML frontmatter）。
- `qa/*.jsonl`：按 6 个主题分卷整理的社区排错与问答记录（UTF-8 每行一条，支持也可直接放 `.md`）。
- `nut_api_index.json`：Squirrel（`.nut`）引擎函数声明索引。

## 更新知识库与重新打包

编辑或新增任意 `.md` / `.jsonl` / `nut_api_index.json` 后，执行：

```bash
# 纯 Go 编译源码为内置压缩索引（internal/kb/embedded/kb.sqlite.gz 与 nut_api_index.json.gz）
make kb

# 重新构建单文件可执行程序（自动触发 make kb）
make build
make build-windows
```

生成的 `.gz` 文件已加入 `.gitignore`，不进入 Git 历史，保证仓库干净可审阅。
