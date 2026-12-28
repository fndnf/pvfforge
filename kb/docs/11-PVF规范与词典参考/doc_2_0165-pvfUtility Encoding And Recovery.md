---
kb_id: "doc_2_0165"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "pvfUtility Encoding And Recovery"
author: ""
pub_time: ""
views: 0
replies: 0
---

# pvfUtility Encoding And Recovery

This page is the primary reference for CJK text safety, UTF-8 WebApi handling, mojibake diagnosis, and restore/retry workflow. The local official contract copy remains [pvfUtilityWebApi-README.md](pvfUtilityWebApi-README.md).

Use this page when Chinese text looks damaged, WebApi JSON parsing fails, import/save text shape changes, or a PVF needs restore-then-retry handling.

## Related Sections

- [Startup And Discovery](webapi-endpoints.md#startup-and-discovery)
- [Verification Pattern](webapi-safe-edit.md#verification-pattern)
- [Safe Numeric Edit Pattern](webapi-safe-edit.md#safe-numeric-edit-pattern)

## Helper Scripts

- `scripts/Invoke-PvfApiUtf8.ps1` for raw-byte UTF-8 response decoding and UTF-8 request bodies.
- `scripts/Test-PvfChineseRead.ps1` for read-only `[name]` / `[name2]` diagnostics and replacement-character detection.
- `scripts/Get-PvfActiveState.ps1 -IncludeProcess` for active PVF and process command-line confirmation.

## Encoding Cautions

- Severe PowerShell 5.x warning: do not use `Invoke-RestMethod ... .Data` as source text for CJK-bearing pvfUtility JSON responses. In Windows PowerShell 5.x, the server may return correct UTF-8 JSON bytes while `Invoke-RestMethod` decodes the response through the local ANSI/GBK path before JSON parsing. This is client-side decode damage, not proof that the PVF stores corrupted text. Use raw response bytes, `[Text.Encoding]::UTF8.GetString($bytes)`, then `ConvertFrom-Json`.
- `GetFileContent` may return UTF-8 text that the PowerShell console renders as mojibake, or it may return already-misdecoded text. Distinguish console display problems from actual data corruption.
- For a read-only check, run `scripts/Test-PvfChineseRead.ps1 -FilePath <internal-path>` and inspect extracted `name`, `name2`, `hasCjk`, and `hasReplacementCharacter`. Remote hosts require `-AllowRemote` only for an explicitly authorized WebApi.
- Stable mojibake that round-trips without text-shape changes can be a display/decoder artifact. U+FFFD replacement characters or changing byte/text shape after import are stronger signals of lossy corruption.
- Actual U+FFFD replacement characters are strong evidence of lossy decoding or corruption. Mojibake-looking sequences such as `閿焋` or `闁跨喐鏋婚幏` are warning signs, but compare raw UTF-8 reads, stable round trips, `getFileData`, and UI/game inspection before declaring stored PVF corruption. Do not repeatedly re-import degraded text; restore from backup if text sections change shape or lose data.
- `ImportFile` must follow the official README's text-content contract. Send a UTF-8 text request body and preserve untouched text exactly as returned by `GetFileContent`.
- Do not use GBK/GB2312/ASCII byte upload as a recovery or standard workflow. It can corrupt unrelated CJK text if applied to a whole file fetched through WebApi as UTF-8 text or as a mojibake projection. When adding new Chinese display text, test on a cloned file through the official API, then verify with `GetItemInfo`, raw text, and preferably the game client or pvfUtility UI.
- Avoid describing `ImportFile` as an alternate byte-upload workflow; the contract is a UTF-8 text request body. Implementation may encode that body for HTTP transport.
- Avoid byte-splicing mixed UTF-8/GBK strings into `.equ` text imports. Prefer one consistent official text import path, then verify through `GetFileContent`, `getFileData`, pvfUtility UI, or the game client.
- `encodingType=CN/TW/KR/JP/UTF8/Unicode` is mainly documented for text files such as `.nut`, `.str`, `.txt`; do not assume it fixes `.equ` script text.
- Prefer not to modify text sections when the task is stat tuning. Preserve original text sections from a trusted source.

## Preferred UTF-8 WebApi Calls

Use the bundled wrapper for reusable UTF-8-safe calls:

```powershell
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Invoke-PvfApiUtf8.ps1' -Endpoint 'GetFileContent' -Query @{ filePath = '<pvf-internal-path>' ; useCompatibleDecompiler = 'false' ; encodingType = 'null' }
```

For imports, send the official UTF-8 text body through `-BodyText` or `-BodyPath`:

```powershell
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Invoke-PvfApiUtf8.ps1' -Endpoint 'ImportFile' -Method POST -Query @{ filePath = '<pvf-internal-path>' } -BodyPath '<utf8-text-file>'
```

The wrapper parses JSON by default and refuses non-local hosts unless `-AllowRemote` is passed.

## Inline Fallback Helper

If the wrapper cannot be used in a temporary shell, use raw response bytes and UTF-8 decoding:

```powershell
function Invoke-PvfJsonUtf8($url) {
  $wc = [System.Net.WebClient]::new()
  try {
    $bytes = $wc.DownloadData($url)
    return ([Text.Encoding]::UTF8.GetString($bytes) | ConvertFrom-Json)
  }
  finally {
    $wc.Dispose()
  }
}
```

## Restore-Then-Retry Pattern

If a saved import corrupts text, treat restore as a user-confirmed recovery operation, not a cleanup shortcut. Verify that the active PVF path, backup path, and process command line all point to the same intended working archive before replacing anything.

```powershell
$ErrorActionPreference = 'Stop'
$base = 'http://127.0.0.1:27000/Api/PvfUtiltiy'
$pvf = '<active-pvf-from-GetPvfPackFilePath>'
$backup = '<path-to-timestamped-backup.pvf>'
$pvfUtilityExe = '<path-to-pvfUtility.exe>'
$confirmation = '<type RESTORE after user approval>'
if ($confirmation -ne 'RESTORE') { throw 'Restore was not explicitly confirmed.' }

$active = Invoke-PvfJsonUtf8 "$base/GetPvfPackFilePath"
if ($active.IsError -or ([IO.Path]::GetFullPath([string]$active.Data) -ne [IO.Path]::GetFullPath($pvf))) {
  throw 'Active PVF does not match the intended restore target.'
}
if (-not (Test-Path -LiteralPath $backup -PathType Leaf)) { throw 'Backup file not found.' }
if ([IO.Path]::GetFullPath($backup) -eq [IO.Path]::GetFullPath($pvf)) { throw 'Backup and target PVF paths are identical.' }

$targetFullPath = [IO.Path]::GetFullPath($pvf)
$process = Get-CimInstance Win32_Process -Filter "Name = 'pvfUtility.exe'" |
  Where-Object { $_.CommandLine -and $_.CommandLine.Contains($targetFullPath) } |
  Select-Object -First 1
if (-not $process) { throw 'No pvfUtility process command line matched the target PVF.' }
Stop-Process -Id $process.ProcessId -Force
Copy-Item -LiteralPath $backup -Destination $pvf -Force
Start-Process -FilePath $pvfUtilityExe -ArgumentList $pvf -WindowStyle Hidden
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Get-PvfActiveState.ps1' -IncludeProcess
```

After restore, retry only the necessary replacements using the official README workflow, with a small round-trip verification before touching broad files.

## Recovery Checklist

- Stop further saves if the suspected corruption is in memory and has not been saved yet.
- If saved, require explicit user approval before replacing any PVF file.
- Confirm active PVF path through WebApi and, when possible, process command line.
- Confirm backup path is a different file and exists.
- Restore only the intended working archive.
- Reopen or re-probe pvfUtility after restore.
- Reapply only the minimum necessary edit.
- Verify CJK text through raw UTF-8 reads, structured parse, and UI/game inspection when available.

## Migration Status

Encoding and restore/retry content has been fully migrated here.
