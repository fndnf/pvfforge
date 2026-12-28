# 实战案例：用 PvfForge MCP + AradGate 一次对话完成 70 级怀旧端全链路改档

> 本文记录了一次真实端到端改档会话：用户通过 **T3 Code + PvfForge HTTP MCP** 用自然语言提出需求，AI 在隔离暂存区安全修改 **1,437 个 PVF 文件**（20 笔可回滚原子操作），经 `pvf_validate` 零错误校验后，在 **PvfForge 桌面端一键重打包推送到 AradGate** 自动部署并重启频道，最终进游戏实机验证生效。
>
> 想看逐轮完整问答与交互细节，可查阅脱敏版原始对话录：[**完整对话实录（已脱敏）**](showcase-70cap-transcript.md)。

---

## 一览：本次改档规模与闭环

| 维度 | 实测结果 |
| :--- | :--- |
| **目标归档** | DNF 70 级未加密 `Script.pvf`（`tw` 编码，422,010 文件 / 709,008 字符串 / 78,322 件装备） |
| **改档工具链** | PvfForge 桌面端内置 HTTP MCP（33 工具）+ 内置知识库 + 参考 PVF + 客户端 `ImagePacks2` |
| **原子操作数** | **20 笔**（`op-000001` ~ `op-000020`，每笔支持按 `op_id` 独立回滚） |
| **修改文件数** | **1,437 个文件**（原 `Script.pvf` 全程只读未改动） |
| **保存前校验** | `pvf_validate`：**1,437 checked / 0 errors**（仅提示 1 条原档固有遗留警告） |
| **部署发布** | PvfForge 桌面端一键重打包推送 → AradGate 自动备份线上档、重建 GM 物品索引、重启游戏频道 |

```mermaid
flowchart LR
    A["用户自然语言需求"] --> B["PvfForge MCP<br/>查档 · 反查引用 · 确认方案"]
    B --> C["隔离暂存批量改档<br/>20 笔操作 / 1,437 文件"]
    C --> D["pvf_validate 校验门禁<br/>0 errors"]
    D --> E["PvfForge 桌面端<br/>一键重打包推送 AradGate"]
    E --> F["AradGate 自动部署<br/>备份 · 重建索引 · 重启频道"]
    F --> G["进游戏实机验收"]
```

---

## 场景一：1–70 级怀旧掉落重构（去假紫、只掉真紫 / 粉 / 史诗）

**用户原话**：
> 帮我把 1-70 的掉落修改一下，不掉假紫，仅掉落真紫和粉装备以及对应等级史诗装备。

**PvfForge MCP 如何避免盲改**：
1. 先用 `pvf_search` 摸清当前 PVF 真实装备池：
   - 1–70 级带 `[random option]` 的假紫共 **732 件**；同级真紫已有 **2,390 件**、粉装 **1,363 件**；
   - 发现原档 **1–44 级史诗全无 `[creation rate]`**（默认不掉），仅 45–70 级有 612 件；且 70 级史诗的 `[grade]` 为 `75`，而 70 级怪原掉落上限表卡在 `71`（打 70 级怪根本掉不出 70 级史诗）。
2. 先给出实测数据与怀旧掉率选项，与用户确认后再执行：
   - `op-000001`：批量将 722 件 1–70 级假紫 `[creation rate]` 归零（其余 10 件原本即 0）；
   - `op-000002`：启用 **144 件** 1–44 级经典旧史诗掉落权重（自动排除 6 件史诗称号）；
   - `op-000003` ~ `op-000008`：修改 5 张掉落表（白图怪物、额外怪物、深渊、通关翻牌、地图物件），白装/蓝装区间归 `0`，并微调 1–73 级 `[item drop ref table]` 上界对齐 `grade 75`（同时在回读 Diff 时当场发现并修正 `itemdropinfo_object.etc` 第 142 级一处笔误）。

**实机验证（幽暗密林通关翻牌：双真紫，零白蓝假紫）**：

![幽暗密林通关翻牌双真紫](images/showcase-70cap/04-dungeon-clearreward-rare.jpg)

---

## 场景二：全服 790 件假紫安全清退 & 客户端贴图评估

**用户原话**：
> 这样调整后假紫是不是就没用了？这批假紫是不是就可以清理掉了？……全服 790 件假紫他们的贴图是不是可以删除？你帮我看下整体这个数据是多大？

**PvfForge MCP 的安全护栏与精确核查**：
- **不建议物理删 `.equ`**：直接注销 ID 会破坏旧存档背包/邮件引用，导致角色读档崩溃或客户端红叉；推荐「保留定义 + 彻底断产出 + 隐藏辞典 + 隐藏 NPC 菜单」（方案 A）：
  - `op-000009`：关闭 71–200 级剩余 **58 件**高阶假紫掉落权重（全服 790 件假紫全部归零），并核查 458 张魔法封印设计图均已为 `0`；
  - `op-000011` / `op-000012`：移除赛丽亚（`npc/seria.npc`）与德利拉（`npc/delilah.npc`）的 `[random option operate]` 菜单；
  - `op-000013`：将全服 790 件假紫代码追加进 `etc/itemdictionary/(r)unvisibleitem.etc`，在装备辞典中彻底隐身。
- **贴图能否删除？用实测引用说话**：
  - 扫描全部 790 件假紫的 `[icon]` 与 `.lay` 引用：它们使用的 98 个图标 `.img` 和穿戴外观层（如 `gunner.lay` 被 8,439 件装备共享）**全部与真紫/粉/史诗共用**，删除会直接导致全服装备变红叉；
  - 实际体积也极小：790 个 `.equ` 脚本在 PVF 中仅约 **0.4 MB**，假紫专属元素只有 `Item/IconMark.img` 第 45 帧的紫色封印角标（几 KB），无需冒险裁剪。

---

## 场景三：80 级装备降 75 级 + 掉落对齐 70 级 + 补录装备辞典

**用户原话**：
> 需要把 75 级以上的装备等级全部调整到 75 级，不然爆出来也没有办法使用对吧……然后装备词典里面要把这批 70 以上的也收录进去。满级是 70 但是有达人契约或者霸王契约，掉落等级也要调整到 70 级。

**执行内容**：
- `op-000010`：批量将全服 **478 件** 80 级装备的 `[minimum level]` 全部调整为 **`75`**（70 级满级开启霸王契约 Lv+5 即可直接穿戴）；
- `op-000014` / `op-000015`：将 **208 件** 75 级粉装 `[grade]` 调至 **`74`**、**180 件** 75 级史诗 `[grade]` 调至 **`75`**，与 70 级掉落池对齐（70–73 级怪物/深渊/翻牌可直接产出）；
- `op-000016` ~ `op-000018`：排查 388 件 75 级粉/史诗时，**自动识别并剔除了 23 件官方未完工占位装**（如 `84_布甲-上衣_神器`），将剩余 **365 件正式装备**（186 粉 + 179 史诗）精确按职业/部位码补录进 `etc/itemdictionary/(r)itemdictionary.etc`（总行数 `11,691 → 12,056`），并在 `(r)baseitemdictionarytable.etc` 补齐缺失的 42 条索引。

**实机验证（装备辞典 Lv75 史诗 + 霸王契约 `75-5 = 等級70以上可以使用`）**：

![装备词典 Lv75 史诗收录与霸王契约实机效果](images/showcase-70cap/03-dictionary-lv75-epic.jpg)

> 图中可以看到原 80 级史诗 **「幽魂魅影腰帶」**、**「游龍之魂腰帶」**、**「深海熔巖腰帶」** 等已完整出现在 Lv75 装备辞典中，开启霸王契约后直接显示 **`等級70以上可以使用 (75-5)`**，状态栏同步点亮达人/霸王契约双图标。

---

## 场景四：商城上架 7/15/30 天契约 + 精简 1,866 个非稀有礼盒

**用户原话**：
> 然后商城里面的要把达人契约和霸王契约加进去，再把那些没啥卵用的时装礼盒全部删除，仅留每个职业的稀有装扮。

**查档发现与精准手术**：
1. 核查 `etc/newcashshop.etc` 与 `etc/premiumlist_new.etc`，发现 `[premium]` 原先已有 3/7/15 天契约，但缺 30 天版本、定价偏高且无推荐标识；同时核查了 `[package]` 全部 2,057 个礼包（逐类抽检内部 `.stk` 与 `.equ` 的 `[rarity]`），精准区分出 **189 个真正稀有装扮（天空套）礼包** 与 **1,868 个普通/节日/搞怪礼盒**。
2. 经用户确认后使用 `pvf_stage_patch_fields` 仅局部修补 `[premium]` 与 `[package]`（完全不触碰长达 13.6 万 token 的 `[avatar]` 散装区）：
   - `op-000019`：`[premium]` 精简为 **7天 / 15天 / 30天** 的霸王与达人契约，定价 **100 / 200 / 300 点券**，全部标记 **HOT（人氣）** 推荐，并保留防大退消失的底层锚点条目；
   - `op-000020`：`[package]` 删除 **1,866 个**普通/节日/搞怪时装礼盒，保留全部 **189 个**各职业天空套（天1～天12多期多色）+ **2 个**功能礼盒（`武器時裝裝扮禮包`、`高級克隆裝扮套裝禮盒`），核查各限购/禁赠清单零悬空引用，且逐 token 核对 100% 一致。

**实机验证（商城礼包页 `1/16` 与时效道具页 `1/2`）**：

![商城礼包区仅留稀有装扮与2个功能盒](images/showcase-70cap/01-cashshop-packages.jpg)

![商城时效道具页 30 天达人契约 300 D币 HOT 人气标](images/showcase-70cap/02-cashshop-contracts.jpg)

---

## 场景五（Bonus 排错彩蛋）：一键部署上线 & 实机揪出 `df_game_r` 硬编码暗坑

所有修改经 `pvf_validate` 验证 **1,437 checked / 0 errors** 后，用户在 **PvfForge 桌面端** 点击推送到 **AradGate**：
- 服务端自动完成 PVF 备份、替换上线、GM 物品索引重建与游戏频道重启，全程零报错。

随后用户开 3 级小号进「幽暗密林」实测，发现**翻牌出了两件真紫，但击杀 Lv.4 Boss 牛头巨兽却掉出了一件白装 `釘頭長棍`**：

![幽暗密林 Boss 掉落白装釘頭長棍现场](images/showcase-70cap/05-dungeon-boss-white-clue.jpg)

Agent 顺藤摸瓜排查完 PVF 掉落表与怪物表后，直接反汇编服务端 `df_game_r` 的 `random_option::CRandomOptionItemHandle::choose_item(ENUM_RARITY& rarity, int level)`（`0x085f15be`），**100% 锁定 Neople 引擎硬编码**：

```cpp
// df_game_r 0x085f15be（在读取 PVF 的 [random application] 之前执行）
if (level <= 9 && rarity == 2 /* 紫装 */) {
    rarity = 0;   // 强行把 1~9 级怪物掉出来的紫装降级成白装 (0)
    return -1;
}
```

- **为什么翻牌是双紫？** 只有翻牌（`CClearReward`）内部调用了 `set_disable_drop_random_option_item()` 跳过该分支；
- **为什么 Lv.10 ~ 70 副本不受影响？** 该硬编码仅命中 `level <= 9`，且 PVF 的 `etc/randomoption/randomizedoptionoverall1.etc` 已关闭假紫拦截；
- 如需连 1–9 级新手图也彻底禁掉白装，只需在 Frida/DP2 脚本中将 `0x085f1560` 短路返回 `-1` 即可，无需改动 PVF。

---

## 附：本次会话全部 20 笔原子操作清单

| Op ID | 操作类型 | 说明 |
| :--- | :--- | :--- |
| `op-000001` | `batch_edit` | 关闭 1–70 级 722 件假紫（魔法封印）`[creation rate]` |
| `op-000002` | `batch_edit` | 启用 1–44 级 144 件经典旧史诗掉落权重（排除 6 件史诗称号） |
| `op-000003` | `patch_fields` | `etc/itemdropinfo_monseter.etc`：真紫 85% / 粉 12% / 史诗 3% + 对齐 `grade 75` |
| `op-000004` | `patch_fields` | `etc/itemdropinfo_monseter_extra.etc`：真紫 85% / 粉 12% / 史诗 3% + 对齐 `grade 75` |
| `op-000005` | `patch_fields` | `etc/itemdropinfo_monster_hell.etc`：深渊真紫 60% / 粉 25% / 史诗 15% + 对齐 `grade 75` |
| `op-000006` | `patch_fields` | `etc/itemdropinfo_clearreward.etc`：翻牌真紫 80% / 粉 15% / 史诗 5% + 对齐 `grade 75` |
| `op-000007` | `patch_fields` | `etc/itemdropinfo_object.etc`：物件掉落真紫 85% / 粉 12% / 史诗 3% + 对齐 `grade 75` |
| `op-000008` | `patch_fields` | 修正 `etc/itemdropinfo_object.etc` 第 142 级偏移笔误 |
| `op-000009` | `batch_edit` | 关闭 71–200 级剩余 58 件高阶假紫掉落权重（全服 790 件清零） |
| `op-000010` | `batch_edit` | 将全部 478 件 80 级装备 `[minimum level]` 调整为 `75` |
| `op-000011` | `patch_fields` | 移除 `npc/seria.npc`（赛丽亚）魔法封印菜单 |
| `op-000012` | `patch_fields` | 移除 `npc/delilah.npc`（德利拉）魔法封印菜单 |
| `op-000013` | `patch_fields` | 在 `etc/itemdictionary/(r)unvisibleitem.etc` 中隐藏全服 790 件假紫 |
| `op-000014` | `batch_edit` | 将 208 件 75 级粉装 `[grade]` 调整为 `74`（对齐 70 级掉落池） |
| `op-000015` | `batch_edit` | 将 180 件 75 级史诗 `[grade]` 调整为 `75`（对齐 70 级掉落池） |
| `op-000016` | `batch_edit` | 在 `(r)baseitemdictionarytable.etc` 补充缺失的 42 条 75 级装备索引 |
| `op-000017` | `batch_edit` | 向 `(r)itemdictionary.etc` 追加 186 件 75 级正式粉装 |
| `op-000018` | `batch_edit` | 向 `(r)itemdictionary.etc` 追加 179 件 75 级正式史诗 |
| `op-000019` | `patch_fields` | `etc/newcashshop.etc` `[premium]`：保留 7/15/30 天霸王与达人契约（100/200/300 点券 + HOT） |
| `op-000020` | `patch_fields` | `etc/newcashshop.etc` `[package]`：清理 1,866 个非稀有礼盒，保留 189 个天空套 + 2 个功能盒 |

---

## 延伸阅读

- [完整对话实录（已脱敏）](showcase-70cap-transcript.md)
- [PvfForge README](../README.md)
