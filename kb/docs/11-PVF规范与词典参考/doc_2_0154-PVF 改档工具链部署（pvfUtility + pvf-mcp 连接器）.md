---
kb_id: "doc_2_0154"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "PVF 改档工具链部署（pvfUtility + pvf-mcp 连接器）"
author: ""
pub_time: ""
views: 0
replies: 0
---

# PVF 改档工具链部署（pvfUtility + pvf-mcp 连接器）

本文件沉淀「PVF 改档工具包」的部署要点，供在环境里搭建 PVF 修改能力时参考。
工具包（含 `一键安装.bat`、`install.ps1`、`1_连接器/pvf-mcp.exe`）由用户另行提供，本 skill 不携带连接器二进制。

## 一、工具链组成

```
pvfUtility（手动打开，加载 script.pvf，HTTP API @ localhost:27000）
   └─> pvf-mcp.exe（MCP 连接器，零依赖 Python stdio 服务，桥接 HTTP API）
         └─> AI 客户端（WorkBuddy）通过 MCP 工具调用读写 PVF
```

- `1_连接器/pvf-mcp.exe` — 连接器主程序（约 8.7 MB，零依赖）。
- `1_连接器/mcp-配置示例.json` — MCP `pvf` 条目参考。
- `2_技能/pvfUtility/` — 修改专家 skill（已安装到 `../pvfUtility/`）。

## 二、前置依赖

| 依赖 | 说明 |
| --- | --- |
| **pvfUtility** | 必须先运行并加载好 `script.pvf`，默认监听 `http://localhost:27000/Api/PvfUtiltiy` |
| **script.pvf** | **未加密**版本。加密 PVF 会导致服务端起不来 |
| AI 客户端 | WorkBuddy 或任何支持 MCP 的客户端 |

## 三、MCP 配置（写入 `~/.workbuddy/mcp.json`）

```json
{
  "mcpServers": {
    "pvf": {
      "command": "%USERPROFILE%\\.workbuddy\\pvf-mcp\\pvf-mcp.exe",
      "args": ["--base-url", "http://localhost:27000/Api/PvfUtiltiy"]
    }
  }
}
```

⚠️ Windows 路径反斜杠必须写两个（`%USERPROFILE%\\...`）。
⚠️ 若所用 MCP 客户端不展开环境变量，把 `%USERPROFILE%` 换成实际的用户目录（绝对路径），且要与第三节安装位置一致。
⚠️ 只追加 `pvf` 条目，不要覆盖已有 `mcpServers` 条目。
⚠️ 新 MCP 默认未启用，装完需在「连接器管理页」点「信任」。

## 四、一键安装

双击工具包根目录 `一键安装.bat`（内部调 `install.ps1`），自动完成：
1. 装连接器 → `%USERPROFILE%\.workbuddy\pvf-mcp\`
2. 合并配置 → 写进 `%USERPROFILE%\.workbuddy\mcp.json`
3. 装技能 → `pvfUtility` 整个文件夹 → `%USERPROFILE%\.workbuddy\skills\`

脚本特性：幂等、旧版本自动备份 `xxx.bak_时间戳`、只追加不覆盖其他 MCP、坏 mcp.json 先备份再重建。
支持自定义根目录：`powershell -NoProfile -ExecutionPolicy Bypass -File .\install.ps1 -HomeDir "D:\测试目录"`

## 五、安装后验证

1. 重启 AI 客户端。
2. 连接器管理页找到 `pvf`，点「信任」。
3. 打开 pvfUtility 加载 script.pvf，让 AI 执行：
   > 调一下 get_version 和 get_loaded_pvf_path
   正常返回版本号（如 `2025.9.28.1`）和 PVF 绝对路径。

## 六、注意

- 手动安装时，`pvf-mcp.exe` 建议放 `%USERPROFILE%\.workbuddy\pvf-mcp\`，路径需与实际一致。
- 工具包 README 提到的 `server/pvf_mcp_server.py`、`tools/find_bus.py` 等在分发包里未包含（属连接器内部实现 / 占位说明），实际以 `pvf-mcp.exe` 为准。
- 解压中文文件名包时用 7-Zip / WinRAR，Windows 资源管理器解压会乱码。
