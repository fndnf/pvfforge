package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"pvfforge/internal/mcp"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

type intFlag[T int | int32] struct{ p **T }

func (f intFlag[T]) String() string { return "" }

func (f intFlag[T]) Set(s string) error {
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return errors.New("not a 32-bit integer")
	}
	v := T(n)
	*f.p = &v
	return nil
}

func searchFlags(fs *flag.FlagSet) *ops.SearchRequest {
	r := &ops.SearchRequest{}
	fs.StringVar(&r.Query, "q", "", "`text` in name or path, or a code")
	fs.Var(intFlag[int32]{&r.Code}, "code", "exact `code`")
	fs.StringVar(&r.Category, "category", "", "equipment|stackable|skill|monster|npc|shop|quest|dungeon|map|creature")
	fs.StringVar(&r.Registry, "registry", "", "registry `key`, e.g. equipment or skill/swordmanskill")
	fs.StringVar(&r.PathPrefix, "prefix", "", "path `prefix`")
	fs.Var(intFlag[int]{&r.Rarity}, "rarity", "rarity `code` (0-7)")
	fs.Var(intFlag[int]{&r.MinLevel}, "min-level", "lowest required `level`")
	fs.Var(intFlag[int]{&r.MaxLevel}, "max-level", "highest required `level`")
	fs.StringVar(&r.EquipType, "equip-type", "", "part of the equipment type `tag`, e.g. coat")
	fs.StringVar(&r.Tag, "tag", "", "script contains this `section`, e.g. \"[skill levelup]\"")
	fs.StringVar(&r.TagValue, "tag-val", "", "`text` inside --tag")
	pageFlags(fs, &r.Limit, &r.Offset, "50, at most 500")
	return r
}

func pageFlags(fs *flag.FlagSet, limit, offset *int, defaultLimit string) {
	fs.IntVar(limit, "limit", 0, "maximum `number` of results (default "+defaultLimit+")")
	if offset != nil {
		fs.IntVar(offset, "offset", 0, "`number` of results to skip")
	}
}

func noteFlag(fs *flag.FlagSet, p *string) { fs.StringVar(p, "note", "", "`text` kept in the history") }

func dryRunFlag(fs *flag.FlagSet, p *bool) {
	fs.BoolVar(p, "dry-run", false, "show the resulting diffs without staging anything")
}

var commands []command

func init() {
	commands = []command{
		{name: "version", short: "Print the version", noSession: true, setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				return e.emit(map[string]string{"version": Version}, func(w io.Writer) { fmt.Fprintf(w, "pvfforge %s\n", Version) })
			}
		}},
		{name: "info", short: "Summarize the PVF, staging state, knowledge base and client", ref: true, setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				return show(e, printInfo)(e.ses.Info())
			}
		}},
		{name: "list", short: "List virtual paths", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.ListRequest
			fs.StringVar(&r.Prefix, "prefix", "", "path `prefix`")
			fs.StringVar(&r.Query, "query", "", "`text` contained in the path")
			pageFlags(fs, &r.Limit, &r.Offset, "100")
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				return show(e, printList)(e.ses.List(r))
			}
		}},
		{name: "read", args: "<path>", short: "Print a file as text", setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				p, err := exactly(args, "a path")
				if err != nil {
					return err
				}
				return e.showText(e.ses.Read(ops.ReadRequest{Path: p}))
			}
		}},
		{name: "item", args: "<path-or-code>", short: "Show the parsed fields of an item", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.ItemRequest
			fs.StringVar(&r.Registry, "registry", "", "registry `key` of an ambiguous code")
			return func(e *env, args []string) error {
				p, err := exactly(args, "a path or code")
				if err != nil {
					return err
				}
				r.Item = ops.ItemRef(p)
				return show(e, printItem)(e.ses.Item(r))
			}
		}},
		{name: "search", args: "[text]", short: "Search registered items, skills, monsters, quests, ...", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			r := searchFlags(fs)
			return func(e *env, args []string) error {
				if err := queryArg(r, args); err != nil {
					return err
				}
				return show(e, printSearch)(e.ses.Search(*r))
			}
		}},
		{name: "refs", args: "<code-or-path>", short: "Find files referring to a code or path", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.RefsRequest
			fs.StringVar(&r.PathPrefix, "prefix", "", "only search below this path `prefix`")
			fs.BoolVar(&r.IncludeLst, "include-lst", false, "also report .lst registries")
			pageFlags(fs, &r.Limit, nil, "200")
			return func(e *env, args []string) error {
				p, err := exactly(args, "a code or path")
				if err != nil {
					return err
				}
				r.Target = ops.ItemRef(p)
				return show(e, printRefs)(e.ses.Refs(r))
			}
		}},
		{name: "deps", args: "<path-or-code>", short: "List the files, images and sounds a file depends on", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.DepsRequest
			fs.IntVar(&r.Depth, "depth", 0, "maximum recursion `depth` (default 4)")
			return func(e *env, args []string) error {
				p, err := exactly(args, "a path")
				if err != nil {
					return err
				}
				r.Item = ops.ItemRef(p)
				return show(e, printDeps)(e.ses.Deps(r))
			}
		}},

		{name: "ref diff", short: "Compare the PVF with the reference PVF", ref: true, setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.RefDiffRequest
			fs.StringVar(&r.PathPrefix, "prefix", "", "only compare below this path `prefix`")
			pageFlags(fs, &r.Limit, nil, "200")
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				return show(e, printRefDiff)(e.ses.RefDiff(r))
			}
		}},
		{name: "ref search", args: "[text]", short: "Search the reference PVF", ref: true, setup: func(fs *flag.FlagSet) func(*env, []string) error {
			r := searchFlags(fs)
			return func(e *env, args []string) error {
				if err := queryArg(r, args); err != nil {
					return err
				}
				return show(e, printSearch)(e.ses.RefSearch(*r))
			}
		}},
		{name: "ref read", args: "<path>", short: "Print a file of the reference PVF as text", ref: true, setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				p, err := exactly(args, "a path")
				if err != nil {
					return err
				}
				return e.showText(e.ses.RefRead(ops.ReadRequest{Path: p}))
			}
		}},
		{name: "ref port-plan", args: "<path-or-code>", short: "Analyze porting an item from the reference PVF", ref: true, setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				p, err := exactly(args, "a path")
				if err != nil {
					return err
				}
				return show(e, printPortPlan)(e.ses.PortPlan(ops.PortPlanRequest{Item: ops.ItemRef(p)}))
			}
		}},
		{name: "ref port", args: "<path-or-code>", short: "Stage an item from the reference PVF with its dependencies", ref: true, setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.PortRequest
			fs.Var(intFlag[int32]{&r.Code}, "code", "`code` to register it under (default: its reference code, or a free one)")
			dryRunFlag(fs, &r.DryRun)
			return func(e *env, args []string) error {
				p, err := exactly(args, "a path")
				if err != nil {
					return err
				}
				r.Item = ops.ItemRef(p)
				return show(e, printPort)(e.ses.Port(r))
			}
		}},

		{name: "stage edit", args: "<path> (--file <local-file> | --stdin)", short: "Stage new text for a file", setup: setupStageEdit},
		{name: "stage patch-fields", args: "<path> --patch-json <json>", short: "Stage changes to sections of a script", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.PatchFieldsRequest
			patches := fs.String("patch-json", "", "patches as `json`, e.g. [{\"section\":\"[name]\",\"strings\":[\"X\"]}]")
			noteFlag(fs, &r.Note)
			return func(e *env, args []string) (err error) {
				if r.Path, err = exactly(args, "a path"); err != nil {
					return err
				}
				if *patches == "" {
					return usagef("--patch-json is required")
				}
				if r.Patches, err = jsonList[workspace.FieldPatch](e, "patch-json", *patches); err != nil {
					return err
				}
				return show(e, printStage)(e.ses.PatchFields(r))
			}
		}},
		{name: "stage patch-lst", args: "<lst-path> --ops-json <json>", short: "Stage changes to a .lst registry", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.PatchLstRequest
			list := fs.String("ops-json", "", "operations as `json`, e.g. [{\"action\":\"set\",\"code\":1,\"rel_path\":\"a.equ\"}]")
			noteFlag(fs, &r.Note)
			return func(e *env, args []string) (err error) {
				if r.LstPath, err = exactly(args, "a registry"); err != nil {
					return err
				}
				if *list == "" {
					return usagef("--ops-json is required")
				}
				if r.Ops, err = jsonList[pvf.LstPatchOp](e, "ops-json", *list); err != nil {
					return err
				}
				return show(e, printStage)(e.ses.PatchLst(r))
			}
		}},
		{name: "stage delete", args: "<path>", short: "Stage the deletion of a file", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.DeleteRequest
			noteFlag(fs, &r.Note)
			return func(e *env, args []string) (err error) {
				if r.Path, err = exactly(args, "a path"); err != nil {
					return err
				}
				return show(e, printStage)(e.ses.Delete(r))
			}
		}},
		{name: "create-item", args: "--registry <reg> --path <path>", short: "Create and register an item", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.CreateRequest
			fs.StringVar(&r.Registry, "registry", "", "registry `key` or .lst path")
			fs.StringVar(&r.Path, "path", "", "`path` of the new script, in full or relative to the registry")
			fs.Var(intFlag[int32]{&r.Code}, "code", "`code` to register (default: next free)")
			fs.StringVar(&r.Name, "name", "", "display `name`")
			fs.StringVar(&r.TemplatePath, "template-path", "", "existing script `path` to copy")
			patches := fs.String("patch-json", "", "sections to set, as `json`")
			noteFlag(fs, &r.Note)
			dryRunFlag(fs, &r.DryRun)
			return func(e *env, args []string) (err error) {
				if err := none(args); err != nil {
					return err
				}
				if r.Registry == "" || r.Path == "" {
					return usagef("--registry and --path are required")
				}
				if r.Patches, err = jsonList[workspace.FieldPatch](e, "patch-json", *patches); err != nil {
					return err
				}
				return show(e, printCreated)(e.ses.Create(r))
			}
		}},
		{name: "clone-item", args: "--source <path-or-code> [--path <new-path>]", short: "Copy an item to a new code and path", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.CloneRequest
			fs.StringVar((*string)(&r.Source), "source", "", "`path or code` of the item to copy")
			fs.StringVar(&r.Registry, "registry", "", "registry `key` of an ambiguous code")
			fs.StringVar(&r.Path, "path", "", "`path` of the copy, in full or relative to the registry (default: next to the source)")
			fs.Var(intFlag[int32]{&r.Code}, "code", "`code` of the copy (default: next free)")
			fs.StringVar(&r.Name, "name", "", "display `name`")
			patches := fs.String("patch-json", "", "sections to change, as `json`")
			noteFlag(fs, &r.Note)
			dryRunFlag(fs, &r.DryRun)
			return func(e *env, args []string) (err error) {
				if err := none(args); err != nil {
					return err
				}
				if r.Source == "" {
					return usagef("--source is required")
				}
				if r.Patches, err = jsonList[workspace.FieldPatch](e, "patch-json", *patches); err != nil {
					return err
				}
				return show(e, printCreated)(e.ses.Clone(r))
			}
		}},
		{name: "batch", args: "--query-json <json> (--patch-json <json> | --replace-old X --replace-new Y)", short: "Apply one edit to all items matching a query", setup: setupBatch},

		{name: "status", short: "List staged files", ref: true, setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				return show(e, printStatus)(e.ses.Status())
			}
		}},
		{name: "diff", args: "[path]", short: "Show staged changes against the original PVF", setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				var r ops.DiffRequest
				if len(args) > 0 {
					var err error
					if r.Path, err = exactly(args, "a path"); err != nil {
						return err
					}
				}
				return show(e, func(w io.Writer, d *ops.DiffResult) { printDiffs(w, d.Diffs) })(e.ses.Diff(r))
			}
		}},
		{name: "history", short: "Show the operation journal", setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				return show(e, printHistory)(e.ses.History(ops.HistoryRequest{}))
			}
		}},
		{name: "validate", short: "Check staged changes; fails if there are errors", setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				report, err := e.ses.Validate()
				if err := show(e, printValidation)(report, err); err != nil {
					return err
				}
				if !report.OK {
					return errReported
				}
				return nil
			}
		}},
		{name: "rollback", args: "(--file <path> | --op <id> | --all)", short: "Undo staged changes", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.RollbackRequest
			fs.StringVar(&r.Path, "file", "", "undo all changes of the file at this virtual `path`")
			fs.StringVar(&r.OpID, "op", "", "undo the operation with this `id` (see history)")
			fs.BoolVar(&r.All, "all", false, "discard every staged change")
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				if n := count(r.Path != "", r.OpID != "", r.All); n != 1 {
					return usagef("give exactly one of --file, --op and --all")
				}
				return show(e, printStatus)(e.ses.Rollback(r))
			}
		}},
		{name: "repack", args: "--out <dest.pvf>", short: "Write a new PVF including the staged changes", ref: true, setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.RepackRequest
			fs.StringVar(&r.OutPath, "out", "", "destination `file`; optional with --replace-original")
			fs.BoolVar(&r.Force, "force", false, "write even if validation finds errors")
			fs.BoolVar(&r.Overwrite, "overwrite", false, "allow replacing an existing file other than the source PVF")
			fs.BoolVar(&r.Backup, "backup", false, "keep a copy of an overwritten file")
			fs.BoolVar(&r.ReplaceOriginal, "replace-original", false, "allow replacing the source PVF (always makes a backup)")
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				if r.OutPath == "" && !r.ReplaceOriginal {
					return usagef("--out is required")
				}
				res, err := e.ses.Repack(r)
				if err != nil && res != nil {
					e.fail(err, res)
					if !e.json {
						printValidation(e.stderr, &res.Validation)
					}
					return errReported
				}
				return show(e, printRepack)(res, err)
			}
		}},

		{name: "kb search", args: "<query>", short: "Search the knowledge base", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.KBSearchRequest
			fs.StringVar(&r.Domain, "domain", "", "study|doc|qa|version|tool|asset|video|all (default study: doc and qa)")
			fs.StringVar(&r.Topic, "topic", "", "`text` in the topic or category")
			pageFlags(fs, &r.Limit, nil, "10")
			return func(e *env, args []string) (err error) {
				if r.Query, err = words(args); err != nil {
					return err
				}
				return show(e, printKBHits)(e.ses.KBSearch(r))
			}
		}},
		{name: "kb show", args: "<kb_id>", short: "Print an article of the knowledge base", setup: func(*flag.FlagSet) func(*env, []string) error {
			return func(e *env, args []string) error {
				id, err := exactly(args, "a kb_id")
				if err != nil {
					return err
				}
				return show(e, printKBRecord)(e.ses.KBShow(ops.KBShowRequest{KBID: id}))
			}
		}},
		{name: "kb nut", args: "<query>", short: "Search the Squirrel (.nut) engine API", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.NutRequest
			pageFlags(fs, &r.Limit, nil, "10")
			return func(e *env, args []string) (err error) {
				if r.Query, err = words(args); err != nil {
					return err
				}
				return show(e, printNut)(e.ses.KBNut(r))
			}
		}},
		{name: "kb field", args: "<tag-or-keyword>", short: "Explain a PVF script tag", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			var r ops.FieldRequest
			pageFlags(fs, &r.Limit, nil, "10")
			return func(e *env, args []string) (err error) {
				if r.Tag, err = words(args); err != nil {
					return err
				}
				return show(e, printKBHits)(e.ses.KBField(r))
			}
		}},

		{name: "ani", args: "<path> [--render-frame <n> --out <out.png>]", short: "Show a binary or text .ani animation, or save a frame as PNG", setup: setupANI},
		{name: "npk list", short: "List the images inside the client's NPK archives", setup: setupNPKList},
		{name: "npk export", args: "<img-path> --out <out.png>", short: "Save a frame of a client image as PNG", setup: setupNPKExport},
		{name: "slim pvf", short: "Find unreferenced files and dead registrations, and stage their removal", setup: setupSlimPVF},
		{name: "slim client", short: "Find missing and unused client images, and export a slimmed copy or patch", setup: setupSlimClient},

		{name: "icon export", args: "(--item <path-or-code> | --img <img-path> --frame <n>) --out <out.png>", short: "Save a client icon as PNG", setup: setupIconExport},
		{name: "serve", short: "Serve the REST API, the pvfUtility-compatible API and MCP over HTTP", ref: true, setup: setupServe},
		{name: "mcp", short: "Serve the Model Context Protocol on stdin/stdout", ref: true, setup: func(fs *flag.FlagSet) func(*env, []string) error {
			allowRepack := fs.Bool("allow-repack", false, "Expose MCP-safe pvf_repack tool (writes to a new file only, never force or replace_original)")
			toolsets := fs.String("toolsets", "", "Comma-separated optional toolsets to enable: core,ref,client,all (default: core + ref if reference PVF is configured)")
			return func(e *env, args []string) error {
				if err := none(args); err != nil {
					return err
				}
				if e.stdout == io.Writer(os.Stdout) {
					os.Stdout = os.Stderr // stray prints must not corrupt the protocol stream
				}
				var ts []string
				for _, part := range strings.Split(*toolsets, ",") {
					if part = strings.TrimSpace(part); part != "" {
						ts = append(ts, part)
					}
				}
				logger := log.New(e.stderr, "pvfforge mcp: ", log.LstdFlags)
				logger.Printf("version %s, PVF %q (allow_repack=%v, toolsets=%v)", Version, e.ses.Config().PVFPath, *allowRepack, ts)
				return mcp.NewServer(e.ses, mcp.Options{
					Version:     Version,
					Log:         logger,
					AllowRepack: *allowRepack,
					Toolsets:    ts,
				}).Serve(e.stdin, e.stdout)
			}
		}},
	}
	commands = append(commands, aradGateCommands()...)
	commands = append(commands, pkgCommands()...)
}

func show[T any](e *env, text func(io.Writer, *T)) func(*T, error) error {
	return func(v *T, err error) error {
		if err != nil {
			return err
		}
		return e.emit(v, func(w io.Writer) { text(w, v) })
	}
}

func count(conds ...bool) (n int) {
	for _, c := range conds {
		if c {
			n++
		}
	}
	return n
}

func words(args []string) (string, error) {
	q := ""
	for i, a := range args {
		if i > 0 {
			q += " "
		}
		q += a
	}
	if q == "" {
		return "", usagef("a query is required")
	}
	return q, nil
}

func queryArg(r *ops.SearchRequest, args []string) error {
	if len(args) == 0 {
		return nil
	}
	if r.Query != "" {
		return usagef("unexpected argument %q next to --q", args[0])
	}
	r.Query, _ = words(args)
	return nil
}

func setupStageEdit(fs *flag.FlagSet) func(*env, []string) error {
	var r ops.EditRequest
	file := fs.String("file", "", "read the new text (UTF-8) from this local `file`")
	stdin := fs.Bool("stdin", false, "read the new text (UTF-8) from standard input")
	noteFlag(fs, &r.Note)
	return func(e *env, args []string) (err error) {
		if r.Path, err = exactly(args, "a path"); err != nil {
			return err
		}
		if count(*file != "", *stdin) != 1 {
			return usagef("give exactly one of --file and --stdin")
		}
		var data []byte
		if *stdin {
			data, err = io.ReadAll(e.stdin)
		} else {
			data, err = os.ReadFile(*file)
		}
		if err != nil {
			return err
		}
		if !utf8.Valid(data) {
			return errors.New("the new text is not valid UTF-8; save or pipe it as UTF-8 (it is converted to the encoding of the PVF)")
		}
		r.Text = string(data)
		return show(e, printStage)(e.ses.Edit(r))
	}
}

func setupBatch(fs *flag.FlagSet) func(*env, []string) error {
	var r ops.BatchRequest
	query := fs.String("query-json", "", "query as `json`, e.g. {\"registry\":\"equipment\",\"rarity\":4}")
	patches := fs.String("patch-json", "", "sections to set, as `json`")
	fs.StringVar(&r.Find, "replace-old", "", "literal `text` to replace")
	fs.StringVar(&r.Replace, "replace-new", "", "replacement `text`")
	fs.IntVar(&r.Limit, "limit", 0, "edit at most this `number` of matches (default: all)")
	fs.IntVar(&r.MaxDiffs, "max-diffs", 0, "maximum `number` of diffs shown by --dry-run (default 20)")
	noteFlag(fs, &r.Note)
	dryRunFlag(fs, &r.DryRun)
	return func(e *env, args []string) error {
		if err := none(args); err != nil {
			return err
		}
		if *query == "" {
			return usagef("--query-json is required")
		}
		if (*patches == "") == (r.Find == "") {
			return usagef("give either --patch-json or --replace-old with --replace-new")
		}
		data, err := e.jsonArg("query-json", *query)
		if err != nil {
			return err
		}
		if err := ops.DecodeStrict(data, &r.Query); err != nil {
			return usagef("--query-json: %v", err)
		}
		if r.Patches, err = jsonList[workspace.FieldPatch](e, "patch-json", *patches); err != nil {
			return err
		}
		return show(e, printBatch)(e.ses.Batch(r))
	}
}

func setupIconExport(fs *flag.FlagSet) func(*env, []string) error {
	var r ops.IconRequest
	fs.StringVar((*string)(&r.ItemPath), "item", "", "`path or code` of the item whose icon to export")
	fs.StringVar(&r.IconPath, "img", "", "IMG `path`, e.g. item/weapon/swordman/sswd.img")
	fs.Var(intFlag[int]{&r.FrameIndex}, "frame", "frame `index` (default: the item's, or 0)")
	out := fs.String("out", "", "PNG `file` to write")
	return func(e *env, args []string) error {
		if err := none(args); err != nil {
			return err
		}
		if count(r.ItemPath != "", r.IconPath != "") != 1 {
			return usagef("give exactly one of --item and --img")
		}
		if *out == "" {
			return usagef("--out is required")
		}
		return e.exportIcon(r, *out)
	}
}

func (e *env) exportIcon(r ops.IconRequest, out string) error {
	icon, err := e.ses.Icon(r)
	if err != nil {
		return err
	}
	abs, err := writePNG(out, icon.PNG)
	if err != nil {
		return err
	}
	res := struct {
		OutputPath string `json:"output_path"`
		*ops.IconResult
	}{abs, icon}
	return e.emit(res, func(w io.Writer) {
		fmt.Fprintf(w, "%s: %s frame %d, %dx%d\n", abs, icon.IconPath, icon.FrameIndex, icon.Width, icon.Height)
	})
}

func writePNG(path string, data []byte) (string, error) {
	const signature = "\x89PNG\r\n\x1a\n"
	if f, err := os.Open(path); err == nil {
		head := make([]byte, len(signature))
		n, _ := io.ReadFull(f, head)
		f.Close()
		if n > 0 && string(head) != signature {
			return "", fmt.Errorf("%s exists and is not a PNG image; choose another --out", path)
		}
	}
	if err := writeFile(path, data); err != nil {
		return "", err
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return path, nil
}
