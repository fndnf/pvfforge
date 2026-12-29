package workspace

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"pvfforge/internal/pvf"
)

type CreateItemRequest struct {
	Registry string `json:"registry,omitempty"`
	LstPath  string `json:"lst_path,omitempty"`

	Code      *int32 `json:"code,omitempty"`
	StartCode int32  `json:"start_code,omitempty"`

	Path string `json:"path"`

	ScriptText string       `json:"script_text,omitempty"`
	SourcePath string       `json:"source_path,omitempty"`
	Name       string       `json:"name,omitempty"`
	Fields     []FieldPatch `json:"fields,omitempty"`
	Note       string       `json:"note,omitempty"`
	DryRun     bool         `json:"dry_run,omitempty"`
}

type CloneItemRequest struct {
	Registry   string `json:"registry,omitempty"`
	LstPath    string `json:"lst_path,omitempty"`
	SourceCode *int32 `json:"source_code,omitempty"`
	SourcePath string `json:"source_path,omitempty"`

	NewCode *int32       `json:"new_code,omitempty"`
	NewPath string       `json:"new_path,omitempty"`
	Name    string       `json:"name,omitempty"`
	Fields  []FieldPatch `json:"fields,omitempty"`
	Note    string       `json:"note,omitempty"`
	DryRun  bool         `json:"dry_run,omitempty"`
}

type CreateItemResult struct {
	Code       int32      `json:"code"`
	Path       string     `json:"path"`
	LstPath    string     `json:"lst_path"`
	RelPath    string     `json:"rel_path"`
	SourcePath string     `json:"source_path,omitempty"`
	OpID       string     `json:"op_id,omitempty"`
	DryRun     bool       `json:"dry_run,omitempty"`
	Diffs      []FileDiff `json:"diffs,omitempty"`
	Warnings   []string   `json:"warnings,omitempty"`
}

func (w *Workspace) CreateItem(req CreateItemRequest) (*CreateItemResult, error) {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	tx := w.begin()
	if req.ScriptText != "" && req.SourcePath != "" {
		return nil, errors.New("use either script_text or source_path, not both")
	}
	if strings.TrimSpace(req.Path) == "" {
		return nil, errors.New("path is required")
	}
	lstPath, err := tx.resolveRegistry(req.Registry, req.LstPath)
	if err != nil {
		return nil, err
	}
	item := newItem{
		lstPath: lstPath, code: req.Code, startCode: req.StartCode,
		newPath: func(int32) string { return req.Path }, name: req.Name, fields: req.Fields,
	}
	switch {
	case req.SourcePath != "":
		item.sourcePath = pvf.NormalizePath(req.SourcePath)
		if item.content, err = tx.mustRead(item.sourcePath); err != nil {
			return nil, err
		}
	case req.ScriptText != "":
		norm, err := w.checkPath(req.Path)
		if err != nil {
			return nil, err
		}
		if isANI(norm) {
			item.content, err = tx.encodeTextOver(norm, req.ScriptText, nil)
		} else {
			item.content, err = tx.compileText(norm, strings.TrimPrefix(req.ScriptText, "\ufeff"), nil)
		}
		if err != nil {
			return nil, err
		}
	default:
		if req.Name == "" && len(req.Fields) == 0 {
			return nil, errors.New("script_text, source_path, name or fields is required")
		}
		item.content = pvf.EncodeTokens(nil)
	}
	return tx.addItem(item, opCreateItem, req.Note, req.DryRun)
}

func (w *Workspace) CloneItem(req CloneItemRequest) (*CreateItemResult, error) {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	tx := w.begin()

	var lstPath, src string
	var srcCode int32
	switch {
	case req.SourcePath != "":
		if req.SourceCode != nil {
			return nil, errors.New("use either source_code or source_path, not both")
		}
		src = pvf.NormalizePath(req.SourcePath)
		foundLst, code, registered, err := tx.findRegistration(src)
		if err != nil {
			return nil, err
		}
		if registered {
			lstPath, srcCode = foundLst, code
		}
		if req.Registry != "" || req.LstPath != "" {
			if lstPath, err = tx.resolveRegistry(req.Registry, req.LstPath); err != nil {
				return nil, err
			}
		}
		if lstPath == "" {
			return nil, fmt.Errorf("%q is not registered in any .lst; specify registry or lst_path", src)
		}
	case req.SourceCode != nil:
		var err error
		if lstPath, err = tx.resolveRegistry(req.Registry, req.LstPath); err != nil {
			return nil, err
		}
		d, err := tx.openLst(lstPath)
		if err != nil {
			return nil, err
		}
		rel, ok := d.lookup(*req.SourceCode)
		if !ok {
			return nil, fmt.Errorf("code %d is not registered in %q", *req.SourceCode, lstPath)
		}
		src, srcCode = d.fullPath(rel), *req.SourceCode
	default:
		return nil, errors.New("source_code or source_path is required")
	}

	content, err := tx.mustRead(src)
	if err != nil {
		return nil, err
	}
	item := newItem{
		lstPath: lstPath, code: req.NewCode, startCode: srcCode + 1, sourcePath: src, content: content,
		name: req.Name, fields: req.Fields,
		newPath: func(code int32) string {
			if strings.TrimSpace(req.NewPath) != "" {
				return req.NewPath
			}
			ext := path.Ext(src)
			return fmt.Sprintf("%s_%d%s", strings.TrimSuffix(src, ext), code, ext)
		},
	}
	return tx.addItem(item, opCloneItem, req.Note, req.DryRun)
}

type newItem struct {
	lstPath    string
	code       *int32
	startCode  int32
	newPath    func(code int32) string
	sourcePath string
	content    []byte
	name       string
	fields     []FieldPatch
}

func (tx *txn) addItem(item newItem, kind, note string, dryRun bool) (*CreateItemResult, error) {
	d, err := tx.openLst(item.lstPath)
	if err != nil {
		return nil, err
	}
	res := &CreateItemResult{LstPath: item.lstPath, SourcePath: item.sourcePath, DryRun: dryRun}

	used, shared, sharedPath := tx.usedCodes(d)
	if item.code != nil {
		res.Code = *item.code
		if res.Code < 0 {
			return nil, fmt.Errorf("invalid code %d", res.Code)
		}
		if used[res.Code] {
			rel, _ := d.lookup(res.Code)
			free, _ := freeCode(used, res.Code)
			return nil, fmt.Errorf("code %d is already registered to %q in %q (next free: %d)", res.Code, d.fullPath(rel), d.path, free)
		}
		if shared[res.Code] {
			res.Warnings = append(res.Warnings, fmt.Sprintf(
				"code %d is also registered in %q; equipment and stackables share one item ID space, so drops, shops and packages become ambiguous",
				res.Code, sharedPath))
		}
	} else {
		for c := range shared {
			used[c] = true
		}
		if res.Code, err = freeCode(used, item.startCode); err != nil {
			return nil, err
		}
	}

	if res.Path, err = tx.w.checkPath(item.newPath(res.Code)); err != nil {
		return nil, err
	}
	if tx.has(res.Path) {
		return nil, fmt.Errorf("%q already exists", res.Path)
	}
	if res.RelPath, err = lstRelPath(d.path, res.Path); err != nil {
		return nil, err
	}

	file := txnFile{data: item.content}
	if item.sourcePath != "" {
		file.origin = item.content
		res.Warnings = append(res.Warnings, tx.brokenRelativeRefs(item.content, path.Dir(item.sourcePath), path.Dir(res.Path))...)
	}
	fields := item.fields
	if item.name != "" {
		fields = append([]FieldPatch{{Section: "[name]", Strings: []string{item.name}}}, fields...)
	}
	if len(fields) > 0 {
		if file.data, err = tx.patchFields(res.Path, item.content, fields); err != nil {
			return nil, err
		}
	}
	if file.data, err = tx.binaryANI(res.Path, file.data); err != nil {
		return nil, err
	}
	tx.set(res.Path, file)
	d.set(res.Code, res.RelPath)
	if err := tx.saveLst(d); err != nil {
		return nil, err
	}

	if dryRun {
		res.Diffs, err = tx.previewDiffs()
		return res, err
	}
	op, err := tx.commit(kind, note, "")
	if err != nil {
		return nil, err
	}
	res.OpID = op.ID
	return res, nil
}

func (tx *txn) brokenRelativeRefs(raw []byte, oldDir, newDir string) []string {
	if oldDir == newDir || !pvf.IsBinaryScript(raw) {
		return nil
	}
	tokens, _, err := decodeScript(raw)
	if err != nil {
		return nil
	}
	var out []string
	seen := make(map[string]bool)
	for _, t := range tokens {
		if t.Type != pvf.TokenString {
			continue
		}
		s, _ := tx.str(t.Value)
		ref := pvf.NormalizePath(s)
		if path.Ext(ref) == "" || seen[ref] {
			continue
		}
		seen[ref] = true
		if !tx.has(ref) && tx.has(path.Join(oldDir, ref)) && !tx.has(path.Join(newDir, ref)) {
			out = append(out, fmt.Sprintf("%q is referenced relative to %q and does not resolve from %q", s, oldDir, newDir))
		}
	}
	return out
}
