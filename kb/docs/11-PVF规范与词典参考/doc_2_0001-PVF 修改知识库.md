---
kb_id: "doc_2_0001"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "知识库说明与安全规范"
title: "PVF 修改知识库"
author: ""
pub_time: ""
views: 0
replies: 0
---

# PVF 修改知识库

本目录是随 pvfUtility 分发的内置知识包。
你可以用 `knowledge_search` 工具检索它。

## 目录构成

| 路径 | 内容 | 规模 |
| --- | --- | --- |
| `skill/SKILL.md` | PVF 修改专家总纲：两条能力线、使用前声明、工作流入口 | 1 篇 |
| `skill/references/` | **操作线**：字段词典、核心规范、bus 表、nut/obj/act、易错点、工序模板 | 35 篇 |
| `skill/templates/` | 可直接套用的方案模板（装备创建、数值修改、套装创建、修复报告） | 4 篇 |
| `教程/` | 社区改档教程，按 20 类分目录（装备 385 / 技能 946 / 地图 101 / 杂项 107 / 高级 84 …） | 1981 篇 |
| `教程/【20】nut深度资料/` | nut 实战笔记（18.2 万字）、Squirrel 3.1 参考手册与标准库、函数注解、8 个 nut 修改实例、NutTutorial 入门 9 篇 | 38 篇 |
| `教程/【21】文件格式参考/` | ACT / Monster / Equipment / PassiveObject / AttackInfo 的文件格式语法与字段说明（英文原档） | 6 篇 |
| `教程/INDEX.md` | 全部教程的标题索引（1836 个唯一标题 / 20 分类） | 1 篇 |
| `nut脚本/` | Squirrel 脚本：API 注释 17 主题 + 资源 nut 函数声明 66 个 + 教程 45 篇 | 130 篇 |
| `词典/` | `字段注释.md`（346 条字段批注）、`技能参数.md`（2100+ 技能参数）、`目录对照.md`（目录名中文对照） | 3 篇 |
| `SAFETY.md` | 安全铁律，每次检索都会附带 | 1 篇 |
| `indexes/knowledge-index.json` | 主题路由索引（由发版脚本生成，不要手改） | — |
| `indexes/nut-api.json` | 766 条 NUT（Squirrel）API：函数名、签名、参数、返回值，供 `nut_doc_search` 查 | — |

## 怎么检索

1. `knowledge_search` 的查询词会先与**主题名**匹配，再落到该主题下的文档打分。所以查"技能伤害"会命中 `PVF教程 04 技能修改`；查"字段"会命中 `PVF字段与参数词典`。
2. 一次最多返回 5 条、单篇最多 12000 字符；返回里 `truncated=true` 表示内容被截断，需要用 `pvf_read_file` 或换更细的词再查。
3. 想找具体教程，先查 `教程/INDEX.md`（主题 `PVF教程总索引`）拿标题，再按标题关键词二次检索。
4. 问「这个 nut 函数收什么参数、返回什么」用 `nut_doc_search` 直接查 `indexes/nut-api.json`，不要去翻长篇教程。

## 使用原则

- 知识库给的是**通用规则**，目标 PVF 的**真实样本才是事实**。冲突时以样本为准。
- 教程原文的 HTML 实体已还原，`&nbsp;` 已转普通空格；抄写代码时仍按 PVF 规范用 Tab 缩进。
- 字段注释、技能参数两个词典的状态是「需验证」，只能作为线索，写入前必须复核目标 PVF。
