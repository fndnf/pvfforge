---
kb_id: "doc_2_0146"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "PVF Utility Operator Lessons Learned"
author: ""
pub_time: ""
views: 0
replies: 0
---

# PVF Utility Operator Lessons Learned

This file stores detailed incident notes, case-specific repair guidance, and expanded verification checklists. Keep the main `SKILL.md` focused on the operating workflow; add long postmortems here and link to them from the main skill only when they materially change future behavior.

## Contents

- [Lessons Learned 2026-04-27](#lessons-learned-2026-04-27)
- [Weapon passive-object effects and `.ptl` resolution](#weapon-passive-object-effects-and-ptl-resolution)
- [Custom `.ptl` creation and set-tier visual scaling](#custom-ptl-creation-and-set-tier-visual-scaling)
- [Template retheme and effect identity verification](#template-retheme-and-effect-identity-verification)
- [Equipmentpartset registry edit failure mode](#equipmentpartset-registry-edit-failure-mode)
- [Job-specific equipment-family planning](#job-specific-equipment-family-planning)
- [Weapon-family identity repair](#weapon-family-identity-repair)
- [Common `[if]` / `[then]` trigger shapes](#common-if--then-trigger-shapes)

## Lessons Learned 2026-04-27

- API-first workflow: for active PVF work, first call WebApi `getVersion` and `GetPvfPackFilePath`. If WebApi is unavailable or `GetPvfPackFilePath` has no active PVF, stop and tell the user to open the PVF in pvfUtility first. Do not start by scanning or editing disk PVF files as a substitute for the active API state. Use process command line only to disambiguate mojibake paths after API confirms an active PVF.
- PowerShell 5.x `Invoke-RestMethod` can misdecode pvfUtility UTF-8 JSON response bodies before JSON parsing, producing mojibake from valid UTF-8 bytes. For CJK-sensitive PVF reads, do not trust `Invoke-RestMethod ... .Data` as the source text. Fetch the HTTP response as raw bytes, decode explicitly with `[System.Text.Encoding]::UTF8.GetString($bytes)`, then parse JSON from that decoded string. This preserves the server's UTF-8 JSON contract and avoids mistaking client-side decode damage for stored PVF corruption.
- Keep `ImportFile` aligned with the official UTF-8 text-content contract unless a raw-byte diagnostic proves a different server contract in the active tool build. Do not upload API-returned mojibake text as CP936/GB2312 as a general rule; that can permanently corrupt CJK in large files such as `etc/equipmentpartset.etc`. For registry appends, read with explicit UTF-8 raw-byte decoding, append the minimal new `[equipment part set]` block, send a UTF-8 text request body, save, and verify by path reads plus `getFileData`.
- `GetFileList` may return a newline-delimited string instead of a JSON array in some pvfUtility builds. Normalize by splitting on CRLF before batching file reads.
- For newly appended equipment or stackable codes, code lookup endpoints can disagree with raw list registration and path reads until pvfUtility reloads its index. Verify with raw `.lst`, path reads, `GetItemInfo(filePath)`, batch lookup where available, and restart/reload before concluding the registration failed.
- PowerShell double-quoted here-strings are unsafe for PVF snippets containing literal backticks. In one set-creation task, a double-quoted registry block removed the backticked `character/partset/...` path and backticked CJK item names from `etc/equipmentpartset.etc`, leaving only section tokens. Use single-quoted here-strings plus a post-pass to replace placeholder `\t` with real tabs, or build the lines with explicit string concatenation. After importing a registry or partset file, reread the exact block and verify that backticked paths, backticked names, slot tokens, and `getFileData` parsing all survived before saving.
- When cloning equipment templates, do not assume every planned numeric field already exists in the source file. Some valid templates omit ordinary fields such as `[physical attack]` or paired equipment attack sections for specific slots. A section replacement helper must either report missing planned sections or insert them at a compatible neighboring location before import. After import/save, verify every planned field explicitly, not only representative fields.
- Do not add intuitive equipment sections just because their names sound correct or `getFileData` parses them. In one custom shoes crash, a cloned shoes file gained `[jump] 100`, but the active PVF's shoes templates used `[jump power]` and a same-slot scan found no other top-level `[jump]` equipment section. The client crashed on acquisition even though WebApi parsing succeeded. Treat the cloned template as an allowlist; any new section must pass the section provenance gate with same-slot/family evidence or be omitted.
- For Chinese text generation in PowerShell 5.x, do not replace player-facing CJK descriptions with English to avoid source-file encoding risk. This is a product/locale defect, not a harmless workaround. Use Unicode codepoint construction, an encoding-safe UTF-8 BOM script, or copy and minimally edit existing active-PVF Chinese text, then verify with `Test-PvfChineseRead.ps1` and path reads. In Chinese PVF tasks, saved English fallback text should fail verification unless the user explicitly requested English.
- Do not choose passive-object effects by ID convenience. A numeric row in `passiveobject/passiveobject.lst` proves only that an ID maps to a path; it does not prove the object is visually or thematically appropriate. Always read the `.obj`, extract `[name]` when available or fallback identity evidence when absent, and record theme-fit plus lifecycle/action safety before wiring the object into equipment or set effects.

### User-supplied passive-object effect templates

These templates were supplied by the user as useful effect references. Treat them as candidate shapes, not as pre-validated effects. Before using any of them in a PVF, resolve the passive object ID through the active PVF's `passiveobject/passiveobject.lst`, read the `.obj`, extract `[name]` or fallback identity evidence, verify lifecycle/action safety, and verify the `.ptl` argument exists or is valid for that object.

Sword dance attack visual:

```text
[if]
	[set my state]
		1
	[my state]
		`attack`
	[cooltime]
		100
[/if]

[then]
	[target]
		`myself`	-1
	[passive object]
		20065	0	0	0	0	0	`Straight3.ptl`
	[/passive object]
[/then]
```

Light-flame attack visual:

```text
[if]
	[set my state]
		1
	[my state]
		`attack`
	[cooltime]
		100
[/if]

[then]
	[target]
		`myself`	-1
	[passive object]
		8085	0	0	50	55	0	`DragonHeadEnergyBall.ptl`
	[/passive object]
[/then]
```

Invisible instant-kill visual:

```text
[if]
	[set my state]
		1
	[my state]
		`attack`
	[cooltime]
		100
[/if]

[then]
	[target]
		`myself`	-1
	[passive object]
		39002	0	0	0	0	0	``
	[/passive object]
[/then]
```

### Weapon passive-object effects and `.ptl` resolution

- Treat visible `[passive object]` procs as first-class weapon and set effects, especially when the user asks for flashy, overpowered, or obviously strong gear. `passiveobject/passiveobject.lst` is the passive object registry; use it to discover valid IDs and initial logical paths, then inspect the referenced scripts before wiring them into equipment.
- Copy complete working trigger shapes from existing equipment when possible, for example `[if]` with `[my state]`/`[attack success]`/`[cooltime]` plus `[then]` containing `[target]` and `[passive object]`. Record the obj ID, source list/script path, cooldown, target, trigger condition, and particle argument such as `` `Straight3.ptl` `` in the plan.
- PVF resource paths are often relative paths. Registry/list paths can also be logical paths whose case or directory prefix differs from the actual `GetFileContent` path. First use `GetFileList` to find the actual PVF path and casing, then normalize references relative to the containing file's directory. Resolve `../` and `../../` structurally, verify the target exists in the active PVF file list, then read/parse it.
- Obj usability check: inspect the candidate `.obj` body before use. If the object has no usable action entry, reject it categorically because it can cause a client crash. Action evidence may be `[basic motion]`, `[basic action]`, `[etc action]`, attack info, explicit destroy/lifetime data, or a known working source proc; do not require only one spelling. An empty `[basic motion]` with no other usable action/lifecycle evidence is still unsafe.
- Obj lifecycle check: before wiring a passive object into an equipment or set proc, verify it has a finite lifecycle through a usable action entry, attack info, int/string data, explicit destroy/lifetime behavior, or a known working source proc. Some skill-component objects are not self-contained. Persistent area, generator, swamp, aura, or setup objects can accumulate and lag/crash when triggered repeatedly from equipment. Do not fix this by merely adding a `.ptl`; `.ptl` controls movement/pathing and does not guarantee object destruction.
- Search and parse candidate `.ptl` files instead of choosing by filename alone. The trailing `.ptl` value in equipment `[passive object]` calls is a particle/pattern file argument consumed by the referenced object. Search active PVF candidates by exact name, nearby family paths, and equipment-specific particle folders; then read candidates with `GetFileContent`/`getFileData` and compare motion/trajectory shape, direction behavior, timing, and referenced resources against the intended proc.
- `.ptl` files used by equipment-triggered passive objects may live under `equipment/character/particle/`, not only under `passiveobject/.../particle/`.
- Parse `.ptl` content into behavior notes before selecting it. Evidence such as `[x axis]`, `[move type]`, `[move variable 1]`, `[life time]`, and `[landing type]` should support claims about movement, lifetime, or disappearance.
- If the user provides a known working `[passive object]` line, preserve it unless a parsed candidate clearly fits better. Do not invent passive object IDs, `.ptl` names, or relative resource paths because they sound plausible.
- After import/save, verify the weapon or set text contains the exact `[passive object]` line, each passive object ID exists in `passiveobject/passiveobject.lst`, referenced `.ptl` candidates were found and parsed, and `getFileData` parses the edited script without error.

### Custom `.ptl` creation and set-tier visual scaling

- If no existing `.ptl` gives the requested direction, spread, lifetime, or visual behavior, create a small custom `.ptl` instead of forcing a mismatched stock particle. First parse several nearby working `.ptl` files to learn the valid section shape, then write the new file with the same minimal grammar and verify it with `getFileData` before wiring it into equipment.
- For simple directional projectile/wave effects, valid custom `.ptl` files should be derived from the active PVF's own movement examples: file header, axis blocks, active `[move type]` syntax, movement variable ranges, `[life time]`, and landing/destruction behavior. Negative x/y movement can create opposite directions; combining x and y movement can create diagonal paths only when the source grammar supports both axes.
- Do not assume the equipment/passive object argument path must be absolute. In many PVFs the `[passive object]` particle argument is just a filename and the object resolves it from a known particle folder. Still create or verify the actual file path, commonly under `equipment/character/particle/`, and record that mapping in the plan.
- When making omnidirectional effects, prefer explicit named particles over trying to rotate one unknown particle unless the PVF has working examples proving rotation syntax for that object.
- Scale visible proc counts by set completion. Low thresholds should tease the visual identity, mid thresholds should expand it, and full set should be the obvious burst. Avoid giving the same passive-object count to low and high tiers unless intentional.
- High-frequency set procs need stricter object selection than one-off skill scripts. If a `[piece set ability]` triggers on `[attack success]` with very short cooldowns, use only passive objects proven to expire cleanly under repeated equipment-triggered spawning.
- Spread effects across set thresholds to give collection pressure. Put foundational stats and a small visual at low tier, elemental/status effects at mid tier, control/status stacks and larger visuals at high tier, and the strongest aura/elemental weapon/full visual burst at full tier. Keep every `[then]` that grants active effects behind a compatible `[if]`, usually `[attack success]` plus `[cooltime]`, unless copied source evidence shows the target PVF accepts an unconditional block.
- Set thresholds need player-facing explanation as well as implementation. Add `[parameter basic explain]` to meaningful `[piece set ability]` blocks so players know what collecting each stage does. Dramatic game phrasing is acceptable only when the script actually implements the threshold/trigger/visual identity being described.
- When rebuilding a partset after a failed regex edit, regenerate the whole `[piece set ability]` script from a known-good plan rather than patching missing nested effect blocks one by one. Then verify thresholds, trigger-pair counts, passive-object counts, and `getFileData` parsing from the saved PVF.
- After editing a `[passive object]` block, verification must inspect the text rows, not only `getFileData`. Compare the target row with the copied source row's argument count and argument types, including whether the final field is a backticked particle/path argument. Reject malformed rows where the object ID appears after the particle field or where the row has fewer/more arguments than the source shape.
- Treat combined close tags in trigger blocks as a severe crash-risk, not cosmetic formatting. Verification must reject combined close tokens and prove `[passive object]` is inside the enclosing `[then] ... [/then]` block.
- `[if] ... [/if]` and `[then] ... [/then]` are a paired trigger unit. A verifier should check adjacency and ownership together: an `[if]` trigger should be followed by its intended `[then]` action block, and action sections should parse inside that `[then]`, not beside it.
- Verification regexes must allow indentation. PVF section headers inside `[piece set ability]` are often tab-indented, so checks like `^\[if\]$` can falsely report zero triggers. Use patterns such as `(?m)^\s*\[if\]\s*$`, and report both text checks and structured `getFileData` results.

### Template retheme and effect identity verification

- A copied template can be correct for strength and set structure while wrong for theme. Do not carry over visual/proc IDs blindly when the user changes the target class, weapon identity, or fantasy. Resolve each copied `[passive object]` ID through `passiveobject/passiveobject.lst`, read the referenced `.obj`, and compare `[name]`, `[basic motion]`, `[etc motion]`, `[attack info]`, and related resources against the requested effect identity before claiming the effect is implemented.
- Descriptions are not implementation. A display string such as "blood wave", "omnidirectional slash", "Berserker aura", or "Taichu effect" is only valid if the underlying script uses compatible passive objects, appendages, statuses, elemental effects, particles, or animations. If the script still uses a mismatched source, report it as a limitation and either replace the source or leave the description unchanged.
- `.ptl` changes can alter movement/pathing, but they do not change the visual identity of the passive object. Directional routing remains the old visual unless the underlying passive object/animation is replaced with a verified theme-compatible object.
- When replacing a passive object with a target-theme object, do not assume the old particle argument remains compatible. Inspect the target `.obj` and working examples. If safe examples are absent, prefer a minimal empty particle argument with explicit X/Y offsets, then verify the block shape and `getFileData`; avoid leaving stale `.ptl` names designed for the old object.
- Conversely, do not claim directional travel, wave travel, or timed disappearance from offsets alone. X/Y offsets only change spawn positions. If the intended effect moves or disappears by path/lifetime, the `[passive object]` call must reference verified `.ptl` movement files or another verified movement mechanism.
- After retheming a set, verification must include a source-identity check: list every custom effect ID used, the registry path/name it resolves to, and whether any old-template effect ID remains. If an old-template effect ID remains intentionally, state why.
- For class/job-themed sets, do not stop at the first parse-safe visible object. First enumerate `passiveobject/passiveobject.lst` with theme keywords from the request and the active PVF naming style, then read candidate `.obj` `[name]` and implementation evidence. A generic thematic-adjacent object is only an acceptable fallback when a themed scan finds no safer match.

### Equipmentpartset registry edit failure mode

- A real failure occurred when deleting a custom set from `etc/equipmentpartset.etc`: an unsafe multiline regex replacement damaged a neighboring block, leaving orphan member-name tokens and literal backtick-newline tokens. `getFileData` still parsed the file, so the bad registry was missed until exact set ID blocks were inspected.
- Prevention checklist for every `etc/equipmentpartset.etc` mutation:
  - Regex may be used, but only after proving the exact match boundary on the current file. Confirm expected match count, inspect the matched text, and reject ambiguous or greedy matches before writing.
  - Prefer line-level ranges or a small registry-block parser when the regex is not clearly bounded.
  - Validate the exact block being removed has the expected set ID and partset path before deletion.
  - Validate the generated output before import: affected block present/absent as intended, neighboring blocks intact, no orphan member rows, no duplicate set IDs.
  - Validate the next and previous neighboring `[equipment part set]` blocks are still present after the edit.
  - Search the imported file for literal backtick-r and backtick-n tokens.
  - Extract all affected and neighboring set IDs from complete `[equipment part set]` blocks and verify expected member counts.
  - Verify each surviving member equipment still has `[part set index]` matching an existing registry block.
- When repairing this failure, remove orphan residue only after printing and validating the exact line range. Then insert the complete missing block and verify the repaired ID, neighboring IDs, duplicate IDs, literal backtick-newline tokens, member counts, and `getFileData`.

### Job-specific equipment-family planning

- A design miss occurred when job-themed sets were cloned from one armor template: names and effects were job-specific, but armor files remained in the source armor family. This is a planning failure, not just a field-edit bug.
- Before creating multiple job/class sets, explicitly write a job equipment matrix in the plan: job name, weapon family, armor family, armor mastery rationale, item code range, target paths, and any intentional deviations. Do this before cloning files.
- Treat path family, `[sub type]`, `[equipment type]`, `[item group name]`, icon family, `[move wav]`, and `equipment.lst` path as one contract. A set is not job-fitted if only the display name or effect IDs changed while the armor family remains copied from the template.
- Verification for job-specific sets must include an armor-family audit: group all armor paths by set and confirm they live in the intended family directories, then confirm each file's `[sub type]`, `[equipment type]`, `[item group name]`, icon fields, and `[move wav]` came from verified examples in that same family.
- The armor-family audit must include `[sub type]` before writing and after saving. A previous repair correctly moved armor paths and changed several identity fields, but initially missed `[sub type]`; this left the real armor type stuck on the template value.
- When the user asks for a set "for" a class/job, assume class-fit matters unless they explicitly ask for cosmetic-only naming. If the target class has a known armor/weapon identity in the active PVF, use it or call out the deviation before implementation.

### Weapon-family identity repair

- A weapon-family repair found custom weapons whose names, paths, and icons claimed one weapon family, but script fields still carried the source template family. In game this can make a weapon named as one type display or behave as another.
- Reference a verified same-family weapon from the active PVF, especially one surfaced through an official selection box. Do not hard-code a past box path; find the equivalent source in the active PVF.
- Treat weapon identity as a contract, not a single field. Audit item-code mapping, internal path, display name, `[equipment type]`, `[sub type]`, `[move wav]`, `[variation]`, every `[layer variation]` under every `[animation job]`, `[equipment ani script]`, `[icon]`, `[field image]`, `[item group name]`, weight, and durability. Decide which family-specific fields to copy and which custom fields to preserve before import.
- Active-PVF examples may show family-specific numeric/type mappings and animation-layer naming. Use verified examples from the target PVF rather than carrying hard-coded values across PVFs.
- When a cloned custom weapon has special effects or custom stats, preserve those blocks and replace only the bounded weapon-identity region. Good verification is path and code lookup plus text inspection showing no wrong-family animation layer names remain. `getFileData` alone is not enough because some visible identity failures are plain text layer-name mismatches.
- PowerShell replacement pitfall: replacing `([equipment type]...\t*)\d+` with `'$1' + 23` can generate a replacement containing `$123`, which .NET may interpret as a different capture reference and remove the section prefix. Use `${1}`, a `MatchEvaluator`, or reconstruct the whole bounded block, then print the exact neighboring lines before saving.
- After any weapon-family repair, include a control item that should remain unchanged when possible. This helps prove the audit distinguishes intended source-family items from wrong-family residue.

### Common `[if]` / `[then]` trigger shapes

- Broad active-PVF scans have found many adjacent `[if] ... [/if]` plus `[then] ... [/then]` blocks across equipment, partset, stackable, appendage, passiveobject, creature, and sampled character equipment scripts. Treat this as evidence that trigger blocks should be copied from active PVF examples whenever possible, not synthesized from memory.
- Do not assume one canonical spelling for the same concept. The active PVF may contain both `[attack success]` and `[event attack success]`, both `[use skill]` and `[event use skill]`, and both `[cooltime]` and `[cool time]`. Preserve the spelling used by the source block unless a verified nearby example proves the target context needs a different token.
- Verification regexes for trigger blocks must allow indentation because `[if]`, `[/if]`, `[then]`, and `[/then]` are often nested inside `[piece set ability]` or other parent sections. Use patterns like `(?m)^\s*\[if\]\s*$` instead of `^\[if\]$`.
- Common always-on or alive-condition shape: `[if]` with `[change status]` HP comparison, optionally with `[cooltime]`, then `[then]` targeting `myself` or enemies and applying stat, appendage, or duration effects. This is a preferred source family for constant equipment buffs and conditional stat bonuses.
- Common hit/proc shape: `[if]` with `[attack success] 1` or `[event attack success] 1`, often paired with `[cooltime]`, target/status/type checks, or dungeon checks; `[then]` usually targets `enemy -1` and applies damage modifiers, statuses, weaknesses, or `[passive object]`.
- Common defensive trigger shape: `[if]` with `[hit] 1`, sometimes with cooldown or attack-condition checks; `[then]` targets `myself` or `enemy` and applies duration, stat, active status, defense, thorn, perform-skill, or summon effects.
- Common skill trigger shape: `[if]` with `[use skill]` or `[event use skill]` plus a job token and skill ID; some examples include an explicit closing tag while others do not. Preserve the complete source section shape.
- Common dungeon/module shape: `[if]` with `[module]` containing dungeon-type mode, usually paired with alive-condition HP checks; `[then]` commonly applies conditional stats or appendages. Copy the whole `[module] ... [/module]` block because its nested end tag matters.
- Common enhancement-condition shape: `[if]` with `[equipment upgrade] ... [/equipment upgrade]`, alive-condition HP check, and cooldown; `[then]` typically applies `[equipment duration]`, `[appendage]`, or `[stat by condition]`. Preserve the exact comparisons and argument count from the source.
- For `[passive object]` procs inside `[then]`, preserve the copied source row contract exactly: object ID, the same argument count and value types, and the same particle/path field shape when present. The final argument may be an empty double-backtick value or a path/filename. After editing, audit text rows in addition to `getFileData` so a malformed replacement cannot move the object ID after the particle field.
- When scanning a large PVF for reusable trigger shapes, avoid starting with every file in the archive. A practical order is `equipment/character/partset`, `equipment/creature`, `stackable`, `appendage`, `passiveobject/character`, and then sampled or targeted `equipment/character` paths. Full archive scans can be slow or time out through WebApi; report scan scope and caps in any derived guidance.
