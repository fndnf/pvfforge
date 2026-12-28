---
kb_id: "doc_2_0168"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "pvfUtility Safe Edit"
author: ""
pub_time: ""
views: 0
replies: 0
---

# pvfUtility Safe Edit

This page is the primary reference for bounded edits, backups, imports, saves, relative power targets, and verification. The local official contract copy remains [pvfUtilityWebApi-README.md](pvfUtilityWebApi-README.md).

Use this page for single-file numeric edits, small existing-item edits, import/save workflow checks, and post-save verification.

## Related Templates

- [Numeric Edit Plan](../templates/numeric-edit-plan.md)
- [Repair Report](../templates/repair-report.md)

## Helper Scripts

- `scripts/Get-PvfActiveState.ps1` for active PVF discovery before editing.
- `scripts/New-PvfBackup.ps1` before the first import/save.
- `scripts/Invoke-PvfApiUtf8.ps1` for UTF-8-safe `GetFileContent`, `getFileData`, and JSON reads.
- `scripts/Import-PvfFileUtf8.ps1` for single-file imports with WebApi `IsError=true`, UTF-8 BOM, and round-trip mismatch guards.
- `scripts/Import-PvfFilesUtf8.ps1` for multi-file imports; it posts `ImportFiles` through a temporary UTF-8 no-BOM JSON file to avoid Windows command-line length limits on large CJK-heavy registries.
- `scripts/Save-PvfFile.ps1` for saving the active PVF with WebApi business-error and active-path mismatch guards.
- `scripts/Test-PvfChangedFiles.ps1` for post-import and post-save reread, parse, registry, encoding, and trigger-nesting checks.

## Backup Pattern

Prefer the bundled backup helper when running on Windows:

```powershell
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/New-PvfBackup.ps1' -PvfPath '<active-pvf-from-GetPvfPackFilePath>' -BackupDir '<working-backup-directory>' -Label '<short-task>'
```

Record the returned `backupPath`, `length`, and `sourceLastWriteTimeUtc` in the plan record. `BackupDir` should be a working backup location, not the authoritative source PVF folder. If you intentionally want the legacy sibling directory beside the active PVF, pass `-UseDefaultBackupDir` explicitly.

Manual equivalent when the helper cannot be used:

```powershell
$pvf = '<active-pvf-from-GetPvfPackFilePath>'
$backupDir = '<working-backup-directory>'
if ([string]::IsNullOrWhiteSpace($backupDir)) { throw 'Choose a working backup directory first.' }
if ((Test-Path -LiteralPath $backupDir -PathType Leaf)) { throw 'Backup directory path points to a file.' }
New-Item -ItemType Directory -Force -Path $backupDir | Out-Null
$backup = Join-Path $backupDir ("Script_before_edit_{0}.pvf" -f (Get-Date -Format 'yyyyMMdd_HHmmss'))
Copy-Item -LiteralPath $pvf -Destination $backup
if ((Get-Item -LiteralPath $backup).Length -ne (Get-Item -LiteralPath $pvf).Length) { throw 'Backup length mismatch.' }
$backup
```

## Vague Power Target Handling

When a user asks for a relative target such as `top tier`, `best in slot`, `version-top`, `overpowered but balanced`, or `do not inflate/deflate values`, ask before broad scanning:

```text
This is a relative power target, not a fixed numeric edit. Do you want me to scan comparable equipment or the broader PVF first, extract current top-tier attack ranges, speed ranges, skill bonuses, trigger effects, and status-effect patterns, then tune this item against that baseline?

That scan reads many equipment scripts and will consume noticeably more tokens/context, but it reduces the risk of making the item too inflated or too weak.

Alternative: I can do a quick heuristic edit using a few comparable items and the current item's existing structure.
```

Suggested scan levels:

- Same weapon family: fast, good for quick relative tuning.
- Same level/rarity band across all weapons: better for top-tier comparisons.
- Full equipment PVF scan: most robust, highest token/context cost.

For broad scans, summarize distributions and exemplars instead of pasting full item files. Track examples by internal path and item code so exact patterns can be reopened later.

## Safe Numeric Edit Pattern

Use the official README contract as the starting point: `GetFileContent` returns UTF-8 text content, `ImportFile` accepts a text request body, and `ImportFiles` accepts a JSON array of `FilePath`/`FileContent` objects. Live testing on pvfUtility `2026.1.22.2` showed that `ImportFile` can return `IsError=false` while storing CJK text as mojibake. Do not trust HTTP success or import success alone. Prefer `scripts/Import-PvfFileUtf8.ps1` for one file and `scripts/Import-PvfFilesUtf8.ps1` for related files, because they fail on WebApi `IsError=true`, reject UTF-8 BOM-bearing temp files by default, reread and compare the imported content before save, and treat any round-trip mismatch as a stop-save condition. Their round-trip compare normalizes newlines and strips line-end spaces/tabs so harmless pvfUtility formatting cleanup does not produce a false stop-save failure. Use `scripts/Save-PvfFile.ps1` so `SaveAsPvfFile` business errors are also hard failures and the requested save path must match the active PVF unless `-AllowSaveAs` is explicitly passed. Do not transcode returned text to ASCII, GBK, or GB2312 as a workaround. In Windows PowerShell 5.x, prefer the bundled helpers over ad hoc `Invoke-RestMethod ... .Data` for CJK-sensitive reads and writes.

Do not run this workflow until `$pvf` has been read from `GetPvfPackFilePath` and backed up. Never substitute a different disk path for `SaveAsPvfFile` unless the user explicitly requested Save As.

```powershell
$ErrorActionPreference = 'Stop'
$base = 'http://127.0.0.1:27000/Api/PvfUtiltiy'
$filePath = 'equipment/character/swordman/weapon/katana/kat_worn.equ'
$skillPath = '<skill-path>'
$backupDir = '<working-backup-directory>'

$activeJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetPvfPackFilePath'
$active = $activeJson | ConvertFrom-Json
if ($active.data.IsError -or [string]::IsNullOrWhiteSpace([string]$active.data.Data)) {
  throw 'No active PVF loaded; open the intended archive in pvfUtility first.'
}
$pvf = [string]$active.data.Data
powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/New-PvfBackup.ps1" -PvfPath $pvf -BackupDir $backupDir -Label 'numeric_edit'

$queryJson = @{ filePath = $filePath ; useCompatibleDecompiler = 'false' ; encodingType = 'null' } | ConvertTo-Json -Compress
$queryJsonBase64 = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($queryJson))
$getJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileContent' -QueryJsonBase64 $queryJsonBase64
$get = $getJson | ConvertFrom-Json
$content = [string]$get.data.Data

$content = [regex]::Replace($content, '\[equipment physical attack\]\r?\n\t\d+\t\d+', "[equipment physical attack]`r`n`t999999`t999999")
$content = [regex]::Replace($content, '\[equipment magical attack\]\r?\n\t\d+\t\d+', "[equipment magical attack]`r`n`t999999`t999999")
$content = [regex]::Replace($content, '\[separate attack\]\r?\n\t\d+\t\d+', "[separate attack]`r`n`t999999`t999999")

$temp = New-TemporaryFile
try {
  $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
  [IO.File]::WriteAllText($temp.FullName, $content, $utf8NoBom)
  powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Import-PvfFileUtf8.ps1" -BaseUrl $base -FilePath $filePath -ContentPath $temp.FullName
}
finally {
  Remove-Item -LiteralPath $temp.FullName -Force -ErrorAction SilentlyContinue
}

powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Save-PvfFile.ps1" -BaseUrl $base -PvfPath $pvf
```

Do not re-upload a whole CJK-heavy file as GBK bytes just because WebApi output looks mojibake. Confirm with a helper-enforced round-trip test and prefer pvfUtility UI/game verification before any broad import. If a CJK import mismatches, immediately re-import the last known safe content or restore from backup before saving. For CJK concerns, use [webapi-encoding-recovery.md](webapi-encoding-recovery.md).

## Regex Safety

- Avoid broad patterns such as `(?m)^\[section\]\s*(...)` when editing PVF scripts. In .NET regex, `\s` includes newlines, so a replacement can consume the next `[section]` and silently delete fields.
- For one-line value sections, match the exact following value line, for example `(?m)(^\[physical attack\]\r?\n[ \t]*)\d+`.
- For paired value sections, match both numbers explicitly on the next line, for example `(?m)(^\[equipment physical attack\]\r?\n[ \t]*)\d+[ \t]+\d+`.
- After replacing paired sections, verify structured children. If a section exists but has no value line, rebuild the bounded block between neighboring headers; do not rely on visual inspection alone.
- If a previous edit damaged a run of adjacent numeric sections, rebuild the bounded block between stable neighboring sections instead of trying more loose section-level replacements. Preview the matched text before replacing and reject it if unexpected sections are included.

```powershell
$replacement = @"
[value]
	1512

[equipment physical attack]
	12345	12345

[equipment magical attack]
	12345	12345

[separate attack]
	12345	12345

[physical critical hit]
	10

[magical critical hit]
	10

[icon]
"@
$pattern = '(?ms)^\[value\]\r?\n[ \t]*1512[ \t]*(?:\r?\n)+.*?^\[icon\]'
$matches = [regex]::Matches($content, $pattern)
if ($matches.Count -ne 1) { throw "Expected exactly one bounded numeric block, found $($matches.Count)" }
$matches[0].Value
$content = [regex]::Replace($content, $pattern, $replacement, 1)
```

## PowerShell Quoting Cautions

- PVF scripts use literal backticks heavily. In PowerShell double-quoted strings, backtick is the escape character, so build replacement text with string concatenation when the replacement contains PVF backticks.
- For large PVF snippets, prefer single-quoted here-strings and placeholder replacement. Double-quoted here-strings can remove backticked names, paths, icon paths, `[trade]`, `[booster selection]`, or other bracket tokens.
- Single-quoted here-strings preserve `\t` literally. Use real tabs, replace `\t` with the PowerShell tab escape after constructing the string, or write tabs explicitly.
- Prefer single-quoted regex patterns and a separate replacement variable to reduce escaping mistakes.
- In Windows PowerShell 5.x, save temporary scripts that contain Chinese literals as UTF-8 with BOM before execution, or build CJK text from a safely decoded source. A UTF-8-without-BOM `.ps1` can be parsed using the local ANSI code page and break both syntax and text content.

```powershell
$section = 'name'
$name = 'GM' + [char]0x964D + [char]0x4E34
$pattern = '(?ms)^\[' + [regex]::Escape($section) + '\]\s*`[^`]*`'
$replacement = '[' + $section + "]`r`n`t``" + $name + '``'
$content = [regex]::Replace($content, $pattern, $replacement, 1)
```

## Verification Pattern

Verify with both text and structured endpoints when possible:

```powershell
$getJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'GetFileContent' -Query @{ filePath = $filePath ; useCompatibleDecompiler = 'false' ; encodingType = 'null' }
$get = $getJson | ConvertFrom-Json
$get.data.Data | Select-String -Pattern '\[(physical attack|magical attack|equipment physical attack|equipment magical attack|separate attack|attack speed|cast speed|durability)\]' -Context 0,1

$dataJson = powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'getFileData' -Query @{ filePath = $filePath }
$data = $dataJson | ConvertFrom-Json
$data.data.Data |
  Where-Object SectionName -in '[physical attack]','[magical attack]','[equipment physical attack]','[equipment magical attack]','[separate attack]','[durability]' |
  Select-Object SectionName,Children
```

For paired sections, confirm `getFileData` reports two child values. A text snippet that visually looks close is not enough if the structured parser returns empty children or merges the next field into the current section.

## Migration Status

Backup, vague power target handling, safe numeric edit, regex/quoting cautions, and verification content has been fully migrated here.
