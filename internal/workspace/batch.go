package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
)

type BatchEditRequest struct {
	Query index.SearchQuery `json:"query,omitzero"`

	Paths []string `json:"paths,omitempty"`

	Patches []FieldPatch `json:"patches,omitempty"`

	Find    string `json:"find,omitempty"`
	Replace string `json:"replace,omitempty"`

	Note           string       `json:"note,omitempty"`
	DryRun         bool         `json:"dry_run,omitempty"`
	ConfirmMatched *int         `json:"confirm_matched,omitempty"`
	Guard          GuardOptions `json:"-"`
}

type BatchSkip struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type BatchEditResult struct {
	DryRun  bool        `json:"dry_run"`
	Matched int         `json:"matched"`
	Total   int         `json:"total"`
	Changed []string    `json:"changed"`
	Skipped []BatchSkip `json:"skipped,omitempty"`
	Diffs   []FileDiff  `json:"diffs,omitempty"`
	OpID    string      `json:"op_id,omitempty"`
}

func (w *Workspace) BatchEdit(req BatchEditRequest) (*BatchEditResult, error) {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	if len(req.Patches) == 0 && req.Find == "" {
		return nil, errors.New("patches or find is required")
	}
	res := &BatchEditResult{DryRun: req.DryRun, Changed: []string{}}
	paths, err := w.selectFiles(req, res)
	if err != nil {
		return nil, err
	}
	res.Matched = len(paths)
	if !req.DryRun && req.ConfirmMatched != nil && res.Matched != *req.ConfirmMatched {
		return nil, fmt.Errorf("batch edit matched %d files, expected confirm_matched=%d; rerun dry_run first", res.Matched, *req.ConfirmMatched)
	}

	tx := w.begin()
	tx.guardStrict, tx.guardAck = req.Guard.Strict, req.Guard.Ack
	var failures []string
	for _, p := range paths {
		if !tx.has(p) {
			res.Skipped = append(res.Skipped, BatchSkip{p, "file does not exist"})
			continue
		}
		raw, err := tx.mustRead(p)
		if err != nil {
			return nil, err
		}
		data, reason, err := tx.batchEditFile(p, raw, req)
		if err != nil {
			failures = append(failures, err.Error())
			continue
		}
		if bytes.Equal(data, raw) {
			res.Skipped = append(res.Skipped, BatchSkip{p, reason})
			continue
		}
		tx.put(p, data)
		res.Changed = append(res.Changed, p)
	}
	if n := len(failures); n > 0 {
		const show = 5
		msg := strings.Join(failures[:min(n, show)], "; ")
		if n > show {
			msg += fmt.Sprintf("; and %d more", n-show)
		}
		return nil, fmt.Errorf("batch edit failed for %d of %d files, nothing was staged: %s", n, len(paths), msg)
	}

	if req.DryRun {
		res.Diffs, err = tx.previewDiffs()
		return res, err
	}
	op, err := tx.commit(opBatchEdit, req.Note, "")
	if err != nil {
		return nil, err
	}
	if op != nil {
		res.OpID = op.ID
	}
	return res, nil
}

func (tx *txn) batchEditFile(p string, raw []byte, req BatchEditRequest) (data []byte, unchangedReason string, err error) {
	data, unchangedReason = raw, "already has the requested values"
	if req.Find != "" {
		var text string
		if pvf.IsBinaryScript(raw) {
			tokens, _, err := decodeScript(raw)
			if err != nil {
				return nil, "", err
			}
			text = renderTokens(tokens, tx.str, tx.w.StringView())
		} else if ani, _, ok := binaryANIText(p, raw, tx.enc); ok {
			text = ani
		} else if isBinaryAsset(raw) {
			return nil, "", fmt.Errorf("%q is a binary asset; text replacement is not possible", p)
		} else {
			enc, clean := pvf.DetectTextEncoding(raw, tx.enc)
			if !clean {
				return nil, "", fmt.Errorf("%q does not decode cleanly; text replacement would corrupt it", p)
			}
			text, _ = pvf.DecodeText(raw, enc)
		}
		edited := replaceText(text, req.Find, req.Replace)
		if edited == text {
			unchangedReason = "text not found"
		} else {
			if data, err = tx.encodeTextOver(p, edited, raw); err != nil {
				return nil, "", err
			}
			unchangedReason = "the match is in localized text resolved from a .str file; edit that file instead"
		}
	}
	if len(req.Patches) > 0 {
		if data, err = tx.patchFields(p, data, req.Patches); err != nil {
			return nil, "", err
		}
	}
	return data, unchangedReason, nil
}

func replaceText(text, find, replace string) string {
	if strings.Contains(find, "\n") && strings.Contains(text, "\r\n") {
		toCRLF := func(s string) string {
			return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
		}
		find, replace = toCRLF(find), toCRLF(replace)
	}
	return strings.ReplaceAll(text, find, replace)
}

func (w *Workspace) selectFiles(req BatchEditRequest, res *BatchEditResult) ([]string, error) {
	var paths []string
	seen := make(map[string]bool)
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			paths = append(paths, p)
		}
	}
	for _, p := range req.Paths {
		norm, err := w.checkPath(p)
		if err != nil {
			return nil, err
		}
		add(norm)
	}

	q := req.Query
	q.Query, q.Registry, q.EquipType = strings.TrimSpace(q.Query), strings.TrimSpace(q.Registry), strings.TrimSpace(q.EquipType)
	q.Tag, q.PathPrefix = strings.TrimSpace(q.Tag), pvf.NormalizePath(q.PathPrefix)
	if q.Tag == "" {
		q.TagValue = ""
	}
	filter := q
	filter.Offset, filter.Limit = 0, 0
	if filter == (index.SearchQuery{}) {
		if len(req.Paths) == 0 {
			return nil, errors.New("a query filter or paths is required; refusing to edit every file")
		}
		return paths, nil
	}
	idx, err := w.Index()
	if err != nil {
		return nil, err
	}

	page := q
	page.Tag, page.TagValue = "", ""
	page.Offset, page.Limit = 0, 500
	matched := 0
	for {
		r := idx.Search(page)
		for _, it := range r.Items {
			if q.Tag != "" && !w.hasTag(it.Path, q.Tag, q.TagValue) {
				continue
			}
			matched++
			if matched > q.Offset && (q.Limit <= 0 || matched <= q.Offset+q.Limit) {
				add(it.Path)
			}
		}
		page.Offset += len(r.Items)
		if len(r.Items) == 0 || page.Offset >= r.Total {
			break
		}
	}
	res.Total = matched
	return paths, nil
}

func (w *Workspace) hasTag(p, tag, value string) bool {
	raw, err := w.ReadFile(p)
	if err != nil || !pvf.IsBinaryScript(raw) {
		return false
	}
	tokens, _, err := decodeScript(raw)
	if err != nil {
		return false
	}
	value = strings.ToLower(strings.TrimSpace(value))
	str := tableStr(w.StringTable())
	secs, _ := parseSections(tokens, str)
	for _, s := range secs {
		if !s.topLevel || !strings.EqualFold(s.name, tag) {
			continue
		}
		if value == "" || strings.Contains(strings.ToLower(renderTokens(s.values(tokens), str, w.StringView())), value) {
			return true
		}
	}
	return false
}
