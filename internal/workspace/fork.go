package workspace

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"pvfforge/internal/pvf"
)

type ForkAssetRequest struct {
	AssetPath  string       `json:"asset_path"`
	TargetPath string       `json:"target_path"`
	NewPath    string       `json:"new_path,omitempty"`
	NewCode    *int32       `json:"new_code,omitempty"`
	Patches    []FieldPatch `json:"patches,omitempty"`
	Note       string       `json:"note,omitempty"`
	DryRun     bool         `json:"dry_run,omitempty"`
}

type ForkAssetResult struct {
	OldAssetPath string     `json:"old_asset_path"`
	NewAssetPath string     `json:"new_asset_path"`
	OldCode      int32      `json:"old_code,omitempty"`
	NewCode      int32      `json:"new_code,omitempty"`
	LstPath      string     `json:"lst_path,omitempty"`
	TargetPath   string     `json:"target_path"`
	Repointed    int        `json:"repointed"`
	OpID         string     `json:"op_id,omitempty"`
	DryRun       bool       `json:"dry_run,omitempty"`
	Diffs        []FileDiff `json:"diffs,omitempty"`
}

func (w *Workspace) ForkAsset(req ForkAssetRequest) (*ForkAssetResult, error) {
	w.opMu.Lock()
	defer w.opMu.Unlock()

	assetPath, err := w.checkPath(req.AssetPath)
	if err != nil {
		return nil, fmt.Errorf("asset_path: %w", err)
	}
	targetPath, err := w.checkPath(req.TargetPath)
	if err != nil {
		return nil, fmt.Errorf("target_path: %w", err)
	}
	if assetPath == targetPath {
		return nil, errors.New("asset_path and target_path must be different")
	}

	tx := w.begin()
	assetRaw, err := tx.mustRead(assetPath)
	if err != nil {
		return nil, err
	}
	targetRaw, err := tx.mustRead(targetPath)
	if err != nil {
		return nil, err
	}
	if !pvf.IsBinaryScript(targetRaw) {
		return nil, fmt.Errorf("target_path %q is not a binary script", targetPath)
	}

	lstPath, oldCode, registered, err := tx.findRegistration(assetPath)
	if err != nil {
		return nil, err
	}

	var newCode int32
	var lstDoc *lstDoc
	if registered {
		lstDoc, err = tx.openLst(lstPath)
		if err != nil {
			return nil, err
		}
		own, shared, _ := tx.usedCodes(lstDoc)
		used := make(map[int32]bool, len(own)+len(shared))
		for c := range own {
			used[c] = true
		}
		for c := range shared {
			used[c] = true
		}
		if req.NewCode != nil {
			if used[*req.NewCode] {
				return nil, fmt.Errorf("new_code %d is already in use in %q", *req.NewCode, lstPath)
			}
			newCode = *req.NewCode
		} else {
			newCode, err = freeCode(used, oldCode+1)
			if err != nil {
				return nil, err
			}
		}
	}

	newPath := strings.TrimSpace(req.NewPath)
	if newPath == "" {
		ext := path.Ext(assetPath)
		stem := strings.TrimSuffix(assetPath, ext)
		if registered {
			newPath = fmt.Sprintf("%s_fork_%d%s", stem, newCode, ext)
		} else {
			newPath = fmt.Sprintf("%s_fork%s", stem, ext)
			for i := 2; tx.has(newPath); i++ {
				newPath = fmt.Sprintf("%s_fork_%d%s", stem, i, ext)
			}
		}
	}
	newPath, err = w.checkPath(newPath)
	if err != nil {
		return nil, fmt.Errorf("new_path: %w", err)
	}
	if tx.has(newPath) {
		return nil, fmt.Errorf("new_path %q already exists", newPath)
	}

	forkedRaw := append([]byte(nil), assetRaw...)
	if len(req.Patches) > 0 {
		forkedRaw, err = tx.patchFields(newPath, forkedRaw, req.Patches)
		if err != nil {
			return nil, err
		}
	}
	if forkedRaw, err = tx.binaryANI(newPath, forkedRaw); err != nil {
		return nil, err
	}
	tx.put(newPath, forkedRaw)

	if registered {
		rel, err := lstRelPath(lstPath, newPath)
		if err != nil {
			return nil, err
		}
		lstDoc.set(newCode, rel)
		if err := tx.saveLst(lstDoc); err != nil {
			return nil, err
		}
	}

	updatedTarget, repointed, err := tx.repointTarget(targetPath, targetRaw, assetPath, newPath, lstPath, oldCode, newCode, registered)
	if err != nil {
		return nil, err
	}
	if repointed == 0 {
		return nil, fmt.Errorf("%q does not appear to reference %q (code %d)", targetPath, assetPath, oldCode)
	}
	tx.put(targetPath, updatedTarget)

	res := &ForkAssetResult{
		OldAssetPath: assetPath,
		NewAssetPath: newPath,
		OldCode:      oldCode,
		NewCode:      newCode,
		LstPath:      lstPath,
		TargetPath:   targetPath,
		Repointed:    repointed,
		DryRun:       req.DryRun,
	}
	if req.DryRun {
		res.Diffs, err = tx.previewDiffs()
		return res, err
	}
	note := req.Note
	if note == "" {
		note = fmt.Sprintf("fork %s -> %s for %s", assetPath, newPath, targetPath)
	}
	op, err := tx.commit(opForkAsset, note, "")
	if err != nil {
		return nil, err
	}
	if op != nil {
		res.OpID = op.ID
	}
	return res, nil
}

func (tx *txn) repointTarget(targetPath string, targetRaw []byte, oldAsset, newAsset, lstPath string, oldCode, newCode int32, registered bool) ([]byte, int, error) {
	tokens, tail, err := decodeScript(targetRaw)
	if err != nil {
		return nil, 0, err
	}
	out := append([]pvf.Token(nil), tokens...)
	repointed := 0

	codeTags := map[string]bool{}
	if registered {
		switch {
		case strings.Contains(lstPath, "appendage"):
			codeTags["[appendage]"] = true
			codeTags["[appendage index]"] = true
		case strings.Contains(lstPath, "passiveobject"):
			codeTags["[passive object]"] = true
			codeTags["[passive object index]"] = true
		case strings.Contains(lstPath, "creature"):
			codeTags["[creature species]"] = true
			codeTags["[creature]"] = true
		}
	}

	targetDir := path.Dir(targetPath)
	currentSec := ""
	for i, tok := range out {
		if tok.Type == pvf.TokenSection {
			if name, ok := tx.str(tok.Value); ok {
				if strings.HasPrefix(name, "[/") {
					currentSec = ""
				} else {
					currentSec = strings.ToLower(name)
				}
			}
			continue
		}
		if registered && (tok.Type == pvf.TokenInt || tok.Type == pvf.TokenIntEx) && codeTags[currentSec] && tok.Int32() == oldCode {
			out[i].Value = uint32(newCode)
			repointed++
			continue
		}
		if tok.Type == pvf.TokenString {
			s, ok := tx.str(tok.Value)
			if !ok || s == "" {
				continue
			}
			norm := pvf.NormalizePath(s)
			resolved := norm
			if !tx.has(resolved) && targetDir != "" && targetDir != "." {
				if j := pvf.NormalizePath(targetDir + "/" + norm); j == oldAsset {
					resolved = j
				}
			}
			if resolved == oldAsset {

				replacement := newAsset
				if !strings.Contains(norm, "/") || strings.HasPrefix(newAsset, targetDir+"/") && norm != oldAsset {
					if rel, ok := strings.CutPrefix(newAsset, targetDir+"/"); ok {
						replacement = rel
					}
				}
				id, err := tx.intern(replacement)
				if err != nil {
					return nil, 0, err
				}
				out[i].Value = id
				repointed++
			}
		}
	}
	return encodeScript(out, tail), repointed, nil
}
