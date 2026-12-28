---
kb_id: "doc_2_0147"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "PVF-MCP 工具全集（26 个）"
author: ""
pub_time: ""
views: 0
replies: 0
---

# PVF-MCP 工具全集（26 个）

服务基于 pvfUtility 的 HTTP API（`http://localhost:27000`）。所有工具以文本返回结果；错误也以文本返回（不是协议错误），需检查返回内容里的 `IsError`、`文件不存在` 等字样。

## 连接与状态

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `get_version` | — | 返回 pvfUtility 版本。**第一个调用**，验证连通 |
| `get_loaded_pvf_path` | — | 当前加载的 PVF 磁盘路径；空串表示未加载 |

## 目录与文件列表

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `get_pvf_root_directory` | — | PVF 顶层目录名 |
| `get_file_list` | `dir_name`(必), `file_type`(选, 如 `.equ`) | 列目录文件 |
| `file_exists` | `file_path`(必) | 文件是否存在 |
| `folder_exists` | `file_path`(必) | 目录（或文件）是否存在 |

## 读取

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `get_file_content` | `file_path`(必), `encoding_type`(选: TW/CN/KR/JP/UTF8/Unicode), `use_compatible_decompiler`(选, 默认 false) | 原始 PVF 文本。`.nut`/`.str`/`.txt` 需显式指定编码 |
| `get_file_data` | `file_path`(必) | **结构化 JSON 树**，改数据首选 |
| `batch_get_file_contents` | `file_paths`(必, JSON 数组字符串) | 批量读原文 |

### get_file_data 节点结构

```json
{
  "SectionName": "[price]",     // 段名；数据行为 null
  "IsSection": true,            // 是否为 [section]
  "HasEndSection": false,       // 是否有 [/section] 闭合
  "DataType": 2,                // 见下方枚举
  "Value": "132234",            // 值的 JSON 字符串；段节点为 null
  "Children": []                // 子节点
}
```

### DataType 枚举（pvfUtility ScriptType，源码 `types.go`）

| 值 | 含义 | PVF 写法 |
| --- | --- | --- |
| 2 | Int | `500` |
| 3 | IntEx | `500` |
| 4 | Float | `0.5` |
| 5 | Section | `[name]` … `[/name]` |
| 6 | Command | `` `cmd` `` |
| 7 | String | `` `值` `` |
| 8 | CommandSeparator | 分隔符 |
| 9 | StringLinkIndex | 字符串表索引 |
| 10 | StringLink | 字符串表引用 |

序列化规则（`serializer.go`）：输出以 `#PVF_File\r\n` 开头；`[section]` 用制表符缩进子级；DataType 6 与 7 输出为反引号包裹，2/3/4 原样输出。

## 搜索

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `search_pvf` | `keyword`(必), `search_folder`(选), `file_types`(选) | 全文搜索。搜文件内容，可限定目录与扩展名 |

## 物品信息

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `get_item_info` | `file_path`(必) | → `{ItemName, ItemCode}` |
| `batch_get_item_infos` | `file_paths`(必) | 批量 |
| `item_code_to_file_info` | `lst_names`(必, 逗号分隔如 `equipment,stackable` 或 `skill/swordman`), `item_code`(必) | → `{FilePath, ItemName}` |
| `batch_item_codes_to_file_infos` | `lst_names`(必, JSON 数组), `item_codes`(必, JSON 数组) | 批量反查 |

## LST 索引

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `get_all_lst_file_list` | — | 所有 `.lst` 索引文件路径 |
| `get_lst_file_info` | `file_path`(必) | → `{物品码: {PathHeader, ItemPath, FullPath, ItemName, ItemCode}}` |
| `file_list_to_lst_rows` | `file_paths`(必) | 文件路径反查它在哪些 lst 中注册 |

## 图标

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `get_item_icon` | `file_path`(必) | base64 图片。**限流 0.5 秒 1 次** |
| `batch_get_item_icons` | `file_paths`(必) | 批量取图标 |

## GUI 交互

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `get_active_document` | — | pvfUtility 当前聚焦的文件 |
| `get_selected_files` | — | 文件树里当前选中的文件 |

## 字符串表

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `get_string_table` | — | `stringtable.bin` 内容（游戏文本数组） |

## 写操作（有副作用）

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `import_file` | `file_path`(必), `content`(必) | 新建/覆盖文件（仅内存） |
| `delete_file` | `file_path`(必) | 删除文件（仅内存） |
| `save_pvf` | `output_path`(选) | **落盘**。所有写操作后必须调用；建议显式指定另存路径 |

## 工具

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `serialize_file_data` | `nodes`(必, JSON 字符串) | JSON 树 → PVF 文本。结构化修改的核心环节 |

## 已知限制

1. 不能远程加载 PVF —— 必须先在 pvfUtility GUI 里手动打开。
2. 本 PVF 版本的商店用**物品组索引**（`[item group index]`），`.shp` 里不逐条列物品，因此「哪些 NPC 卖这件物品」无法直接反查。
3. 图标接口限流 0.5s/次。
4. 多个 pvfUtility 实例并存时 HTTP 端口会变化（默认 27000）。
5. 写操作只改内存，`save_pvf` 才落盘。
6. 补全/辅助能力依赖 pvfUtility 版本，老版本可能不支持部分接口。
