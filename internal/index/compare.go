package index

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
)

type ArchiveDiffEntry struct {
	Path        string `json:"path"`
	Status      string `json:"status"`
	PrimarySize int    `json:"primary_size,omitempty"`
	RefSize     int    `json:"ref_size,omitempty"`
}

type ArchiveDiffSummary struct {
	OnlyInPrimary int                `json:"only_in_primary"`
	AddedInRef    int                `json:"added_in_ref"`
	Modified      int                `json:"modified"`
	Unchanged     int                `json:"unchanged"`
	Entries       []ArchiveDiffEntry `json:"entries"`
}

func CompareArchives(primary, ref FileProvider, pathPrefix string, limit int) ArchiveDiffSummary {
	if limit <= 0 {
		limit = 200
	}
	prefix := pvf.NormalizePath(pathPrefix)

	pMap := make(map[string]*pvf.Entry)
	for _, e := range primary.Entries() {
		if prefix != "" && !strings.HasPrefix(e.Path, prefix) {
			continue
		}
		pMap[e.Path] = e
	}
	rMap := make(map[string]*pvf.Entry)
	for _, e := range ref.Entries() {
		if prefix != "" && !strings.HasPrefix(e.Path, prefix) {
			continue
		}
		rMap[e.Path] = e
	}

	allPathSet := make(map[string]struct{}, len(pMap)+len(rMap))
	for p := range pMap {
		allPathSet[p] = struct{}{}
	}
	for p := range rMap {
		allPathSet[p] = struct{}{}
	}
	allPaths := sortedKeys(allPathSet)

	var summary ArchiveDiffSummary
	for _, p := range allPaths {
		pe, inP := pMap[p]
		re, inR := rMap[p]
		switch {
		case inP && !inR:
			summary.OnlyInPrimary++
			if len(summary.Entries) < limit {
				summary.Entries = append(summary.Entries, ArchiveDiffEntry{
					Path:        p,
					Status:      "only_in_primary",
					PrimarySize: pe.DataLen,
				})
			}
		case !inP && inR:
			summary.AddedInRef++
			if len(summary.Entries) < limit {
				summary.Entries = append(summary.Entries, ArchiveDiffEntry{
					Path:    p,
					Status:  "added_in_ref",
					RefSize: re.DataLen,
				})
			}
		default:
			if pe.DataLen == re.DataLen && pe.Checksum == re.Checksum {
				summary.Unchanged++
				continue
			}

			pb, _ := primary.ReadFile(p)
			rb, _ := ref.ReadFile(p)
			if bytes.Equal(pb, rb) {
				summary.Unchanged++
				continue
			}
			summary.Modified++
			if len(summary.Entries) < limit {
				summary.Entries = append(summary.Entries, ArchiveDiffEntry{
					Path:        p,
					Status:      "modified",
					PrimarySize: pe.DataLen,
					RefSize:     re.DataLen,
				})
			}
		}
	}
	return summary
}

type PortPlan struct {
	TargetPath      string              `json:"target_path"`
	TargetItem      *domain.ItemSummary `json:"target_item,omitempty"`
	Dependencies    DependencyGraph     `json:"dependencies"`
	FilesToCopy     []string            `json:"files_to_copy"`
	ExistingFiles   []string            `json:"existing_files,omitempty"`
	CodeConflicts   []string            `json:"code_conflicts,omitempty"`
	SuggestedCode   int32               `json:"suggested_code,omitempty"`
	RegistryKey     string              `json:"registry_key,omitempty"`
	RegistryLstPath string              `json:"registry_lst_path,omitempty"`
}

func BuildPortPlan(primaryIdx, refIdx *Index, targetPath string) (PortPlan, error) {
	norm := pvf.NormalizePath(targetPath)
	if !refIdx.provider.Has(norm) {
		return PortPlan{}, fmt.Errorf("target %q not found in reference PVF", norm)
	}

	deps := refIdx.ExtractDependencies(norm, 4)
	plan := PortPlan{
		TargetPath:   norm,
		Dependencies: deps,
	}

	if item, ok := refIdx.LookupByPath(norm); ok {
		cp := *item
		plan.TargetItem = &cp
		plan.RegistryKey = item.Registry
		if reg, ok := primaryIdx.Registry(item.Registry); ok {
			plan.RegistryLstPath = reg.LstPath
			if existingPath, conflict := reg.ByCode[item.Code]; conflict && existingPath != norm {
				plan.CodeConflicts = append(plan.CodeConflicts,
					fmt.Sprintf("registry %q code %d already assigned to %q in primary PVF", item.Registry, item.Code, existingPath))
				plan.SuggestedCode = pvf.NextAvailableCode(reg.Entries, item.Code+1)
			} else {
				plan.SuggestedCode = item.Code
			}
		}
	}

	for _, f := range deps.PVFFiles {
		if primaryIdx.provider.Has(f) {
			plan.ExistingFiles = append(plan.ExistingFiles, f)
		} else {
			plan.FilesToCopy = append(plan.FilesToCopy, f)
		}
	}
	sort.Strings(plan.FilesToCopy)
	sort.Strings(plan.ExistingFiles)
	return plan, nil
}
