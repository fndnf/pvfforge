# 外部 HTTP API

PvfForge 可以把当前打开的 PVF 通过 HTTP 提供给脚本、网页和第三方插件。一个端口上同时有三种接口：

| 路径 | 用途 |
|---|---|
| `/api/v1/` | REST API，接口定义见 `/api/v1/openapi.json`（OpenAPI 3.1） |
| `/Api/PvfUtiltiy/` | 兼容 pvfUtility WebApi，现有插件改 IP 与端口即可使用 |
| `/mcp` | AI Agent 使用的 MCP（Streamable HTTP） |

`/health` 返回服务状态与以上地址。

## 启动

**桌面端**：在「设置与 MCP」页点击「启动 MCP 服务」。API 与窗口共用同一个 PVF 和暂存区，改动会立即显示在界面上。「REST / pvfUtility」标签页有可以直接复制的示例。

**无界面**：

```bash
pvfforge serve --pvf /path/to/Script.pvf --client /path/to/ImagePacks2
curl "http://127.0.0.1:27810/api/v1/search?q=10001"
```

| 参数 | 默认值 | 说明 |
|---|---|---|
| `--host` | `127.0.0.1` | 监听地址 |
| `--port` | `27810` | 监听端口，`0` 表示任选空闲端口 |
| `--token` | 环境变量 `PVFFORGE_API_TOKEN` | 要求请求携带此令牌 |
| `--read-only` | 关 | 禁用所有会暂存或写入的接口，包括 MCP 工具 |
| `--allow-repack` | 关 | 允许导出新的 PVF 文件 |
| `--allow-origin` | 配置文件中的 CORS 来源 | 允许的网页来源，可重复；`*` 表示全部 |
| `--allow-insecure-no-auth` | 关 | 允许在没有令牌时监听非本机地址 |

`--pvf`、`--client`、`--kb`、`--ref`、`--session` 等全局参数同样有效，未指定时读取桌面端保存的配置。加 `--json` 会以 JSON 打印启动信息。按 Ctrl+C 退出。

## 安全模型

- **原 PVF 不会被改动。** 所有修改只进入暂存区，并经过与桌面端相同的语法检查和护栏。导出只能写到其他文件。
- **默认只有本机能访问。** 监听其他地址时必须设置令牌，否则拒绝启动。
- **令牌**放在 `Authorization: Bearer <token>` 或 `X-API-Key: <token>` 中。设置后，除 `/health` 与 `/api/v1/openapi.json` 外都需要令牌。令牌以明文 HTTP 传输，跨公网使用时请放在 HTTPS 反向代理之后。
- **网页访问**受 CORS 限制，默认只允许 `localhost`、`127.0.0.1` 与 `::1` 上的页面。
- 桌面端的服务默认仅监听 `127.0.0.1`、禁止导出 PVF；可在「设置与 MCP」中切换为 `0.0.0.0`（强制配置 API Token，支持一键生成随机 Token）并开启「只读模式」。

```bash
PVFFORGE_API_TOKEN="$(openssl rand -hex 24)" pvfforge serve --host 0.0.0.0 --read-only
```

## REST API

成功时返回 `{"ok":true,"data":...}`，失败时返回：

```json
{"ok":false,"error":"原因","code":"not_found"}
```

有结构化详情时还包含 `details`。

| 状态码 | 含义 |
|---|---|
| 400 | 参数或请求体有误 |
| 401 | 缺少令牌或令牌错误 |
| 403 | 服务为只读、未允许导出，或来源不被允许 |
| 404 | 文件、代码、图片或接口不存在 |
| 405 | 请求方法不对 |
| 409 | 未打开 PVF、未配置客户端等，或与现有状态、目标文件冲突 |
| 413 | 请求体超过 64 MB |
| 422 | 修改未通过语法检查或护栏，原因在 `details` 中 |
| 500 | 内部错误 |

### 浏览与检索

以下都是 GET。分页接口使用 `limit` 与 `offset`。

| 路径 | 参数 | 说明 |
|---|---|---|
| `/info` | | PVF、注册表、暂存区、知识库与客户端概况 |
| `/openapi.json` | | 接口定义 |
| `/files` | `prefix` `contains` `ext` `limit` `offset` | 列出文件，`ext` 可用逗号分隔多个 |
| `/file` | `path` `max_lines` `start_line` `view` `source` | 读取文件文本，包含暂存的修改 |
| `/file/structured` | `path` `kind` `select` `limit` `offset` | 把商店、掉落、任务、礼盒、副本等解析为字段 |
| `/search` | `q` `category` `rarity` `min_level` `max_level` `equip_type` `tag` `tag_value` `registry` `prefix` `source` `limit` `offset` | 搜索已注册的条目，简繁互通 |
| `/item` | `path`，或 `code` 加可选的 `category` `registry` | 条目详情 |
| `/lookup` | `code` `category` | 某个代码对应的全部条目 |
| `/refs` | `target` `prefix` `limit` | 引用了某代码或路径的文件 |
| `/deps` | `path` `max_depth` | 文件依赖的脚本、贴图与音效 |
| `/tree` | `prefix` `depth` | 带中文说明的目录树 |

`source=ref` 表示读取参考 PVF。`category` 可取 `equipment`、`stackable`、`skill`、`monster`、`npc`、`shop`、`quest`、`dungeon`、`map`、`creature`、`passiveobject`、`script`、`other`。

### 图标与动画

| 路径 | 参数 | 说明 |
|---|---|---|
| `/icon` | `path` 加 `frame`，或 `file`；`format` | 渲染客户端图片的一帧，或某个条目的图标 |
| `/npk/list` | `filter` `limit` `offset` | 列出客户端 NPK 中的图片 |
| `/ani` | `path` | 解析 `.ani`；`note` 说明二进制 ani 的文本能否改回去 |
| `/ani/frame` | `path` `frame` `format` | 渲染动画的一帧 |

`/icon` 与 `/ani/frame` 返回 `image/png`，可以直接用在 `<img>` 中；`format=base64` 时改为返回 JSON，包含 `data_uri`、`base64`、`width`、`height`。如果设置了令牌，`<img>` 无法携带请求头，请改用 `fetch`。

### 知识库

| 路径 | 参数 | 说明 |
|---|---|---|
| `/kb/search` | `q` `domain` `topic` `limit` | 全文搜索 |
| `/kb/doc` | `id` | 读取文章 |
| `/kb/nut` | `q` `limit` | 查询 Nut 引擎函数 |
| `/kb/field` | `q` `limit` | 解释 PVF 标签，如 `[minimum level]` |

### 暂存与导出

POST 请求体为 JSON，未知字段会报错。`note` 会记入历史。

| 方法与路径 | 主要字段 | 说明 |
|---|---|---|
| GET `/staging/status` | `limit` | 已暂存的文件与最近操作 |
| GET `/staging/diff` | `path` `limit` `offset` | 与原 PVF 的差异 |
| GET `/staging/validate` | | 导出前检查 |
| POST `/stage/edit` | `path` `text` | 替换整个文件，或新建未注册的文件 |
| POST `/stage/patch-fields` | `path` `patches` | 设置、添加或删除脚本中的段 |
| POST `/stage/patch-lst` | `lst_path` `ops` | 修改 `.lst` 注册项 |
| POST `/stage/delete` | `path` | 删除文件 |
| POST `/stage/create-item` | `registry` `path` `code` `name` `template_path` 或 `script_text` | 新建条目并注册 |
| POST `/stage/clone-item` | `source` `code` `path` `name` `patches` | 复制条目 |
| POST `/stage/fork-asset` | 见 OpenAPI | 为单个条目复制一份共享资源 |
| POST `/stage/batch` | `query` 或 `paths`，`patches` 或 `find` `replace`，`dry_run` | 批量修改，全部成功或全部不改 |
| POST `/staging/rollback` | `path`、`op_id` 或 `all` | 撤销文件、单次操作或全部 |
| POST `/repack` | `out_path` `overwrite` `backup` | 导出到服务器上的绝对路径，需要 `--allow-repack` |

`.ani` 的 `#PVF_File` 文本会编码成客户端使用的二进制 ani：

- 未知标签、缺少参数、数值越界，或 `[FRAME MAX]` 与实际帧数不符都会报错，不会暂存。每帧必须有 `[IMAGE]` 和 `[IMAGE POS]`。
- 已有的二进制 ani 可以读出文本，改完再整份提交。少数文件的文本不完整（例如同一帧里重复保存了同一属性），读取结果的 `note` 会说明原因，这类文件只读。
- 原 PVF 中本来就是脚本格式的 ani，编辑后仍是脚本格式。要改成二进制，先删除该文件，再提交文本新建。
- `/staging/validate` 会把新增的或由二进制变成的脚本格式 ani 报为错误 `ani_format`。

护栏拒绝修改时返回 422，例如删除仍被引用的文件，或整体替换时丢失了段。`details` 说明原因，可能包含引用列表与替代方案。如果其中有 `ack`，确认影响后把它加入同一请求再发送一次即可。

### 瘦身分析

| 路径 | 参数 | 说明 |
|---|---|---|
| `/slim/pvf` | `tier` `limit` `offset` | 未引用的文件、失效注册项与多余字符串 |
| `/slim/client` | `whitelist` `limit` `offset` | 对比 PVF 引用与客户端贴图；`whitelist` 是服务器上的文件路径 |

两个接口都只分析，不修改任何文件。在完整的 PVF 上可能需要较长时间，期间其他请求会等待。

### Python 示例

```python
import json
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import Request, urlopen

BASE = "http://127.0.0.1:27810/api/v1"
TOKEN = ""  # 设置了 --token 时填写

def call(endpoint, body=None, **params):
    url = f"{BASE}{endpoint}?{urlencode(params)}"
    data = None if body is None else json.dumps(body).encode()
    req = Request(url, data, {"Content-Type": "application/json", "X-API-Key": TOKEN})
    try:
        raw = urlopen(req).read()
    except HTTPError as e:
        err = json.load(e)
        raise SystemExit(f"{err['code']}: {err['error']}")
    return json.loads(raw)["data"]

item = call("/search", q="无影剑", category="equipment", limit=1)["items"][0]
call("/stage/patch-fields", {
    "path": item["path"],
    "patches": [{"section": "[minimum level]", "ints": [60]}],
    "note": "降低使用等级",
})
print(call("/staging/diff", path=item["path"])["diffs"][0]["unified"])
```

### JavaScript 示例

```js
const base = "http://127.0.0.1:27810/api/v1";
const headers = { Authorization: "Bearer " + token }; // 未设置令牌时可省略

const res = await fetch(`${base}/search?${new URLSearchParams({ q: "无影剑", limit: 20 })}`, { headers });
const { ok, data, error } = await res.json();
if (!ok) throw new Error(error);

for (const item of data.items) {
  const icon = await fetch(`${base}/icon?${new URLSearchParams({ file: item.path })}`, { headers });
  if (!icon.ok) continue; // 没有图标或未配置客户端
  const img = new Image();
  img.src = URL.createObjectURL(await icon.blob());
  document.body.append(img, `${item.code} ${item.name}`);
}
```

页面不在本机来源上时，需要用 `--allow-origin https://example.com`，或在桌面端填写「CORS 允许来源」。

## pvfUtility 兼容接口

### 迁移

把插件中的 IP 与端口改为 PvfForge 的地址（默认 `127.0.0.1:27810`）即可，路径保持不变。原版拼写 `/Api/PvfUtiltiy/` 与正确拼写 `/Api/PvfUtility/` 都可以使用，路径、接口名和查询参数名都不区分大小写。

返回格式与 pvfUtility 相同：

```json
{"Data":"2023.3.9.1","IsError":false,"Msg":null,"ErrorId":0}
```

操作失败时 HTTP 状态仍为 200，`IsError` 为 `true`，`Msg` 是原因。令牌错误、只读、未知接口等返回对应的 4xx 状态，响应体格式不变。

### 接口

| 方法 | 接口 | 参数或请求体 | `Data` |
|---|---|---|---|
| GET | `getVersion` | | `"2023.3.9.1"` |
| GET | `GetPvfPackFilePath` | | PVF 文件路径 |
| GET | `getPvfRootDirectory` | | 顶层目录名 |
| GET | `GetAllLstFileList` | | 全部 `.lst` 路径 |
| GET | `GetFileList` | `dirName` `returnType` `fileType` | `returnType=1` 为数组，`0` 为换行分隔的文本 |
| GET | `FileIsExists` `folderExists` | `filePath` | `null`；不存在时 `IsError` 为 `true` |
| GET | `GetFileContent` | `filePath` `encodingType` | 文件文本 |
| POST | `GetFileContents` | `{"FileList":[],"EncodingType":null}` | `{"FileContentData":{路径:文本}}` |
| GET | `getFileData` | `filePath` | 脚本的段落树 |
| GET | `GetItemInfo` | `filePath` | `{"ItemName","ItemCode"}` |
| POST | `GetItemInfos` | `["路径"]` | 按路径索引的上述对象 |
| GET | `ItemCodeToFileInfo` | `lstNames` `itemCode` | `{"FilePath","ItemName"}` |
| POST | `ItemCodesToFileInfos` | `{"lstNames":[],"ItemCodes":[]}` | `{"Infos":{代码:{...}}}` |
| POST | `FileListToLstRows` | `["路径"]` | `{lst路径:{代码:相对路径}}` |
| GET | `getLstFileInfo` | `filePath` | 按代码索引的注册项 |
| GET | `getStringTable` | | 字符串表 |
| GET | `getFileIcon` | `filePath` | `data:image/png;base64,...` |
| POST | `filesToIconBase64` | `["路径"]` | `{路径:base64}` |
| POST | `SearchPvf` | `{"SearchFolder","Keyword","FileTypesString","Type","UseRegularExpression","IsStartMatch"}` | 匹配的路径；`Type` 为 `0` 搜文件名，`1` 搜内容 |
| POST | `ImportFile` | `filePath`，请求体为文本或 JSON 字符串 | `null` |
| POST | `ImportFiles` | `[{"FilePath","FileContent"}]` | 失败的路径 |
| GET、POST | `DeleteFile` | `filePath` | `null` |
| POST | `DeleteFiles` | `["路径"]` | 不存在或未删除的路径 |
| GET | `SaveAsPvfFile` | `filePath` | `null`；需要 `--allow-repack` |
| GET | `GetActiveDocumentFilePath` | | 正在编辑的文件 |
| GET | `GetTreeListFocusedFilePath` `GetSearchPanelTreeListFocusedFilePath` | | 选中的文件 |
| GET | `GetTreeSelectedFiles` `GetSearchPanelSelectedFiles` | | 选中的文件列表 |
| GET | `goToTreeListNode` | `filePath` `openTextDocument` | 在界面中定位文件 |

### 与 pvfUtility 的差异

- `ImportFile`、`ImportFiles`、`DeleteFile` 与 `DeleteFiles` 只修改暂存区，在桌面端「变更打包」中检查后再导出。
- 语法错误和高风险修改会被拒绝。提示中给出确认码时，可以加上查询参数 `ack=确认码` 重试。
- `ImportFiles` 与 `DeleteFiles` 中只要有一个文件被护栏拒绝，整批都不会执行。`DeleteFiles` 会跳过不存在的文件。
- `SaveAsPvfFile` 不能覆盖当前打开的 PVF。目标 `.pvf` 已存在时会先备份再替换。
- `GetFileContents`、`GetItemInfos` 与 `filesToIconBase64` 会略过无法读取的文件，并在 `Msg` 中列出，`IsError` 仍为 `false`。
- `UseCompatibleDecompiler` 被忽略，始终使用 PvfForge 的反编译格式。
- 用 `pvfforge serve` 启动时没有界面，界面相关的接口返回空字符串或空数组。
