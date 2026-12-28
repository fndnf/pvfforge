---
kb_id: "doc_2_0173"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "repair-report"
author: ""
pub_time: ""
views: 0
replies: 0
---

---
plan_meta:
  template: repair-report
  risk: ""
  active_pvf: ""
  backup_path: ""
  changed_paths: []
  item_codes: []
  set_ids: []
  verification_status: pending
  rollback_source: ""
---

# Repair Report

## Reported Problem

- User report:
- Risk level: Medium / High / Critical
- Affected PVF:
- Suspected files:

## Active PVF

- `getVersion`:
- `GetPvfPackFilePath`:
- Process evidence when needed:

## Defect Evidence

- Broken PVF-internal paths:
- Structural symptoms:
- Encoding symptoms:
- Lookup symptoms:
- Reproduction / read evidence:

## Intended Behavior To Preserve

- User constraints:
- Item codes / set IDs / paths to preserve:
- Known-good effect IDs or source blocks:
- Display language strategy:

## Repair Strategy

- Restore from backup or regenerate from template:
- Source template / backup path:
- Minimal changes to reapply:
- Sections intentionally removed:
- Sections intentionally preserved:

## Backup

- Backup before repair:
- Backup timestamp:
- Backup length verification:

## Import And Save

- Files imported together:
- Pre-save audit:
- Save endpoint/result:

## Verification

- Reread repaired paths:
- `getFileData` parse:
- Registry sentinels intact:
- Effect block nesting valid:
- CJK text diagnostic:
- Manual/game verification limitation:

## Rollback

- Restore source:
- Restore steps:

## Final Notes

- Changed PVF-internal files:
- Residual risk:
- Follow-up lesson candidate:
