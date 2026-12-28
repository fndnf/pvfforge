---
kb_id: "doc_2_0167"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "pvfUtility Equipment And Set"
author: ""
pub_time: ""
views: 0
replies: 0
---

# pvfUtility Equipment And Set

This page is the primary reference for equipment creation, set work, registries, stackable gift boxes, booster-selection packages, and registry verification. The local official contract copy remains [pvfUtilityWebApi-README.md](pvfUtilityWebApi-README.md).

Use this page for equipment/set creation, `equipment.lst`, `stackable/stackable.lst`, `equipmentpartset.etc`, partset `.equ` files, and full-category booster selection boxes.

## Related References

- [Generic Equipment / Set Plan Template](generic-equipment-plan-template.md)
- [Equipmentpartset registry edit failure mode](lessons-learned.md#equipmentpartset-registry-edit-failure-mode)
- [Safe Edit](webapi-safe-edit.md)
- [Encoding And Recovery](webapi-encoding-recovery.md)

## Related Templates

- [Equipment Creation Plan](../templates/equipment-create-plan.md)
- [Equipment Set Creation Plan](../templates/set-create-plan.md)
- [Repair Report](../templates/repair-report.md)

## Helper Scripts

- `scripts/Get-PvfActiveState.ps1` for active PVF discovery before editing.
- `scripts/New-PvfBackup.ps1` before the first import/save.
- `scripts/Invoke-PvfApiUtf8.ps1` for UTF-8-safe `GetFileContent`, `getFileData`, `GetFileList`, and JSON reads.
- `scripts/Import-PvfFileUtf8.ps1` for single-file imports with WebApi `IsError=true`, UTF-8 BOM, and round-trip mismatch guards.
- `scripts/Save-PvfFile.ps1` for saving the active PVF with WebApi business-error and active-path mismatch guards.
- `scripts/Test-PvfChangedFiles.ps1` for reread, `getFileData`, registry, encoding, and trigger-nesting checks after import/save.

## Equipment Set Editing

Equipment set linkage has three parts:

- Member equipment files contain `[part set index]` with a numeric set ID.
- `etc/equipmentpartset.etc` registers each set under `[equipment part set]`.
- The registered set-effect file lives under `equipment/character/partset/*.equ` even though the registry path is usually written as `character/partset/*.equ`.

Registry block shape in `etc/equipmentpartset.etc`:

```text
[equipment part set]
    <set id>    `character/partset/<set-effect-file>.equ`
    `<member display name>`    `<slot token>`    <arg1>    <arg2>
    ...
[/equipment part set]
```

Observed slot tokens include:

```text
[amulet], [wrist], [ring], [coat], [shoulder], [pants], [waist], [shoes],
[weapon], [support], [magic stone],
[hat avatar], [hair avatar], [face avatar], [breast avatar], [coat avatar],
[pants avatar], [waist avatar], [shoes avatar], [skin avatar], [aurora avatar],
[artifact blue], [artifact green], [artifact red]
```

Set-effect file shape:

```text
[set name]
    `...`

[piece set ability]
    <required piece count>
    [physical attack]
        10
    [skill data up]
        `[swordman]`    67    `[dungeon type]`    `[level]`    0    `%`    20
    [/skill data up]
    [if]
        ...
    [/if]
    [then]
        ...
    [/then]
    [parameter basic explain]
        `...`
[/piece set ability]
```

Observed set-effect sections include ordinary stats (`[physical attack]`, `[HP MAX]`, speed fields), `[skill data up]`, `[if]`/`[then]`, `[multiple then]`, `[stat]`, `[appendage]`, and `[parameter basic explain]`.

Read and summarize the registry safely:

```powershell
$base = 'http://127.0.0.1:27000/Api/PvfUtiltiy'
$skillPath = '<skill-path>'
$getJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileContent' -Query @{ filePath = 'etc/equipmentpartset.etc' ; useCompatibleDecompiler = 'false' ; encodingType = 'null' }
$text = [string](($getJson | ConvertFrom-Json).data.Data)
$blocks = [regex]::Matches($text, '(?ms)^\[equipment part set\]\s*(.*?)^\[/equipment part set\]')
$sets = foreach ($b in $blocks) {
  $lines = ($b.Groups[1].Value -split "`r?`n") | Where-Object { $_.Trim() }
  $head = [regex]::Match($lines[0].Trim(), '^(\d+)\s+`([^`]*)`')
  if ($head.Success) {
    [pscustomobject]@{
      Id = [int]$head.Groups[1].Value
      RegistryPath = $head.Groups[2].Value
      PvfPath = 'equipment/' + $head.Groups[2].Value
      MemberLineCount = [Math]::Max(0, $lines.Count - 1)
    }
  }
}
$sets | Sort-Object Id | Select-Object -First 20
```

Find equipment that points to a set ID. Scope the directory as narrowly as possible and cap the scan so a casual lookup does not become a full-PVF crawl:

```powershell
$setId = 12846
$dir = '<target-equipment-directory>'
$maxFiles = 500
$encodedDir = [uri]::EscapeDataString($dir)
$listJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileList' -Query @{ dirName = $dir ; returnType = '1' ; fileType = '.equ' }
$list = $listJson | ConvertFrom-Json
$files = ([string]$list.data.Data) -split "`r?`n" | Where-Object { $_ } | Select-Object -First $maxFiles
[pscustomobject]@{ scanDirectory = $dir; scannedFileCount = $files.Count; maxFiles = $maxFiles }
foreach ($file in $files) {
  $contentJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileContent' -Query @{ filePath = $file ; useCompatibleDecompiler = 'false' ; encodingType = 'null' }
  $content = [string](($contentJson | ConvertFrom-Json).data.Data)
  if ($content -match "(?m)^\[part set index\]\s*\r?\n\s*$setId\b") { $file }
}
```

If the cap is reached or the target directory is unknown, ask before widening the scan to `equipment` or a full-PVF baseline pass.

Set editing cautions:

- Back up before editing either the registry or a set-effect file; registry mistakes can affect many items at once.
- Prefer editing the existing `equipment/character/partset/*.equ` effect file when only changing set bonuses.
- Edit `etc/equipmentpartset.etc` only when adding/removing members, changing the set ID/path, or creating a new set.
- Keep set IDs unique. Before adding a set, scan existing IDs and choose an unused ID.
- Keep every member equipment's `[part set index]` equal to the registry set ID. If an item is not activating the set, verify its part set index first.
- Preserve member line shape: display name, slot token, and two numeric arguments. Avoid rewriting CJK display names in large registries unless necessary.
- Do not use GBK/GB2312/ASCII byte upload for `etc/equipmentpartset.etc` or CJK-bearing partset `.equ` files. Follow the official README text-content API and verify on a small target first.
- In `piece set ability`, the first number is the required piece count. Do not set thresholds higher than the registered member count unless intentionally making the bonus unreachable.
- Multiple `[piece set ability]` blocks can stack at different piece counts. Verify all thresholds after edits.
- `[parameter basic explain]` is descriptive text, not the source of truth for effects. For newly created or meaningfully modified set thresholds, add or update it so player-facing text matches the implemented threshold rewards; otherwise avoid unnecessary display-text edits.

## Creating Equipment And Sets

Creation is higher risk than editing because it touches registrations, IDs, paths, and often multiple files. Prefer cloning a nearby working item/set over writing a new script from scratch.

### New Equipment Checklist

1. Choose a template item from the same family:
   - Same class/job and equipment family, for example swordman katana to swordman katana.
   - Same broad type: weapon, armor, accessory, avatar, artifact, support, magic stone, etc.
   - Similar rarity/level/effect style if possible.
2. Choose a new internal path under the same directory, for example `equipment/character/swordman/weapon/katana/my_new_kat.equ`.
3. Choose or allocate a unique item code in the relevant `.lst`; do not reuse an existing code unless replacing. When appending a new registration, prefer the current maximum code plus one instead of a low unused gap.

```powershell
$lstPath = 'equipment/equipment.lst'
$lstJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileContent' -Query @{ filePath = $lstPath ; useCompatibleDecompiler = 'false' ; encodingType = 'null' }
$lst = [string](($lstJson | ConvertFrom-Json).data.Data)
$codes = [regex]::Matches($lst, '(?m)^(\d+)\s+`[^`]+`') | ForEach-Object { [int64]$_.Groups[1].Value }
$newCode = ($codes | Measure-Object -Maximum).Maximum + 1
while ($lst -match "(?m)^$newCode\s") { $newCode++ }
$newCode
```

4. Copy the template `.equ` and update only necessary fields:
   - `[name]`, `[name2]`, descriptions only if a safe text-edit route is available.
   - Stats/effects.
   - Keep relative file/resource references valid for the clone's directory.
   - `[icon]`, `[field image]`, animation paths only if assets exist.
   - `[part set index]` if the new item belongs to a set.
5. Register the new item in the correct `.lst` file with the new item code and internal path.
6. Import the new `.equ` and updated `.lst`, reread the imported in-memory content, run structural validation, save the PVF only if that pre-save audit passes, then verify:
   - `ItemCodeToFileInfo?lstNames=equipment&itemCode=<new code>`
   - `GetFileContent?filePath=<new path>`
   - `getFileData?filePath=<new path>`
   - Raw `.lst` contains exactly one `<new code>\t` line for the new path.

If `ItemCodeToFileInfo` returns not found immediately after save but the raw `.lst` line exists and `GetItemInfo?filePath=<new path>` succeeds, suspect a stale pvfUtility item-code index. Restart pvfUtility or reload the PVF and retry the lookup before changing the registration again.

If you restart pvfUtility, wait for `GetPvfPackFilePath` to return a loaded path before retrying. A transient response such as "load PVF first" after `getVersion` succeeds means the WebApi process is up but the archive index is not ready yet.

For newly appended `stackable/stackable.lst` codes, `ItemCodeToFileInfo?lstNames=stackable` can also stay stale even when the raw list line, path read, `getFileData`, and display sections are correct. Do not keep changing the code solely to satisfy the stale lookup. Report the stale lookup separately and reload pvfUtility before retesting.

When using `ImportFiles` from Windows PowerShell 5.x, force array shape even for one item. A one-element array passed through the pipeline or converted implicitly can serialize as a single JSON object instead of `[{'FilePath':...,'FileContent':...}]`, causing no-op or malformed imports. For a single file, prefer `ImportFile?filePath=<path>` with an explicit UTF-8 text request body.

For stackable full-category selection boxes, search the active PVF for existing `[booster selection]` `.stk` files and parse their category behavior. A full-category reward box is the type where each `[booster select category]` contains an `[equipment]` block with multiple code/count rows, and selecting that category grants all rows in the block. Copy its discovered controls such as `[/need material]`, `[booster selection num]`, `[booster equipment upgrade]`, category count, and category-name shape from the parsed same-behavior template.

Creation cautions:

- Do not invent icon/image/animation asset paths. Reuse existing paths or verify assets exist first.
- Do not invent effect spellings or reference IDs.
- Preserve `[equipment type]`, `[sub type]`, `[usable job]`, animation sections, and slot-specific fields from the template unless intentionally changing type.
- For armor, `[sub type]` is the armor material type: `0` cloth, `1` leather, `2` light, `3` heavy, `4` plate. `[move wav]` is the sound used when the item drops to the ground or is moved. Keep both aligned with the template path; observed mappings include cloth/leather `CLOTH_TOUCH`, light `BONE_TOUCH`, and heavy/plate `SCRAP_TOUCH`.
- Keep the `.lst` registration path style consistent with the list file. `equipment/equipment.lst` entries usually omit the leading `equipment/`, while API file reads use the full internal path with `equipment/`.
- For new CJK names or descriptions, distinguish actual corruption from tool-display mojibake before rewriting. Stable mojibake after UTF-8 upload may be only pvfUtility display decoding and needs in-client or byte-level confirmation; replacement-character output after a different upload path is a stronger corruption signal.
- New string fields may look like mojibake in WebApi output while still being valid in pvfUtility or the game client. In one observed workflow, `[name]`, `[basic explain]`, and `[detail explain]` changes were accepted by `ImportFile`, parsed by `getFileData`, and manually verified as working. Treat WebApi mojibake as a display/encoding symptom unless manual UI/game inspection or structural parsing shows a real failure.
- If restart verification or `ItemCodeToFileInfo` disagrees with a successful manual UI/game check, report that WebApi indexing/string lookup is inconsistent. Do not repeatedly re-import text solely to satisfy WebApi display. Use raw `.lst`, path reads, `getFileData`, and manual inspection together.
- If CJK names/descriptions are needed, use official README-aligned UTF-8 text upload or edit in pvfUtility UI/another verified encoding-safe path. Otherwise preserve existing UTF-8 text and avoid display-text rewrites.
- For high-risk new files or registry edits, import first, then reread the imported in-memory content and validate structure before saving. If the pre-save read shows malformed trigger pairing, missing registration rows, damaged backticks, or unintended inherited template restrictions, correct and re-import before `SaveAsPvfFile`.

### New Equipment Set Checklist

1. Choose a set template of the same type:
   - Normal equipment set, avatar set, artifact set, or class-specific set.
2. Pick an unused set ID:

```powershell
$registryJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileContent' -Query @{ filePath = 'etc/equipmentpartset.etc' ; useCompatibleDecompiler = 'false' ; encodingType = 'null' }
$text = [string](($registryJson | ConvertFrom-Json).data.Data)
$ids = [regex]::Matches($text, '(?ms)^\[equipment part set\]\s*(\d+)') | ForEach-Object { [int]$_.Groups[1].Value }
$ids | Sort-Object -Descending | Select-Object -First 20
```

3. Choose a new set-effect path under `equipment/character/partset/`, but register it in `etc/equipmentpartset.etc` without the leading `equipment/` prefix, matching existing registry style.
4. Copy the template set-effect `.equ` and update `[set name]`, `[piece set ability]` thresholds/effects, and optional descriptions.
5. Add a complete `[equipment part set]` block to `etc/equipmentpartset.etc`:
   - First line: new set ID and registry path.
   - Member lines: display name, slot token, arg1, arg2.
   - Preserve member line shape from a compatible set.
6. Update every member equipment `.equ` with `[part set index]` equal to the new set ID.
7. Import all changed files together where possible: new partset `.equ`, updated member `.equ` files, updated `equipmentpartset.etc`, and any `.lst` changes.
8. Save and verify:
   - Registry contains the new set ID exactly once.
   - Set-effect path reads successfully with `equipment/` prefix.
   - Member equipment files contain the new `[part set index]`.
   - `getFileData` parses the registry and set-effect file.
   - Meaningful `[piece set ability]` thresholds include `[parameter basic explain]` text that tells players what the set stage does.

Set creation cautions:

- Do not set `[piece set ability]` thresholds above the number of registered members unless intentionally unreachable.
- Do not mix incompatible slot tokens, for example avatar slots with armor slots, unless copying a known hybrid pattern.
- If adding only a bonus to an existing set, do not create a new set; edit the existing set-effect file.
- If creating a set from existing items, consider whether changing their `[part set index]` removes them from an old set.

## Booster Selection Full-Category Equipment Box Template

Use this pattern when a stackable gift box should let the player choose one category, then receive every equipment row inside that chosen category. This is the observed shape for armor-type boxes and full-set choice boxes. Prefer cloning a current-PVF `.stk` with the same shape, then replacing only display text, reward codes, category names, icon, attachment policy, level, and registration.

Minimal one-level category shape:

```text
#PVF_File

[name]
    `Box name`

[explain]
    `When opened, choose one category to receive all equipment in that category.`

[flavor text]
    `Optional bottom gray description.`

[grade]
    1

[rarity]
    4

[icon mark]
    `item/iconmark.img`    68

[usable job]
    `[all]`
[/usable job]

[attach type]
    `[trade]`

[minimum level]
    1

[icon]
    `Item/stackable/consumption.img`    2102

[stackable type]
    `[booster selection]`    0

[move wav]
    `BONE_TOUCH`

[booster category num]
    1    <category-count>

[booster selection num]
    0

[booster select category]
    0    0
    [equipment]
        <equipment-code>    <count>
        <equipment-code>    <count>
    [/equipment]
[/booster select category]

[booster category name]
    `Choose category.`
    `Category 1 display name`
[/booster category name]
```

Interpretation:

- `[stackable type]` must be `` `[booster selection]` 0 `` for this choice-box style.
- `[booster category num]` first value is the menu depth. For a simple one-screen choice, use `1`; the second value is the number of selectable categories.
- `[booster selection num]` is observed as `0` for "choose one category and grant all rows inside that category" full-category boxes. Do not change it unless the active PVF has a matching example for the desired behavior.
- Each `[booster select category]` first line maps a category index to a sub-index. For one-level category boxes, use `0 0`, `1 0`, `2 0`, and so on.
- The `[equipment]` block inside a category grants every `<code> <count>` row after that category is selected. It is not one-random-row behavior.
- `[booster category name]` first line is the prompt. The remaining lines must match category indexes and count from `[booster category num]`.
- Optional category-local blocks such as `[booster equipment upgrade]` can appear before `[equipment]` if the source template uses them. Preserve their exact source shape or omit them for ordinary unupgraded equipment rewards.
- Register the new `.stk` in `stackable/stackable.lst`; the list path usually omits the leading `stackable/`.
- When cloning a box, audit inherited restrictions and costs before saving: `[need material]`, `[usable job]`, `[attach type]`, expiry/delete/event-only conditions, cooldowns, reward-upgrade blocks, category counts, and `[booster selection num]`.

Verification:

- Reread the `.stk` by path and confirm `[stackable type]`, `[booster category num]`, `[booster selection num]`, every `[booster select category]`, every `[equipment]` code/count row, and `[booster category name]`.
- `getFileData` should parse the `.stk` and show one `[booster select category]` per choice with an enclosed `[equipment]` child.
- Reread `stackable/stackable.lst` and confirm the stackable code maps to the path without a leading `stackable/`.
- After save/reload, check `ItemCodeToFileInfo?lstNames=stackable&itemCode=<box-code>`. If raw registration and path reads are correct but lookup fails before reload, report it as a stale index rather than changing the code immediately.
- For reward codes, verify all referenced equipment codes exist through raw `equipment/equipment.lst`, path reads, or `ItemCodeToFileInfo` after reload.

## Migration Status

Equipment set editing, equipment/set creation, registry cautions, and booster-selection box content has been fully migrated here.
