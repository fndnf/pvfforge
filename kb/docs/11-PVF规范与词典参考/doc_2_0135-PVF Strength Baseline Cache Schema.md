---
kb_id: "doc_2_0135"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "Agent规范与模板"
title: "PVF Strength Baseline Cache Schema"
author: ""
pub_time: ""
views: 0
replies: 0
---

# PVF Strength Baseline Cache Schema

Use this format when the user chooses to scan the current PVF for equipment strength. The goal is to pay the scan cost once, then reuse the result for later equipment/set creation against the same PVF.

Store files under the current working directory by default:

- `pvf-baselines/manifest.json`
- `pvf-baselines/<baseline-id>/baseline.json`
- `pvf-baselines/<baseline-id>/baseline.md`

Do not store these cache files inside the PVF archive. They are external working artifacts.

## Format Choice

Use both formats:

- `baseline.json`: structured, machine-readable, stable for reuse by future tasks.
- `baseline.md`: concise human-readable summary for the user and plan records.

JSON is the source of truth for reuse. Markdown is a report.

## Manifest

`manifest.json` maps a PVF logical identity to available baseline folders. Do not use file size or mtime as the primary identity: this skill may create equipment and save the PVF after a scan, changing those values while the baseline is still useful. Use normalized PVF path and an optional user-facing PVF label as the main lookup key. Store file size, mtime, pvfUtility version, and hashes as advisory change signals.

```json
{
  "schemaVersion": 1,
  "updatedAt": "2026-04-27T22:00:00+08:00",
  "entries": [
    {
      "pvfPath": "D:/path/Script.pvf",
      "normalizedPvfPath": "d:/path/script.pvf",
      "pvfLabel": "DNF 240621 working Script.pvf",
      "pvfSizeAtScan": 123456789,
      "pvfLastWriteTimeUtcAtScan": "2026-04-27T14:00:00Z",
      "pvfUtilityVersionAtScan": "2026.1.22.2",
      "baselineId": "dnf-240621-targeted-20260427-220000",
      "baselineDir": "pvf-baselines/dnf-240621-targeted-20260427-220000",
      "baselineJson": "pvf-baselines/dnf-240621-targeted-20260427-220000/baseline.json",
      "baselineMarkdown": "pvf-baselines/dnf-240621-targeted-20260427-220000/baseline.md",
      "scanScope": "targeted:same-slot-level-rarity",
      "summary": "Targeted level 95-100 weapon/accessory/set baseline",
      "createdAt": "2026-04-27T22:00:00+08:00"
    }
  ]
}
```

## Baseline JSON

`baseline.json` should be compact but complete enough to tune future equipment without rereading many item files.

```json
{
  "schemaVersion": 1,
  "createdAt": "2026-04-27T22:00:00+08:00",
  "createdBy": "pvf-utility-operator",
  "pvf": {
    "path": "D:/path/Script.pvf",
    "normalizedPath": "d:/path/script.pvf",
    "label": "DNF 240621 working Script.pvf",
    "sizeAtScan": 123456789,
    "lastWriteTimeUtcAtScan": "2026-04-27T14:00:00Z",
    "pvfUtilityVersionAtScan": "2026.1.22.2",
    "logicalKey": "d:/path/script.pvf"
  },
  "scan": {
    "scope": "targeted",
    "description": "same slot, level band 95-100, rarity 4-7",
    "directories": [
      "equipment/character/common/amulet",
      "equipment/character/partset"
    ],
    "fileCountScanned": 120,
    "itemCountSummarized": 30,
    "tokenCostCaveatShown": true
  },
  "strengthBands": {
    "balanced": {
      "description": "near current top tier",
      "statRanges": {
        "physical attack": {"min": 100, "median": 220, "max": 400},
        "magical attack": {"min": 100, "median": 220, "max": 400}
      }
    },
    "strong": {
      "multiplierHint": 1.2
    },
    "topTier": {
      "multiplierHint": 1.5
    },
    "overpowered": {
      "multiplierHint": 3.0,
      "requiresExplicitUserIntentForHugeValues": true
    }
  },
  "slotBaselines": [
    {
      "slot": "weapon",
      "equipmentType": "[weapon]",
      "family": "swordman/ssword",
      "sampleCount": 8,
      "representativeItems": [
        {
          "code": 101000849,
          "name": "example",
          "path": "equipment/character/swordman/weapon/ssword/101000849.equ",
          "level": 95,
          "rarity": 4,
          "stats": {
            "equipment physical attack": [1011, 878],
            "equipment magical attack": [1224, 1063],
            "separate attack": [657, 426]
          },
          "effects": [
            {
              "type": "basic explain only or script block",
              "sourceBlock": "[if] ... [/then]",
              "notes": "copy exact block only after verifying implementation"
            }
          ]
        }
      ],
      "recommendedRanges": {
        "balanced": {
          "equipment physical attack": [900, 1300],
          "equipment magical attack": [1000, 1500]
        },
        "topTier": {
          "equipment physical attack": [1300, 1800],
          "equipment magical attack": [1500, 2200]
        }
      }
    }
  ],
  "setBaselines": [
    {
      "setId": 20230738,
      "name": "example set",
      "path": "equipment/character/partset/example.equ",
      "pieceThresholds": [3, 5, 8],
      "statsByThreshold": {},
      "effectsByThreshold": []
    }
  ],
  "effectSources": [
    {
      "effectType": "attack proc self buff",
      "sourcePath": "equipment/character/partset/example.equ",
      "sourceThreshold": 5,
      "blocks": ["[if]", "[then]"],
      "idsReferenced": {
        "appendage": [10121],
        "passiveObject": []
      },
      "compatibilityNotes": "Known-good in active PVF set script."
    }
  ],
  "caveats": [
    "Descriptions can mention effects that are implemented elsewhere; verify script blocks before copying."
  ]
}
```

## Markdown Summary

`baseline.md` should summarize:

- PVF logical identity and advisory change signals. Avoid saying "invalid" solely because size/mtime changed.
- Scan scope and scanned directories.
- Strength bands.
- Top representative items per slot.
- Set-effect patterns found.
- Reusable special-effect sources with exact PVF paths.
- Caveats and recommended reuse notes.

Keep it readable. Avoid dumping full item scripts unless necessary; link/reference internal PVF paths instead.

## Baseline Choice Display

When the user chooses scan-based tuning and any baseline exists, show a compact choice table before scanning or reusing:

```text
Available PVF baselines:
1. <baselineId>
   Scope: <scanScope>
   Created: <createdAt>
   PVF: <pvfLabel or pvfPath>
   Summary: <summary>
   Report: <baseline.md path>
   Advisory changes: <none | size changed | mtime changed | utility version changed>
```

Then ask the user to choose one of:

- Reuse a listed baseline.
- Rescan and create a new baseline.
- Supplemental scan for the missing slot/class/tier, then update or add a baseline.
- Ignore baselines and use heuristic tuning.

Do not hide existing baselines only because advisory signals changed. Say what changed and let the user choose.

## Reuse Rules

Before scanning or reusing a baseline:

1. Read active `GetPvfPackFilePath`.
2. Load `manifest.json` if present.
3. Show available baselines whose normalized path or label matches the active PVF. If none match exactly, show nearby/recent baselines only if they are plausibly relevant and label them clearly.
4. For each baseline, display baseline id, created time, scan scope, summary, baseline `.md` path, and advisory change signals such as size/mtime differences.
5. Ask the user to choose reuse, rescan, or supplemental scan. Do not silently reuse a baseline without showing it when the user has chosen scan-based tuning.
6. Reuse `baseline.json` and cite it in the plan when the user chooses it.
7. If the user asks for a different slot/class/tier than the cached scope covers, either do a targeted supplemental scan and update/add a baseline, or mark the plan as only partially baseline-scanned.
