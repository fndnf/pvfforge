package api

import (
	"encoding/base64"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/mcp"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/presenter"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

const v1Prefix = "/api/v1"

// route describes an endpoint completely: the dispatcher and the OpenAPI document are both made from it.
type route struct {
	method, path, tag, summary string

	params []param
	body   reflect.Type // request body, if any
	data   reflect.Type // "data" of the envelope; nil for a bare document

	png     bool // returns an image unless format=base64
	mutates bool
	repack  bool
	public  bool

	handle func(c *call) (any, error)
}

type param struct {
	name, typ, doc string
	required       bool
}

func str(name, doc string) param      { return param{name: name, typ: "string", doc: doc} }
func integer(name, doc string) param  { return param{name: name, typ: "integer", doc: doc} }
func required(p param) param          { p.required = true; return p }
func paging(defaultLimit int) []param { return []param{limitParam(defaultLimit), offsetParam} }
func limitParam(n int) param {
	return integer("limit", "Maximum number of results (default "+strconv.Itoa(n)+").")
}

var (
	offsetParam = integer("offset", "Number of results to skip.")
	formatParam = str("format", "base64 returns JSON with the image as base64 and as a data URI instead of image/png.")
	categoryDoc = "Business category: equipment, stackable, skill, monster, npc, shop, quest, dungeon, map, creature, passiveobject, script or other."
)

// call is one request being handled.
type call struct {
	*server
	ses   *ops.Session
	query url.Values
	body  []byte
	err   error // first invalid parameter
}

// rawDocument is sent as it is, without the envelope.
type rawDocument []byte

type picture struct {
	png           []byte
	width, height int
}

type Picture struct {
	DataURI string `json:"data_uri"`
	Base64  string `json:"base64"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
}

func get[R any](path, tag, summary string, handle func(c *call) (R, error), params ...param) route {
	return route{
		method: http.MethodGet, path: path, tag: tag, summary: summary, params: params, data: reflect.TypeFor[R](),
		handle: func(c *call) (any, error) { return untyped(handle(c)) },
	}
}

// untyped turns a nil pointer into a nil interface.
func untyped[R any](res R, err error) (any, error) {
	if v := reflect.ValueOf(res); v.Kind() == reflect.Pointer && v.IsNil() {
		return nil, err
	}
	return res, err
}

func getPNG(path, tag, summary string, handle func(c *call) (*picture, error), params ...param) route {
	r := get(path, tag, summary, handle, append(params, formatParam)...)
	r.png, r.data = true, reflect.TypeFor[Picture]()
	return r
}

func post[A, R any](path, tag, summary string, handle func(c *call, req A) (R, error)) route {
	return route{
		method: http.MethodPost, path: path, tag: tag, summary: summary, mutates: true,
		body: reflect.TypeFor[A](), data: reflect.TypeFor[R](),
		handle: func(c *call) (any, error) {
			var req A
			if err := mcp.DecodeInput(c.body, &req); err != nil {
				return nil, badRequest("invalid request body: %v", err)
			}
			return untyped(handle(c, req))
		},
	}
}

func (s *server) serveV1(w http.ResponseWriter, r *http.Request, path string) {
	rt := s.routes[path]
	if rt == nil {
		s.serve(w, r, endpoint{name: v1Prefix + path, noLock: true}, v1Failure, func([]byte) reply {
			return v1Failure(unknownEndpoint(v1Prefix + path))
		})
		return
	}
	ep := endpoint{
		name: v1Prefix + path, methods: []string{rt.method},
		mutates: rt.mutates, repack: rt.repack, public: rt.public, noLock: rt.public,
	}
	s.serve(w, r, ep, v1Failure, func(body []byte) reply {
		c := &call{server: s, ses: s.Session, query: r.URL.Query(), body: body}
		res, err := rt.handle(c)
		if err != nil {
			e := *classify(err)
			if e.details == nil && res != nil {
				e.details = res
			}
			return v1Failure(&e)
		}
		if doc, ok := res.(rawDocument); ok {
			return reply{status: http.StatusOK, contentType: jsonType, body: doc}
		}
		if pic, ok := res.(*picture); ok {
			const cache = "public, max-age=300"
			switch format := strings.ToLower(c.str("format")); format {
			case "", "png":
				return reply{status: http.StatusOK, contentType: "image/png", cache: cache, body: pic.png}
			case "base64", "json":
				b64 := base64.StdEncoding.EncodeToString(pic.png)
				return v1Success(Picture{DataURI: "data:image/png;base64," + b64, Base64: b64, Width: pic.width, Height: pic.height}, cache)
			default:
				return v1Failure(badRequest("unknown format %q (expected png or base64)", format))
			}
		}
		return v1Success(res, "")
	})
}

const jsonType = "application/json; charset=utf-8"

type successBody struct {
	OK   bool `json:"ok"`
	Data any  `json:"data"`
}

type errorBody struct {
	OK      bool   `json:"ok"`
	Error   string `json:"error"`
	Code    string `json:"code"`
	Details any    `json:"details,omitempty"`
}

func v1Success(data any, cache string) reply {
	body, err := encodeJSON(successBody{true, data})
	if err != nil {
		return v1Failure(fail(http.StatusInternalServerError, "internal", "encode response: %v", err))
	}
	return reply{status: http.StatusOK, contentType: jsonType, cache: cache, body: body}
}

func v1Failure(e *apiError) reply {
	body, err := encodeJSON(errorBody{Error: e.message, Code: e.code, Details: e.details})
	if err != nil {
		body, _ = encodeJSON(errorBody{Error: e.message, Code: e.code})
	}
	return reply{status: e.status, contentType: jsonType, body: body, err: e.message}
}

func (c *call) str(name string) string { return strings.TrimSpace(c.query.Get(name)) }

func (c *call) need(name string) string {
	v := c.str(name)
	if v == "" && c.err == nil {
		c.err = badRequest("parameter %s is required", name)
	}
	return v
}

func (c *call) optInt(name string) *int {
	v := c.str(name)
	if v == "" {
		return nil
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil {
		if c.err == nil {
			c.err = badRequest("parameter %s must be a 32-bit integer, not %q", name, v)
		}
		return nil
	}
	i := int(n)
	return &i
}

func (c *call) int(name string) int {
	if n := c.optInt(name); n != nil {
		return *n
	}
	return 0
}

func (c *call) code(name string) *int32 {
	n := c.optInt(name)
	if n == nil {
		return nil
	}
	v := int32(*n)
	return &v
}

// limit returns the page size: fallback if absent, and at most most.
func (c *call) limit(fallback, most int) int {
	n := c.int("limit")
	if n <= 0 {
		n = fallback
	}
	return min(n, most)
}

func (c *call) list(name string) []string {
	return splitList(strings.Join(c.query[name], ","))
}

func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == '|' || r == ' ' })
}

// ready reports the first invalid parameter.
func ready[A, R any](c *call, fn func(A) (R, error), req A) (R, error) {
	if c.err != nil {
		var none R
		return none, c.err
	}
	return fn(req)
}

var v1Routes []route

func init() {
	const (
		explore = "Explore"
		media   = "Media"
		know    = "Knowledge base"
		staging = "Staging"
		health  = "Slimming"
	)
	repack := post("/repack", staging, "Validate, then write a new PVF with all staged changes. Never replaces the source PVF. Needs --allow-repack.", (*call).repackPVF)
	repack.repack = true

	v1Routes = []route{
		{method: http.MethodGet, path: "/openapi.json", tag: explore, summary: "This document.", public: true, handle: func(c *call) (any, error) {
			doc, err := c.openAPI()
			return rawDocument(doc), err
		}},
		get("/info", explore, "Summarize the loaded PVF, its registries, the staging state, the knowledge base and the client.",
			func(c *call) (*ops.InfoResult, error) { return c.ses.Info() }),
		get("/files", explore, "List virtual paths.", (*call).files, append([]param{
			str("prefix", "Only paths starting with this, e.g. equipment/character/."),
			str("contains", "Only paths containing this text."),
			str("ext", "Only these file extensions, comma-separated, e.g. .equ,.stk."),
		}, paging(100)...)...),
		get("/file", explore, "Read a file as text, including staged changes.", func(c *call) (*ops.ReadResult, error) {
			return ready(c, c.ses.Read, ops.ReadRequest{
				Path: c.need("path"), Source: c.str("source"), View: c.str("view"), StartLine: c.int("start_line"), MaxLines: c.int("max_lines"),
			})
		}, required(str("path", "Virtual path.")), integer("max_lines", "Maximum number of lines (default: all)."),
			integer("start_line", "First line to return, counted from 1."),
			str("view", "text (default) or outline, a list of the top-level sections."),
			str("source", "primary (default) or ref, the reference PVF.")),
		get("/file/structured", explore, "Parse a shop, drop table, quest, gift box, dungeon, map or skill into named fields.", func(c *call) (*ops.StructuredResult, error) {
			return ready(c, c.ses.Structured, ops.StructuredRequest{
				Path: c.need("path"), Kind: c.str("kind"), Select: c.str("select"), Offset: c.int("offset"), Limit: c.limit(1000, 100000),
			})
		}, append([]param{
			required(str("path", "Virtual path of a script.")),
			str("kind", "gift_box, shop, cerashop, independent_drop, drop_list, world_drop, monster_drop, hellparty, quest, dungeon, town, map or skill (default: detected)."),
			str("select", "Dot path of the part to return, e.g. entries.12."),
		}, paging(1000)...)...),
		get("/search", explore, "Search registered items, skills, monsters, quests etc. Simplified and Traditional Chinese match each other.", func(c *call) (*index.SearchResult, error) {
			return ready(c, c.ses.Search, ops.SearchRequest{
				Query: c.str("q"), Source: c.str("source"), Category: c.str("category"), Registry: c.str("registry"), PathPrefix: c.str("prefix"),
				Rarity: c.optInt("rarity"), MinLevel: c.optInt("min_level"), MaxLevel: c.optInt("max_level"),
				EquipType: c.str("equip_type"), Tag: c.str("tag"), TagValue: c.str("tag_value"), Limit: c.int("limit"), Offset: c.int("offset"),
			})
		}, append([]param{
			str("q", "Text in the name or path, or an exact code."), str("category", categoryDoc),
			str("registry", "Registry key, e.g. equipment or skill/swordmanskill."), str("prefix", "Path prefix."),
			integer("rarity", "Rarity code: 0 普通, 1 高级, 2 稀有, 3 神器, 4 史诗, 5 勇者, 6 传说, 7 神话."),
			integer("min_level", "Lowest required level."), integer("max_level", "Highest required level."),
			str("equip_type", "Part of the equipment type, e.g. coat or weapon."),
			str("tag", "Only scripts with this section, e.g. [skill levelup]."), str("tag_value", "Text the section given by tag must contain."),
			str("source", "primary (default) or ref, the reference PVF."),
		}, integer("limit", "Maximum number of results (default 50, at most 500)."), offsetParam)...),
		get("/item", explore, "Parsed fields of an item, given its path or its code.", (*call).item,
			str("path", "Virtual path. Give either this or code."), integer("code", "Numeric code."),
			str("category", "With code: "+categoryDoc), str("registry", "With code: the registry key, if the code is ambiguous.")),
		get("/lookup", explore, "Everything registered under a code.", func(c *call) (*index.SearchResult, error) {
			c.need("code")
			return ready(c, c.ses.Lookup, ops.LookupRequest{Code: int32(c.int("code")), Category: c.str("category")})
		}, required(integer("code", "Numeric code.")), str("category", categoryDoc)),
		get("/refs", explore, "Files referring to a code or path.", func(c *call) (*ops.RefsResult, error) {
			return ready(c, c.ses.Refs, ops.RefsRequest{Target: ops.ItemRef(c.need("target")), PathPrefix: c.str("prefix"), Limit: c.limit(200, 10000)})
		}, required(str("target", "Numeric code or virtual path.")), str("prefix", "Only search below this path prefix."), limitParam(200)),
		get("/deps", explore, "Files, client images and sounds a file depends on.", func(c *call) (*index.DependencyGraph, error) {
			return ready(c, c.ses.Deps, ops.DepsRequest{Item: ops.ItemRef(c.need("path")), Depth: c.int("max_depth")})
		}, required(str("path", "Virtual path or numeric code.")), integer("max_depth", "Maximum recursion depth (default 4).")),
		get("/tree", explore, "Directory tree with file counts and Chinese descriptions.", (*call).tree,
			str("prefix", "Directory to start at (default: the root)."), integer("depth", "Number of levels to return (default 1).")),

		getPNG("/icon", media, "Render an icon: any frame of a client image, or the icon of an item.", (*call).icon,
			str("path", "Client image, e.g. item/weapon/swordman/sswd.img. Give either this or file."),
			str("file", "Virtual path or code of an item, whose [icon] is rendered."),
			integer("frame", "Frame of the image, counted from 0 (default: 0, or the frame the item names).")),
		get("/npk/list", media, "List the images in the client's NPK archives.", func(c *call) (*ops.NPKListResult, error) {
			return ready(c, c.ses.NPKList, ops.NPKListRequest{Filter: c.str("filter"), Limit: c.limit(100, 10000), Offset: c.int("offset")})
		}, append([]param{str("filter", "Text in the image path or NPK file name.")}, paging(100)...)...),
		get("/ani", media, "Parse an .ani animation, binary or text.", func(c *call) (*ops.ANIResult, error) {
			return ready(c, c.ses.ANI, ops.ANIRequest{Path: c.need("path")})
		}, required(str("path", "Virtual path of an .ani file."))),
		getPNG("/ani/frame", media, "Render a frame of an .ani animation.", (*call).aniFrame,
			required(str("path", "Virtual path of an .ani file.")), integer("frame", "Frame, counted from 0 (default 0).")),

		get("/kb/search", know, "Full-text search of the knowledge base.", func(c *call) (*ops.KBHits, error) {
			return ready(c, c.ses.KBSearch, ops.KBSearchRequest{Query: c.need("q"), Domain: c.str("domain"), Topic: c.str("topic"), Limit: c.limit(10, 200)})
		}, required(str("q", "Search text.")), str("domain", "study (default), doc, qa, version, tool, asset, video or all."), str("topic", "Text in the topic or category."), limitParam(10)),
		get("/kb/doc", know, "Read an article.", func(c *call) (*ops.KBRecord, error) {
			return ready(c, c.ses.KBShow, ops.KBShowRequest{KBID: c.need("id")})
		}, required(str("id", "kb_id from a search result."))),
		get("/kb/nut", know, "Search the Squirrel (.nut) engine functions.", func(c *call) (*ops.NutResult, error) {
			return ready(c, c.ses.KBNut, ops.NutRequest{Query: c.need("q"), Limit: c.limit(10, 200)})
		}, required(str("q", "Function name or words of its description.")), limitParam(10)),
		get("/kb/field", know, "Explain a PVF section tag.", func(c *call) (*ops.KBHits, error) {
			return ready(c, c.ses.KBField, ops.FieldRequest{Tag: c.need("q"), Limit: c.limit(10, 200)})
		}, required(str("q", "Tag such as [minimum level], or a keyword.")), limitParam(10)),

		get("/staging/status", staging, "Staged files and the most recent operations.", func(c *call) (*ops.StatusWithHistory, error) {
			return ready(c, c.ses.StatusSummary, c.limit(20, 1000))
		}, integer("limit", "Maximum number of recent operations (default 20).")),
		get("/staging/diff", staging, "Staged changes against the original PVF.", func(c *call) (*ops.DiffResult, error) {
			return ready(c, c.ses.Diff, ops.DiffRequest{Path: c.str("path"), Limit: c.limit(50, 10000), Offset: c.int("offset")})
		}, append([]param{str("path", "Only files whose path contains this text, or matches it as a glob.")}, paging(50)...)...),
		get("/staging/validate", staging, "Check the staged changes. data.ok is false if a repack would be refused.",
			func(c *call) (*workspace.ValidationReport, error) { return c.ses.Validate() }),
		post("/stage/edit", staging, "Replace the whole text of a file, or create an unregistered one.",
			func(c *call, r ops.EditRequest) (*ops.StageResult, error) { return c.ses.Edit(r) }),
		post("/stage/patch-fields", staging, "Set, add or delete sections of a script.",
			func(c *call, r ops.PatchFieldsRequest) (*ops.StageResult, error) { return c.ses.PatchFields(r) }),
		post("/stage/patch-lst", staging, "Add, repoint or delete registrations in a .lst registry.",
			func(c *call, r ops.PatchLstRequest) (*ops.StageResult, error) { return c.ses.PatchLst(r) }),
		post("/stage/delete", staging, "Stage the deletion of a file.", func(c *call, r ops.DeleteRequest) (*ops.StageResult, error) {
			if err := c.exists(r.Path); err != nil {
				return nil, err
			}
			return c.ses.Delete(r)
		}),
		post("/stage/create-item", staging, "Create a script and register it, as one operation.",
			func(c *call, r ops.CreateRequest) (*workspace.CreateItemResult, error) { return c.ses.Create(r) }),
		post("/stage/clone-item", staging, "Copy an item to a new code and path, as one operation.",
			func(c *call, r ops.CloneRequest) (*workspace.CreateItemResult, error) { return c.ses.Clone(r) }),
		post("/stage/fork-asset", staging, "Copy a shared asset for a single item and repoint that item to the copy.",
			func(c *call, r ops.ForkAssetRequest) (*workspace.ForkAssetResult, error) { return c.ses.ForkAsset(r) }),
		post("/stage/batch", staging, "Apply the same patches or text replacement to many files, all or none. Try dry_run first.",
			func(c *call, r ops.BatchRequest) (*ops.BatchResult, error) { return c.ses.Batch(r) }),
		post("/staging/rollback", staging, "Undo one file, one operation or everything.",
			func(c *call, r ops.RollbackRequest) (*workspace.WorkspaceStatus, error) { return c.ses.Rollback(r) }),
		repack,

		get("/slim/pvf", health, "Find unreferenced files, dead registrations and unused strings.", func(c *call) (*ops.PVFAnalysis, error) {
			return ready(c, c.ses.AnalyzePVF, ops.PVFAnalyzeRequest{Tier: c.str("tier"), Limit: c.limit(100, 10000), Offset: c.int("offset")})
		}, append([]param{str("tier", "safe, review, protected or all (default: safe and review).")}, paging(100)...)...),
		get("/slim/client", health, "Compare the images the PVF uses with the client's NPK archives.", (*call).slimClient, append([]param{
			str("whitelist", "Text file on the server's disk listing images to keep."),
		}, paging(100)...)...),
	}
}

func (c *call) exists(p string) error {
	ws, err := c.ses.Workspace()
	if err != nil {
		return err
	}
	if norm := pvf.NormalizePath(p); norm != "" && !ws.Has(norm) {
		return notFound("%q does not exist in the PVF", norm)
	}
	return nil
}

func (c *call) files() (*ops.ListResult, error) {
	limit, offset := c.limit(100, 100000), max(c.int("offset"), 0)
	if c.err != nil {
		return nil, c.err
	}
	ws, err := c.ses.Workspace()
	if err != nil {
		return nil, err
	}
	contains := strings.ToLower(c.str("contains"))
	paths := listFiles(ws, pvf.NormalizePath(c.str("prefix")), c.list("ext"), func(p string) bool { return strings.Contains(p, contains) })
	res := &ops.ListResult{Total: len(paths), Offset: min(offset, len(paths))}
	res.Paths = append([]string{}, paths[res.Offset:min(len(paths), res.Offset+limit)]...)
	return res, nil
}

// listFiles returns the sorted paths with the given prefix and one of the extensions, if there are any.
func listFiles(ws *workspace.Workspace, prefix string, exts []string, keep func(string) bool) []string {
	exts = slices.Clone(exts)
	for i, e := range exts {
		exts[i] = "." + strings.TrimLeft(strings.ToLower(e), "*.")
	}
	out := []string{}
	for _, e := range ws.Entries() {
		if strings.HasPrefix(e.Path, prefix) && (keep == nil || keep(e.Path)) &&
			(len(exts) == 0 || slices.ContainsFunc(exts, func(x string) bool { return strings.HasSuffix(e.Path, x) })) {
			out = append(out, e.Path)
		}
	}
	slices.Sort(out)
	return out
}

func (c *call) item() (*ops.ItemResult, error) {
	p, code := c.str("path"), c.code("code")
	if c.err != nil {
		return nil, c.err
	}
	if (p == "") == (code == nil) {
		return nil, badRequest("give either path or code")
	}
	req := ops.ItemRequest{Item: ops.ItemRef(p), Registry: c.str("registry")}
	if code == nil {
		return c.ses.Item(req)
	}
	req.Item = ops.ItemRef(strconv.Itoa(int(*code)))
	category := c.str("category")
	if category == "" {
		return c.ses.Item(req)
	}

	found, err := c.ses.Lookup(ops.LookupRequest{Code: *code, Category: category})
	if err != nil {
		return nil, err
	}
	matches := slices.DeleteFunc(found.Items, func(it domain.ItemSummary) bool {
		return req.Registry != "" && !strings.EqualFold(it.Registry, req.Registry) || c.exists(it.Path) != nil
	})
	switch len(matches) {
	case 0:
		return nil, notFound("code %d is not registered to an existing file of category %s", *code, category)
	case 1:
		return c.ses.Item(ops.ItemRequest{Item: ops.ItemRef(matches[0].Path)})
	}
	e := badRequest("code %d is ambiguous; add registry, or use path", *code)
	e.code, e.details = "ambiguous", matches
	return nil, e
}

type TreeNode struct {
	Name     string      `json:"name"`
	Path     string      `json:"path"`
	Label    string      `json:"label,omitempty"`
	Dir      bool        `json:"dir"`
	Files    int         `json:"files"`
	Children []*TreeNode `json:"children,omitempty"`
}

type TreeResult struct {
	Prefix string      `json:"prefix"`
	Files  int         `json:"files"`
	Nodes  []*TreeNode `json:"nodes"`
}

func (c *call) tree() (*TreeResult, error) {
	prefix, depth := strings.Trim(pvf.NormalizePath(c.str("prefix")), "/"), max(c.int("depth"), 1)
	if c.err != nil {
		return nil, c.err
	}
	ws, err := c.ses.Workspace()
	if err != nil {
		return nil, err
	}
	dir := ""
	if prefix != "" {
		dir = prefix + "/"
	}
	paths := listFiles(ws, dir, nil, nil)
	if len(paths) == 0 && prefix != "" {
		return nil, notFound("directory %q does not exist in the PVF", prefix)
	}
	level := presenter.BuildDirTree(paths)
	for range strings.Count(dir, "/") {
		level = level[0].Children
	}
	return &TreeResult{Prefix: prefix, Files: len(paths), Nodes: treeNodes(level, depth)}, nil
}

func treeNodes(level []*presenter.TreeNode, depth int) []*TreeNode {
	out := []*TreeNode{}
	for _, n := range level {
		node := &TreeNode{Name: n.Name, Path: n.Path, Label: n.Label, Dir: n.IsDir, Files: n.Count}
		if n.IsDir && depth > 1 {
			node.Children = treeNodes(n.Children, depth-1)
		}
		out = append(out, node)
	}
	return out
}

func (c *call) icon() (*picture, error) {
	req := ops.IconRequest{IconPath: c.str("path"), ItemPath: ops.ItemRef(c.str("file")), FrameIndex: c.optInt("frame")}
	if c.err != nil {
		return nil, c.err
	}
	if (req.IconPath == "") == (req.ItemPath == "") {
		return nil, badRequest("give either path (a client image) or file (an item)")
	}
	icon, err := c.ses.Icon(req)
	if err != nil {
		return nil, err
	}
	return &picture{icon.PNG, icon.Width, icon.Height}, nil
}

func (c *call) aniFrame() (*picture, error) {
	p, frame := c.need("path"), c.int("frame")
	if c.err != nil {
		return nil, c.err
	}
	res, err := c.ses.ANI(ops.ANIRequest{Path: p})
	if err != nil {
		return nil, err
	}
	if frame < 0 || frame >= res.FrameCount {
		return nil, notFound("frame %d does not exist: %q has %d frames, counted from 0", frame, res.Path, res.FrameCount)
	}
	if res, err = c.ses.ANI(ops.ANIRequest{Path: p, RenderFrame: &frame}); err != nil {
		return nil, err
	}
	if res.Render == nil {
		if _, err := c.ses.Packs(); err != nil {
			return nil, err
		}
		return nil, fail(http.StatusNotFound, "render_failed", "frame %d of %q cannot be rendered: %s", frame, res.Path, res.RenderError)
	}
	return &picture{res.Render.PNG, res.Render.Width, res.Render.Height}, nil
}

func (c *call) repackPVF(req ops.SafeRepackRequest) (*workspace.RepackResult, error) {
	if !filepath.IsAbs(req.OutPath) {
		return nil, badRequest("out_path must be an absolute path on the server's disk")
	}
	res, err := c.ses.SafeRepack(req)
	return res, repackError(err)
}

// repackError reports a destination the workspace refuses as a conflict.
func repackError(err error) error {
	if err != nil && classify(err).status == http.StatusBadRequest {
		return fail(http.StatusConflict, "destination_refused", "%v", err)
	}
	return err
}

func (c *call) slimClient() (*ops.ClientAnalysis, error) {
	req := ops.ClientAnalyzeRequest{WhitelistPath: c.str("whitelist"), Limit: c.limit(100, 10000), Offset: c.int("offset")}
	res, err := ready(c, c.ses.AnalyzeClient, req)
	var disk *fs.PathError
	if req.WhitelistPath != "" && errors.As(err, &disk) && disk.Path == req.WhitelistPath {
		return nil, badRequest("whitelist: %v", err)
	}
	return res, err
}
