# PvfForge

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Windows-lightgrey)](#快速开始)

> **开源、跨平台、同时面向 AI Agent（MCP）与可视化直改的 DNF `Script.pvf` 编辑工具链。**

`PvfForge` 采用 **纯 Go（`CGO_ENABLED=0`）+ [MyGo](https://github.com/egoist/mygo) Native UI** 打造，将无损 PVF 引擎、安全暂存工作流、仿游戏所见即所得桌面编辑器、客户端 NPK/ANI 浏览器、内置技术知识库与实时 MCP Server 整合进**单个绿色可执行文件**中（无需安装 Electron / WebView2 / Node.js 运行时）。

---

## 界面预览

### 1. 仿游戏装备预览、套装展示与所见即所得直改
直接点击卡片上的名称、品级、等级、属性、说明即可就地修改，实时同步代码视图与暂存区；完整解析装备/时装/宠物装备三类套装并支持点击跳转件装。

![装备预览与直改](docs/images/01-equipment-preview.png)

### 2. 汉化原始目录树与代码视图双向同步
原始目录树自动标注常见 PVF 目录中文职责与物品名称/品级配色，支持路径与中文混合筛选；右侧内置带语法高亮与诊断定位的脚本编辑器。

![汉化目录树与代码视图](docs/images/02-directory-code.png)

### 3. 客户端 NPK / IMG 贴图与 ANI 动画浏览器
零外部依赖解码 `ImagePacks2` 中的 NPK/IMG（支持 v1/v2/v4/v5/v6、调色板与 DDS DXT1/3/5）及二进制/文本 `.ani` 动画，支持帧缩放、背景切换与 PNG 导出。

![NPK 贴图与 ANI 动画浏览器](docs/images/03-media-npk.png)

### 4. 内置 DNF / PVF 技术知识库与 Nut API 索引
开箱内置 3,979 篇清洗整理后的 PVF 技术文档、字段词典、排错问答与 766 条 Nut 引擎 API 声明，支持中文 FTS5 全文检索（源码全部以纯文本保存在 [`kb/`](docs/kb.md) 中，可直接审阅和提 PR）。

![内置技术知识库](docs/images/04-kb-search.png)

### 5. 统一设置中心与内置实时 HTTP MCP 服务
桌面端一键启动本地 Streamable HTTP MCP 服务，Claude Code / Cursor / T3 Code 等 AI Agent 与桌面端共享同一个内存工作区，Agent 修改实时同步到可视化预览与 Diff 审查界面。

> **端到端实战案例**：查看 [一次自然语言对话完成 70 级端 1,437 个文件改档并一键推送上线](docs/showcase-70cap-rebalance.md)（含游戏实机验收截图与[脱敏完整对话实录](docs/showcase-70cap-transcript.md)）。

![设置与内置 MCP 服务](docs/images/05-settings-mcp.png)

---

## 核心特性

- **无损 PVF 内核（`internal/pvf`）**
  - 完整读写 Legacy `Script.pvf` 容器（CRC32 / ROL32 加解密、5 字节脚本 token 双向编解码、`stringtable.bin` & `.lst` 注册表）。
  - 支持 **NKPI** 容器（覆盖 DNF90 等新版客户端以及使用旧密钥的 NKPI 格式 `Script.pvf`）：可浏览、搜索、反查引用、对比。修改功能处于**试验阶段**：可以修改脚本、新增脚本和目录，只能另存为新文件；暂不支持删除原有文件、修改 `.xui` / `.lua` / `.str`、导入资源包和跨包移植。导出的文件尚未在游戏中验证，使用前请备份；服务端与客户端需要使用同一份 `Script.pvf`。
  - 自动编码识别（`TW/Big5`、`CN/GBK`、`KR/CP949`、`JP/SJIS`、`UTF-8`），写回时执行严格可逆编码检查，拦截中文乱码；字符串表按脚本实际引用的文本判断，`.str` 等文本文件逐个识别，兼容多种编码混用的 PVF。
  - 未修改条目采用原始字节直通（Raw Passthrough）重打包，42 万级文件全包无损重打包仅需秒级。
- **安全暂存工作流（`internal/workspace`）**
  - **原 PVF 全程只读**，所有人工与 AI Agent 修改均写入隔离暂存区（NTFS 兼容哈希 + Manifest）。
  - 暂存内容每次修改后立即落盘，重新打开同一份 PVF 会自动恢复。默认位置：macOS `~/Library/Application Support/pvfforge`、Windows `%LocalAppData%\pvfforge`、Linux `~/.local/share/pvfforge`；旧版本放在系统缓存目录中的会话会在打开对应 PVF 时自动移过来。
  - 支持统一/分栏 Diff、前后卡片对比、保存期语法/结构/引用/编码多维校验门禁、按文件/按事务/全量回滚与安全另存重打包。
- **全场景检索与可视化编辑（`internal/domain`、`internal/index`、`internal/gui`）**
  - **简繁互通检索**：支持按 ID、简繁体名称、业务类别、等级、品级、脚本标签组合查询与二进制 token 级高速引用反查。
  - **上下文直改编辑器**：覆盖装备/套装、NPC 立绘与对话、礼盒/魔盒、NPC 商店/商城、掉落表/爆率/深渊、任务、副本/城镇/地图 2D 视图、技能参数与同职业技能树。
  - **双 PVF 对比与跨端搬运**：同时挂载只读参考 PVF，执行语义 Diff、跨端搜索与带依赖解析的一键搬运。
- **PVF 与客户端体检瘦身（`internal/slimming`）**
  - 扫描 PVF 未注册孤儿文件（安全/复核/引擎受保护分级）、僵尸 `.lst` 注册项与冗余字符串，先出报告勾选确认后再原子清理。
  - **客户端贴图体检与瘦身（实验性）**：结合 PVF 实际引用与可选白名单扫描客户端 `ImagePacks2`（当前仅覆盖贴图 NPK，不含音效），定位缺失贴图、统计可裁剪体积，并始终安全导出精简包或增量补丁至新目录（建议在副本客户端进游戏实测后再替换）。
- **AI Agent 原生友好（`internal/mcp` & `internal/cli`）**
  - 同一单文件主程序同时提供 **GUI 内置实时 HTTP MCP**、**独立 Stdio MCP（`pvfforge mcp`）** 与 **完整 CLI（支持 `--json`）**。

---

## 快速开始

### 方式一：下载预编译发布包（推荐）

前往 [GitHub Releases](../../releases) 下载对应平台压缩包，解压即用：

| 平台 | 文件 | 说明 |
|---|---|---|
| macOS (Apple Silicon) | `PvfForge-<version>-darwin-arm64.zip` | 内含双击即开的 `PvfForge.app` 及 `pvfforge` 命令行软链 |
| macOS (Intel) | `PvfForge-<version>-darwin-amd64.zip` | 内含 `PvfForge.app` 及 `pvfforge` 命令行软链 |
| Windows (x64 / amd64) | `PvfForge-<version>-windows-amd64.zip` | 单文件绿色 `PvfForge.exe`，零依赖、无控制台黑框 |
| Windows (ARM64) | `PvfForge-<version>-windows-arm64.zip` | 适用于 Windows ARM64 设备 / Apple Silicon 虚拟机 |

> **macOS 首次启动提示**：如系统提示未签名应用，可在解压目录执行 `xattr -dr com.apple.quarantine PvfForge.app` 后打开。

### 方式二：从源码构建

前置环境：**Go 1.27+**（全程 `CGO_ENABLED=0`，无需 GCC / Xcode Command Line Tools / Node.js）。

```bash
git clone https://github.com/fndnf/pvfforge.git
cd pvfforge

# 构建本机单文件主程序（自动从 kb/ 编译内置知识库）-> bin/pvfforge
make build

# 交叉编译 Windows 64 位绿色可执行程序 -> dist/windows-amd64/PvfForge.exe
make build-windows

# 运行全部单元测试
make test
```

### 运行桌面端

```bash
# 无参启动（或直接双击可执行程序 / PvfForge.app）打开图形界面
./bin/pvfforge

# 也可通过命令行参数指定初始资产路径
./bin/pvfforge \
  --pvf "/path/to/Script.pvf" \
  --client "/path/to/ImagePacks2"
```

---

## 接入 AI Agent（MCP）

### 推荐：GUI 内置实时 HTTP MCP（所见即所得联动）

1. 打开 `PvfForge` 桌面端并加载你的 `Script.pvf`。
2. 切换到顶部 **「设置与 MCP」** 页面，点击 **「启动 MCP 服务」**（默认监听 `http://127.0.0.1:27810/mcp`）。
3. 点击页面上的 **「一键复制 JSON 配置」** 或 **「复制 Claude Code 命令」** 填入你的 AI 客户端：

```json
{
  "mcpServers": {
    "pvfforge": {
      "type": "http",
      "url": "http://127.0.0.1:27810/mcp"
    }
  }
}
```

### 备选：独立 Stdio MCP / CLI 自动化

在无界面环境或脚本流水线中，可直接以 Stdio 模式运行同一二进制：

```json
{
  "mcpServers": {
    "pvfforge": {
      "command": "/path/to/pvfforge",
      "args": ["mcp", "--pvf", "/path/to/Script.pvf"]
    }
  }
}
```

脚本、网页与 pvfUtility 插件可以使用同一端口上的 [HTTP API](docs/api.md)。无界面时用 `serve` 启动：

```bash
pvfforge serve --pvf /path/to/Script.pvf
```

查看全部 CLI 子命令：

```bash
./bin/pvfforge --help
```

---

## 连接 AradGate 服务端

PvfForge 可直接对接 AradGate 网关：拉取线上 PVF，或把暂存修改重打包后上传、部署并重启频道。

- **桌面端**：在 **「设置与 MCP」→「AradGate 网关」** 填写地址，点击 **「浏览器授权登录」** 并核对确认码；随后可 **「从 AradGate 拉取 PVF」**，或在 **「变更与打包」** 页点击 **「重打包并推送到 AradGate」**，部署后可查看启动日志并一键回滚。
- **命令行**（均支持 `--json`）：

```bash
pvfforge aradgate login https://gate.example.com
pvfforge aradgate status
pvfforge aradgate versions
pvfforge aradgate pull --version live --out live.pvf
pvfforge aradgate push --pvf /path/to/Script.pvf --note "调整掉落" --deploy --restart
pvfforge aradgate rollback <version-id> --restart
pvfforge aradgate logs --tail 200 --follow
```

Token 以 `0600` 权限单独保存在配置目录的 `aradgate_token` 中，不写入 `config.json`。自动化环境可用 `PVFFORGE_ARADGATE_URL` 与 `PVFFORGE_ARADGATE_TOKEN` 覆盖。拉取功能需要服务端提供 PVF 下载接口（较旧的 AradGate 会返回 404）。出于安全考虑，部署与重启不通过 MCP 开放。

---

## 项目结构

```text
pvfforge/
├── cmd/
│   ├── pvfforge/          # 统一单文件入口（无子命令启动 GUI，带子命令运行 CLI / MCP）
│   └── kbgen/             # 纯 Go 知识库构建器（将 kb/ 编译为内置 SQLite FTS5 索引）
├── internal/
│   ├── pvf/               # PVF 容器加解密、脚本 token 编解码、stringtable、.lst、无损重打包
│   ├── domain/            # 装备/套装/道具/NPC/商店/掉落/任务/副本/技能等业务模型与可视化编辑器内核
│   ├── index/             # 简繁互通检索索引、双向引用图、依赖提取与双 PVF 对比
│   ├── workspace/         # 安全暂存区、Diff、校验门禁、回滚、高层原子操作与跨端搬运
│   ├── npk/               # 客户端 NPK/IMG（v1~v6 + DDS）与 ANI 动画编解码及重打包
│   ├── slimming/          # PVF 自身与客户端贴图体检/瘦身分析与导出引擎
│   ├── kb/                # 内置 + 外部 SQLite FTS5 知识库、字段词典与 Nut API 检索引擎
│   ├── app/               # 统一配置与会话服务层
│   ├── aradgate/          # AradGate 网关客户端（设备授权、上传/下载、部署/回滚、日志）
│   ├── api/               # REST API（OpenAPI 3.1）与 pvfUtility 兼容接口
│   ├── cli/               # 命令行接口（支持 --json 输出）
│   ├── mcp/               # 标准 MCP Server（Stdio + Streamable HTTP）及共享业务操作
│   ├── presenter/         # GUI 展示模型、汉化目录树与 Tooltip 视图组装
│   └── gui/               # MyGo 纯 Go Native 桌面界面
├── kb/                    # 纯文本可审阅的知识库源码（Markdown / JSONL / Nut API JSON）
├── docs/                  # 界面截图、知识库维护与集成测试指南
└── scripts/               # 跨平台发布打包脚本
```

---

## 更多文档

- [实战案例：70 级怀旧端全链路改档 Showcase](docs/showcase-70cap-rebalance.md) — AI 通过 MCP 批量改 1,437 个文件 + 推送 AradGate + 进游戏实机截图（附[脱敏完整对话实录](docs/showcase-70cap-transcript.md)）
- [外部 HTTP API](docs/api.md) — REST API、pvfUtility 兼容接口与 `pvfforge serve`
- [内置知识库维护说明](docs/kb.md) — 如何更新 `kb/` 纯文本源码并重新编译内置索引
- [测试数据与环境变量说明](docs/testing.md) — 如何挂载本地 `Script.pvf` / `ImagePacks2` 跑完整集成回归测试

---

## 声明与开源协议

- 本项目仅作为通用游戏资源归档与脚本编辑工具用于技术学习与研究，不包含任何游戏服务端、客户端资源、登录器或外挂功能。
- 本项目基于 [Apache License 2.0](LICENSE) 开源。
