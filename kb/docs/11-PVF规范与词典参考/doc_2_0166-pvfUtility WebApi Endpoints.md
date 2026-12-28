---
kb_id: "doc_2_0166"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "pvfUtility WebApi Endpoints"
author: ""
pub_time: ""
views: 0
replies: 0
---

# pvfUtility WebApi Endpoints

This page is the primary reference for endpoint discovery, request shape confirmation, and basic WebApi startup behavior. The local official contract copy remains [pvfUtilityWebApi-README.md](pvfUtilityWebApi-README.md).

Use this page when confirming base URL, controller spelling, endpoint availability, startup readiness, or search request shape.

## Cross-Reference Router

- Backups, safe edits, vague power target handling, import/save examples, and verification: [webapi-safe-edit.md](webapi-safe-edit.md).
- CJK encoding diagnostics, UTF-8 wrapper usage, and restore/retry recovery: [webapi-encoding-recovery.md](webapi-encoding-recovery.md).
- Equipment creation, set registration, registry edits, and booster-selection boxes: [webapi-equipment-set.md](webapi-equipment-set.md).
- Trigger/effect inspection, passive objects, appendages, `.ptl`, and known effect spellings: [webapi-effects.md](webapi-effects.md).

## Helper Scripts

- `scripts/Get-PvfActiveState.ps1` for read-only active PVF discovery.
- `scripts/Invoke-PvfApiUtf8.ps1` for reusable UTF-8-safe GET/POST calls.
- `scripts/Start-PvfSession.ps1` for a combined read-only startup report covering active PVF, process evidence, root directory, and optional Chinese probes.
- `scripts/Find-PvfItem.ps1` for item candidate lookup by keyword, item code, or PVF-internal path.
- `scripts/Test-PvfChangedFiles.ps1` for reread, `getFileData`, registry, encoding, and trigger-nesting checks on changed paths.
- `scripts/Test-PvfPlanRecord.ps1` for persistent plan metadata and required-section validation.
- `scripts/Import-PvfFileUtf8.ps1`, `scripts/Import-PvfFilesUtf8.ps1`, and `scripts/Save-PvfFile.ps1` for UTF-8-safe import/save workflows with safe query passing and guarded request bodies.
- `scripts/New-PvfBackup.ps1` for deterministic backups after active PVF confirmation.

## Startup And Discovery

Prefer the bundled read-only session report:

```powershell
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Start-PvfSession.ps1' -IncludeProcess
```

Use `Get-PvfActiveState.ps1` when only active PVF discovery is needed. These helpers decode WebApi JSON as UTF-8 and are preferred when the active PVF path can contain CJK characters. They refuse non-local hosts unless `-AllowRemote` is passed for an explicitly authorized remote WebApi. Use only a user-approved working PVF path when starting pvfUtility. Do not open a backup/source-of-truth folder as the active edit target; if the path appears to be under a backup directory, copied release archive, or source folder, stop and ask the user to confirm a working copy.

For reusable UTF-8-safe WebApi calls, prefer the wrapper:

```powershell
$queryJson = @{ filePath = 'equipment/...' ; useCompatibleDecompiler = 'false' ; encodingType = 'null' } | ConvertTo-Json -Compress
$queryJsonBase64 = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($queryJson))
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Invoke-PvfApiUtf8.ps1' -Endpoint 'GetFileContent' -QueryJsonBase64 $queryJsonBase64
```

Use `-BodyText`, `-BodyJson`, `-BodyJsonBase64`, or `-BodyPath` for POST bodies. Use `-QueryJsonBase64` when calling the wrapper from another PowerShell process and query values contain quotes, backslashes, or CJK text. The wrapper reads and writes UTF-8 explicitly, parses JSON by default, and refuses non-local hosts unless `-AllowRemote` is passed.

For `GetFileList`, the directory query key is `dirName`. Do not use `dirPath`; current pvfUtility builds can ignore it and return the full PVF file list, which is slow and can flood logs. The wrapper rejects `GetFileList` calls that pass `dirPath` without `dirName`.

For target lookup:

```powershell
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Find-PvfItem.ps1' -Keyword '<name-or-path-fragment>' -SearchFolder 'equipment' -FileTypesString '.equ'
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Find-PvfItem.ps1' -ItemCode <code> -LstNames 'equipment'
```

Pass `-EnrichContent` only when names from `[name]`/`[name2]` are needed; large directory searches should first inspect the returned paths. Treat the `errors` array as endpoint business/transport failures, not as candidates. An invalid item code or missing path should produce `count=0` with an `errors` entry.

For first-pass changed-file verification:

```powershell
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Test-PvfChangedFiles.ps1' -FilePath 'equipment/a.equ,equipment/equipment.lst' -HighRisk
```

For single-file import/save:

```powershell
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Import-PvfFileUtf8.ps1' -FilePath 'equipment/a.equ' -ContentPath '<utf8-temp-file>'
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Save-PvfFile.ps1'
```

For multi-file import/save:

```powershell
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Import-PvfFilesUtf8.ps1' -FilePath 'equipment/a.equ,etc/equipmentpartset.etc' -ContentPath '<utf8-a-file>,<utf8-registry-file>'
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Save-PvfFile.ps1'
```

`Import-PvfFileUtf8.ps1` and `Import-PvfFilesUtf8.ps1` reject UTF-8 BOM-bearing temp files unless `-AllowUtf8Bom` is explicitly passed, fail on WebApi `IsError=true`, then reread the imported content and fail on mismatch by default. `Import-PvfFilesUtf8.ps1` sends the `ImportFiles` JSON body through a temporary UTF-8 no-BOM file instead of command-line Base64, because large CJK-heavy registry imports can exceed Windows command-line length limits. `Save-PvfFile.ps1` also fails on `SaveAsPvfFile` business errors, not only transport errors. When `-PvfPath` is omitted, it saves the current `GetPvfPackFilePath` target; this avoids command-line CJK path mojibake. When `-PvfPath` is supplied, it refuses to save a path that differs from `GetPvfPackFilePath` unless `-AllowSaveAs` is explicitly passed. If CJK text round-trips as mojibake, do not save; re-import safe content, use pvfUtility UI, or follow encoding recovery guidance.

For persistent plan validation:

```powershell
powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Test-PvfPlanRecord.ps1' -Path 'pvf-plans/<timestamp>-task.md'
```

Minimal manual startup check for non-CJK quick checks:

```powershell
Start-Process -FilePath '<path-to-pvfUtility.exe>' -ArgumentList '<user-approved-working-Script.pvf>' -WindowStyle Hidden
Start-Sleep -Seconds 10
Invoke-RestMethod -Uri 'http://127.0.0.1:27000/Api/PvfUtiltiy/getVersion'
Invoke-RestMethod -Uri 'http://127.0.0.1:27000/Api/PvfUtiltiy/GetPvfPackFilePath'
Get-CimInstance Win32_Process -Filter "Name = 'pvfUtility.exe'" | Select-Object ProcessId,CommandLine
```

If the port is unknown, inspect listening TCP connections and probe candidate localhost ports with `getVersion`.

After restarting with a PVF path that contains CJK characters, the WebApi can answer `getVersion` before the archive is actually loaded. Poll `GetPvfPackFilePath` until `IsError` is false before running verification:

```powershell
$base = 'http://127.0.0.1:27000/Api/PvfUtiltiy'
for ($i = 0; $i -lt 30; $i++) {
  $pathJson = powershell -ExecutionPolicy Bypass -File '<skill-path>/scripts/Invoke-PvfApiUtf8.ps1' -BaseUrl $base -Endpoint 'GetPvfPackFilePath'
  $pathResp = $pathJson | ConvertFrom-Json
  if (-not $pathResp.data.IsError -and $pathResp.data.Data) { $pathResp.data; break }
  Start-Sleep -Seconds 1
}
```

## Useful Endpoints

The controller name is misspelled in most endpoints as `PvfUtiltiy`; preserve that spelling unless the endpoint is documented/verified as `PvfUtility`, such as `goToTreeListNode`.

- `GET /Api/PvfUtiltiy/getVersion`
- `GET /Api/PvfUtiltiy/GetPvfPackFilePath`
- `GET /Api/PvfUtiltiy/getPvfRootDirectory`
- `GET /Api/PvfUtiltiy/GetFileList?dirName=equipment/character/swordman/weapon/katana&returnType=1&fileType=.equ`
- `GET /Api/PvfUtiltiy/GetFileContent?filePath=<internal path>&useCompatibleDecompiler=false&encodingType=null`
- `POST /Api/PvfUtiltiy/GetFileContents`
- `GET /Api/PvfUtiltiy/getFileData?filePath=<internal path>`
- `GET /Api/PvfUtiltiy/GetItemInfo?filePath=<internal path>`
- `POST /Api/PvfUtiltiy/GetItemInfos`
- `GET /Api/PvfUtiltiy/ItemCodeToFileInfo?lstNames=equipment&itemCode=<code>`
- `POST /Api/PvfUtiltiy/ItemCodesToFileInfos`
- `POST /Api/PvfUtiltiy/SearchPvf`
- `POST /Api/PvfUtiltiy/ImportFile?filePath=<internal path>`
- `POST /Api/PvfUtiltiy/ImportFiles`
- `GET /Api/PvfUtiltiy/SaveAsPvfFile?filePath=<absolute encoded PVF path>`
- `GET /Api/PvfUtility/goToTreeListNode?filePath=<internal path>&openTextDocument=1`

## Search Request Shape

Use this shape for `SearchPvf`. Keep JSON `null` lowercase in request bodies.

```powershell
$base = 'http://127.0.0.1:27000/Api/PvfUtiltiy'
$skillPath = '<skill-path>'
$body = @{
  SearchFolder = 'equipment'
  Keyword = 'katana'
  Type = 1
  SourceType = 0
  NormalUsing = 1
  IsStartMatch = $false
  SearchResult = $null
  ScriptContentSearchMode = 1
  IsUseLikeSearchPath = $false
  Trait = $false
  UseRegularExpression = $false
  WholeWordMatch = $false
  RemoveOrKeep = 1
  FileTypesString = @('.equ')
  ScriptContent = ''
  ScriptContentStart = ''
  ScriptContentStop = ''
} | ConvertTo-Json -Compress

powershell -ExecutionPolicy Bypass -File "$skillPath/scripts/Invoke-PvfApiUtf8.ps1" -BaseUrl $base -Endpoint 'SearchPvf' -Method POST -BodyJson $body
```

`FileTypesString` is a JSON **array** (`@('.equ')` → `[".equ"]`). Older builds choke on a bare string
(`"FileTypesString": ".equ"` → `Error converting value ".equ" to type 'List`1[String]'`, whole request 500);
builds from 2026-11-17 on accept a string, a comma/semicolon/space separated string, or an array, and auto-add the
leading dot / lowercase the extension. Write arrays anyway — it is the documented contract.

## Request And Endpoint Caveats

- Some official examples omit the localhost port; use the discovered port, usually `27000`.
- Some examples show `Null`; JSON request bodies should use lowercase `null`.
- Preserve endpoint spelling exactly: most routes are `PvfUtiltiy`, while some are `PvfUtility`.
- The bundled README's explanatory Chinese text may be mojibake; endpoint shapes and examples remain the contract unless a clean upstream copy is available.
- For CJK-bearing responses, prefer `scripts/Invoke-PvfApiUtf8.ps1` over `Invoke-RestMethod ... .Data`.
- For newly appended list registrations, treat `ItemCodeToFileInfo`, `ItemCodesToFileInfos`, and `GetItemInfo(...).ItemCode` as secondary indexes. They can remain stale even after `SaveAsPvfFile` while raw `.lst` lines, path `GetFileContent`, and `getFileData` are correct. Reload pvfUtility before retesting code lookup, and do not reassign valid codes solely to satisfy a stale index endpoint.
- For import/save workflows, read [webapi-safe-edit.md](webapi-safe-edit.md) before editing.

## Migration Status

Startup/discovery, useful endpoints, search request shape, and endpoint caveats have been fully migrated here.
