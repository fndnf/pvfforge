# `.pvfpkg.zip` 资源包规范（Format v1）

`.pvfpkg.zip` 是 PvfForge 用于**打包分享与智能导入** DNF `Script.pvf` 模组素材（装备、套装、APC、礼盒/魔盒、怪物、技能、NUT 特效与配套客户端贴图）的开放归档格式。

---

## 设计目标

1. **纯文本可审阅、跨端零乱码**：包内所有 PVF 脚本统一以 **UTF-8 明文 `#PVF_File`** 存放，导出时自动展开本地化 `<idx::key>` 字符串引用；导入时再按目标 PVF 的实际编码（Big5/GBK/CP949/SJIS/UTF-8）严格编译与校验；其中 `.ani` 文本编码成客户端使用的二进制 ani，无法准确编码时导入报错。
2. **禁止直接覆盖 `.lst` 与 `stringtable.bin`**：所有注册关系声明在 `manifest.json` 的 `entries` 中，由导入引擎与目标 PVF 的 `.lst` 安全合并。
3. **整包联动 ID 重映射（Smart Remap）**：遇到 ID 冲突时（自动识别 `equipment`/`stackable` 共享 ID 池），引擎不仅为冲突条目分配空闲 Code、避免路径覆盖，还会自动沿着类型化引用规则改写包内交叉引用：
   - 礼盒/魔盒：`[package data]`、`[package data selection]`、`[package data include usable period]`、`[random list]`
   - 装备特效：`[appendage]`、`[appendage index]`、`[passive object]`、`[passive object index]`、`[creature]`、`[summon monster]`、`[summon apc]`
   - 套装：`[set item]`、`[set item master]`
   - APC 人偶：`[summon apc]`、`[ai character]`、`[party member]`、`.aic` 内的 `[equipment]` 与 `[limit passiveobject]`
4. **声明式文本补丁（NUT 挂载点安全）**：公共脚本（如 `sqr/loadstate.nut`）通过 `text_patches` 以带标记块（`// [begin pvfpkg:<id>]` ... `// [end pvfpkg:<id>]`）方式幂等注入，避免整文件覆盖。
5. **原子事务与一键回滚**：整包导入作为单个暂存区事务（`import_package`）提交，支持 `--dry-run` 预检与 `rollback --op <op_id>` 一键完全卸载。
6. **客户端贴图隔离**：包内附带的 `.img` 资源不会破坏原版 `ImagePacks2` NPK，导入时可按需导出为独立的增量补丁 `.npk`。

---

## 归档目录结构

```text
my-mod.pvfpkg.zip
├── manifest.json                         # 必需：包元信息、注册表声明、校验和与文本补丁
├── pvf/                                  # PVF 虚拟路径映射（明文 UTF-8 脚本或二进制文件）
│   ├── stackable/hero_box.stk
│   ├── equipment/weapon/hero_sword.equ
│   ├── appendage/custom/slash.apd
│   └── sqr/custom/hero_fx.nut
└── client/                               # 可选：配套客户端资源（如 .img 贴图）
    └── sprite/item/weapon/hero_sword.img
```

---

## `manifest.json` 字段说明

```json
{
  "format_version": 1,
  "id": "hero-box",
  "name": "勇者禮盒",
  "version": "1.0.0",
  "category": "giftbox",
  "author": "modder",
  "description": "内含自定义武器、特效与配套贴图的礼盒包",
  "tags": ["giftbox", "weapon"],
  "source_encoding": "tw",
  "roots": ["stackable/hero_box.stk"],
  "entries": [
    {
      "registry": "stackable",
      "lst_path": "stackable/stackable.lst",
      "code": 10001,
      "path": "stackable/hero_box.stk",
      "name": "勇者禮盒",
      "category": "stackable"
    }
  ],
  "files": [
    {
      "path": "stackable/hero_box.stk",
      "format": "script",
      "sha256": "...",
      "size": 248
    }
  ],
  "text_patches": [
    {
      "path": "sqr/loadstate.nut",
      "mode": "append",
      "content": "sq_RunScript(\"custom/hero_fx.nut\");",
      "note": "注册自定义武器特效脚本"
    }
  ],
  "client_assets": [
    {
      "path": "sprite/item/weapon/hero_sword.img",
      "kind": "img",
      "sha256": "...",
      "size": 4096
    }
  ],
  "required_client_images": ["item/weapon/hero_sword.img"],
  "required_client_sounds": []
}
```

### `files[].format` 取值
- `script`：UTF-8 `#PVF_File` 文本脚本，导入时按目标 PVF 编码编译为 5 字节 token 并执行引用重映射。
- `text`：UTF-8 纯文本文件（如 `.nut` / `.str` / `.txt`），导入时按目标 PVF 编码严格转码。
- `binary`：原始二进制文件，导入时原样拷贝。

---

## CLI 与 MCP 使用方式

### 1. 导出打包（自动抓取依赖、子物品、特效与可选客户端贴图）

```bash
# 导出一个礼盒（自动把礼盒内装备、特效 .apd/.ani 全部打包）
pvfforge pkg export stackable/hero_box.stk \
  --pvf Script.pvf \
  --client ImagePacks2 \
  --bundle-client \
  --author "modder" \
  --out hero-box.pvfpkg.zip

# 导出一个 APC 人偶召唤物（自动带出 .aic、ai/*.ai、key/*.key 与穿戴装备）
pvfforge pkg export stackable/summon_hero.stk \
  --pvf Script.pvf \
  --out hero-apc.pvfpkg.zip
```

### 2. 检查与校验包内容（无需加载 PVF）

```bash
pvfforge pkg inspect hero-box.pvfpkg.zip
```

### 3. 预检并智能导入（含自动改 ID 与客户端补丁导出）

```bash
# 先 dry-run 预检：查看冲突重分配、自动改写的引用、缺失外部引用与 Diff
pvfforge pkg import hero-box.pvfpkg.zip --pvf Target.pvf --dry-run

# 正式导入到暂存区，同时将附带贴图导出为独立客户端补丁 NPK
pvfforge pkg import hero-box.pvfpkg.zip \
  --pvf Target.pvf \
  --client-patch-out "ImagePacks2/!patch_hero_box.npk"

# 如需指定某个条目的目标 Code
pvfforge pkg import hero-box.pvfpkg.zip \
  --pvf Target.pvf \
  --code "equipment:10002=88001"

# 导入后不满意，按返回的 Operation ID 一键回滚
pvfforge rollback --op op-0001 --pvf Target.pvf
```

### 4. MCP 工具（AI Agent 原生可用）
- `pvf_pkg_inspect`：读取并校验 `.pvfpkg.zip` 清单、条目、脚本风险与所需客户端资源。
- `pvf_pkg_export`：从当前工作区一键导出 `.pvfpkg.zip`。
- `pvf_pkg_import`：带 `dry_run` 预检、冲突重映射、跨引用自动改写与事务回滚的智能导入。

---

## 去中心化素材商店（静态 `index.json` 订阅源）

PvfForge 采用类似 Homebrew Tap / Obsidian 插件源的**静态索引订阅源协议**：软件本体不内置游戏版权资源，任何人或团队只需把若干 `.pvfpkg.zip` 和一份 `index.json` 托管在 GitHub Releases、Gitee、静态对象存储或本地共享目录，即可作为商店订阅源使用。

### 1. 一键生成商店索引 `index.json`

```bash
pvfforge pkg index ./my-packages \
  --name "社区示例源" \
  --desc "装备、APC 与礼盒分享源" \
  --out ./my-packages/index.json
```

生成的 `index.json`（`format_version: 1`）包含每个包的元信息、SHA256 校验和、大小、`has_nut_scripts` / `has_client_assets` 标记与相对或绝对 `download_url`。

### 2. CLI 订阅源管理、搜索与安装

```bash
# 添加远程 index.json 源或本地素材包目录（纯目录无需 index.json 也可自动扫描）
pvfforge pkg source add https://example.com/pvf-store/index.json --name "社区源"
pvfforge pkg source add /path/to/local-packs --name "团队本地库"
pvfforge pkg source list

# 搜索已订阅源中的素材包
pvfforge pkg search 礼盒 --category giftbox

# 从订阅源下载、校验 SHA256 并智能导入（先 --dry-run 预检）
pvfforge pkg install hero-box --pvf Target.pvf --dry-run
pvfforge pkg install hero-box --pvf Target.pvf
```

### 3. 桌面端「素材商店」
点击顶部导航栏 **「素材商店」**：
- **素材浏览与导入**：搜索与按分类筛选已订阅源的装备、套装、APC、礼盒，或直接点 **「打开本地包…」** / **「导入散装目录…」**；选中后自动执行 Dry-Run 试装预检（展示自动避让的 ID、联动改写引用、缺失外部引用警告，默认开启 **「自动繁简转换适配编码」**），点击 **「确认导入到暂存区」**（或同时导出独立客户端补丁 `.npk`），随时可在 **「变更打包」** 页审查或一键回滚。
- **订阅源管理**：添加/启停/删除远程 `index.json` 链接或本地素材目录（持久化保存在 `config.json`）。
- **打包导出分享**：从当前打开的 PVF 中输入路径/编号（或一键填入当前浏览物品），自动抓取依赖并打包为 `.pvfpkg.zip`。

---

## 散装社区资源包（野包）识别与 AI Agent 协同

对于从论坛/网盘下载的无 `manifest.json` 散装目录或压缩包（常含中文外层目录、`说明.txt`、GBK 简体脚本、`//` 注释、散装 `.npk`）：

- **AI Agent 协同（推荐处理复杂野包）**：
  1. Agent 调用 `pvf_guide("package")` 获取标准导入流程。
  2. 调用 `pvf_pkg_from_loose(input_path="...")` 只读扫描，一次性拿到解码后的 `说明.txt`、推断的 PVF 路径、解析出的 `.lst` 代码片段、`.npk` 内贴图列表与歧义清单。
  3. Agent 结合 `说明.txt` 补齐 `file_overrides`、`entries` 和 `text_patches`（如 `sqr/loadstate.nut` 挂载行），再调用 `pvf_pkg_from_loose(..., out_path="...")` 转成标准 `.pvfpkg.zip`。
  4. 调用 `pvf_pkg_import(..., dry_run=true, auto_convert_zh=true)` 预检后一键导入。
- **命令行快捷转换**：
  ```bash
  pvfforge pkg scan-loose ./某某魔剑补丁.zip
  pvfforge pkg pack-loose ./某某魔剑补丁.zip --out mojian.pvfpkg.zip
  pvfforge pkg import mojian.pvfpkg.zip --pvf Script.pvf --convert-zh --dry-run
  ```
