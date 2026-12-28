---
kb_id: "doc_2_0164"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "pvfUtility Effects"
author: ""
pub_time: ""
views: 0
replies: 0
---

# pvfUtility Effects

This page is the primary reference for trigger/effect inspection, passive objects, appendages, `.ptl`, known effect spellings, and visible-effect implementation. The local official contract copy remains [pvfUtilityWebApi-README.md](pvfUtilityWebApi-README.md).

Use this page when adding or reviewing combat triggers, special effects, passive object rows, appendages, item aura, animation job, skill data, status effects, or broad requests such as "cool effects" and "flashy effects".

## Related References

- [Creative Design Guardrails](core-standards.md#creative-design-guardrails)
- [Effect Standard](core-standards.md#effect-standard)
- [Lessons Learned](lessons-learned.md)
- [Safe Edit](webapi-safe-edit.md)
- [Encoding And Recovery](webapi-encoding-recovery.md)

## Helper Scripts

- `scripts/Get-PvfActiveState.ps1` for active PVF discovery before editing.
- `scripts/New-PvfBackup.ps1` before the first import/save.
- `scripts/Invoke-PvfApiUtf8.ps1` for UTF-8-safe `GetFileContent`, `getFileData`, `GetFileList`, and JSON reads.
- `scripts/Import-PvfFileUtf8.ps1` for single-file imports with WebApi `IsError=true`, UTF-8 BOM, and round-trip mismatch guards.
- `scripts/Save-PvfFile.ps1` for saving the active PVF with WebApi business-error and active-path mismatch guards.
- `scripts/Test-PvfChangedFiles.ps1` for reread, `getFileData`, registry, encoding, and trigger-nesting checks after import/save.

## Trigger Block Inspection

Use this when an item has procs or special effects. The example below is `Yodo Siran`, item code `27668`, internal path `equipment/character/swordman/weapon/katana/n_kat_yodosiran.equ`.

Text form:

```text
[if]
    [cooltime]
        7500
    [attack success]
        1
[/if]

[then]
    [target]
        `enemy` -1
    [duration]
        5000
    [probability]
        2
    [active status]
        `stun` 40
[/then]
```

Interpretation:

- `[if]` defines the trigger gate: this proc has a 7500 ms internal cooldown and triggers on successful attack.
- `[then]` defines the effect: target enemy, duration 5000 ms, probability 2, apply `stun` at level 40.
- To strengthen this existing proc without changing structure, lower `[cooltime]`, raise `[probability]`, raise `[duration]`, or raise the status level in `[active status]`.
- To add new proc behavior, find a similar complete `[if]`/`[then]` block from another item and copy the whole block. Verify balanced section tags.

Structured inspection:

```powershell
$base = 'http://127.0.0.1:27000/Api/PvfUtiltiy'
$skillPath = '<skill-path>'
$filePath = 'equipment/character/swordman/weapon/katana/n_kat_yodosiran.equ'
$dataJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'getFileData' -Query @{ filePath = $filePath }
$data = $dataJson | ConvertFrom-Json
$data.data.Data |
  Where-Object SectionName -in '[if]','[then]','[skill levelup]','[random option]' |
  ConvertTo-Json -Depth 20
```

Regex extraction from `GetFileContent`:

```powershell
$getJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileContent' -Query @{ filePath = $filePath ; useCompatibleDecompiler = 'false' ; encodingType = 'null' }
$r = $getJson | ConvertFrom-Json
[regex]::Matches($r.data.Data, '(?s)\[if\].*?\[/if\]\s*\r?\n\s*\[then\].*?\[/then\]') |
  ForEach-Object { $_.Value }
```

Safe numeric strengthening example:

```powershell
$content = [regex]::Replace($content, '(?s)(\[if\].*?\[cooltime\]\s+)\d+', '${1}100')
$content = [regex]::Replace($content, '(?s)(\[then\].*?\[duration\]\s+)\d+', '${1}30000')
$content = [regex]::Replace($content, '(?s)(\[then\].*?\[probability\]\s+)\d+', '${1}100')
$content = [regex]::Replace($content, '(?s)(\[then\].*?\[active status\]\s+`stun`\s+)\d+', '${1}999')
```

After changing nested trigger blocks, upload according to the official README text-content contract unless a small tested target proves another encoding path is required. Verify both `GetFileContent` and `getFileData`.

## Effect Section Taxonomy

These sections were observed in katana equipment and should be treated as gameplay-affecting, not just display text.

Top-level always-on or static effects:

- `[skill levelup]`: direct skill level bonuses, usually job + skill id/range values.
- `[skill data up]`: modifies skill data such as level, attack, cooldown, or dungeon-type scoped values.
- `[all skill item]` / `[all skill item container]`: broad all-skill level bonuses with growtype, level bounds, phases, and extra conditions.
- `[elemental property]`: gives the weapon an element such as light/dark/fire/water.
- `[all elemental attack]`, `[fire attack]`, `[water attack]`, `[light attack]`, `[dark attack]`: elemental attack bonuses.
- `[item aura]`: aura-style element/stat effect, for example dark element + value + radius/duration-looking fields.
- `[spectrum]`: visual spectrum/aura parameters; can be tied to special-looking equipment.
- `[level linear ability]`, `[level section ability]`, `[level section ani]`: growth equipment scaling and level-bracket stats/animation.
- `[random option]`: random option / magic seal support. For existing items, do not remove unless intentionally disabling randomization or magic seal. For newly created equipment, default to no `[random option] 1` unless the user explicitly requests magic-sealed equipment and the target slot supports it.
- `[character item check]`: equip or character condition checks.

Observed `[if]` condition/gate sections:

- Trigger events: `[attack success]`, `[event attack success]`, `[hit]`, `[after attack]`, `[casting]`, `[use skill]`, `[event use skill]`, `[use command]`, `[combo]`, `[target death]`, `[party death]`.
- Gating checks: `[cooltime]`, `[cool time]`, `[is stat]`, `[my state]`, `[my appendage]`, `[target active status]`, `[target type]`, `[character]`, `[dungeon check]`, `[party count]`, `[consume item]`.

Observed `[then]` effect/action sections:

- Targeting/timing: `[target]`, `[duration]`, `[equipment duration]`, `[probability]`, `[then probability]`, `[time]`.
- Status and buffs: `[active status]`, `[change status]`, `[set my state]`, `[stat]`, `[stat by condition]`, `[stat change]`, `[stat change by stat]`, `[restore]`, `[weakness]`.
- Damage and combat modifiers: `[add absolute damage]`, `[increase damage]`, `[increase critical damage]`, `[elemental weapon]`, `[element]`, `[thorn]`.
- Skill behavior: `[skill]`, `[skill cooltime reset]`, `[skill super armor]`.
- Spawn/attach effects: `[passive object]`, `[appendage]`, `[module]`, `[speech on]`.
- PVP reductions: `[reduce probability at pvp module]`, `[reduce probability to human armor at pvp module]`, `[reduce duration to human armor at pvp module]`.

Editing guidance:

- For broad user requests such as "cool effects", "flashy effects", or "special effects", default to visible effects first: find a working `[passive object]` proc that references an existing `.obj`, verify the `.obj` and any `.ptl`/animation resources, then copy the complete compatible trigger block. Use numeric stat or skill-data effects as supplemental power, not as the only implementation of a visual-effect request.
- Prefer strengthening existing values over adding new sections.
- For `[passive object]`, `[appendage]`, `[module]`, and `[skill]`, IDs must refer to existing scripts/resources; copy from a working item unless the ID is known.
- For `[skill data up]` and `[all skill item]`, preserve job/growtype, skill id, phase, condition, and bound structure; only adjust numeric value fields first.
- For growth sections, update all related level brackets consistently or the item may scale unevenly.

## Effect Spelling Discovery

Before writing enum-like values, extract real tokens from the active PVF. Do this per target equipment family when possible because private servers may add custom spellings. Keep this as a targeted-directory scan; add a cap or ask before widening beyond the chosen family directory.

Extract backtick values used by specific sections:

```powershell
$base = 'http://127.0.0.1:27000/Api/PvfUtiltiy'
$skillPath = '<skill-path>'
$dir = 'equipment/character/swordman/weapon/katana'
$maxFiles = 500
$listJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileList' -Query @{ dirName = $dir ; returnType = '1' ; fileType = '.equ' }
$list = $listJson | ConvertFrom-Json
$files = ([string]$list.data.Data) -split "`r?`n" | Where-Object { $_ } | Select-Object -First $maxFiles
$sections = 'active status','change status','target','elemental property','elemental weapon','item aura','skill group','skill phase','extra condition','target type','my state','module'
$values = @{}
foreach ($section in $sections) { $values[$section] = @{} }

foreach ($file in $files) {
  $contentJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileContent' -Query @{ filePath = $file ; useCompatibleDecompiler = 'false' ; encodingType = 'null' }
  $text = [string](($contentJson | ConvertFrom-Json).data.Data)
  foreach ($section in $sections) {
    $pattern = '(?ms)^\s*\[' + [regex]::Escape($section) + '\]\s*(.*?)(?=^\s*\[[^\]/]|^\s*\[/|\z)'
    foreach ($m in [regex]::Matches($text, $pattern)) {
      foreach ($v in [regex]::Matches($m.Groups[1].Value, '`([^`]*)`')) {
        $token = $v.Groups[1].Value
        if (-not $values[$section].ContainsKey($token)) {
          $values[$section][$token] = [pscustomobject]@{ Count = 0; Sample = $file }
        }
        $values[$section][$token].Count++
      }
    }
  }
}
```

Extract numeric reference lines for ID-based effects:

```powershell
$numericSections = 'appendage','passive object','skill','module'
$out = @{}
foreach ($section in $numericSections) { $out[$section] = @{} }

foreach ($file in $files) {
  $contentJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileContent' -Query @{ filePath = $file ; useCompatibleDecompiler = 'false' ; encodingType = 'null' }
  $text = [string](($contentJson | ConvertFrom-Json).data.Data)
  foreach ($section in $numericSections) {
    $pattern = '(?ms)^\s*\[' + [regex]::Escape($section) + '\]\s*(.*?)(?=^\s*\[[^\]/]|^\s*\[/|\z)'
    foreach ($m in [regex]::Matches($text, $pattern)) {
      $line = (($m.Groups[1].Value -split "`r?`n") | Where-Object { $_.Trim() } | Select-Object -First 1).Trim()
      if ($line -and -not $out[$section].ContainsKey($line)) {
        $out[$section][$line] = [pscustomobject]@{ Count = 0; Sample = $file }
      }
      if ($line) { $out[$section][$line].Count++ }
    }
  }
}
```

Use the sample file as the source of truth for argument shape. For example, do not write `[passive object] 990000` alone if the working item uses a full argument line:

```text
990000    0    0    0    0    -1    ``
```

## Known Equipment Effect Spellings

Observed in `equipment/character/swordman/weapon/katana` in one active PVF. Verify again in the target PVF before use.

Targets:

- `all enemy`
- `enemy`
- `enemy near`
- `myself`
- `party`

Statuses for `[active status]`:

- `bleeding`
- `bless`
- `blind`
- `burn`
- `curse`
- `freeze`
- `haste`
- `hold`
- `lightning`
- `poison`
- `slow`
- `stun`

Elements:

- `[dark element]`
- `[fire element]`
- `[light element]`
- `[water element]`
- `dark`
- `fire`
- `light`
- `water`
- `dark element`

Skill/all-skill tokens:

- `[all]`
- `[except for ex skill]`

Target type tokens:

- `human`
- `spirit`
- `undead`

State tokens:

- `attack`
- `jump attack`

Module tokens:

- `[dead tower]`
- `[dungeon type]`
- `[dungeon]`
- `[pvp]`

Change-status expression tokens observed inside `[change status]`:

- `hp`
- `%`
- `>`
- `end`

Common ID-based effect examples from katana equipment:

Appendage IDs:

```text
117, 1236, 1237, 1246, 1333, 1517, 165, 2653, 2658, 337, 338, 38,
3900, 3903, 3915, 3916, 4, 4000, 4001, 4002, 4003, 452, 9
```

Passive object argument lines:

```text
990000    0     0     0    0     -1    ``
10007    -50   -40    0    99     0    `straight.ptl`
20065      0     0    0    99     0    `Straight2.ptl`
48030      0     0    0    99     1    ``
```

Skill effect argument examples:

```text
`swordman`          60
`swordman`          73
`demonic swordman`  60
`creator mage`      249
```

For ID-based examples, copy from the sample item and preserve all arguments unless the meaning is known. Treat the source row's argument count and value types as the contract for that copied effect; do not assume every `[passive object]` call in every PVF uses the same number of numeric arguments.

## Case Study: Worn Katana

The registered worn katana item was:

- Internal path: `equipment/character/swordman/weapon/katana/kat_worn.equ`
- Item code: `27601`
- English name2: `Worn Katana`

If `GetFileContent` shows the Chinese name or flavor text as mojibake, that alone is not proof of corruption. A red flag is the same text changing shape after import, sections losing closing backticks, or `getFileData` no longer parsing cleanly.

## Migration Status

Trigger inspection, effect taxonomy, spelling discovery, known spellings, ID-based examples, and the worn-katana case study have been fully migrated here.
