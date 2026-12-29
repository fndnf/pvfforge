package ops

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

type StageResult struct {
	Path        string `json:"path"`
	Changed     bool   `json:"changed"`
	OpID        string `json:"op_id,omitempty"`
	StagedFiles int    `json:"staged_files"`

	Diff *workspace.FileDiff `json:"diff_from_base,omitempty"`
}

func (s *Session) stage(p string, fn func(ws *workspace.Workspace) error) (*StageResult, error) {
	res := &StageResult{Path: pvf.NormalizePath(p)}
	err := s.mutate(func(ws *workspace.Workspace) error {
		before := lastSeq(ws)
		if err := fn(ws); err != nil {
			return err
		}
		if h := ws.History(); len(h) > 0 && h[len(h)-1].Seq != before {
			res.Changed, res.OpID = true, h[len(h)-1].ID
		}
		res.StagedFiles = len(ws.Status().Files)
		diffs, err := ws.Diff(res.Path)
		if err != nil {
			return err
		}
		for i := range diffs {
			if diffs[i].Path == res.Path {
				res.Diff = &diffs[i]
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func lastSeq(ws *workspace.Workspace) int64 {
	if h := ws.History(); len(h) > 0 {
		return h[len(h)-1].Seq
	}
	return 0
}

type EditRequest struct {
	Path string `json:"path" req:"true" doc:"Virtual path. A file that does not exist is created (register items with pvf_create_item instead)."`
	Text string `json:"text" req:"true" doc:"Complete new content: #PVF_File text for scripts, plain text for .nut/.str/.txt. The #PVF_File text of an .ani is stored as a binary animation. Never send a partial read."`
	Note string `json:"note,omitempty" doc:"Reason for the edit, kept in the history."`
	Ack  string `json:"ack,omitempty" doc:"Confirmation token returned by a guardrail error (only pass when the user explicitly approved the high-impact change)."`
}

func (s *Session) Edit(req EditRequest) (*StageResult, error) {
	return s.stage(req.Path, func(ws *workspace.Workspace) error {
		return ws.StageScriptTextGuarded(req.Path, scriptNewlines(req.Text), req.Note, workspace.GuardOptions{Strict: s.StrictGuards, Ack: req.Ack})
	})
}

// EditBatch stages several whole files as one operation: either all of them or none.
func (s *Session) EditBatch(files []workspace.TextFile, note, ack string) error {
	files = slices.Clone(files)
	for i := range files {
		files[i].Text = scriptNewlines(files[i].Text)
	}
	return s.mutate(func(ws *workspace.Workspace) error {
		return ws.StageScriptTextBatchGuarded(files, note, workspace.GuardOptions{Strict: s.StrictGuards, Ack: ack})
	})
}

// DeleteBatch stages the deletion of several files as one operation: either all of them or none.
func (s *Session) DeleteBatch(paths []string, note, ack string) error {
	return s.mutate(func(ws *workspace.Workspace) error {
		return ws.StageDeleteBatchGuarded(paths, note, workspace.GuardOptions{Strict: s.StrictGuards, Ack: ack})
	})
}

func scriptNewlines(text string) string {
	if strings.HasPrefix(strings.TrimLeft(text, "\ufeff \t\r\n"), "#PVF_File") && !strings.Contains(text, "\r\n") {
		return strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

type PatchFieldsRequest struct {
	Path    string                 `json:"path" req:"true" doc:"Virtual path of a binary script."`
	Patches []workspace.FieldPatch `json:"patches" req:"true" doc:"Sections to set, add or delete. For repeated sections, specify duplicates:\"collapse\", duplicates:\"last\", or occurrence."`
	Note    string                 `json:"note,omitempty" doc:"Reason for the edit, kept in the history."`
	Ack     string                 `json:"ack,omitempty" doc:"Confirmation token returned by a guardrail error (only pass when the user explicitly approved a global shared-asset change)."`
}

func (s *Session) PatchFields(req PatchFieldsRequest) (*StageResult, error) {
	if len(req.Patches) == 0 {
		return nil, errors.New("patches is empty")
	}
	return s.stage(req.Path, func(ws *workspace.Workspace) error {
		return ws.StagePatchFieldsGuarded(req.Path, req.Patches, req.Note, workspace.GuardOptions{Strict: s.StrictGuards, Ack: req.Ack})
	})
}

type PatchLstRequest struct {
	LstPath string           `json:"lst_path" req:"true" doc:"Registry file such as equipment/equipment.lst, or its key such as equipment."`
	Ops     []pvf.LstPatchOp `json:"ops" req:"true" doc:"Registrations to add, set or delete. add rejects existing codes; set changing an existing code requires old_path."`
	Note    string           `json:"note,omitempty" doc:"Reason for the edit, kept in the history."`
}

func (s *Session) PatchLst(req PatchLstRequest) (*StageResult, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	lst, err := registryLst(ws, req.LstPath)
	if err != nil {
		return nil, err
	}
	return s.stage(lst, func(ws *workspace.Workspace) error {
		return ws.StagePatchLstGuarded(lst, req.Ops, req.Note, workspace.GuardOptions{Strict: s.StrictGuards})
	})
}

type DeleteRequest struct {
	Path string `json:"path" req:"true" doc:"Virtual path."`
	Note string `json:"note,omitempty" doc:"Reason for the edit, kept in the history."`
	Ack  string `json:"ack,omitempty" doc:"Confirmation token returned by a guardrail error when deleting a file still referenced by others."`
}

func (s *Session) Delete(req DeleteRequest) (*StageResult, error) {
	return s.stage(req.Path, func(ws *workspace.Workspace) error {
		return ws.StageDeleteGuarded(req.Path, req.Note, workspace.GuardOptions{Strict: s.StrictGuards, Ack: req.Ack})
	})
}

type CreateRequest struct {
	Registry     string                 `json:"registry" req:"true" doc:"Registry key or .lst path, e.g. equipment, stackable or skill/swordmanskill."`
	Path         string                 `json:"path" req:"true" doc:"Path of the new script, in full or relative to the registry directory."`
	Code         *int32                 `json:"code,omitempty" doc:"Code to register. Default: the next free one."`
	StartCode    int32                  `json:"start_code,omitempty" doc:"Where to start looking for a free code when code is omitted."`
	Name         string                 `json:"name,omitempty" doc:"Display name, stored in [name]."`
	TemplatePath string                 `json:"template_path,omitempty" doc:"Existing script to copy as a starting point."`
	ScriptText   string                 `json:"script_text,omitempty" doc:"Complete #PVF_File text of the new script, instead of a template."`
	Patches      []workspace.FieldPatch `json:"patches,omitempty" doc:"Sections to set on top of the template, text or empty script."`
	Note         string                 `json:"note,omitempty" doc:"Reason for the edit, kept in the history."`
	DryRun       bool                   `json:"dry_run,omitempty" doc:"Return the resulting diffs without staging anything."`
}

func (s *Session) Create(req CreateRequest) (res *workspace.CreateItemResult, err error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	lst, err := registryLst(ws, req.Registry)
	if err != nil {
		return nil, err
	}
	err = s.mutate(func(ws *workspace.Workspace) (err error) {
		res, err = ws.CreateItem(workspace.CreateItemRequest{
			LstPath: lst, Path: inRegistry(lst, req.Path), Code: req.Code, StartCode: req.StartCode, Name: req.Name,
			SourcePath: req.TemplatePath, ScriptText: scriptNewlines(req.ScriptText), Fields: req.Patches, Note: req.Note, DryRun: req.DryRun,
		})
		return err
	})
	return res, err
}

type CloneRequest struct {
	Source   ItemRef                `json:"source" req:"true" doc:"Virtual path or numeric code of the item to copy."`
	Registry string                 `json:"registry,omitempty" doc:"Registry of the source, if its code alone is ambiguous or it is not registered."`
	Path     string                 `json:"path,omitempty" doc:"Path of the copy, in full or relative to the registry directory. Default: next to the source."`
	Code     *int32                 `json:"code,omitempty" doc:"Code of the copy. Default: the first free one after the source."`
	Name     string                 `json:"name,omitempty" doc:"New display name."`
	Patches  []workspace.FieldPatch `json:"patches,omitempty" doc:"Sections to change in the copy."`
	Note     string                 `json:"note,omitempty" doc:"Reason for the edit, kept in the history."`
	DryRun   bool                   `json:"dry_run,omitempty" doc:"Return the resulting diffs without staging anything."`
}

func (s *Session) Clone(req CloneRequest) (res *workspace.CreateItemResult, err error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	src, err := primary(ws).resolve(req.Source, req.Registry, "")
	if err != nil {
		return nil, err
	}
	out := workspace.CloneItemRequest{SourcePath: src.path, NewCode: req.Code, Name: req.Name, Fields: req.Patches, Note: req.Note, DryRun: req.DryRun}
	registry := req.Registry
	if src.item != nil {

		registry, out.SourcePath, out.SourceCode = src.item.Registry, "", &src.item.Code
	} else if registry == "" && req.Path != "" {
		idx, err := ws.Index()
		if err != nil {
			return nil, err
		}
		if it, ok := idx.LookupByPath(src.path); ok {
			registry = it.Registry
		}
	}
	if registry != "" {
		if out.LstPath, err = registryLst(ws, registry); err != nil {
			return nil, err
		}
	}
	if out.NewPath = req.Path; req.Path != "" && out.LstPath != "" {
		out.NewPath = inRegistry(out.LstPath, req.Path)
	}
	err = s.mutate(func(ws *workspace.Workspace) (err error) {
		res, err = ws.CloneItem(out)
		return err
	})
	return res, err
}

type BatchRequest struct {
	Query          *SearchRequest         `json:"query,omitempty" doc:"Selects registered items, with the same filters as pvf_search. Without limit all matches are edited."`
	Paths          []string               `json:"paths,omitempty" doc:"Additional files by virtual path, e.g. unregistered .nut scripts."`
	Patches        []workspace.FieldPatch `json:"patches,omitempty" doc:"Sections to set in every selected script."`
	Find           string                 `json:"find,omitempty" doc:"Literal text to replace in the text of every selected file."`
	Replace        string                 `json:"replace,omitempty" doc:"Replacement for find."`
	Limit          int                    `json:"limit,omitempty" doc:"Edit at most this many query matches."`
	Note           string                 `json:"note,omitempty" doc:"Reason for the edit, kept in the history."`
	DryRun         bool                   `json:"dry_run,omitempty" doc:"Return the affected files and diffs without staging anything. Do this first."`
	ConfirmMatched *int                   `json:"confirm_matched,omitempty" doc:"Expected matched file count from dry_run; aborts if the live count differs."`
	Ack            string                 `json:"ack,omitempty" doc:"Confirmation token if editing shared assets in bulk."`
	MaxDiffs       int                    `json:"max_diffs,omitempty" doc:"Maximum number of diffs a dry run returns (default 20)."`
}

type BatchResult struct {
	DryRun       bool                  `json:"dry_run"`
	OpID         string                `json:"op_id,omitempty"`
	Matched      int                   `json:"matched"`
	Total        int                   `json:"total"`
	ChangedCount int                   `json:"changed_count"`
	SkippedCount int                   `json:"skipped_count"`
	Changed      []string              `json:"changed"`
	Skipped      []workspace.BatchSkip `json:"skipped,omitempty"`
	Diffs        []workspace.FileDiff  `json:"diffs,omitempty"`
	DiffsOmitted int                   `json:"diffs_omitted,omitempty"`
}

func (s *Session) Batch(req BatchRequest) (*BatchResult, error) {
	in := workspace.BatchEditRequest{
		Paths: req.Paths, Patches: req.Patches, Find: req.Find, Replace: req.Replace, Note: req.Note, DryRun: req.DryRun,
		ConfirmMatched: req.ConfirmMatched,
		Guard:          workspace.GuardOptions{Strict: s.StrictGuards, Ack: req.Ack},
	}
	if req.Query != nil {
		var err error
		if in.Query, err = req.Query.query(); err != nil {
			return nil, fmt.Errorf("query: %w", err)
		}
	}
	if req.Limit > 0 {
		in.Query.Limit = req.Limit
	}
	var out *workspace.BatchEditResult
	if err := s.mutate(func(ws *workspace.Workspace) (err error) {
		out, err = ws.BatchEdit(in)
		return err
	}); err != nil {
		return nil, err
	}
	res := &BatchResult{
		DryRun: out.DryRun, OpID: out.OpID, Matched: out.Matched, Total: out.Total, ChangedCount: len(out.Changed),
		SkippedCount: len(out.Skipped), Changed: out.Changed, Skipped: out.Skipped,
	}
	if req.MaxDiffs <= 0 {
		req.MaxDiffs = 20
	}
	res.Diffs = out.Diffs[:min(len(out.Diffs), req.MaxDiffs)]
	res.DiffsOmitted = len(out.Diffs) - len(res.Diffs)
	return res, nil
}

type StatusWithHistory struct {
	workspace.WorkspaceStatus
	RecentOperations []HistoryEntry `json:"recent_operations,omitempty"`
}

func (s *Session) StatusSummary(limit int) (*StatusWithHistory, error) {
	st, err := s.Status()
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	h, err := s.History(HistoryRequest{Limit: limit})
	if err != nil {
		return nil, err
	}
	return &StatusWithHistory{
		WorkspaceStatus:  *st,
		RecentOperations: h.Operations,
	}, nil
}

type SafeRepackRequest struct {
	OutPath   string `json:"out_path" req:"true" doc:"Destination file on disk (must be a new file; the original PVF is never overwritten)."`
	Overwrite bool   `json:"overwrite,omitempty" doc:"Allow replacing an existing output file (never the source PVF)."`
	Backup    bool   `json:"backup,omitempty" doc:"Keep a timestamped copy if overwriting an existing output file."`
}

func (s *Session) SafeRepack(req SafeRepackRequest) (*workspace.RepackResult, error) {
	return s.Repack(RepackRequest{
		OutPath:   req.OutPath,
		Overwrite: req.Overwrite,
		Backup:    req.Backup,
	})
}
func (s *Session) Status() (*workspace.WorkspaceStatus, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	st := ws.Status()
	return &st, nil
}

type DiffRequest struct {
	Path   string `json:"path,omitempty" doc:"Only files whose path contains this text, or matches it as a glob if it contains * or ?. Default: all staged files."`
	Limit  int    `json:"limit,omitempty" doc:"Maximum number of files (default 50)."`
	Offset int    `json:"offset,omitempty" doc:"Number of files to skip."`
}

type DiffResult struct {
	Total int                  `json:"total"`
	Diffs []workspace.FileDiff `json:"diffs"`
}

func (s *Session) Diff(req DiffRequest) (*DiffResult, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	diffs, err := ws.Diff(req.Path)
	if err != nil {
		return nil, err
	}
	res := &DiffResult{Total: len(diffs)}
	diffs = diffs[min(max(req.Offset, 0), len(diffs)):]
	if req.Limit > 0 {
		diffs = diffs[:min(len(diffs), req.Limit)]
	}
	res.Diffs = diffs
	return res, nil
}

type HistoryRequest struct {
	Limit int `json:"limit,omitempty" doc:"Return only this many of the newest operations (default 50)."`
}

type HistoryEntry struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Note       string    `json:"note,omitempty"`
	Time       time.Time `json:"time"`
	RolledBack bool      `json:"rolled_back,omitempty"`
	Reverts    string    `json:"reverts,omitempty"`
	FileCount  int       `json:"file_count"`
	Files      []string  `json:"files,omitempty"`
}

type HistoryResult struct {
	Total      int            `json:"total"`
	Operations []HistoryEntry `json:"operations"`
}

func (s *Session) History(req HistoryRequest) (*HistoryResult, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	h := ws.History()
	res := &HistoryResult{Total: len(h), Operations: []HistoryEntry{}}
	if req.Limit > 0 {
		h = h[max(0, len(h)-req.Limit):]
	}
	for _, op := range h {
		e := HistoryEntry{ID: op.ID, Kind: op.Kind, Note: op.Note, Time: op.Time, RolledBack: op.RolledBack, Reverts: op.Reverts, FileCount: len(op.Changes)}
		for _, c := range op.Changes[:min(len(op.Changes), 20)] {
			e.Files = append(e.Files, c.Path)
		}
		res.Operations = append(res.Operations, e)
	}
	return res, nil
}

func (s *Session) Validate() (*workspace.ValidationReport, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	r := ws.Validate()
	return &r, nil
}

type RollbackRequest struct {
	Path string `json:"path,omitempty" doc:"Drop all staged changes of this one file."`
	OpID string `json:"op_id,omitempty" doc:"Undo one operation from pvf_history, e.g. op-000003, including its registrations."`
	All  bool   `json:"all,omitempty" doc:"Discard every staged change. Cannot be undone."`
}

func (s *Session) Rollback(req RollbackRequest) (*workspace.WorkspaceStatus, error) {
	n := 0
	for _, given := range []bool{req.Path != "", req.OpID != "", req.All} {
		if given {
			n++
		}
	}
	if n != 1 {
		return nil, errors.New("choose exactly one of a file, an operation or everything to roll back")
	}
	err := s.mutate(func(ws *workspace.Workspace) error {
		switch {
		case req.Path != "":
			return ws.RollbackFile(req.Path)
		case req.OpID != "":
			return ws.RollbackOp(req.OpID)
		}
		return ws.RollbackAll()
	})
	if err != nil {
		return nil, err
	}
	return s.Status()
}

type RepackRequest struct {
	OutPath         string `json:"out_path,omitempty" doc:"Destination file on disk. Required unless replace_original is set."`
	Force           bool   `json:"force,omitempty" doc:"Write even if validation reports errors."`
	Overwrite       bool   `json:"overwrite,omitempty" doc:"Allow replacing an existing destination file (never the source PVF)."`
	Backup          bool   `json:"backup,omitempty" doc:"Keep a timestamped copy of an overwritten destination."`
	ReplaceOriginal bool   `json:"replace_original,omitempty" doc:"Allow replacing the source PVF itself. A backup is always made. Only use when the user asked for it."`
}

func (s *Session) Repack(req RepackRequest) (res *workspace.RepackResult, err error) {
	err = s.mutate(func(ws *workspace.Workspace) (err error) {
		out := req.OutPath
		if strings.TrimSpace(out) == "" {
			if !req.ReplaceOriginal {
				return errors.New("an output path is required")
			}
			out = ws.Archive().FilePath()
		}
		res, err = ws.Repack(out, workspace.RepackOptions{
			Force: req.Force, AllowOverwrite: req.Overwrite, CreateBackup: req.Backup, ReplaceOriginal: req.ReplaceOriginal,
		})
		return err
	})
	return res, err
}
