---
kb_id: "doc_2_0131"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "SKILL"
author: ""
pub_time: ""
views: 0
replies: 0
---

---
name: pvfUtility
description: "DNF / DFO 私服 PVF 修改专家。用于读写与修改 PVF（script.pvf）内的装备 .equ、消耗品 .stk、技能 .skl、怪物 .mob、NPC .npc、商店 .shp、地图 .map、任务 .que、职业脚本 .nut、特效对象 .obj、行为脚本 .act、伤害判定 .atk、索引 .lst 等文件。覆盖：按名称或物品码定位文件、读取结构化字段、修改属性/伤害/掉落/商店/技能参数、写回并保存 PVF；以及复杂场景——Squirrel 技能脚本（状态机/攻击信息/AP 附加对象）、nut 自定义 UI 与按钮、obj/act/atk 特效三件套、装备与套装整套创建、触发特效装配、中文乱码诊断与恢复。提供双通道工具链：MCP 连接器 pvf-mcp，或直连 pvfUtility WebApi 的 PowerShell 脚本（含备份、计划记录、导入保存、校验脚本）。触发词：PVF、pvf、装备修改、技能修改、怪物修改、掉落修改、NPC商店、DNF改档、pvfUtility、pvf-mcp、物品代码、nut 脚本、nut窗口、nut按钮、obj、act、equ/stk/mob/npc/shp/nut 文件、装备套装创建、PVF 乱码、PVF 备份。"
description_zh: "PVF 修改专家：DNF 私服 script.pvf 的搜索、读取、修改与写回，含字段词典、社区经验库、装备套装创建流程与 MCP/PowerShell 双通道工具链"
description_en: "PVF modding expert for DNF/DFO private servers — search, read, modify and write back script.pvf"
version: 2.0.4
category: Game Modding
display_name: "PVF 修改专家"
display_name_en: "PVF Modding Expert"
visibility: "private"
metadata:
  author: "白泽（上游 pvf-utility-operator）"
  contact: "QQ244660944"
  group: "QQ群号662667921"
  maintainer: "白泽"
  version: "2026.11.16"
  updated_at: "2026-11-16"
  upstream: "pvf-utility-operator 2026.05.06"
---

# PVF 修改专家

DNF（地下城与勇士）客户端资源包 `script.pvf` 的修改。所有内容以**先读后写**为铁律。

本 skill 合并了两条能力线：

- **知识线（本 skill 原有）**——PVF 目录结构、字段词典、nut/obj/技能数据总线等**游戏系统语义**，用于判断「这个字段是什么、这个段该长什么样」。
- **操作线（并入上游 pvf-utility-operator 2026.05.06）**——pvfUtility WebApi 的**端点契约、备份/计划/导入保存/校验纪律、中文编码安全**，用于保证「这次改动不会损坏 PVF」。

两条线缺一不可：知识线告诉你改什么，操作线保证改得下去、活得下来。

## ⚠️ 使用前声明（必须告知用户）

**在动手做任何写入类修改之前，必须先把下面这段话原样告知用户，得到确认后再继续。** 只读操作（读取、搜索、查看字段）不需要。

> **修改前须知**
> 1. 使用本 SKILL 修改 PVF 前，请**自行**做好 PVF 备份（本 SKILL 不代做备份）。
> 2. 本 SKILL 采集网络公开资料编制，不保证百分之百正确，AI 修改仅供参考。

配套动作（说声明的同时就做，不要等用户提醒）：

- **不代备份**：**不要**主动复制、打包或另存 PVF 备份，**不要**在改前跑 `New-PvfBackup.ps1`。用户已明确说明备份由他自己做（详见铁律 18）。只在声明里提醒他先备份。
- **直连固定地址**：需要修改 PVF 时，默认连 `http://127.0.0.1:27000`，不用问、不用探测（详见铁律 17）。
- **另存不覆盖**：`save_pvf` 一律带 `output_path` 另存成新文件，绝不直接覆盖用户正在用的 PVF。
- **不擅自封包**：改完停在「已导入、未保存」，读回核对后向用户汇报；**用户明确说了保存才落盘**。`SaveAsPvfFile` 是整包写盘，脏缓冲区会一起写进去（详见铁律 16）。
- **保留回退路径**：说明回退靠**用户自己的备份**完成（备份路径由他掌握，不必问他；他主动给了才记录），以及改完的产物在哪。

## 铁律（不可违反）

1. **先读后写。** 任何写入前必须先 `get_file_data` / `get_file_content` 读出真实样本，禁止凭记忆或词典臆造字段。
2. **先声明、再改。** 写入类操作前先向用户输出「使用前声明」（见上节）；**备份由用户自行负责，不要代做**（铁律 18）。`save_pvf` 用 `output_path` 另存，不覆盖原文件。
3. **写不等于保存。** `import_file` / `delete_file` 只改内存中的 PVF，必须再调 `save_pvf` 才落盘。
4. **词典仅供参考。** 社区批注状态为「需验证」，写入前必须在目标 PVF 中复核同类样本。
5. **改完读回。** 写入后重新 `get_file_data` 确认字段值正确。
6. **`.lst` 是高危区。** 物品代码↔路径索引，路径写错、结尾多/少换行都会导致服务端起不来。改完必须检查结尾换行。
7. **拿不准就问。** 涉及删文件、批量改、改 `.lst`、改服务端相关文件时，先向用户确认。
8. **结构化回写前先自检。** 走「改 JSON → serialize」之前必调 `check_serialize_roundtrip`；不一致就改用原文替换法。
9. **客户端与服务端是两份 PVF。** 涉及掉落/交易/伤害结算/新增实体的改动要双端都换，且**服务端那份必须是未加密 PVF**（加密版会让服务端起不来）。
10. **说明文字里的百分号写 `%%`。** 实测 `有5%%的几率` 才显示成 `5%`，单写 `%` 会被吞。
11. **不发明 PVF 词条。** 段名、状态名、对象 ID、技能 ID、元素名、参数形状，一律从当前 PVF 的可用样本抄，不靠记忆。
12. **新增段要走「段来源闸门」。** 模板里没有的段（顶级段/嵌套段/参数形状），必须先在同槽位/同族的现存样本里找到证据，记下源文件路径、段形状、兼容性理由，才允许加；找不到就不加。
13. **导入成功 ≠ 存对了。** `ImportFile` 可能返回 `IsError=false` 却把中文存成乱码。含中文的改动**必须读回逐字节比对**，不一致就重导，不要保存。
14. **不要手改 `stringtable.bin`。** 改脚本/注册表文件，让 pvfUtility 在导入保存时自己重建。
15. **不写死本机绝对路径。** 外部可执行文件、PVF、备份、工作区路径必须来自用户、WebApi 发现、运行中的进程或本地搜索。
16. **不许擅自封包用户打开的 PVF。** 用户没有在**当轮明确要求落盘**时，禁止调用 `save_pvf` / `SaveAsPvfFile` / `Save-PvfFile.ps1` 对用户当前开着的 PVF 保存。改完先读回、汇报改了什么，把「是否保存」交给用户决定。
    - 原因：`SaveAsPvfFile` 是**整包写盘**，不是只写你改过的那一个文件。包里任何一个脏缓冲区都会跟着落盘。
    - 真实事故：`.map` 被 `ImportFile` 误当纯文本解析后，缓冲区里只剩一行一个 token 的裸列表；此时一次「顺手保存」就会把整张地图写废。这类损坏不会报错，导入始终返回 `IsError=false`。
    - 判断标准：只有用户说「保存 / 写进去 / 落盘 / 改完就行」这类口令，才算授权；「帮我改一下」不等于授权落盘。
17. **默认直连 `http://127.0.0.1:27000`。** 需要修改 PVF 时直接用这个地址，**不要**每轮再去探测端口、翻配置、找进程参数或反问用户。
    - 触发条件：只有用户明确说「端口变了 / 换了端口 / 不是 27000 / 端口是 XXXX」时才改，并以他当轮给出的值为准；该值只在当轮有效，下一轮回到 27000，除非他再次说明。
    - 连不上时的正确动作：先报「27000 连不上」，再让用户确认 pvfUtility 是否启动、PVF 是否已加载、端口是否被改过——**不要**自己换端口去试。
18. **备份由用户自己负责，不要代做。** 用户明确说明「备份我自己会搞」，因此**禁止**主动复制 / 打包 / 另存 PVF 备份，**禁止**在写入前跑 `New-PvfBackup.ps1`。这条优先级高于上游 skill 遗留的「先备份」流程。
    - 仍需做的：在「使用前声明」里提醒他自己先备份；汇报时明说「本次未代做备份」。
    - 唯一例外：用户当轮明确说「帮我备份 / 备份一下 / 先备个份」，才执行并在汇报中给出路径。
    - 与铁律 16 的分工：16 管「别擅自**保存**（改盘）」，18 管「别擅自**备份**（动备份目录）」。合起来 = 用户没发话时，既不动封包也不动备份目录。
19. **改完自动清理临时文件。** 每轮任务汇报完成后，清掉**本轮自己创建**的临时产物，不留垃圾。
    - **清什么**：本轮为构造改版、比对、回读、批量抓取而写的临时文件与目录——`%TEMP%\<任务名>\`、`/tmp/<任务名>/`、`*.new.*`、`*_readback.*`、批量下载的 `.act`/`.map`/`.obj` 缓存、导出的中间 JSON。
    - **不清什么**：① 用户自己的任何文件；② PVF 封包与用户的备份目录；③ **显式归档的改动前后对照件**（如 `_blacksmoke_fixA_20261029/`）与 `pvf-plans/` 计划记录——这些是留证据用的，**不属于临时文件**；④ 用户明确说「留着」的任何东西。
    - **安全要求**：只删本轮自己创建的**精确路径**，禁止用通配符递归清目录；先列出待删清单再删；删不掉就如实报告，不要静默跳过。
    - **顺序**：先汇报结果与归档路径，**再**清理——避免刚告诉用户「文件在哪」就把它删了。
    - 汇报末尾用一行说明清掉了什么、留了什么。
20. **写 `.qst` 任务必须逐段闭合、数字必须用 tab 分隔。** 每个带内容的 `[段名]` 都要有配对的 `[/段名]`；`[reward selection int data]` **即使没有可选奖励也必须写成空段**（开标签 + 空行 + 闭标签），漏了会把后面的 `[name]` / `[event]` 吞掉，任务在游戏里不生效而 PVF 导入保存都不报错。段内多个数字（`[level]`、`[int data]`、`[reward int data]`）必须是 tab，`1<TAB>85` 粘成 `185` 同样废掉任务。模板、自检清单与编号对应见 `知识库/教程/【07】任务修改/11401_任务段成对闭合与tab分隔-写任务必查.md`。
21. **同一个 `[段名]` 写了两遍时，只有最后一段生效。** PVF 的段没有闭合标签，客户端解析是「后写覆盖先写」，前面几段全部被忽略 —— 改它们等于没改。
    - 实测（2026-11-20）：异界史诗套装 2400150~2400154 的 `.equ` 里有两段 `[need material]`，界面/预览按第一段显示、游戏按第二段扣材料；照第一段改成「450 个特级邪念结晶」后，编辑器显示已改，进游戏兑换条件毫无变化。
    - 动手前先数：读出的全文里该段出现几次。
    - 出现 ≥2 次时不要只改其中一段：**把同名段全部删掉、只写一段**；pvfUtility 里有 `pvf_set_shop_terms`（兑换材料）和 `pvf_bulk_set_section`（任意段批量），都会自动去重。
    - 改完读回：目标段必须只剩一段，且值就是目标值。
22. **组队 / 通关类任务：`[sub type] 5` + `[int data]` 只能一行、只能一个副本。** 改「组队通关」必须同时满足：`[type] [condition under clear]`、`[sub type] 5`、`[int data]` **单行三列** `副本ID<TAB>难度<TAB>人数`、人数 ≥ `2`。
    - **一个任务只能写一个副本。** 想覆盖 A/B/C 三张图就必须**拆成三个任务文件**（各自注册进 `quest.lst`），多行 `[int data]` 不是"多副本写法"，而是直接让任务表加载失败 —— 实测进游戏 `Loading Quests Fail`，整张任务表全废。
    - 难度码 `-1` 不限 / `0` 普通 / `1` 冒险 / `2` 勇士 / `3` 王者，**没有 4**，「王者及以上」只能写 `3`。
    - `[dungeon info]` **不是必需**（官方 `achievement_49_title.qst` 就没有），别为"保险"补；`[sub type] 6` 只认两列，别塞三列。
    - 改完先**只应用一条**、保存封包、进游戏确认任务表能加载，再批量 —— 格式错时一次全应用等于一次全炸。
    - 完整结构、拆分流程、奖励平分、排查顺序见 `references/quest-party.md`。
23. **掉落类改动先认清表结构，再谈数字。** 两张表机制完全不同，照文档猜列义一定翻车：
    - `etc/worlddrop.etc` 是**按等级分段**的：同一个物品代码可能在十几个等级段里各有一条（实测「50代币券礼盒」散布 20 段）。只改搜索命中的那一段 = 游戏里照样掉。动手前先数该物品代码在全文件出现几次，逐段删/改，改完读回确认 0 处残留。
    - `etc/independent_drop.etc` 一条 **17 列**，第 4~8 列是**五个难度的掉率**（普通 / 冒险 / 勇士 / 王者 / 英雄，百万制 `1000000` = 100%），第 9~12 列是**组队人数**维度而**不是等级**（2026-11-20 被用户当场纠正）。「英雄级保底」= 只把该行**第 8 列** `0` 改 `1000000`，不加行、不动其它列（2026-12-03 三条实测 applied）。
    - 「打冒险只掉 15 个」不是在一行里塞 15，而是**同一难度写多行、每行数量 1、只在本难度给满率、其他难度率写 0**（该写法当时仍被否，属待验证，见 `references/world-content.md` 掉落节）。
    - 列义一律从**目标文件里已经生效的行**反推，教程 10373 自己都写着「我猜测」。
24. **上一轮自己改过的段，这一轮不能再用旧 find。** 应用失败报「当前文件里找不到这段原文」= 手里的 find/target 还是改动前的文本（典型场景：用户说「继续」，同一段上一轮已应用）。正确动作是**重新读文件、重新取原文**再提议，不要拿旧文本反复重试，也不要退回「整段重写」。
25. **批处理「替换文本」多行内容不要手打，从目标文件里复制，并核对 tab 箭头。** 这一页是正则替换（`Regex.Escape` 后逐字比对），行首缩进差一层、行内 tab 变空格就整批 0 命中；客户端 2026-11-21 起对多行内容自动回退到容错块匹配（忽略缩进、空白归一、容忍制表符被吞），并把未匹配原因写进完成通知。但**替换内容仍原样落盘** —— 替换框里 tab 丢了不会报错，会把 `编号<TAB>数量` 写成粘连数字。编辑器里 `→` 表示 tab，箭头少了就是丢了；只改某一段内部几行时用本页签，整段结构改造（如统一 `[emancipate]` 配方）改用「特征替换」页签，填起始 `[emancipate]` / 结束 `[/emancipate]`，按关键字整段覆盖，不受缩进影响。
26. **改 `.apd` / `.obj` / `.act` / `.atk` 前必须先查引用 —— 它们是共享资源。** 一个 apd 常被几十件装备、卡片、宠物引用；一个 obj 同时被装备和技能 nut 引用。直接改内容会同时改掉**所有**引用者，而 PVF 导入、保存、客户端加载**都不报错**，等玩家换装备才发现。引用数 ≥2（或文件是 `appendage/stat/`、`skill_level*/`、`green*`、`shared_passive_object/` 这类通用件）时**不许就地改**：复制原内容 → 新建同名带后缀的文件 → 在对应 lst 末尾**追加**一条 `<新编号><TAB>\`路径\``（⚠️ `pvf_patch_lst` 只能改**已有** id，新增条目要用 `pvf_propose_edit` 追加，并保证结尾换行）→ 只把目标装备的编号改成新号，原文件一字节不动。查引用用 `pvf_find_references`（`truncated: true` 时不能下"没人引用"的结论）。完整流程与判定表见 `references/shared-assets.md`。
27. **装备 / 时装 / 道具 / 宠物的词条不一定写在文件本体。** 显示词条和实际效果分三层：本体 `[stat]`/`[attack info]`、`[appendage]` → `appendage/*.apd`、`[passive object]` → `passiveobject/*.obj`（+act/atk/ani），宠物还有 `[creature species]` → `.cre`。用户说「找不到这个属性」「改了没反应」时，先按引用链把 apd/obj 读出来再决定改哪一层；**绝对不要**在本体硬塞一个等价词条 —— 原 apd/obj 的效果还在，会变成双份叠加（伤害翻倍、移速加两次），比不改更难查。判定链见 `references/shared-assets.md` 第 6 节。
28. **改「全部等级」的数值，一次整段替换，不许拆成几十条逐行 replace。** 一个 `[level info]` 有 70 行就拆 70 条 find/replace（实测 `waveeye.skl`、`silverstream.skl` 各 70 条）有三个硬伤：同数值行会命中错行；前面应用后后面的 find 已是旧文本（= `stale`）；无法核对漏行。
    - 正解优先级：**整段替换**（读出含 `[/level info]` 的整段，本地按列算好，一次覆盖）> `pvf_bulk_set_section` 按段写入 > 分批，每批 ≤ 20 行且**每批重新读文件**。
    - **整段替换只换段内内容，段头段尾原样保留。** 把 `[dungeon]` 一起写进 replace 会导致两层 `[dungeon]`，编辑器与 `pvf_validate_file` 都不报错，游戏里该表读不到 —— 2026-11-21 一次写坏 11 个 `.skl`。
    - 同一文件条数 ≥ 20、或 reason 里开始出现「第 N 级」，就是机制错了，停下来换手段。
29. **强化技能（`*ex.skl`）与主技能的 `[level info]` 是两张独立表，改主技能必须同步。** 不改的话，技能本体按新数值算、「强化-XXX」还按旧数值算，同一技能两个伤害。
    - 用户说「复制粘贴 / 同步一下」= 把主技能**当前**的对应列抄到 `*ex.skl`；列数不一致时按列号对齐逐列覆盖，别整行照搬，对不上先问。
    - 改完一个职业要回头扫同目录所有 `*ex.skl`，漏一个就是「某个技能的强化版还是旧伤害」。实测 2026-11-21 女鬼剑主技能 60+ 个改完，补了 40+ 条同步。
    - **用户口语里的「特性强化」= `*ex.skl`**（2026-11-29 两次原话：「特性强化也要改」「记得改特性强化」）。听到这个词就直接按「主技能 + 同名 ex 文件一起改」处理，不要再问是哪张表。
30. **`.etc` 里按 `grade` / 品级索引的表段，键值是跨段全局唯一的。** 同一个 `grade` 出现在两段（`[avatar convert result]` 与 `[rare avatar convert result]` 都写 `1`）→ 服务端 `Loading Avatar Convert script` 报 `duplicate grade:1`，连锁 `Init Arad GameScriptManager Fail`，**整个服务端起不来**。
    - 改这类表前先列全文件所有段与它们的 grade，确认唯一（普通 1 < 特殊 2 < 稀有 3 的排序是实测口径）。
    - **同一段内部的 grade 也不许重复**。`[emblem compound result]` 每行 6 格，**第 1 格就是 grade**，不是权重、不是序号、不是概率。2026-11-28 有人把它当权重，为了压低白金掉率把 `3`、`4` 改成 `1`，段内出现三个 grade `1`，服务端 `Loading Emblem Compound script - [emblem compound result] duplicate grade:1 Fail` → 整个服务端起不来。**调整某品级的出现概率动概率列（第 3 / 5 格），第 1 格只许改号、不许重号**。
    - 同类文件：`etc/disjoint.etc`、`etc/emblemrenewal/*.etc` 这类「按职业 / 品级分段」的转换表。
    - 这类错误客户端完全正常，只有服务端启动日志能看出来 —— 改完 `.etc` 必须让用户重启服务端确认能起来。
31. **礼包「给多少」写在父礼包文件里，不在道具本体里。** 用户说「XX 礼包里的门票数量增加到 100」，要改的是**发这个道具的那个礼包 `.stk`** 的 `[etc]` 行（`道具代码<TAB>2800<TAB>数量`），不是道具自己的文件。
    - 2026-11-28 实测反例：想给「深渊派对门票礼包 8667」加到 100 张，改 `stackable/8667.stk` 的 `[booster info]` 抽取次数 `10 → 100`、给 `material_3330.stk` 补 `[stack limit] 20000`，**三条全被否**（`discarded`）。正解是改父礼包 `stackable/20210212/202102123.stk` 里 `8667 2800 1 → 100`、`3330 2800 5000 → 20000`，一次就过。
    - 判据：先问「这个道具是从哪来的」——从礼包来就改礼包；改道具本体的堆叠上限只影响背包能放多少，不影响一次开箱给几个。
    - 「抽取次数 / 概率 / 一次给几种」在道具自己的 `[booster info]`；「给几个 / 给哪些」在父礼包 `[etc]` 的固定条目或 `[booster selection]`。
32. **同一份数据常常存在多个副本，只改一份 = 没改。** 改任何装备 / 套装 / 技能词条之前，先按名称或编号把**同族文件**全搜一遍，确认改的是全部副本：
    - **男女双份**：`[gunner]` / `[at gunner]`、`[fighter]` / `[at fighter]`、`[mage]` / `[at mage]` —— `at` 前缀是**女角色**，同一件装备里两组词条各写一遍，只改男版则女角色面板不变。
    - **套装原版 + 升级版**：`equipment/character/partset/4choroset227.equ` 与 `equipment/1e4shenhua/character/partset/4choroset227.equ` 是两个独立文件（升级版另一套数值）。用户 2026-11-29 原话：「以上套装的改动，升级了的套装也要一并修改」。
    - 搜法：按文件基名（`4choroset227.equ`）全库搜路径；按装备名搜 `[name]`；道具按编号搜各 `.lst`。
    - 改完在汇报里点名「改了哪几个副本」，缺一个用户就会回来说「女角色/升级版没生效」。
33. **数据改了，说明文字必须同批改；说明本来就写错的，改文案不改数据。** 装备 / 套装的 `[basic explain]`（以及套装 `[parameter basic explain]`）是玩家唯一能看到的口径，数据动了文案不动，游戏里就是「面板显示与实际不符」。
    - 2026-11-29 一条改动里 4 处是纯文案同步（`rm` 只动说明行）；用户还明确指出既有文案写错了：`610540.equ` 写「增加 1000 点智力」，实际数据是**魔法攻击力** → 以数据为准把文案改成「魔法攻击力」，**不要**为了匹配文案去加智力词条。
    - 文案里的百分号写 `%%`（铁律 10）；删词条时对应的说明行要一起删，别留一行孤立的旧描述。
34. **宠物 / 佣人 / 坐骑「站错位置」只改 ani 的 `[IMAGE POS]`，并全帧、全同族一起改。**（2026-12-02 实测 559 条、返工 6 轮）
    - 只动 `[IMAGE POS]` 的 x / y：y 更负 = 上移，y 绝对值变小 = 下移；左右挪只改 x。**不要**去改 `[DAMAGE BOX]`、`[DELAY]`，大小是 `[IMAGE RATE]` 的事。
    - 1 个单位 = 1 像素：用户量出「差 83px」就按 83 加减，别自己换算。
    - 一个角色有站立 / 行走 / 攻击 / 待机多个 ani（如 `sray.ani`、`boss_stand.ani`、`boss_walk.ani`、`move.ani`），**只改一个 = 站着对、一动就飘**；开工先把同族文件列全，一次性全帧替换（原文替换法），改完确认 `[FRAME MAX]` 未变。
    - 判断偏高/偏低只认游戏里的脚底对比图，改完一轮必须让用户再看图；「只调了 Y 没动 X」是这类需求最常见的返工原因。细则见 `references/animation.md` §6.1。
35. **用户说「没看见应用提示」不是让你重写文件。**（2026-12-02 实测 31 条）
    - 正确顺序：① 读回确认上一轮是否已写入（比对关键词）；② 看客户端通知区；③ 确认没写才补。
    - **禁止**用 `find` 为空 + `replace` 填整份 `#PVF_File` 的写法去"再试一次"——那等于无条件覆盖，会把文件里已有、但不在你模板里的字段冲掉。
36. **批量改同类词条之前，先落一份「命中清单 + 原值」对照表。**（2026-11-29 实测）
    - 一条「把 X 词条改回原样」实际命中 **126 个 `.equ`**（男女两侧各一份），回滚时旧 find 已全部失效，只能按原值逐条还原。
    - 对照表放 `%TEMP%`，不写进工程；批量条数过大时拆小批、每批读回（同批 2 个文件连续 4 轮「写入编辑器失败」）。
37. **技能固伤改百分比不能只改技能文件（`.skl` / `.atk`）—— 实测不生效，还可能改变技能形态。**（2026-12-16 用户明确纠正）
    - 2026-12-11 曾把死亡墓碑 / 冥炎之卡洛 / 墓碑三绝阵等改成百分比（`.atk` 加 `[weapon damage apply] 1`、`.skl` `[level property]` 补 `%%`），用户进游戏测试后原话：「你这几个技能 改动是无效的 包括强化技能 我需要你读取参考 pvf 里 把技能还原掉 就是还原成原本的混伤」；2026-12-16 再次强调「不能只改技能文件 因为根本就是不生效的 甚至还会导致技能形态发生不可预料的变化」。12 条改动随后全部还原。
    - 因此：**遇到「固伤改百分比 / 百分比改固伤」，不要把「改 `.skl` 数值 + `.atk` 开关」当成可交付方案**；先告知不生效与形态风险，按参考 PVF 的原始混伤写法处理，或先问用户要不要另找真正生效的机制（**待验证**）。
    - 仅保留一条事实：`.skl` 的 `[level property]` 模板缺 `%%` 时，百分比数值会显示成裸数字（如 `4` 而非 `4%`）—— 这只管**显示**，不代表伤害按百分比结算。
38. **隐藏装备产出分清两个开关，都只改数值、不删文件。**（2026-12-11 / 12-14 实测）
    - `[creation rate]` 改 `0` = 隐藏深渊产出（本体保留）；`[creation rate] 150 → 75` = 深渊权重减半。用户提醒「罐子 / 独立掉落表 / 兑换也要一起查」—— 只改装备文件不够。
    - `[grade]` 改 `0` = 移出掉落等级段、暂时无法获取（装备仍可使用，用户原话「只是暂时无法获取 不是要删掉」）；实测 85→0、91→0 两批。
    - 辞典里显示的等级看 `etc/itemdictionary/(r)itemdictionary.etc` 的 **grade 列**（不是装备文件）；装备从 `equipment.lst` 注销时，图鉴对应行要同步删（先删 lst 后删图鉴，否则 4 连 `failed`）。
39. **带 `(r)` 前缀的同名文件是另一份内容。** `itemshop/equipmentshop7.shp` 与 `itemshop/(r)equipmentshop7.shp` 是两个商店，上架/下架/改价前先确认目标文件名带不带 `(r)`（2026-12-07 用户「上架错了」就是落到了 `(r)` 版）。商店的购买条件写在道具本体 `.stk`：金币 `[price]`、材料 `[need material]`；原文没有 `[price]` 段就在文件末尾补。
40. **世界地图按钮「隐藏」只关开关位，不删整行。** `worldmap/ui/*.ui` 里按钮行形如 `` `IDC_WORLDMAP_BUTTONn`<TAB>x<TAB>y<TAB>1 ``，末位 `1`=显示 / `0`=隐藏；用户原话「搞错 不是删除 是隐藏」，隐藏时按钮定义与副本条目全部保留。关闭某区域入口还要一起查 NPC `[move town]` 与地图 `[town movable area]` 传送口（2026-12-11 关闭克洛诺斯岛入口三处同改）。
41. **新建卡片 / 宝珠必须把 `[name]` 改成自己的名字，不许沿用模板原名。** 2026-12-14 抄模板新建卡片/宝珠后 `[name]` 仍是模板原文，用户问「为什么会乱码」；改成卡片名 / 宝珠名后 applied。新建时 `[explain]`、`[flavor text]` 等文案段也一并核对，别把模板原文带出去。
42. **用户说「把 X 也放进 Y 礼盒」= 改已有 Y 的随机池，不是新建 X 子礼盒。** 2026-12-14 原话「不是把传承单独做盒子 是吧 100 张图纸也放到欧皇随机礼盒里面 概率一样」——AI 先建了 4 个传承子礼盒被否，改成在 `900005521.stk` 随机池里按原权重（每项 1000）追加 100 张图纸后 applied。已有礼盒追加条目沿用原池权重，不要另起盒子。

## 工具链：双通道（MCP ↔ 直连 WebApi）

pvfUtility 的 HTTP API（默认 `http://127.0.0.1:27000`）是**唯一真源**，两条通道访问的是同一套端点。

| | **A 通道：MCP 连接器** | **B 通道：直连 WebApi（PowerShell）** |
| --- | --- | --- |
| 入口 | MCP 连接器 `pvf`（`pvf-mcp.exe`） | `Invoke-RestMethod` / 本 skill 的 PS1 脚本 |
| 配置 | `~/.workbuddy/mcp.json`，见 `references/pvf-mcp-setup.md` | 无需配置，脚本自带 UTF-8 处理 |
| 适合 | 日常读写、批量查询、结构化修改 | 编码修复、批量导入保存、备份、计划校验、离线自检 |
| 端点名风格 | 蛇形：`get_file_content`、`import_file`、`save_pvf` | 原样：`GetFileContent`、`ImportFile`、`SaveAsPvfFile` |
| 工具清单 | `references/mcp-tools.md`（26 个） | `references/webapi-endpoints.md` + `references/pvfUtilityWebApi-README.md` |

**选路规则**：

- 常规读写 → **A 通道**（工具直调，token 省）。
- 需要**计划记录 / 导入保存 / 改完自动校验 / 中文乱码诊断** → **B 通道**（脚本把这些步骤固化了）。备份脚本只在用户明确要求代备时才用（铁律 18）。
- **MCP 未连接或用户明确要求「不装东西」** → 直接走 B 通道，不要因为缺 MCP 就停工。
- 两条通道**不要混用同一批文件的写操作**：一次任务固定走一条通道，避免"半边已写内存半边没写"的错位。

### B 通道常用脚本

`<skill>` = 本 SKILL.md 所在目录（绝对路径 = SKILL.md 路径取父目录）。所有脚本都在 `<skill>/scripts/`，用法：

```powershell
powershell -ExecutionPolicy Bypass -File '<skill>/scripts/Start-PvfSession.ps1' -IncludeProcess
```

| 脚本 | 用途 |
| --- | --- |
| `scripts/Start-PvfSession.ps1` | 一次性只读报告：版本 + 活动 PVF + 进程命令行 + 根目录（+ 中文探针） |
| `scripts/Get-PvfActiveState.ps1` | 只读查活动 PVF 路径 |
| `scripts/Find-PvfItem.ps1` | 按关键词 / 物品码 / 内部路径找候选 |
| `scripts/New-PvfBackup.ps1` | 时间戳确定性备份（**仅用户当轮要求代备时才用**，铁律 18） |
| `scripts/Test-PvfChineseRead.ps1` | 中文读取诊断（区分"接口乱码"与"数据损坏"） |
| `scripts/Invoke-PvfApiUtf8.ps1` | UTF-8 安全的 GET/POST 包装器 |
| `scripts/Import-PvfFileUtf8.ps1` | 单文件导入（拒 BOM、往返校验、IsError 硬失败） |
| `scripts/Import-PvfFilesUtf8.ps1` | 多文件导入（走临时文件，避开命令行长度上限） |
| `scripts/Save-PvfFile.ps1` | 保存（路径与活动 PVF 不符则拒绝，除非显式 Save As） |
| `scripts/Test-PvfChangedFiles.ps1` | 改完后的读回/解析/注册表/编码/触发嵌套审计 |
| `scripts/Test-PvfPlanRecord.ps1` | 计划记录元数据与必备章节校验 |
| `scripts/Test-LocalPvfTextGuards.ps1` | 离线文本守卫回归（不碰 PVF） |
| `scripts/Test-SkillHealth.ps1` / `scripts/Test-SkillRelease.ps1` | 本 skill 自身的健康/发布门禁 |

**连接自检**：先调 `get_version` 与 `get_loaded_pvf_path`（A 通道）或 `Start-PvfSession.ps1`（B 通道）。两者都返回正常值才可继续。失败则检查 pvfUtility 是否启动、PVF 是否已加载、端口是否为 27000、MCP 连接器是否已「信任」启用。

> WebApi 控制器名多数端点都拼作 `PvfUtiltiy`（少一个 i），**照抄这个拼写**，除非端点明确写成 `PvfUtility`（如 `goToTreeListNode`）。

## 标准工作流

1. **启动或找到 `pvfUtility.exe`**——优先用运行中的进程或用户给的路径，不要假设安装位置；WebApi **固定用 `http://127.0.0.1:27000`**，不探测、不询问（铁律 17），只有用户当轮说端口变了才改。若文本/路径出现乱码，先看进程命令行，别急着判定数据损坏。
2. **确认活动 PVF**——`getVersion` + `GetPvfPackFilePath`。活动 PVF 不对就停下来让用户打开正确的包。中文疑似损坏时，先跑 `scripts/Test-PvfChineseRead.ps1`。
3. **定位目标**——`Find-PvfItem.ps1` 出候选，再用 `GetFileList` / `.lst` 注册表 / `ItemCodeToFileInfo` / `GetItemInfo` / `GetFileContent` / `getFileData` 交叉确认。中文名要靠代码、内部路径、`[name2]`、目录、图标或多个端点视图共同确认。
4. **计划与风险分级**——见下方「任务风险分级」。高危/关键任务必须落一份持久化计划。
5. **备份提醒（不代做）**——在声明里提醒用户自己备份，**不要**执行备份动作。若用户当轮要求代备，才用 `New-PvfBackup.ps1` 时间戳备份到用户认可的目录，并记录原路径与备份路径。
6. **保守编辑**——优先克隆同族同版本的可用文件，只改有界的段；保留段名、结束标签、反引号、制表符、参数个数、图标、动画层、`.lst` 路径风格。
   - 用**行级或有界块**编辑，避免宽泛的多行正则，除非已在当前文件上验证过匹配边界。
   - PowerShell 编辑时小心 PVF 反引号与替换反向引用：涉及段头或数值的替换，用显式重建、`${1}` 或 `MatchEvaluator`。
7. **导入与保存**——`ImportFile`/`ImportFiles` 用 UTF-8 请求体；`SaveAsPvfFile` 落盘。相关文件一起导入（成员 `.equ` + `.lst` + partset `.equ` + `etc/equipmentpartset.etc` + `.ptl`）。
   - **保存前闸门**：先读回逐个确认改对了，再问用户「是否落盘」。用户没明确说保存，就停在「已导入、未保存」并说明后续怎么保存。
   - `SaveAsPvfFile` 是**整包写盘**，不是单文件写。调用前必须确认包里没有其它脏缓冲区，尤其是本次误导入过的 `.map`。
   - 改 `.map` 前必须把行尾归一化为单 `\r\n` 再导入：`\r\r\n` 双回车会让 map 退化成纯文本，节名全丢，此时保存即毁图。
8. **保存后验证**——逐个改过的路径 `GetFileContent` 读回；高危注册表/特效文件再跑 `getFileData`；优先用 `scripts/Test-PvfChangedFiles.ps1` 做第一轮自动审计，再做任务级人工核验。
   - 验证**完整包围的特效块**，不只验一行。
   - 套装注册表：证明每个目标套装 ID 落在完整的 `[equipment part set] ... [/equipment part set]` 块内，且路径与成员数符合预期。
   - 视觉效果优先用 pvfUtility / 进游戏人工看；做不到就**如实报告局限**，不要声称已验证。
9. **记录与汇报**——更新计划记录（实际改动文件、保存结果、验证结果、注意事项、偏差、回滚路径）；最终输出必须分列：外部文件、用到的基线文件、PVF 内部路径、创建/改动装备时的物品代码映射、备份路径（**仅代做过备份才列路径；未代做就写「未代做备份，由用户自理」**）。复盘要简短，**流程本已覆盖时不要编造教训**。
10. **清理临时文件**——汇报完之后按铁律 19 清掉本轮临时产物：只删自己创建的精确路径，保留归档对照件、`pvf-plans/` 计划记录、用户备份与用户文件。汇报末尾一行说明「清掉了哪些、保留了什么」。

## 任务风险分级

| 级别 | 范围 | 要求 |
| --- | --- | --- |
| **低** | 精确单文件数值修改 / 已有段的文本中性格编辑 | 聊天里说清目标与回滚即可；保存后仍要验证 |
| **中** | 克隆装备、改描述/名称、单个新消耗品、小范围多段编辑 | 改动超过一个文件就用计划模板 |
| **高** | 装备/套装创建、套装注册、礼盒、`.lst` 注册表、触发/特效块、被动对象、AP、`.ptl`、中文密集注册表 | 持久化计划 + 提醒用户备份 + 存盘前审计 + 逐路径验证 |
| **关键** | 删除、批量导入、恢复/重试、编码恢复、大范围注册表重写 | 显式确认活动 PVF、确认用户已自行备份、持久化计划、存盘前审计、存盘后验证、回滚说明，一个都不能少 |

## 任务专项要点（并入上游的能力）

按任务类型对号入座。这些是**决策级硬约束**，细则见对应的 `references/`。

### 数值 / 小改已有物品

- 细则见 `references/webapi-safe-edit.md`；涉及中文再看 `references/webapi-encoding-recovery.md`。
- 保留原文件形状，只替换目标的有界段。
- 成对数值段（如 `[equipment physical attack]`）要确认结构化解析返回**预期的两个数值子节点**。

### 装备 / 套装创建

- 细则见 `references/generic-equipment-plan-template.md` + `references/webapi-equipment-set.md`。
- 克隆兼容模板，**不要从零手写 `.equ`**。
- `[attach type]` 默认 `[free]`；除非用户明确要求且当前 PVF 有证据支持，否则**省略 `[random option] 1`**。
- 职业专属装备要在**七个维度**证明职业契合：路径族、子/装备类型、物品组、图标与图像、音效、动画层、注册表路径。
- **物品编号是跨 `.lst` 的共享命名空间：选号前必须全表查重。** 只查你准备写入的那张表（例如只查 `stackable.lst`）**等于没查** —— 同一个号可能已经躺在 `equipment.lst`（含 `title` / `aura`）、`creature.lst` 等任何一张表里，而**同号就是同一个物品**。
  - 客户端 AI：调 `pvf_check_item_codes`（`codes` 数组或 `from`/`to` 闭区间），一次把所有候选号在全部注册表上过一遍。
  - WebApi 通道：逐表 `ItemCodeToFileInfo`，或 `getLstFileInfo` 拉全量在本地筛。
  - 查到冲突就把**新内容整体平移**到未占用号段，**绝对不要**改原装备的编号；平移后旧编号在角色背包 / 邮件里会解析成别的物品（数据库存的是旧编号），要在汇报里提醒用户重新发放。
  - 真实事故与复盘见 `references/pitfalls.md`「新建道具和原装备撞号」。
- 套装 ID 同理：动 `etc/equipmentpartset.etc` 之前也要先扫一遍现有编号。

### 特效与特殊效果

- 先读 `references/core-standards.md` 的**创意护栏**与**特效标准**，再读 `references/webapi-effects.md`，特效源一律从当前 PVF 的样本里解析出来。
- 用户要「炫酷 / 闪亮 / 特效拉满」时，**优先给可见效果**——复制一个引用了已验证 `.obj` 的兼容 `[passive object]` 触发；纯数值/技能效果只是辅助，除非用户明确说只要数值。
- **不要仅凭 ID 使用被动对象。** 接线任何 `[passive object]` 行之前必须：经 `passiveobject/passiveobject.lst` 解析该 ID → 读取目标 `.obj` → 记录 `[name]`（没有 `[name]` 时记其他身份证据）→ 记下它与物品/套装主题匹配的理由。身份证据缺失或不相关就**拒绝**该对象，除非它是作为「已验证可用的完整源特效」整块复制过来的，且明确标注为通用。
- 整块复制兼容的 `[if]`/`[then]`、`[multiple then]`、`[appendage]`、`[passive object]`、`[item aura]`、`[animation job]`、`[skill data up]` 或状态块。
- **触发嵌套畸形 = 崩溃风险。** 必须验证成对的相邻 `[if] ... [/if]` 与 `[then] ... [/then]`，拒绝 `[/if][then]`、`[/passive object][/then]` 这类把关闭与开启标记挤在一起的写法。
- 短时间内找不到兼容源，就把该特效标记为 **deferred**，或问用户是否要做更深入的特效源扫描。
- **技能骨架类需求（多段 / 换目标 / 改节拍）不要重发 state** —— 那是技能整段重放（动作重启、实测伤害翻倍），
  而且客户端的目标选择 nut 改不了。要改骨架就用 `IRDSQRCharacter.pushState(职业, "脚本", "前缀", 状态号, 技能ID)`
  自建状态接管，状态机里自己「找目标 → 打 → 下一段」；回滚 = 删那一行。
  详见 `references/nut-skill.md` 第 3 节与 `references/real-cases-and-root-causes.md` 7.4。


### 礼盒 / 自选礼包

- 克隆当前 PVF 里**行为相同**的礼盒，然后审计并**有意地**保留 / 删除 / 替换继承来的条件：`[need material]`、`[usable job]`、`[attach type]`、过期与删除条件、活动限定检查、冷却、分类数、选择数、奖励升级块。
- 「选一个分类、拿到该分类全部物品」的盒子：先解析当前 PVF 里同形状的 `[booster selection]` 模板（见 `references/webapi-equipment-set.md`）。
- **`[booster selection num]` 是可选项数，不是「能否自选」**：`0` = 开盒**全部获得**，`1` = 自选 1 件。真实踩过：13 个自选礼盒全写 0，变成一次给三件。完整写法与编号规则见 `references/real-cases-and-root-causes.md` 第三节。

### 套装注册表

- 细则见 `references/webapi-equipment-set.md` 与 `references/lessons-learned.md` 的 `Equipmentpartset registry edit failure mode`。
- `etc/equipmentpartset.etc` 是**高危、中文密集**的注册表，只对**最小完整块**做追加 / 替换 / 删除。
- **导入前先校验生成的注册表文本**，导入保存后用 `scripts/Test-PvfChangedFiles.ps1` 做第一轮自动审计。

### 任务（`.qst`）：改成「通关 / 组队通关」

- 细则见 `references/quest-party.md`。
- 目标形态：`[type] [condition under clear]` + `[sub type] 5` + `[int data]` **单行** `副本 难度 人数`。
- **一个任务一个副本**：多副本需求 → 拆成多个任务文件 + `quest.lst` 追加/删旧行，奖励按份数平分（总量不变）。
- **`[int data]` 写多行 = 任务表加载失败**（`Loading Quests Fail`），不是"多副本写法"。
- 人数列 ≥ `2` 才强制组队；`1` 单人也能过。难度 `0~3` = 普通/冒险/勇士/王者，`-1` 不限，**无 4**。
- 改造后删掉 `[monster reward item]`（任务道具掉落），并同步改 `[depend message]` / `[condition message]` 文案。
- 先改一条 → 保存封包 → 进游戏确认任务表能加载 → 再批量。

### 复查 / 修复

- **「改了不生效」先查根因清单**：`references/real-cases-and-root-causes.md` 第二节按命中率列了 12 条（`[static]` 无基数、`[if]` 多 `[time]`、步数不是总值、只改一侧场景、`[booster selection num] 0/1`、速度 ÷10、`[cooltime]` 毫秒 vs 百分比、双端 PVF、`[ATTACK BOX]` 是角坐标 …）。别从头猜。
- **nut 特效「没反应 / 看不见 / 一按就进 CD」**先查 `references/nut-skill.md` 第 11 节四条：`sq_CreateAnimation` 返回 null 早退、
  对象类型过滤用了 `OBJECTTYPE_MONSTER`（分身/APC 是 `OBJECTTYPE_ACTIVE`）、`.skl` 缺 `[seal enable]`、扫描窗口没清分身导致重复引爆。
  其余真因（8 条完整版）与「穿满 N 件才出错」的单变量对照手法见 `references/real-cases-and-root-causes.md` 第七节。

- 采取**代码审查立场**：区分「结构性缺陷」与「用户有意的选择」。
- 有意的选型要保留：1 级可用、物品代码、内部路径、套装 ID、已选定的安全显示名策略、已知可用的特效 ID。
- 自定义文件被**结构性污染**时，从同槽位的原始模板 + 计划改动**重新生成**，不要在畸形嵌套段上打补丁绕过去。
- 修复后**重跑同样的检查**，并同时报告「缺陷」与「修复证据」。

## 恢复（Recovery）

导入破坏了文本或结构时：

1. **还没保存** → 立即停止后续任何保存动作。
2. **已经保存** → 走 `references/webapi-encoding-recovery.md` 的 Restore-Then-Retry：先取得用户**显式确认**，核对活动 PVF 路径、**用户自己做的备份**路径、以及 `pvfUtility.exe` 进程命令行三者匹配，然后**只恢复目标工作包**。本 skill 不代做备份，所以恢复源一律用用户提供的备份文件；用户没有备份时，如实说明无法回滚，让他决定是重下封包还是逐文件修。
3. **只重做必要的改动**，先用小范围往返校验确认稳定，再碰大范围注册表文件。
4. 必需的中文编辑在 WebApi 下始终不稳定时，**改用 pvfUtility 界面编辑 + 视觉验证**，不要反复硬导。

## 计划记录（persistent plan）

创建/删除/套装/注册表/特效/批量/多文件导入，**在动手前**落一份计划文件到 `pvf-plans/<时间戳>-<短任务名>.md`（用户指定位置则以用户为准），执行后回填结果。

模板在 `<skill>/templates/`：`numeric-edit-plan.md`、`equipment-create-plan.md`、`set-create-plan.md`、`repair-report.md`。模板开头带 `plan_meta` 块，可用 `scripts/Test-PvfPlanRecord.ps1 -Path <plan.md>` 机器校验。

## 编码与中文安全（Windows PowerShell 5.x）

pvfUtility 的编码坑是**实测踩出来的**，不是理论风险：

1. **不要信任 `Invoke-RestMethod ... .Data`** 处理含中文的 JSON。取原始 HTTP 字节 → 按 UTF-8 解码 → 再解析 JSON。用 `scripts/Invoke-PvfApiUtf8.ps1`。
2. **`ImportFile` 返回成功不代表存对了。** 当前版本可能 `IsError=false` 却存进乱码。含中文的导入**必须读回做字节/语义比对**；不一致就重导安全内容，**不保存**。
3. **临时脚本文件写成 UTF-8 无 BOM。** `Import-PvfFileUtf8.ps1` 默认拒绝带 BOM 的内容。
4. **大文件多文件导入走临时文件**（`Import-PvfFilesUtf8.ps1`），Base64 JSON 请求体可能超 Windows 命令行长度限制。
5. **保存路径含中文时省略 `-PvfPath`**，让脚本自己取 `GetPvfPackFilePath`，避免命令行编码问题。
6. **绝不用「把中文改成英文」来绕开编码问题。** 用 UTF-8 安全脚本、Unicode 码点构造，或直接抄当前 PVF 里的中文。
7. 怀疑是乱码时，先跑 `scripts/Test-PvfChineseRead.ps1` 区分「接口显示乱码」与「数据真的坏了」，再决定要不要走恢复流程（`references/webapi-encoding-recovery.md`）。

## 三大工作流

### A. 查找定位

```
item_code_to_file_info(lst_names="equipment,stackable", item_code=27098)   → 代码反查路径+名称（首选）
get_all_lst_file_list()                        → 35 个 .lst 清单
get_lst_file_info(file_path="equipment.lst")   → 全量索引，落盘后本地 grep 名称
get_file_list(dir_name=...)                    → 列目录，落盘后本地 grep
```

⚠️ **`search_pvf` 实测返回空**（中英文关键词、三种 `Type` 都试过，响应体长度 0）。不要用它定位。
只有名字没有代码时：取 `.lst` 全量条目 → 本地 Grep 名称 → 拿代码 → `item_code_to_file_info` 验证。
完整分析流程见 `references/workflow.md` 第 2 节。

### B. 结构化修改（先自检再走）

```
check_serialize_roundtrip(file_path)   → 必须返回 CONSISTENT 才能走这条路
get_file_data(file_path)               → JSON 树
  ↓ 改 JSON 里目标节点的 Value
serialize_file_data(nodes)             → 还原成 PVF 文本
import_file(file_path, content) → save_pvf(output_path=...) → get_file_data 读回校验
```

**`get_file_data` 的 JSON 树不保留行分组信息**，所以对含多行数据区的文件（技能动态参数、装备的 `[layer variation]` / `[skill levelup]`、掉落表等）序列化会失真——
实测装备文件往返不一致率很高。因此结构化路径**必须先过 `check_serialize_roundtrip`**，返回 `INCONSISTENT` 立即改用 C。

### C. 原文修改（默认推荐）

```
get_file_content(file_path)   → 原始 PVF 文本
  ↓ 精确文本替换（保留 \r\n、制表符缩进、[section] 结构）
import_file(file_path, content) → save_pvf(output_path=...) → get_file_content 读回校验
```

文本替换时只改目标那一行的值，其余字节原样保留，格式风险最低。装备、技能、怪物等复杂文件一律走这条路。

原文修改必须保留：制表符缩进、`#PVF_File` 头、反引号字符串 `` `值` ``、CRLF 换行。
教程明确提到：部分字段（如装备 grade 段）**值前必须有且仅有一个空格**，否则写入失败。

> **新增装备/套装时**，C 路线要落到**克隆模板 + 只改有界段**：模板即白名单，模板没有的段必须先过段来源闸门。清单见 `references/generic-equipment-plan-template.md` 与 `references/webapi-equipment-set.md`。

## 文件结构速查

| 目录 / 扩展名 | 含义 |
| --- | --- |
| `equipment/*.equ` + `equipment.lst` | 可穿戴装备 |
| `stackable/*.stk` + `stackable.lst` | 不可穿戴物品（消耗品/材料/礼盒） |
| `skill/<职业目录>/*.skl` | 职业技能；目录名见下方对照 |
| `monster/*.mob` | 怪物 |
| `npc/*.npc`、`.shp` | NPC、商店 |
| `map/*.map`、`dungeon/` | 地图、地下城 |
| **`sqr/`** | **所有 Squirrel 脚本（.nut）**。实测 1742 个：`sqr/character/` 1498、`sqr/ui/` 52、`sqr/appendage/` 22、`sqr/equipment/` 16。**不在 `character/` 下** |
| **`passiveobject/`** | **特效对象**。实测 10793 个 `.obj`、11672 个 `.act`；配套 `attackinfo/*.atk`、`animation/*.ani`、`particle/*.ptl` |
| **`appendage/*.apd`** | **声明式 AP（附加状态）**。实测 832 个 + `appendage.lst`。`[type]` 决定数据区解释方式 |
| **`ui/*.ui`** | **声明式窗口**。实测 286 个，`[ui path]` + `[ui controls]`。与 `sqr/ui/*.nut`（代码画的 HUD）是两套系统 |
| **`aicharacter/`** | **APC**。实测 `.aic` 602 / `.key` 6449 / `.ai` 2529 |
| `monster/**/*.ai` | 怪物 AI 决策树，实测 6924 个 |
| `etc/*.etc` | 商城、公会、掉落、冒险团等杂项配置。**掉落**：`etc/worlddrop.etc`（分段，`-1` 结束）、`etc/independentdrop/*.etc` |
| **`clientonly/`** | **纯客户端**配置（技能树 UI、快捷键、手柄映射）。改这里不需服务端同步 |
| `*.lst` | 物品代码 ↔ 文件路径索引（高危） |
| `*.str` | 名称字符串表 |
| `*.ati` / `.ani` | 动画 |
| `quest/` | 任务 |

> obj 内部目录约定：`<对象>.obj` + `action/*.act` + `animation/*.ani` + `attackinfo/*.atk` 同级。

> **`.lst` 条目格式**（交叉印证自 PVF-AI-Editor 后端实现）：每行 `物品ID + 制表符 + 反引号包裹的文件路径`，即 `` 27098	`equipment/character/swordman/...` ``。`.lst` 是哈希索引，路径写错/结尾少换行会让服务端起不来。详见 `references/pvf-ai-editor-analysis.md`。

> **新建条目后代码反查可能"过期"**：`ItemCodeToFileInfo` / `ItemCodesToFileInfos` / `GetItemInfo(...).ItemCode` 在 pvfUtility 重载前可能返回旧值。**以原始 `.lst` 注册行 + 路径读取 + `getFileData` 为准**，过期要单独说明，不要靠反复改合法代码去"修复"。

职业目录对照：`swordman` 鬼剑士(男)、`atswordman` 女鬼剑、`fighter` 格斗(女)、`atfighter` 男格斗、`gunner` 神枪手(男)、`atgunner` 女枪、`mage` 魔法师(女)、`atmage` 男法、`priest` 圣职者(男)、`atpriest` 女圣职、`thief` 暗夜使者、`demonicswordman` 黑暗武士、`demoniclancer` 魔枪士、`creatormage` 缔造者。

## 常用字段对照（写入前仍须复核）

| 中文 | 字段 | 备注 |
| --- | --- | --- |
| 力量/体力/智力/精神 | `[physical attack]` `[physical defense]` `[magical attack]` `[magical defense]` | 顺序即力体智精 |
| 命中率 | `[stuck]` | 数值为负 |
| 回避率 / 移动速度 / 攻速 / 施放速度 | `[stuck resistance]` `[move speed]` `[attack speed]` `[cast speed]` | 实际值 = 数值/10 |
| HP/MP 上限与恢复 | `[HP MAX]` `[MP MAX]` `[HP regen speed]` `[MP regen speed]` | |
| 物理/魔法暴击 | `[physical critical hit]` `[magical critical hit]` | |
| 属抗 | `[fire/dark/light/water resistance]`、`[all elemental resistance]` | |
| 物攻/魔攻/独立 | `[equipment physical attack]` 等 | 高低值成对 |
| 价格 | `[price]` | 第一个子节点即价格 |
| 技能修正 | `[skill data up]` | 七段：职业 / 技能ID / 场景 / 数据区 / 列号 / 运算符 / 数值。**列号从 0 起，含义必须读技能文件的 `[level property]` 确认**。详见 `references/skill-data-up.md` |

注意：此表来自社区整理，字段名与值域在不同 PVF 版本可能不同，**以读回的真实样本为准**。

## 按任务加载对应参考

### 复杂场景（本技能的主战场）

改价格、改装备基础属性这类单值修改不值得动用这套流程——真正需要 AI 的是**要写脚本、要理解运行时行为**的活。

| 要做什么 | 读哪个 |
| --- | --- |
| **nut 技能脚本**：状态机、攻击信息、伤害换算、创建 obj、AP 附加对象 | `references/nut-skill.md` |
| **nut 窗口 / 按钮 / 鼠标交互**：自定义 HUD、能量条、可点按钮 | `references/nut-ui.md` |
| **obj / act / atk**：特效对象三件套、行为脚本、伤害判定 | `references/obj-act.md` |
| **`[skill data up]` 属性加载**：装备/AP 给技能挂修正的七段语法（职业·技能ID·场景·数据区·列号·运算符·数值） | `references/skill-data-up.md` |
| **「数据总线」技能**：⚠️ **不要记 ID**（换 PVF 就变）→ 按 `references/skill-data-bus.md` 的判据 + grep 命令手动发现，再解析列号 | `references/skill-data-bus.md` |
| **总线列号速查（169 后跳 / 181 唤醒）**：本 PVF 实测的完整列号→属性表、冲突列、说明文本与 nut 的错位 | `references/bus-169-181-cheatsheet.md` |
| **伤害叠加与计算规则**：同列多次写入是累加/覆盖/取最高？相加 vs 相乘、各列除数字典 | `references/damage-stacking.md` |
| **`.apd` 声明式 AP**：`appendage/` 下 832 个，4 种 `[type]` 的数据区写法 | `references/apd-appendage.md` |
| **改共享资源前查引用**（apd/obj/act/atk/ani 被谁引用、引用数 ≥2 必须复制新建、词条到底写在哪一层） | `references/shared-assets.md` |
| **附魔卡片 `.stk`**：`[enchant]` 内嵌 `[if]/[then]`、`[stat]` 属性块、169/181 总线词条走卡片、`%%` 转义 | `references/enchant-card.md` |
| **`ui/*.ui` 声明式窗口**：286 个，与 `sqr/ui/*.nut` 是两套系统 | `references/ui-window.md` |
| **ani 动画**：帧结构、`SET FLAG` ↔ `onKeyFrameFlag` 通道 | `references/animation.md` |
| **AI 与 APC**：怪物 `.ai`、APC 的 `.aic` / `.key` | `references/ai-apc.md` |
| nut 回调总表与 API 速查（含踩坑） | `references/nut-scripting.md` |
| **任务改成「通关 / 组队通关」**（`sub type 5`、单行 `int data`、多副本拆分、奖励平分、`Loading Quests Fail` 排查） | `references/quest-party.md` |

### 装备 / 套装 / 特效（并入上游的能力）

> 动手前先看上一节「任务专项要点」里对应类型的硬约束（如被动对象不得仅凭 ID 使用、`[attach type]` 默认 `[free]`），再进下表取细则。

| 要做什么 | 读哪个 |
| --- | --- |
| **新建装备 / 新建套装**（克隆模板、属性档、注册表、图标、套装效果） | `references/generic-equipment-plan-template.md` + `references/webapi-equipment-set.md` |
| **套装注册表 `etc/equipmentpartset.etc` 编辑**（高危 CJK 密集） | `references/webapi-equipment-set.md` + `references/lessons-learned.md` |
| **礼盒 / 自选礼包**（`[booster selection]`、分类全给） | `references/webapi-equipment-set.md` |
| **逐字成品样本**（皮肤 `.equ` / 自选礼盒 / 代币礼盒 / 成就任务 / 任务改掉落 / `.apd` / 面板伤害 / 商店行 / 套装块 / 设计图配方 / 撞号处理，34 会话 1701 条真实改动） | `references/verbatim-samples.md` |
| **触发特效 / 被动对象 / AP / `.ptl` 装配** | `references/webapi-effects.md` |
| **通用标准、段来源闸门、技能维护规范** | `references/core-standards.md` |
| **高危事故复盘与修复清单** | `references/lessons-learned.md` |
| **强度档位扫描缓存格式**（做「同档对比/扫表调优」时） | `references/baseline-cache-schema.md` |

### 操作纪律 / 接口契约（并入上游的能力）

| 要做什么 | 读哪个 |
| --- | --- |
| **端点清单、请求形状、启动与发现流程** | `references/webapi-endpoints.md` |
| **官方 WebApi README 本地副本**（端点契约冲突时以此为准） | `references/pvfUtilityWebApi-README.md` |
| **安全数值修改、导入/保存模式、验证流程** | `references/webapi-safe-edit.md` |
| **中文乱码诊断、UTF-8 处理、恢复与重试** | `references/webapi-encoding-recovery.md` |
| **MCP 连接器 26 个工具的参数与类型** | `references/mcp-tools.md` |
| **MCP 安装与配置**（`~/.workbuddy/mcp.json`） | `references/pvf-mcp-setup.md` |

### 横向主题（方法论）

| 要做什么 | 读哪个 |
| --- | --- |
| **不知道从哪下手** / 想实现 X 找参考文件 | `references/workflow.md` 第 2 节（分析四步法） |
| **改了不生效**（客户端 vs 服务端边界） | `references/workflow.md` 第 1 节 |
| Squirrel 语法坑（整数除法、类型、同名函数覆盖） | `references/workflow.md` 第 3 节 |
| 游戏内调试（实时显示变量、拿 ani ID） | `references/workflow.md` 第 4 节 |
| **新增一个全新物品 / 技能**（.lst + 图标 + 名称 + 掉落全链路） | `references/workflow.md` 第 5、6 节 |
| 社区教程路径打不开 | `references/workflow.md` 第 7 节（路径对照表） |
| 查常量（OBJECTTYPE / ELEMENT / STATUS / DRAWLAYER …） | `references/constants.md` |

### 常规场景

| 要做什么 | 读哪个 |
| --- | --- |
| 装备/武器/时装改属性、加触发 | `references/equipment.md` |
| 技能改伤害、CD、MP、SP、等级（只改 `.skl` 数值） | `references/skill.md` |
| 怪物、攻击判定、商店、掉落、任务、副本 | `references/world-content.md` |
| 查某个字段是什么意思 | `references/fields.md`（346 条全量，按分组） |
| **界面位置不对 / 改成 16:9 后某个窗口错位、被切、收起时还露一半** | `知识库/教程/【12】高级教程/UI界面/11990_界面位置与16比9适配-UI四类来源与修炼场nut坐标调整.md`（按「PVF `.ui` → nut 自绘 → 客户端内置 → 贴图」四类判，别跳过 nut） |
| 改完不对、连不上、报错 | `references/pitfalls.md` |
| 找教程/检索知识库 | `references/kb-map.md` |
| **改完不生效 / 想知道这类需求到底该改哪** | `references/real-cases-and-root-causes.md`（111 个真实会话 + 2026-11-14 补录 7 例：需求→文件速查、12 条不生效根因、礼盒写法、工具纪律、nut 追踪/多段技能真因） |
| **PVF 容器格式（NewNkpi）**：哈希表+zlib+CRC+GUID加密、`.lst` 条目格式、制表符规则（交叉印证） | `references/pvf-ai-editor-analysis.md` |

**优先级**：先读目标文件的真实样本 → 再查字段词典确认含义 → 改 → 读回校验。词典只当线索，不当依据。

### 复杂场景的五条硬约束

1. **nut 变量名可能已被混淆**（实测：函数名保留，局部变量全是随机串）。定位靠函数名 + 数字常量，改法用原文替换法，只动目标行的数字/字符串。
2. **同名 nut 函数后加载覆盖先加载**。要扩展就打开原函数体合并，别新建同名函数。
3. **`fe.*` 系列 nut 是污染数据**（Attract-Mode 前端框架的 API，被误打包进资料）。可用的只有 `language.dof.*` 系列声明。
4. **通用技能可能是「数据总线」，且 ID 因 PVF 而异**。千万不要记「169 就是总线」——
   那是**当前这份 PVF** 的样本，换一份可能是 188。
   **每拿到新 PVF 先按 `references/skill-data-bus.md` 第 1 节四条判据手动发现**，拿到属于那份 PVF 的总线清单
   （判据：被跨职业通用脚本读 + 全职业同名 + 职业脚本完全不读它 + 高位列/循环扫列）。
   然后 grep 全量 nut 找 `sq_GetIntData(<ID>, N)` 从**读取方**反推列含义 ——
   技能文件的 `[level property]` 和牧野词典**都查不到**扩展列。见 `references/skill-data-bus.md`。
   注意同一列常被多套系统抢用，动手前先查冲突。
   ⚠️ grep 时**必须同时覆盖两参数 `obj.sq_GetIntData(ID,N)` 和三参数 `sq_GetIntData(obj,ID,N)`**，
   只查一种会漏光（181 全部读取点都是三参数）。技能文件自带的说明文本也可能与 nut 实现不一致，
   **一律以 nut 为准**。
5. **数值不是"写多少就是多少"**。各列除数不同（169 列1~17 ÷100、列2 ÷10、列7~25 ÷1000、181 列27/28 ÷2…），
   且合成分**求和 / 乘法 / 加法**三种。写值前先定除数，见 `references/damage-stacking.md`。

## 内置知识库

本 skill **已完整内置**一份社区知识库，位于 `<本技能目录>/知识库/`（与 `SKILL.md` 同级），无需任何外部依赖。

**遇到不确定、查不到、或 `references/` 里没写的知识点，先来这里查。**

| 子目录 / 文件 | 内容 |
| --- | --- |
| `知识库/教程/` | **1981 篇** DAF 社区教程（纯文本 Markdown，20 个大分类） |
| `知识库/教程/INDEX.md` | 1837 个唯一标题的索引（按分类 + 子目录；同名文件只列一次） |
| `知识库/教程/【20】nut深度资料/` | nut 实战笔记 18.2 万字、Squirrel 3.1 参考手册与标准库、函数注解、8 个修改实例、NutTutorial 入门 9 篇（38 篇） |
| `知识库/教程/【21】文件格式参考/` | ACT / Monster / Equipment / PassiveObject / AttackInfo 的格式语法与字段说明（6 篇，英文原档） |
| `知识库/nut-api.json` | **766 条** NUT（Squirrel）函数逐条文档：签名 / 参数 / 返回值，用 `scripts/Search-NutApi.ps1` 查 |
| `知识库/nut脚本/` | nut 知识统一入口：17 篇 API 注释 + 资源 nut 声明（66 个）+ 教程（45 篇 nut 解读/入门/技能添加） |
| `知识库/词典/` | 三个词典：`字段注释.md`（346 条字段批注）、`技能参数.md`（2100+ 技能参数）、`目录对照.md`（PVF 目录名对照） |

**检索方式**（比读索引快）：
```
Grep(pattern="独立攻击", path="<SKILL.md所在目录>/知识库", output_mode="content", head_limit=40)
```
关键词示例：`独立攻击`、`[cool time]`、`礼盒`、`附魔卡片`、`伤害字体`、`skill data up`。

**查 nut 函数签名（改 `.nut` 之前必做，别凭记忆写函数名和参数顺序）**：

```
powershell -NoProfile -ExecutionPolicy Bypass -File "<SKILL.md所在目录>/scripts/Search-NutApi.ps1" -Query sq_GetSkill
powershell -NoProfile -ExecutionPolicy Bypass -File "<SKILL.md所在目录>/scripts/Search-NutApi.ps1" -Query 冷却 -Limit 10
```

- `references/nut-api-quickref.md`：766 条的紧凑索引（只有函数名 + 一句话），用于「先定位」；
- `知识库/nut-api.json`：完整条目（签名 / 参数 / 返回值 / 备注），要细节时用脚本查或直接 grep。
- 库里标了「官方未使用词条，暂不知用法」的条目**不要用**，换同义的 `sq_*` 函数。
⚠️ Grep 的 `path` 需要**绝对路径**。知识库就在本 skill 目录内，其绝对路径 = **SKILL.md 所在目录 + `/知识库`**。
skill 复制/移动到任何位置，这个相对关系（`SKILL.md` 与 `知识库/` 同级）保持不变，直接按新位置的绝对路径拼接即可。

**⚠️ 知识源优先级（冲突时按此顺序采信）**：

1. **`references/`** — 本 PVF 的真实样本与实测结论，**最高**
2. **`知识库/`** — 社区资料，**针对的是别的 PVF 版本**，字段名/数值/写法在本版可能失效
3. **模型自身记忆** — 最不可靠，只用于兜底

从②③取到的写法，**写入前必须在当前 PVF 里读一个同类样本复核**（铁律 1、4）。

> 教程清洗脚本：`scripts/build_kb.py`（DAF 教程 JSON→Markdown 的一键清洗，已在本次内置化时执行完毕，仅作留档与将来重新清洗用）。

---

## 收尾：自学习复盘（每次用完本 skill 必做）

每次收尾输出都要附一段简短复盘，三项：

1. **弯路**：哪里比预期慢、哪个假设错了、哪个端点/脚本行为出乎意料、用了什么绕法。
2. **可复用改进**：能防止同样弯路的最小改动（新参考片段、更稳的校验步骤、helper 脚本、搜索模式、告警）。
3. **`Skill update needed: yes/no`**——`yes` 表示这条教训是持久性的且现有指南没覆盖；`no` 表示是一次性/环境/用户特定/已被覆盖。

`yes` 时**问用户**是否要落进 skill；用户本轮已经要求维护 skill 的，直接改并汇报改了什么。

## Skill 维护与发布门禁

- `SKILL.md` 保持「工作流 + 导航」定位；细节案例、长清单、端点示例、单次事故分析一律放 `references/`。
- 可复用文件里**不得出现本机绝对路径**（PVF 路径、备份路径、工作区路径、一次性测试产物路径）。
- `SKILL.md` 保持 UTF-8 无 BOM，首字节必须是 `2D 2D 2D`（`---`）。
- 发布前按 `references/core-standards.md` 的 **release readiness checklist** 走：
  1. `CHANGELOG.md` 补当天条目；
  2. 跑 **official skill validator**（官方校验器，外部环境执行，通过结果记进 CHANGELOG）；
  3. 跑 `scripts/Test-SkillRelease.ps1`（一键执行全部自动门禁；或分项跑 `scripts/Test-SkillHealth.ps1` 与 `scripts/Test-LocalPvfTextGuards.ps1`）；
  4. 涉及导入/保存/校验行为变更的，再做一次 **live disposable-PVF regression**（导入 → 存盘前校验 → 保存 → 存盘后校验）。

> 本 skill 的 frontmatter 含 WorkBuddy 平台字段（`description_zh` / `version` / `display_name` 等），跑 `scripts/Test-SkillHealth.ps1` 时需带 `-AllowedFrontMatterKeys` 列出这些额外根键，否则会被判为"不支持的 frontmatter 键"。

---

## 关联 skill（服务端运维 / 二进制补丁）

本 skill 只负责 **`script.pvf` 客户端资源包**的修改。以下任务请切换到独立 skill **`dnfserver`**（位于 `../dnfserver/`）：

| 任务 | 走哪个 skill |
| --- | --- |
| 连接服务器 / 查数据库 / dbmw | `dnfserver` |
| 角色名乱码（双重编码）修复 | `dnfserver` |
| **df_game_r 二进制等级上限 / 炸频道 / 防卡道具补丁** | `dnfserver` |

> 典型联动："改 100 级" = PVF 经验表/技能表/觉醒任务（本 skill）+ `df_game_r` 二进制等级常量（`dnfserver` 的 `scripts/gen_level_patch.py`）。两者经常成对出现。
