---
kb_id: "doc_2_0144"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "Generic PVF Equipment / Set Plan Template"
author: ""
pub_time: ""
views: 0
replies: 0
---

# Generic PVF Equipment / Set Plan Template

Use this as the default planning shape for creating or modifying PVF equipment, weapons, accessories, or equipment sets. Do not assume a request means a fixed top-tier recipe; convert the user's wording into an explicit strength profile, creative design boundary, and effect plan before importing files.

## Contents

- [Strength Profile](#strength-profile)
- [Required Plan Fields](#required-plan-fields)
- [Equipment Attach Type Policy](#equipment-attach-type-policy)
- [Equipment Magic Seal / Random Option Policy](#equipment-magic-seal--random-option-policy)
- [Effects / Special Effects Plan](#effects--special-effects-plan)
- [Strength-Scaled Defaults](#strength-scaled-defaults)
- [Plan Record Skeleton](#plan-record-skeleton)
- [Verification Checklist](#verification-checklist)

## Strength Profile

Classify the requested strength before editing:

- Version-fit / balanced: scan comparable equipment first when possible; keep values near the active PVF's current top tier.
- Strong: above comparable equipment, but avoid extreme values and avoid unsupported effects.
- Top-tier / version-top: clearly best-in-slot or near best-in-slot; can exceed current top tier, but still verify section shapes and likely client limits.
- Overpowered / GM: intentionally extreme; still avoid numeric values likely to overflow or break parsing unless the user explicitly requests them.
- Custom: use user-provided numbers, level policy, class policy, trade/attach policy, or named effects exactly as constraints.

Record whether tuning is baseline-scanned or heuristic.

Before finalizing the plan, ask the user whether to tune against the current PVF's existing equipment strength only when the request uses a vague or relative strength target, or when the user asks for version-fit balance. State that targeted or broad scans consume more tokens/context and time because they read and summarize many item scripts. If the user already explicitly chose heuristic/no-scan tuning, record that choice and continue without asking again.

- Heuristic / no scan: scale from the user's wording and mark the result as heuristic.
- Targeted scan: inspect comparable items in the same slot, family, level band, rarity, or set tier.
- Deeper scan: inspect broader comparable equipment or multiple tiers before choosing values/effects.

If the user chooses a scan, check the baseline cache first:

- Structured cache: `pvf-baselines/<baseline-id>/baseline.json`.
- Human summary: `pvf-baselines/<baseline-id>/baseline.md`.
- Index: `pvf-baselines/manifest.json`.

Always show available matching or nearby baselines to the user before scanning or reusing. List at least baseline id, scan scope, created time, source PVF path, and advisory change signals. File size, mtime, pvfUtility version, and hashes are advisory only; they should not automatically invalidate a baseline because this skill may change the PVF after a scan. Ask the user to choose reuse, rescan, or supplemental scan.

## Required Plan Fields

Before any import/save, write these fields to the persistent plan record:

- Active PVF path reported by `GetPvfPackFilePath`.
- Backup path to create.
- User request and constraints copied verbatim where useful.
- Strength profile and whether it is heuristic or baseline-scanned.
- User choice on current-PVF strength scan, including scan scope and token/time caveat.
- Baseline cache status: none, created, reused, stale, or ignored; include `baseline.json` and `baseline.md` paths when applicable.
- Slot model and item count.
- Template source paths for every created/modified item.
- Section provenance table for every section/token/argument shape added beyond the cloned template. Include source path, same-slot/family evidence, copied shape, and verification. If no source exists, mark the requested idea deferred rather than adding the section.
- New item codes and set IDs, chosen after the current high-water range unless replacing existing items intentionally.
- New PVF-internal output paths. When cloning from a template, default each output path to the template's same directory unless relative references have been audited and rewritten.
- `.lst` registrations to add or modify.
- Set registry block to add or modify in `etc/equipmentpartset.etc`.
- Base stat changes by item and set threshold.
- Effects / special effects plan.
- Creative design boundary: allowed names/themes/explanations/effect combinations, active-PVF sources required for implementation, and deferred unsupported ideas.
- Section provenance: active-PVF source evidence for every new section/token/argument shape not already present in the cloned target template.
- Set explanation plan for `[parameter basic explain]` when creating or modifying set-effect thresholds.
- Player-facing language plan. For Chinese PVFs or Chinese user requests, names, explanations, set text, and gift-box text must be Chinese unless the user explicitly asks otherwise.
- Attach policy. Default equipment `[attach type]` to `[free]` unless the user explicitly requests another trade policy.
- Magic seal / random option policy. Default to no `[random option]` magic seal unless explicitly requested and slot-compatible.
- Encoding strategy.
- Verification checklist.
- Rollback path and caveats.

## Equipment Attach Type Policy

Use these `[attach type]` tokens for PVF equipment trade behavior:

- `[free]`: unrestricted / 不限制. Use this by default for newly created equipment unless the user requests otherwise.
- `[sealing]`: sealing / 封装.
- `[trade]`: untradeable / 不可交易.
- `[account]`: account-bound / 帐号绑定.
- `[trade delete]`: cannot trade and cannot delete / 无法交易、删除.
- `[sealing trade]`: sealing and untradeable / 封装且不可交易.

When cloning an item, replace the source attach policy with the planned policy instead of inheriting a restrictive template value by accident.

## Equipment Magic Seal / Random Option Policy

For equipment, adding this block enables the magic seal label:

```text
[random option]
    1
```

Default to not adding magic seal / `[random option] 1` on newly created equipment. Some equipment slots do not fit magic seal behavior, such as auxiliary equipment, and Seria cannot remove magic seals from those unsupported items. Add it only when the user explicitly requests magic-sealed equipment and the target slot is known to support it. To cancel magic seal on an item, remove the `[random option]` block.

## Effects / Special Effects Plan

Every creation plan must include this section, even for stats-only work.

For each planned effect, record:

- Effect type: visual aura, animation/layer, attack proc, cast proc, room/dungeon condition, self buff, party aura, enemy debuff, active status, passive object, appendage, elemental property, skill level/data change, random option, item aura, or set-threshold effect.
- Creative intent: what the player should see, feel, or understand, including theme-fit and set-stage fantasy when relevant.
- Active-PVF source path and exact copied block, for example `[if]` + `[then]`, `[multiple then]`, `[appendage]`, `[passive object]`, `[item aura]`, `[animation job]`, or `[skill data up]`.
- For every `[passive object]`, record ID, `passiveobject.lst` row, resolved `.obj` path, `[name]` or fallback identity evidence, and why it matches the theme. Do not use an object ID based only on numeric lookup.
- Target PVF path and threshold, if it is a set effect.
- Compatibility/safety evidence: why the source is compatible with the target family/version, IDs/resources exist, and object/lifecycle/particle behavior is safe.
- Parameter changes: probability, cooldown, duration, stat amount, status level, appendage ID, passive object ID, element, skill IDs, `.ptl` path, or count.
- Verification: reread full enclosing block, `getFileData`, path read, source ID/resource audit, and manual UI/game inspection when visual effects matter.

If no effect is implemented, explicitly write one of:

- `Stats only by user request.`
- `Special effects deferred: no compatible source found in quick scan.`
- `Special effects deferred pending deeper effect-source scan.`

Do not silently omit effects from the plan. Creative descriptions or names do not count as implemented effects unless backed by script blocks and verified resources.

## Strength-Scaled Defaults

These are planning guides, not hard-coded numbers:

- Balanced: clone comparable item/set, adjust values in the same order of magnitude, copy only existing compatible effects.
- Strong: increase baseline stats moderately and add one or two compatible effects from active PVF sources.
- Top-tier / version-top: use high stats, multiple set thresholds, and at least one meaningful copied effect/proc/aura when the active PVF has a compatible source.
- Overpowered / GM: use extreme but parse-safe values, multiple thresholds, and explicit effects. Values above `9999999` require explicit user intent because clients or server code may clamp or overflow.

## Plan Record Skeleton

```markdown
# PVF Plan: <short task>

## Request

- User request:
- Strength profile:
- Current-PVF strength scan choice:
- Scan scope:
- Token/time caveat shown to user:
- Baseline cache:
- Baseline JSON:
- Baseline summary:
- Constraints:
- Creative design boundary:
- Player-facing language:
- Chinese text writing method:
- Attach policy:
- Magic seal / random option policy:

## Active PVF And Backup

- Active PVF:
- Backup:
- Rollback:

## IDs And Paths

| Code/ID | Name | Slot | Template | Output path |
|---:|---|---|---|---|

Record whether each output path stays in the template directory. If not, list every relative reference in the template and how it was rewritten or verified.

## Stats Plan

| Item/threshold | Planned stats |
|---|---|

## Section Provenance

| Target | New section/token/shape | Active-PVF source | Same-slot/family evidence | Copied shape / insertion point | Decision |
|---|---|---|---|---|---|

Use this table for ordinary stats as well as effects. If a field is not present in the template and has no compatible source, write `deferred` in Decision and do not add it.

## Effects / Special Effects

| Effect | Creative intent | Active-PVF source path/block | Object identity/theme evidence | Compatibility/safety evidence | Parameters | Verification |
|---|---|---|---|---|---|

## Set Player-Facing Explanations

| Threshold | Implemented effect summary | `[parameter basic explain]` plan |
|---:|---|---|

Use readable game language for set-stage explanations. Dramatic names and fantasy phrasing are acceptable when they help players understand the reward, as long as the text is tied to implemented thresholds, triggers, or bonuses.
For Chinese PVFs or Chinese user requests, write this text in Chinese. Do not use English as an encoding workaround; record the safe Chinese writing method in the plan.

## Registry Plan

- `.lst` changes:
- `etc/equipmentpartset.etc` changes:

## Execution Log

- Pending before import.

## Verification Results

- Pending before import.

## Caveats

- Pending before import.
```

## Verification Checklist

- Raw `.lst` contains every planned registration.
- Every new/modified item path can be read by `GetFileContent`.
- `getFileData` parses representative items and set/effect files.
- Every member item has the planned `[part set index]`, `[minimum level]`, rarity, attach policy, and equipment type.
- Set registry contains the planned slot names and set file path.
- Every planned effect block is present with balanced start/end sections.
- Every section/token/argument shape added beyond the cloned template appears in the Section Provenance table with active-PVF source evidence. `getFileData` parse success alone is not enough.
- Every implemented effect has an active-PVF source path/block or parsed resource evidence; unsupported creative ideas are marked deferred.
- Every `[passive object]` has ID lookup, resolved `.obj` path, `[name]` or fallback identity evidence, theme-fit rationale, and lifecycle/action evidence. Numeric ID existence alone is not enough.
- Meaningful set thresholds include `[parameter basic explain]` text that describes the implemented rewards in player-facing language.
- Player-facing names, descriptions, set explanations, and gift-box text match the requested/active PVF language. English fallback in a Chinese PVF is a verification failure unless explicitly requested.
- Copied ID-based effects reference IDs that exist in the active PVF.
- Visual effects are manually inspected in pvfUtility/game when possible.
- CJK names/descriptions are not replacement-character corrupted.
- Any stale `ItemCodeToFileInfo` index issue is reported separately from raw registration/path success.
