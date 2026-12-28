---
kb_id: "doc_2_0139"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "PVF Core Standards"
author: ""
pub_time: ""
views: 0
replies: 0
---

# PVF Core Standards

Use this reference for standards that are broader than a single endpoint or incident. Keep it concise and promote only durable rules here. Put long examples, postmortems, and case-specific repair notes in `lessons-learned.md`.

## Skill Structure Standard

- `SKILL.md`: trigger-time operating workflow, non-negotiable rules, reference map, and final reporting requirements.
- `references/webapi-endpoints.md`: endpoint startup, discovery, request shapes, and basic WebApi routing.
- `references/webapi-safe-edit.md`: backups, safe numeric edits, import/save patterns, and verification.
- `references/webapi-equipment-set.md`: equipment creation, set registration, registry edits, and booster-selection boxes.
- `references/webapi-effects.md`: trigger/effect inspection, passive objects, appendages, `.ptl`, and known effect spellings.
- `references/webapi-encoding-recovery.md`: CJK encoding diagnostics, UTF-8 handling, and restore/retry recovery.
- `references/generic-equipment-plan-template.md`: planning skeleton for equipment, weapons, accessories, sets, effects, and verification.
- `references/baseline-cache-schema.md`: reusable strength-scan cache format and user choice display.
- `references/lessons-learned.md`: incident notes, specialized checklists, repair stories, and high-risk edge cases.
- `references/pvfUtilityWebApi-README.md`: local official README copy for endpoint contracts.
- `scripts/Get-PvfActiveState.ps1`: read-only WebApi probe for version, active PVF path, and optional process command lines.
- `scripts/New-PvfBackup.ps1`: deterministic timestamped PVF backup helper. Use it with the active PVF path reported by WebApi.
- `scripts/Test-PvfChineseRead.ps1`: read-only UTF-8 diagnostic for extracting Chinese `[name]`/`[name2]` fields and detecting replacement characters. `-FilePath` is mandatory; remote WebApi hosts require explicit `-AllowRemote`.

When content feels redundant, keep the shortest operational rule in `SKILL.md` and move the detailed rationale or failure example into the most specific reference.

## Self-Learning Review Standard

Every final response after using this skill must include a concise self-learning review:

- Detours: what went slower than expected, what assumption failed, what endpoint/tool behavior was surprising, or what workaround was needed.
- Proposed optimization: the smallest reusable improvement that would prevent the same detour, such as a new reference snippet, safer verification step, helper script, search pattern, or warning.
- Skill update needed: `yes` when the lesson is durable and not already covered; `no` when the detour was one-off, environmental, user-specific, or already covered by existing guidance.

If `Skill update needed: yes`, ask the user whether to apply the skill update unless the user explicitly requested skill maintenance in the same turn. If the user requested skill maintenance, update the skill directly and report what changed. Keep this review short; it is a decision record, not a postmortem.

## Release Readiness Standard

Treat a skill revision as release-ready only after the reusable skill files and the active PVF workflow both pass their checks. A release candidate may still have known pvfUtility limitations, but those limitations must be documented and must not be confused with edit failure.

Minimum release gate:

- `CHANGELOG.md` has a current-date entry describing every helper, workflow, or reference change.
- `SKILL.md` frontmatter passes the official skill validator and contains only release-supported root keys for this skill: `name`, `description`, and `metadata`. Required release metadata lives under `metadata`: `author`, `contact`, `group`, `maintainer`, `version`, and `updated_at`. The official skill validator must be run by the maintainer in an external environment before publishing; record the pass result in the current-date CHANGELOG entry.
- `scripts/Test-SkillRelease.ps1` passes (preferred one-pass gate), or individually: `scripts/Test-SkillHealth.ps1` with `-ReleaseMode` passes with zero errors and zero warnings, and `scripts/Test-LocalPvfTextGuards.ps1` passes after any trigger, registry, encoding, import, save, or verification change.
- If import/save/verification behavior changed, run at least one disposable-PVF live regression that imports, verifies before save, saves, and verifies after save. For multi-file, registry, equipment, set, or effect work, cover a high-risk path and record the plan and backup.
- Reusable skill files contain no local absolute PVF paths, backup paths, workspace paths, or one-off test artifact paths. Absolute paths are allowed only in user-created workspace regression scripts or plan records.
- Known pvfUtility index limits are represented in the guidance. Newly appended `equipment/equipment.lst` and `stackable/stackable.lst` rows can be correct even when `ItemCodeToFileInfo`, `ItemCodesToFileInfos`, or `GetItemInfo(...).ItemCode` are stale until reload. Raw `.lst` registration, path `GetFileContent`, and `getFileData` are the authoritative verification signals for saved new files; stale code lookup must be reported separately, not repaired by repeatedly changing valid codes.

## PVF File Role Standard

- `equipment/equipment.lst`: item-code registry. Verify raw lines and path mapping after edits.
- `equipment/character/**/*.equ`: equipment item scripts. Preserve template shape, identity fields, stats, effects, and display fields unless intentionally changed.
- `equipment/character/partset/*.equ`: equipment set effect scripts. Verify thresholds, triggers, and effect blocks.
- `etc/equipmentpartset.etc`: set registry. Treat as high-risk because it is large, CJK-heavy, and easy to corrupt with broad replacements.
- `stackable/stackable.lst`: stackable item-code registry. Entries usually omit the leading `stackable/`; verify raw registrations after appends because code lookup can be stale.
- `stackable/**/*.stk`: consumables, boxes, packages, and booster-selection scripts. Preserve template token shapes, display text, icon fields, and selection category blocks.
- `passiveobject/passiveobject.lst`: passive object ID registry. Resolve IDs through this before use.
- `passiveobject/**/*.obj`: passive object implementation. Inspect before wiring into equipment effects.
- `equipment/character/particle/*.ptl` and related particle paths: movement/lifetime arguments for passive-object calls. Parse candidate files before selection.
- `stringtable.bin`: generated/managed by pvfUtility. Do not manually patch.

The root registries `equipment/equipment.lst`, `stackable/stackable.lst`, and `passiveobject/passiveobject.lst` are stable PVF contracts. Treat these paths as constants for lookup/edit workflows instead of rediscovering them, while still verifying their content and registrations in the active PVF.

## Script Section Standard

- Base stats include sections such as `[minimum level]`, `[physical attack]`, `[magical attack]`, `[equipment physical attack]`, `[attack speed]`, `[durability]`, `[rarity]`, `[price]`, and `[value]`.
- Identity/display/registration includes `[name]`, `[name2]`, `[explain]`, `[basic explain]`, `[detail explain]`, `[flavor text]`, icon paths, animation/layer sections, `[equipment type]`, `[sub type]`, `[move wav]`, `[item group name]`, `.lst` entries, and set registry rows.
- Effects include `[if]`, `[then]`, `[multiple then]`, `[active status]`, `[passive object]`, `[appendage]`, `[random option]`, `[elemental property]`, `[item aura]`, `[level linear ability]`, `[skill levelup]`, `[skill data up]`, `[all skill item]`, and related module/status sections.
- Set linkage includes `[part set index]` in member equipment, complete `[equipment part set]` blocks in `etc/equipmentpartset.etc`, and set-effect files under `equipment/character/partset/`.
- Set explanation includes `[parameter basic explain]` inside meaningful `[piece set ability]` thresholds. It is not an effect implementation, but it is part of player-facing set usability and should describe the implemented threshold rewards in readable game language.
- Section lists in this document are not permission to add those sections to every file. They are taxonomy only. A section is allowed in a target file only when it is already present in the cloned template, or when the section provenance gate proves it is valid for that slot/family/context in the active PVF.

## Section Provenance Gate

- Treat every cloned equipment, set, stackable, object, and particle template as the default allowlist. Changing values inside existing sections is lower risk; adding a section that the template did not contain is high risk.
- Before adding a new top-level section, nested section, token, ID row, or argument shape, record all of:
  - Target internal path and target slot/family/context.
  - Source internal path from the active PVF.
  - Exact copied section/block shape, including end tags, indentation, argument count, backticks, and companion sections.
  - Compatibility evidence: same slot/family when slot-sensitive, or exact copied effect block/resource evidence when effect-specific.
  - Verification method beyond `getFileData`, such as same-slot scan count, raw text comparison to the source, resource existence, or manual UI/game check.
- If same-slot or same-context search finds no active-PVF example for the new section, do not add it. Use an existing template section instead, or mark the idea deferred.
- If a post-import same-slot scan shows that the new custom file is the only file using that section, treat it as invented and remove it unless the user explicitly accepts crash risk.
- Do not treat `getFileData` parse success as proof of client safety. The WebApi parser can accept sections that the game client rejects during acquisition, inventory display, tooltip rendering, or effect application.
- For slot-specific stats, preserve the section spelling used by same-slot templates. Example: shoes in one active PVF used `[jump power]`; adding an unverified `[jump]` section was invalid even though it parsed.

For armor equipment, `[sub type]` is the armor material type and `[move wav]` is the sound used when the item drops to the ground or is moved. These must stay consistent with path family, `[equipment type]`, and `[item group name]`:

- `[sub type] 0`: cloth armor, usually `[move wav]` `CLOTH_TOUCH`.
- `[sub type] 1`: leather armor, usually `[move wav]` `CLOTH_TOUCH`.
- `[sub type] 2`: light armor, usually `[move wav]` `BONE_TOUCH`.
- `[sub type] 3`: heavy armor, usually `[move wav]` `SCRAP_TOUCH`.
- `[sub type] 4`: plate armor, usually `[move wav]` `SCRAP_TOUCH`.

## Edit Boundary Standard

- Prefer changing existing numeric values before adding new sections.
- Replace only a single known section or a bounded block between stable neighboring headers.
- When adding a section is unavoidable, add only sections that passed the section provenance gate. Insert them near the same neighboring sections used by the source/template; do not append unsupported sections by intuition.
- Avoid `\s*` in regex patterns where it can cross into the next `[section]`; use line-anchored or line-scanned replacements.
- Rebuild malformed regions from a compatible template when a file has nested sections, duplicated sections, misplaced `[grade]`/`[rarity]`, missing `[icon mark]`, or section content inside `[usable job]`.
- Preserve real tab characters, CRLF shape where practical, PVF backticks, section end tags, argument counts, and untouched CJK text.
- In PowerShell replacement strings, avoid ambiguous backreferences such as `$1` followed by digits. Use `${1}`, a `MatchEvaluator`, or explicit block reconstruction.
- For PVF snippets containing literal backticks, avoid double-quoted here-strings unless every escape is intentional and verified.

## Backup And Plan Standard

- Confirm the active PVF through WebApi before backup. Prefer `scripts/Get-PvfActiveState.ps1` for this read-only probe.
- Back up before the first import/save for every PVF-editing task. For bulk processing, create the backup before batching.
- Prefer `scripts/New-PvfBackup.ps1` for backups when running on Windows. It accepts `-PvfPath`, required `-BackupDir` unless `-UseDefaultBackupDir` is explicitly intended, and optional `-Label`, avoids same-second name collisions, verifies copied length, then prints JSON with the original path, backup path, size, and source last-write time.
- For creation, deletion, registry work, rethemes, effects, or multi-file changes, create a persistent plan before import.
- The plan must include active PVF path, backup path, item codes, set IDs, internal paths, templates, registry edits, intended stats, intended effects, encoding strategy, rollback, and verification checklist.
- After execution, update the same plan with actual imports, saved PVF path, verification results, caveats, and deviations.
- For high-risk imports, validation must happen before save as well as after save. Trigger/effect scripts, `etc/equipmentpartset.etc`, `.lst` registries, and stackable gift boxes must be reread from pvfUtility after import and structurally audited before `SaveAsPvfFile`; failed pre-save validation is a hard stop.

## Encoding Standard

- Treat the official WebApi contract as UTF-8 text for `GetFileContent` and `ImportFile` unless active-tool diagnostics prove otherwise.
- In Windows PowerShell 5.x, fetch raw bytes and decode as UTF-8 before JSON parsing for CJK-sensitive reads. Prefer `scripts/Invoke-PvfApiUtf8.ps1` for reusable GET/POST calls instead of ad hoc `Invoke-RestMethod ... .Data` reads.
- In Windows PowerShell 5.x, scripts containing Chinese literals should be run from a UTF-8 BOM file or should avoid raw CJK literals. Re-encode temporary execution scripts before running if the host uses a non-UTF-8 system code page.
- Use `scripts/Test-PvfChineseRead.ps1 -FilePath <internal-path>` as the quick diagnostic when Chinese text appears mojibake in WebApi, terminal, or logs.
- Encoding workarounds must preserve the requested display language. If the active PVF or user-facing content is Chinese, write Chinese names/descriptions/explanations through a safe encoding path; do not substitute English text just because it is easier to type safely in PowerShell.
- If writing Chinese literals is risky in the current shell, use one of these safe paths: construct strings from Unicode codepoints, save the editing script as UTF-8 with BOM before execution, copy existing active-PVF Chinese text and minimally edit it, or use pvfUtility UI for the text field.
- Do not re-upload text that is only a mojibake display artifact.
- Replacement characters or changing byte/text shape after import are stronger corruption signals than stable mojibake display.
- Avoid rewriting large CJK-heavy registries from unsafe-decoded text. Read explicitly, patch minimally, upload UTF-8, and verify sentinels or neighboring blocks.
- Do not use ASCII names as an encoding fallback unless the user explicitly requests it.

## Creation Standard

- Clone a compatible working item or set instead of writing from scratch.
- Default to value edits inside the cloned template's existing sections. Do not expand the file's section vocabulary unless the section provenance gate has passed.
- Match player-facing language to the active PVF/user request. For Chinese PVFs, new `[name]`, `[explain]`, `[basic explain]`, `[detail explain]`, `[flavor text]`, `[set name]`, `[parameter basic explain]`, and gift-box text should be Chinese unless explicitly requested otherwise.
- Choose templates from the same class, weapon/armor/accessory family, rarity/level band, and behavior style when possible.
- When creating a new file from a template, default the output path to the template's same PVF-internal directory. Template files can contain relative references to sibling resources; moving the clone to another directory requires auditing and rewriting those references before import.
- For armor, choose and preserve the intended armor material family. Do not change `[sub type]` without also matching the path family and `[move wav]` mapping from the active PVF.
- For stackable gift boxes or choice boxes, clone a working `.stk` from the same stackable type instead of synthesizing category blocks from memory. For "select one category and receive every item in that category" boxes, first find and parse an active-PVF full-category `[booster selection]` template: it should have one `[booster select category]` per choice, a category-name list, and each selected category should grant all code/count rows inside its `[equipment]` block. Copy the discovered section shapes and numeric controls from that template.
- After cloning a gift box or package, audit inherited conditions before import/save. Explicitly decide whether to keep, remove, or replace `[need material]`, `[usable job]`, `[attach type]`, expiry/delete/event restrictions, cooldowns, stackability controls, category counts, selection counts, and reward-upgrade blocks.
- Verify new item codes, set IDs, and paths are unique before import.
- Prefer new item codes after the active list high-water mark; pvfUtility lookups can be stale or order-sensitive after appends.
- For sets, align member `[part set index]`, partset `.equ`, and `etc/equipmentpartset.etc` registry ID.
- If the user asks for a class/job-specific set, decide the weapon family and armor family before cloning and record intentional deviations.

## Creative Design Guardrails

- Allowed creativity: item/set names, themes, player-facing set-stage explanations, stat/effect combinations, threshold pacing, and small supporting `.ptl` particles when grounded in active-PVF examples.
- Required boundary: every implemented effect must cite an active-PVF source path and copied block or parsed resource evidence. If no source is found, mark the effect deferred or ask for a deeper scan.
- Theme-fit is correctness, not decoration. A safe generic source is a fallback only after a theme-specific scan finds no compatible source.
- Descriptions cannot outrun implementation: `[basic explain]`, `[detail explain]`, `[parameter basic explain]`, and flavor text may be dramatic, but they must map to implemented thresholds, triggers, bonuses, resources, or explicitly deferred features.
- Strength and proc frequency must stay within the chosen baseline/limits. Use baseline scans or heuristic labels honestly, and require explicit user intent for overflow-risk or extreme values.
- Create a small custom `.ptl` only after parsing several working active-PVF `.ptl` examples with the needed movement/lifetime grammar; verify the custom file before wiring it into effects.
- Unsupported invention is forbidden: do not invent tokens, IDs, object paths, resource paths, enum values, argument shapes, or unverified effect behavior.

## Effect Standard

- Copy exact tokens and argument shapes from active-PVF examples.
- When the user asks for "special effects", "cool effects", "flashy effects", or similar broad wording, prefer visible effects implemented through verified `[passive object]` calls and existing `.obj` resources. Numeric stat boosts, skill-data changes, and text descriptions are supporting effects; they should not be treated as satisfying a visual-effect request by themselves.
- For visual/proc effects, resolve every `[passive object]`, `[appendage]`, `[item aura]`, status, animation, particle, and skill reference to active-PVF sources.
- Passive object selection must include identity evidence, not only ID existence. For each `[passive object]` ID, resolve the ID in `passiveobject/passiveobject.lst`, read the target `.obj`, extract `[name]` when present, or record other identity evidence such as object path, action names, attack info names, animation/resource paths, or a known-working source item that already uses it. Reject anonymous or irrelevant objects unless the user explicitly accepts a generic visual and the object is copied from a complete known-working equipment effect.
- For class/job-themed equipment or sets, theme-fit is part of effect correctness. Before choosing visible effects, enumerate `passiveobject/passiveobject.lst` candidates by ID/path/name keywords, read promising `.obj` files to inspect `[name]`, action, attack-info, animation, and lifecycle evidence, then prefer objects that match the requested class fantasy. A merely safe generic object is a fallback, not the default, when theme-specific candidates exist.
- Reject passive objects with no usable action entry or no safe lifecycle evidence for repeated equipment-triggered spawning. Usable action evidence can be `[basic motion]`, `[basic action]`, `[etc action]`, attack info, explicit destroy/lifetime data, or a known working source proc in the same active PVF; do not require only one section spelling.
- Verify `.ptl` movement/lifetime files when claiming directional travel, spread, or disappearance.
- If no compatible source is found quickly, record the effect as deferred or ask for a deeper scan. Do not retheme only by description.

## Verification Standard

- Verify raw text and structured parsing. Neither alone is enough for high-risk edits.
- Verify the section provenance gate after import/save: every section added beyond the cloned template must have a recorded active-PVF source and compatibility evidence. A missing source is a verification failure, even when parsing succeeds.
- Verify language preservation for player-facing text. English fallback text in a Chinese PVF is a defect unless the user requested English or the plan explicitly marks that text as temporary and not saved.
- For new/changed equipment, verify path read, raw `.lst`, code lookup after reload when needed, required sections, `[part set index]`, level, rarity, attach policy, equipment type, and planned effects.
- For new/changed stackables, verify path read, raw `stackable/stackable.lst`, `[name]`/`[explain]`, `[icon]`, `[stackable type]`, selection blocks, and every reward code row. Treat stale `ItemCodeToFileInfo` as secondary when raw registration and path parse succeed.
- For sets, verify complete registry block, member count/slots, partset path, member `[part set index]`, thresholds, and effect blocks.
- For set-effect files, verify `[parameter basic explain]` coverage for the meaningful `[piece set ability]` thresholds. Dramatic or named fantasy phrasing is acceptable, but the explanation should map back to implemented thresholds, triggers, or bonuses.
- For effects, reread the full enclosing block and audit ID references. For `[passive object]`, verify the target text row preserves the source row's argument count and argument types, including the final backticked particle/path argument when the source uses one. Do not hard-code one global row arity for all PVFs or contexts.
- For `[passive object]`, verification must include identity and theme evidence: ID lookup row, resolved `.obj` path, `[name]` or fallback identity evidence, lifecycle/action evidence, and the reason it matches the requested item/set. ID lookup plus parse success is insufficient.
- For generated or edited trigger blocks, structural parse success is not enough. Text-audit that each trigger is a complete adjacent `[if] ... [/if]` plus `[then] ... [/then]` pair, and that the `[then]` block owns its effect children rather than leaving them as top-level sections. Prefer line scanning or a small stack/block parser over broad greedy regexes, especially inside `[piece set ability]`; reject combined close/open or close/close tokens such as `[/if][then]` and `[/passive object][/then]`, because those can leave `[then]` empty or unpaired and are crash-risk in game.
- Report stale WebApi index issues separately from raw registration/path success.
- Manual pvfUtility/game inspection is preferred for display names and visual effects when possible.

## Redundancy Handling

- Do not duplicate large rules across files. Keep one source of truth and link to it.
- If a detailed lesson becomes a recurring operational rule, summarize it here and leave the original incident in `lessons-learned.md`.
- If an endpoint example becomes stale or conflicts with the official README, keep the official README as authoritative and update the relevant split WebApi reference page.
- If a checklist grows beyond what belongs in trigger-time context, move it to a reference and add a short "read this when..." pointer in `SKILL.md`.
- Remove obsolete one-off notes only after their durable lesson is represented in either this file or the relevant reference.

## Skill File Encoding Standard

- `SKILL.md` and reference markdown must be UTF-8 text without BOM.
- `SKILL.md` frontmatter must stay release-clean: root keys are `name`, `description`, and `metadata`. Keep author, contact, group, maintainer, version, and update date under `metadata`, not as root keys.
- The first three bytes of `SKILL.md` must be `2D 2D 2D` (`---`).
- After skill maintenance edits, run `scripts/Test-SkillHealth.ps1` from the skill root or by absolute path and resolve any error-level findings before using the updated skill.
