---
kb_id: "doc_2_0174"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "set-create-plan"
author: ""
pub_time: ""
views: 0
replies: 0
---

---
plan_meta:
  template: set-create-plan
  risk: ""
  active_pvf: ""
  backup_path: ""
  changed_paths: []
  item_codes: []
  set_ids: []
  verification_status: pending
  rollback_source: ""
---

# Equipment Set Creation Plan

## Request

- User request:
- Risk level: High / Critical
- Reason for risk level:
- Creative boundary:

## Active PVF

- `getVersion`:
- `GetPvfPackFilePath`:
- Process evidence when needed:

## Set Identity

- Set name / display language:
- Set ID:
- Member count:
- Member item codes and paths:
- Partset `.equ` path if used:

## Template Evidence

- Source set path/block:
- Same family evidence:
- Sections copied as-is:
- Sections changed:
- New sections and provenance evidence:

## Registry Work

- `etc/equipmentpartset.etc` source state:
- Complete `[equipment part set]` block:
- Neighboring block sentinels:
- Duplicate set ID scan:
- Member row count check:

## Set Effects

- Thresholds:
- Implemented stat/skill/status effects:
- Trigger/effect source paths:
- Passive object / appendage / `.ptl` evidence:
- `[parameter basic explain]` text matches behavior:
- Deferred effects:

## Backup

- Backup path:
- Backup timestamp:
- Backup length verification:

## Import And Save

- Files imported together:
- Pre-save registry audit:
- Save endpoint/result:

## Verification

- Reread member files:
- Reread set/equipmentpartset files:
- `getFileData` parse:
- Full enclosing effect block audit:
- Lookup by item code/path:
- Visual/manual verification limitation:

## Rollback

- Restore source:
- Registry removal plan:

## Final Notes

- Changed PVF-internal files:
- Caveats:
