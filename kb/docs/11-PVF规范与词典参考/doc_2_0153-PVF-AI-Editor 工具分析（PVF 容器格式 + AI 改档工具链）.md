---
kb_id: "doc_2_0153"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "PVF-AI-Editor 工具分析（PVF 容器格式 + AI 改档工具链）"
author: ""
pub_time: ""
views: 0
replies: 0
---

# PVF-AI-Editor 工具分析（PVF 容器格式 + AI 改档工具链）

> 分析对象：`PVF-AI-Editor-1.5.7.zip`（约 170MB，Electron 应用）
> 分析日期：2026-10-28
> 分析方式：解析 app.asar（Electron 前端）+ DNFPvfServer.exe（后端二进制）+ 日志

## 一、这是什么工具

**PVF-AI-Editor 是一个独立的、商业化的「AI 驱动 PVF 编辑器」**，与 `pvfUtility`（MCP 工具链）是**两个不同的产品**，但目标一致（让 AI 修改 DNF 私服 `script.pvf`）。

| 维度 | PVF-AI-Editor（本工具） | pvfUtility（本 skill 方案） |
|------|------------------------|-------------------------------|
| 形态 | 独立桌面应用（Electron） | WorkBuddy 内的 skill + MCP |
| PVF 引擎 | 自带 C++ 引擎 `DNFPvfServer.exe` | 依赖第三方 `pvfUtility` |
| AI 集成 | 内置 AI Chat（OpenAI/Anthropic/第三方代理） | 由 WorkBuddy 驱动 |
| 知识库 | 无内置知识库 | 1900+ 篇社区教程 |
| 操作方式 | AI 写 JS 脚本 `main(ctx)` 调 `ctx.pvf.*` | AI 直接调 MCP 工具 |

## 二、技术架构

```
PVF-AI-Editor.exe（Electron / Theia IDE 内核，基于 VS Code）
├── lib/backend/main.js           主进程（9MB bundle，含 PVF 客户端类）
├── lib/backend/pvf-javascript-worker.js   JS 沙箱（提供 ctx 对象）
├── lib/backend/DNFPvfServer.exe    C++ 原生 PVF 引擎（NewNkpi 格式）
└── lib/frontend/bundle.js         前端 UI（编辑器 + AI Chat）

调用链：
AI Chat → 生成 JavaScript 脚本 main(ctx)
  → pvf-javascript-worker.js 沙箱执行
  → ctx.pvf.* 通过 RPC 转发
  → main.js 通过 WebSocket 转发
  → DNFPvfServer.exe 读写 PVF 二进制
```

**AI Provider**：内置 OpenAI / Anthropic / 自定义 endpoint（日志显示用了第三方代理 `api.senzo.online`，模型 `claude-opus-4-8` 等）。API key 明文存本机，支持余额/用量查询。

## 三、核心机制：ctx.pvf JavaScript API

AI 通过写 `async function main(ctx)` 脚本操作 PVF。`ctx.pvf` 暴露 29 个方法，分四类：

### 读取类（reads）
```
help()                          — API 帮助
info()                          — PVF 信息（版本/文件数）
listDir(path, offset, limit)    — 列目录
listFiles(options)              — 列文件
readText(path) → {path,text,format,dataLen,checksum,dirty}
readMany(paths)                 — 批量读
readFileSlice(path, offset, length, encoding)
summarizeFile(path, encoding)   — 文件摘要
searchFiles({q, target, path, limit, mode})
searchByTags(options)
batchGetFiles({paths, encoding, limit})
listLstEntries(path, offset, limit, q)
findLstEntry(path, id)
findLstEntriesById(id, limit)
validateLst(path)
previewBulkTransform(rule, sampleLimit)
getChanges()
inspectImport(sourcePaths, targetDirectory)
```

### 本地写出（localWrites）
```
extractPath(sourcePath, outputDirectory, overwrite)   — 从 PVF 提取到本地磁盘
extractPaths(sourcePaths, outputDirectory, overwrite)
```

### 暂存修改（stagedMutations，脚本成功才统一提交）
```
writeText(path, text, create)          — 写文本（有 PVF 脚本预检）
writeMany([{path,text,create},...])
deleteFile(path)
copyFile(sourcePath, targetPath, overwrite)
copyPath(sourcePath, targetDirectory)
createLst(path, entries, overwrite)    — 创建 .lst
patchLstEntries(path, operations)      — 补丁 .lst 条目
batchOperations(operations)
```

### 上下文对象（ctx）
```
ctx.fs.*       — readText/writeText/readJson/writeJson/list/stat/exists/mkdir/copyFile/remove
ctx.log.*      — info/warn/error/debug
ctx.progress.* — update(current, total, message) / message(text)
ctx.abort.*    — cancelled(boolean) / throwIfAborted()
```

**运行时约束**：
- 所有 `ctx.pvf` 调用必须 `await`。
- 写入是「暂存」的，`main(ctx)` 正常返回后才统一提交（原子性）。
- 静默超时会被判为死循环终止；长循环内要调 `ctx.abort.throwIfAborted()`。
- 单次运行建议控制在几百个文件 / 约 1 分钟内。

## 四、PVF 容器格式（NewNkpi）—— 本工具揭示的底层知识

`DNFPvfServer.exe` 的字符串暴露了 PVF 包（`script.pvf`）的**容器格式**，内部代号 **NewNkpi**：

| 结构 | 证据（错误字符串） | 说明 |
|------|-------------------|------|
| 文件索引 | `invalid NewNkpi hash table` / `hash bucket count` / `distinct hash count` | **哈希表**索引文件（按路径 hash） |
| 压缩 | `failed to compress/decompress NewNkpi zlib block` | **zlib** 压缩文件块 |
| 完整性校验 | `header crc mismatch` / `checksum` / `BCryptHashData` | CRC + BCrypt 哈希校验 |
| 加密 | `invalid PVF encrypted buffer length` / `guidHex` / `guidLen` | 支持加密 PVF（GUID 作密钥标识） |
| 字符串表 | `invalid stringtable offset table` / `stringViewListCount` | 独立字符串表 |
| 文件树 | `invalid PVF file tree entry/length` / `file name length` | 文件树 + 文件名长度 |
| 版本 | `incompatible version` / `unknown header flags set` | 版本 + 头标志检查 |
| ANI 格式 | `invalid ANI SPECTRUM block` / `SET FLAG` / `flip type` / `damage type` | 完整 ANI 动画格式（帧/声音/光谱/翻转/伤害） |

**关键结论**：`script.pvf` 是「哈希表 + zlib 压缩 + CRC 校验」的容器，可选 GUID 加密。加密 PVF 必须解密才能被服务端加载（与 `pvfUtility` 的"未加密 PVF"约束一致）。

## 五、PVF 文件内部格式规则（交叉印证）

本工具的写预检逻辑与 `pvfUtility` 的知识库**完全一致**，互相印证了 PVF 文件内部格式的核心规则：

1. **字段分隔必须用制表符（tab），不是空格**：写预检 `findPvfTaggedScriptSpacingErrors` 报错 `"tagged fields must be separated by tabs, not spaces"`。
2. **`.lst` 条目格式**：`${物品ID}\t\`${路径}\`` —— 即 `ID + tab + 反引号包裹的路径`，每行一条。
3. **`.lst` 不能用 writeText 直改**，必须走 `patchLstEntries` / `createLst`（高危区，与 skill 铁律 6 一致）。
4. **文件编码分三类**：`script`（PVF 脚本）/ `raw`（.lst 原始）/ `ani`（动画二进制）。不同扩展名用不同编码处理。
5. **文件头标记**：`#PVF_File` / `#pvf_file` / `#pvf_file_add`。

## 六、与 skill 的关系

本工具的分析价值**不在于复刻它**，而在于：

1. **印证 PVF 格式规则**（制表符/反引号/.lst 格式），增强 skill 结论的置信度。
2. **补充 PVF 容器格式知识**（NewNkpi：哈希表+zlib+CRC+GUID 加密），这是 skill 知识库缺失的底层。
3. **提供一套「AI 操作 PVF 的 API 语义参考」**，`ctx.pvf` 的 29 个方法命名/参数/返回结构，可作为设计 MCP 工具时的对照。

若用户问起这个工具，可按本文档说明其架构与能力，并指出：本 skill（pvfUtility + pvf-mcp）已经提供了等价甚至更强的能力（有 1900 篇知识库支撑），无需再依赖这个闭源商业工具。
