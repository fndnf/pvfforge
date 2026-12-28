package api

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"golang.org/x/text/encoding/unicode"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

// compatVersion satisfies the version checks of plugins: every documented endpoint exists since 2023.3.9.1.
const compatVersion = "2023.3.9.1"

const compatPrefix = "/Api/PvfUtiltiy/"

var errFileMissing = errors.New("文件不存在")

// compatReply is the envelope of pvfUtility. Failures of an action are reported with status 200,
// as plugins read Msg only from successful responses.
type compatReply struct {
	Data    any
	IsError bool
	Msg     *string
	ErrorId int
}

func compatFailure(data any, format string, args ...any) compatReply {
	msg := fmt.Sprintf(format, args...)
	return compatReply{Data: data, IsError: true, Msg: &msg, ErrorId: 1}
}

func (r compatReply) encode(status int) reply {
	out := reply{status: status, contentType: jsonType}
	if r.IsError {
		out.err = *r.Msg
	}
	var err error
	if out.body, err = encodeJSON(r); err != nil {
		return compatFailure(nil, "encode response: %v", err).encode(http.StatusInternalServerError)
	}
	return out
}

func compatDenied(e *apiError) reply { return compatFailure(nil, "%s", e.message).encode(e.status) }

type action struct {
	name    string // as documented
	methods []string

	mutates bool
	repack  bool
	noLock  bool

	run func(c *compatCall) (any, error)
}

// compatCall is a call whose parameter names ignore case.
type compatCall struct {
	*call
	params map[string]string
}

func (c *compatCall) param(name string) string { return c.params[strings.ToLower(name)] }

func (c *compatCall) decode(v any) error {
	if err := json.Unmarshal(c.body, v); err != nil {
		return fmt.Errorf("请求内容不是有效的 JSON：%w", err)
	}
	return nil
}

func (s *server) serveCompat(w http.ResponseWriter, r *http.Request, name string) {
	act := compatActions[name]
	if act == nil {
		s.serve(w, r, endpoint{name: compatPrefix + name, noLock: true}, compatDenied, func([]byte) reply {
			return compatDenied(fail(http.StatusNotFound, "", "未知接口：%s", name))
		})
		return
	}
	ep := endpoint{name: compatPrefix + act.name, methods: act.methods, mutates: act.mutates, repack: act.repack, noLock: act.noLock}
	s.serve(w, r, ep, compatDenied, func(body []byte) reply {
		c := &compatCall{call: &call{server: s, ses: s.Session, query: r.URL.Query(), body: body}, params: map[string]string{}}
		for k, v := range c.query {
			c.params[strings.ToLower(k)] = v[0]
		}
		res, err := act.run(c)
		if err != nil {
			return compatFailure(nil, "%v", err).encode(http.StatusOK)
		}
		if full, ok := res.(compatReply); ok {
			return full.encode(http.StatusOK)
		}
		return compatReply{Data: res}.encode(http.StatusOK)
	})
}

var compatActions = map[string]*action{}

func init() {
	getOnly, postOnly := []string{http.MethodGet}, []string{http.MethodPost}
	for _, a := range []action{
		{name: "getVersion", methods: getOnly, noLock: true, run: func(*compatCall) (any, error) { return compatVersion, nil }},
		{name: "GetPvfPackFilePath", methods: getOnly, run: (*compatCall).packPath},
		{name: "getPvfRootDirectory", methods: getOnly, run: (*compatCall).rootDirectories},
		{name: "GetAllLstFileList", methods: getOnly, run: (*compatCall).registryPaths},
		{name: "GetFileList", methods: getOnly, run: (*compatCall).fileList},
		{name: "FileIsExists", methods: getOnly, run: (*compatCall).fileExists},
		{name: "folderExists", methods: getOnly, run: (*compatCall).folderExists},
		{name: "GetFileContent", methods: getOnly, run: (*compatCall).fileContent},
		{name: "GetFileContents", methods: postOnly, run: (*compatCall).fileContents},
		{name: "getFileData", methods: getOnly, run: (*compatCall).fileData},
		{name: "GetItemInfo", methods: getOnly, run: (*compatCall).itemInfo},
		{name: "GetItemInfos", methods: postOnly, run: (*compatCall).itemInfos},
		{name: "ItemCodeToFileInfo", methods: getOnly, run: (*compatCall).codeToFile},
		{name: "ItemCodesToFileInfos", methods: postOnly, run: (*compatCall).codesToFiles},
		{name: "FileListToLstRows", methods: postOnly, run: (*compatCall).lstRows},
		{name: "getLstFileInfo", methods: getOnly, run: (*compatCall).lstInfo},
		{name: "getStringTable", methods: getOnly, run: (*compatCall).stringTable},
		{name: "getFileIcon", methods: getOnly, run: (*compatCall).fileIcon},
		{name: "filesToIconBase64", methods: postOnly, run: (*compatCall).fileIcons},
		{name: "SearchPvf", methods: postOnly, run: (*compatCall).search},

		{name: "ImportFile", methods: postOnly, mutates: true, run: (*compatCall).importFile},
		{name: "ImportFiles", methods: postOnly, mutates: true, run: (*compatCall).importFiles},
		{name: "DeleteFile", methods: []string{http.MethodGet, http.MethodPost}, mutates: true, run: (*compatCall).deleteFile},
		{name: "DeleteFiles", methods: postOnly, mutates: true, run: (*compatCall).deleteFiles},
		{name: "SaveAsPvfFile", methods: getOnly, mutates: true, repack: true, run: (*compatCall).saveAs},

		// These wait for the user interface, so they must not hold the session.
		{name: "GetActiveDocumentFilePath", methods: getOnly, noLock: true, run: (*compatCall).activeFile},
		{name: "GetTreeListFocusedFilePath", methods: getOnly, noLock: true, run: (*compatCall).focusedFile},
		{name: "GetSearchPanelTreeListFocusedFilePath", methods: getOnly, noLock: true, run: (*compatCall).focusedFile},
		{name: "GetTreeSelectedFiles", methods: getOnly, noLock: true, run: (*compatCall).selectedFiles},
		{name: "GetSearchPanelSelectedFiles", methods: getOnly, noLock: true, run: (*compatCall).selectedFiles},
		{name: "goToTreeListNode", methods: getOnly, noLock: true, run: (*compatCall).goToNode},
	} {
		compatActions[strings.ToLower(a.name)] = &a
	}
}

// file returns the workspace and the normalized path of an existing file.
func (c *compatCall) file(p string) (*workspace.Workspace, string, error) {
	ws, err := c.ses.Workspace()
	if err != nil {
		return nil, "", err
	}
	norm := pvf.NormalizePath(p)
	switch {
	case norm == "":
		return nil, "", errors.New("缺少参数 filePath")
	case !ws.Has(norm):
		return nil, "", errFileMissing
	}
	return ws, norm, nil
}

func (c *compatCall) index() (*workspace.Workspace, *index.Index, error) {
	ws, err := c.ses.Workspace()
	if err != nil {
		return nil, nil, err
	}
	idx, err := ws.Index()
	return ws, idx, err
}

func (c *compatCall) packPath() (any, error) {
	ws, err := c.ses.Workspace()
	if err != nil {
		return nil, err
	}
	return ws.Archive().FilePath(), nil
}

func (c *compatCall) rootDirectories() (any, error) {
	ws, err := c.ses.Workspace()
	if err != nil {
		return nil, err
	}
	seen, dirs := map[string]bool{}, []string{}
	for _, e := range ws.Entries() {
		if dir, _, ok := strings.Cut(e.Path, "/"); ok && !seen[dir] {
			seen[dir] = true
			dirs = append(dirs, dir)
		}
	}
	slices.Sort(dirs)
	return dirs, nil
}

func (c *compatCall) registryPaths() (any, error) {
	_, idx, err := c.index()
	if err != nil {
		return nil, err
	}
	paths := []string{}
	for _, r := range idx.Registries() {
		paths = append(paths, r.LstPath)
	}
	return paths, nil
}

// inFolder returns the files below a directory, or the file itself. An empty dir is the whole archive.
func inFolder(ws *workspace.Workspace, dir string, exts []string) []string {
	dir = strings.Trim(pvf.NormalizePath(dir), "/")
	return listFiles(ws, dir, exts, func(p string) bool {
		return dir == "" || len(p) == len(dir) || p[len(dir)] == '/'
	})
}

func (c *compatCall) fileList() (any, error) {
	ws, err := c.ses.Workspace()
	if err != nil {
		return nil, err
	}
	files := inFolder(ws, c.param("dirName"), splitList(c.param("fileType")))
	switch t := c.param("returnType"); t {
	case "1":
		return files, nil
	case "", "0":
		return strings.Join(files, "\r\n"), nil
	default:
		return nil, fmt.Errorf("returnType 无效：%s（应为 0 或 1）", t)
	}
}

func (c *compatCall) fileExists() (any, error) {
	_, _, err := c.file(c.param("filePath"))
	return nil, err
}

func (c *compatCall) folderExists() (any, error) {
	ws, _, err := c.file(c.param("filePath"))
	if err == nil || !errors.Is(err, errFileMissing) {
		return nil, err
	}
	if ws, err = c.ses.Workspace(); err != nil {
		return nil, err
	}
	dir := strings.Trim(pvf.NormalizePath(c.param("filePath")), "/") + "/"
	for _, e := range ws.Entries() {
		if strings.HasPrefix(e.Path, dir) {
			return nil, nil
		}
	}
	return nil, errFileMissing
}

// readText returns the text of a script, animation or text file. encoding only applies to the latter.
func readText(ws *workspace.Workspace, p, encoding string) (string, error) {
	raw, err := ws.ReadFile(p)
	if err != nil {
		return "", err
	}
	if pvf.IsBinaryScript(raw) {
		return pvf.Decompile(raw, ws.StringTable(), ws.StringView())
	}
	if strings.HasSuffix(p, ".ani") && domain.IsBinaryANI(raw) {
		anim, err := domain.ParseANI(raw, nil, nil, ws.Encoding())
		if err != nil {
			return "", err
		}
		return domain.DecompileANI(anim), nil
	}
	switch strings.ToLower(encoding) {
	case "", "null", "auto":
		text, _, err := ws.ReadText(p)
		return text, err
	case "unicode":
		out, err := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder().Bytes(raw)
		if errors.Is(err, unicode.ErrMissingBOM) {
			out, err = unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewDecoder().Bytes(raw)
		}
		return string(out), err
	}
	enc, err := pvf.ParseEncoding(encoding)
	if err != nil {
		return "", fmt.Errorf("encodingType 无效：%s", encoding)
	}
	return pvf.DecodeText(raw, enc)
}

func (c *compatCall) fileContent() (any, error) {
	ws, p, err := c.file(c.param("filePath"))
	if err != nil {
		return nil, err
	}
	return readText(ws, p, c.param("encodingType"))
}

func (c *compatCall) fileContents() (any, error) {
	var req struct {
		FileList     []string
		EncodingType *string
	}
	if err := c.decode(&req); err != nil {
		return nil, err
	}
	encoding := ""
	if req.EncodingType != nil {
		encoding = *req.EncodingType
	}
	texts := map[string]string{}
	return forEach(req.FileList, struct{ FileContentData map[string]string }{texts}, func(p string) error {
		ws, norm, err := c.file(p)
		if err != nil {
			return err
		}
		texts[p], err = readText(ws, norm, encoding)
		if err != nil {
			delete(texts, p)
		}
		return err
	})
}

// forEach runs fn on every path and returns data. Files that failed are missing from data and named in Msg.
func forEach(paths []string, data any, fn func(p string) error) (any, error) {
	const show = 20
	var failed []string
	for _, p := range paths {
		if err := fn(p); err != nil {
			failed = append(failed, fmt.Sprintf("%s：%v", p, err))
		}
	}
	res := compatReply{Data: data}
	if n := len(failed); n > 0 {
		msg := fmt.Sprintf("%d 个文件未返回：%s", n, strings.Join(failed[:min(n, show)], "；"))
		if n > show {
			msg += " …"
		}
		res.Msg = &msg
	}
	return res, nil
}

// fileDataNode is WebApiFileData of pvfUtility.
type fileDataNode struct {
	SectionName   *string
	IsSection     bool
	HasEndSection bool
	DataType      pvf.ScriptType
	Value         *string
	Children      []*fileDataNode
}

func (c *compatCall) fileData() (any, error) {
	ws, p, err := c.file(c.param("filePath"))
	if err != nil {
		return nil, err
	}
	raw, err := ws.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if !pvf.IsBinaryScript(raw) {
		return nil, fmt.Errorf("%s 不是脚本文件", p)
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return nil, err
	}
	return scriptTree(tokens, ws.StringTable(), ws.StringView()), nil
}

// scriptTree nests the tokens of a script by section. A section without an end tag reaches to the next tag.
func scriptTree(tokens []pvf.Token, st *pvf.StringTable, sv *pvf.StringView) []*fileDataNode {
	text := func(t pvf.Token) string {
		s, _ := st.Get(int(t.Value))
		return s
	}
	ends, open := map[int]int{}, map[string][]int{}
	for i, t := range tokens {
		if t.Type != pvf.TokenSection {
			continue
		}
		name := text(t)
		if !strings.HasPrefix(name, "[/") {
			open[name] = append(open[name], i)
			continue
		}
		name = "[" + name[2:]
		if n := len(open[name]); n > 0 {
			ends[open[name][n-1]] = i
			open[name] = open[name][:n-1]
		}
	}

	var build func(from, to int) []*fileDataNode
	build = func(from, to int) []*fileDataNode {
		nodes := []*fileDataNode{}
		for i := from; i < to; i++ {
			t := tokens[i]
			if t.Type == pvf.TokenSection {
				name := text(t)
				n := &fileDataNode{SectionName: &name, IsSection: true, DataType: t.Type, Children: []*fileDataNode{}}
				nodes = append(nodes, n)
				if end, ok := ends[i]; ok && end < to {
					n.HasEndSection = true
					n.Children = build(i+1, end)
					i = end
					continue
				}
				if strings.HasPrefix(name, "[/") {
					continue // an end tag that closes nothing
				}
				end := i + 1
				for end < to && tokens[end].Type != pvf.TokenSection {
					end++
				}
				n.Children = build(i+1, end)
				i = end - 1
				continue
			}

			value := ""
			switch t.Type {
			case pvf.TokenInt, pvf.TokenIntEx:
				value = strconv.Itoa(int(t.Int32()))
			case pvf.TokenFloat:
				value = pvf.FormatFloat(t.Float32())
			case pvf.TokenString, pvf.TokenCommand, pvf.TokenCommandSeparator:
				value = "`" + text(t) + "`"
			case pvf.TokenStringLinkIndex:
				// The two tokens of a string link become one node, in the notation of script text.
				if i+1 < to && tokens[i+1].Type == pvf.TokenStringLink {
					i++
					key := text(tokens[i])
					resolved, _ := sv.Lookup(int(t.Int32()), key)
					value = fmt.Sprintf("<%d::%s`%s`>", t.Int32(), key, resolved)
					t.Type = pvf.TokenStringLink
				} else {
					value = strconv.Itoa(int(t.Int32()))
				}
			case pvf.TokenStringLink:
				value = "<0::" + text(t) + "``>"
			default:
				value = strconv.Itoa(int(t.Int32()))
			}
			nodes = append(nodes, &fileDataNode{DataType: t.Type, Value: &value, Children: []*fileDataNode{}})
		}
		return nodes
	}
	return build(0, len(tokens))
}

type itemInfo struct {
	ItemName string
	ItemCode int32
}

func (c *compatCall) infoOf(p string) (*itemInfo, error) {
	ws, norm, err := c.file(p)
	if err != nil {
		return nil, err
	}
	idx, err := ws.Index()
	if err != nil {
		return nil, err
	}
	if it, ok := idx.LookupByPath(norm); ok {
		return &itemInfo{it.Name, it.Code}, nil
	}
	raw, err := ws.ReadFile(norm)
	if err != nil {
		return nil, err
	}
	return &itemInfo{ItemName: domain.ExtractSummary(domain.ItemSummary{}, raw, ws.StringTable(), ws.StringView()).Name}, nil
}

func (c *compatCall) itemInfo() (any, error) {
	info, err := c.infoOf(c.param("filePath"))
	if err != nil {
		return nil, err
	}
	return info, nil
}

func (c *compatCall) itemInfos() (any, error) {
	var paths []string
	if err := c.decode(&paths); err != nil {
		return nil, err
	}
	infos := map[string]*itemInfo{}
	return forEach(paths, infos, func(p string) error {
		info, err := c.infoOf(p)
		if err == nil {
			infos[p] = info
		}
		return err
	})
}

type fileInfo struct {
	FilePath string
	ItemName string
}

// registriesNamed resolves lst names as pvfUtility writes them: equipment, n_quest/quest, skill/swordman, ...
func registriesNamed(idx *index.Index, names []string) ([]*index.Registry, error) {
	if len(names) == 0 {
		names = []string{"equipment", "stackable"}
	}
	var out []*index.Registry
	for _, name := range names {
		name = strings.TrimSuffix(pvf.NormalizePath(name), ".lst")
		i := slices.IndexFunc(idx.Registries(), func(r *index.Registry) bool {
			file := strings.TrimSuffix(r.LstPath, ".lst")
			return name == r.Key || name == file || name+"skill" == file
		})
		if i >= 0 {
			out = append(out, idx.Registries()[i])
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("lst 不存在：%s", strings.Join(names, ","))
	}
	return out, nil
}

func fileOfCode(idx *index.Index, regs []*index.Registry, code int32) (*fileInfo, bool) {
	for _, r := range regs {
		if p, ok := r.ByCode[code]; ok {
			info := &fileInfo{FilePath: p}
			if it, ok := idx.LookupByPath(p); ok {
				info.ItemName = it.Name
			}
			return info, true
		}
	}
	return nil, false
}

func (c *compatCall) codeToFile() (any, error) {
	code, err := strconv.ParseInt(strings.TrimSpace(c.param("itemCode")), 10, 32)
	if err != nil {
		return nil, errors.New("itemCode 必须是整数")
	}
	_, idx, err := c.index()
	if err != nil {
		return nil, err
	}
	regs, err := registriesNamed(idx, splitList(c.param("lstNames")))
	if err != nil {
		return nil, err
	}
	info, ok := fileOfCode(idx, regs, int32(code))
	if !ok {
		return nil, fmt.Errorf("物品代码 %d 未注册", code)
	}
	return info, nil
}

func (c *compatCall) codesToFiles() (any, error) {
	var req struct {
		LstNames  []string
		ItemCodes []int32
	}
	if err := c.decode(&req); err != nil {
		return nil, err
	}
	_, idx, err := c.index()
	if err != nil {
		return nil, err
	}
	regs, err := registriesNamed(idx, req.LstNames)
	if err != nil {
		return nil, err
	}
	infos := map[int32]*fileInfo{}
	for _, code := range req.ItemCodes {
		if info, ok := fileOfCode(idx, regs, code); ok {
			infos[code] = info
		}
	}
	return struct{ Infos map[int32]*fileInfo }{infos}, nil
}

func (c *compatCall) lstRows() (any, error) {
	var paths []string
	if err := c.decode(&paths); err != nil {
		return nil, err
	}
	_, idx, err := c.index()
	if err != nil {
		return nil, err
	}
	wanted := map[string]bool{}
	for _, p := range paths {
		wanted[pvf.NormalizePath(p)] = true
	}
	rows := map[string]map[int32]string{}
	for _, r := range idx.Registries() {
		for _, e := range r.Entries {
			if !wanted[e.FullPath] {
				continue
			}
			if rows[r.LstPath] == nil {
				rows[r.LstPath] = map[int32]string{}
			}
			rows[r.LstPath][e.Code] = e.RelPath
		}
	}
	return rows, nil
}

type lstFileInfo struct {
	PathHeader string
	ItemPath   string
	FullPath   string
	ItemName   string
	ItemCode   int32
}

func (c *compatCall) lstInfo() (any, error) {
	ws, p, err := c.file(c.param("filePath"))
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(p, ".lst") {
		return nil, fmt.Errorf("%s 不是 lst 文件", p)
	}
	raw, err := ws.ReadFile(p)
	if err != nil {
		return nil, err
	}
	entries, err := pvf.ParseLst(raw, p, ws.StringTable(), ws.Encoding())
	if err != nil {
		return nil, err
	}
	idx, err := ws.Index()
	if err != nil {
		return nil, err
	}
	header := strings.TrimPrefix(path.Dir(p), ".")
	infos := make(map[int32]lstFileInfo, len(entries))
	for _, e := range entries {
		info := lstFileInfo{PathHeader: header, ItemPath: e.RelPath, FullPath: e.FullPath, ItemCode: e.Code}
		if it, ok := idx.LookupByPath(e.FullPath); ok {
			info.ItemName = it.Name
		}
		infos[e.Code] = info
	}
	return infos, nil
}

func (c *compatCall) stringTable() (any, error) {
	ws, err := c.ses.Workspace()
	if err != nil {
		return nil, err
	}
	st := ws.StringTable()
	out := make([]string, st.Count())
	for i := range out {
		out[i], _ = st.Get(i)
	}
	return out, nil
}

func (c *compatCall) iconOf(p string) (string, error) {
	_, norm, err := c.file(p)
	if err != nil {
		return "", err
	}
	icon, err := c.ses.Icon(ops.IconRequest{ItemPath: ops.ItemRef(norm)})
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(icon.PNG), nil
}

func (c *compatCall) fileIcon() (any, error) {
	icon, err := c.iconOf(c.param("filePath"))
	if err != nil {
		return nil, err
	}
	return "data:image/png;base64," + icon, nil
}

func (c *compatCall) fileIcons() (any, error) {
	var paths []string
	if err := c.decode(&paths); err != nil {
		return nil, err
	}
	icons := map[string]string{}
	return forEach(paths, icons, func(p string) error {
		icon, err := c.iconOf(p)
		if err == nil {
			icons[p] = icon
		}
		return err
	})
}

const searchFileNames = 0 // Type of SearchPvf; every other value searches the content

func (c *compatCall) search() (any, error) {
	req := struct {
		SearchFolder         string
		Keyword              string
		FileTypesString      string
		Type                 int
		UseRegularExpression bool
		IsStartMatch         bool
		WholeWordMatch       bool
	}{Type: 1}
	if err := c.decode(&req); err != nil {
		return nil, err
	}
	names := req.Type == searchFileNames
	if req.Keyword == "" && !names {
		return nil, errors.New("Keyword 不能为空")
	}
	match, err := textMatcher(req.Keyword, req.UseRegularExpression, req.IsStartMatch, req.WholeWordMatch)
	if err != nil {
		return nil, err
	}
	ws, err := c.ses.Workspace()
	if err != nil {
		return nil, err
	}
	files := inFolder(ws, req.SearchFolder, splitList(req.FileTypesString))
	if names {
		return slices.DeleteFunc(files, func(p string) bool { return !match(p) && !match(path.Base(p)) }), nil
	}

	found := make([]bool, len(files))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < len(files); i = int(next.Add(1)) - 1 {
				text, err := readText(ws, files[i], "")
				found[i] = err == nil && match(text)
			}
		})
	}
	wg.Wait()
	hits := []string{}
	for i, p := range files {
		if found[i] {
			hits = append(hits, p)
		}
	}
	return hits, nil
}

// textMatcher ignores case. start and word refer to the values of a script: a value starts at the beginning
// of a line or after a tab, and strings are quoted with backticks.
func textMatcher(keyword string, isRegexp, start, word bool) (func(string) bool, error) {
	if !isRegexp && !start && !word {
		keyword = strings.ToLower(keyword)
		return func(text string) bool { return strings.Contains(strings.ToLower(text), keyword) }, nil
	}
	pattern := keyword
	if !isRegexp {
		pattern = regexp.QuoteMeta(keyword)
	}
	pattern = "(?:" + pattern + ")"
	if start || word {
		pattern = "(?:^|\t)`?" + pattern
	}
	if word {
		pattern += "`?(?:$|[\r\t])"
	}
	re, err := regexp.Compile("(?im)" + pattern)
	if err != nil {
		return nil, fmt.Errorf("正则表达式无效：%w", err)
	}
	return re.MatchString, nil
}

const compatNote = "pvfUtility WebApi"

func (c *compatCall) importFile() (any, error) {
	p := c.param("filePath")
	if strings.TrimSpace(p) == "" {
		return nil, errors.New("缺少参数 filePath")
	}
	if !utf8.Valid(c.body) {
		return nil, errors.New("文件内容必须是 UTF-8 编码")
	}
	text := string(c.body)
	var quoted string
	if strings.HasPrefix(strings.TrimSpace(text), `"`) && json.Unmarshal(c.body, &quoted) == nil {
		text = quoted
	}
	if text == "" {
		return nil, errors.New("文件内容为空")
	}
	_, err := c.ses.Edit(ops.EditRequest{Path: p, Text: text, Note: compatNote, Ack: c.param("ack")})
	return nil, err
}

func (c *compatCall) importFiles() (any, error) {
	var req []struct{ FilePath, FileContent string }
	if err := c.decode(&req); err != nil {
		return nil, err
	}
	paths, files := []string{}, []workspace.TextFile{}
	for _, f := range req {
		paths = append(paths, f.FilePath)
		files = append(files, workspace.TextFile{Path: f.FilePath, Text: f.FileContent})
		if f.FileContent == "" {
			return compatFailure(paths[len(paths)-1:], "%s：文件内容为空，未导入任何文件", f.FilePath), nil
		}
	}
	if err := c.ses.EditBatch(files, compatNote, c.param("ack")); err != nil {
		return compatFailure(paths, "未导入任何文件：%v", err), nil
	}
	return []string{}, nil
}

func (c *compatCall) deleteFile() (any, error) {
	_, p, err := c.file(c.param("filePath"))
	if err != nil {
		return nil, err
	}
	_, err = c.ses.Delete(ops.DeleteRequest{Path: p, Note: compatNote, Ack: c.param("ack")})
	return nil, err
}

// deleteFiles returns the files that do not exist, as pvfUtility does, and deletes the others.
func (c *compatCall) deleteFiles() (any, error) {
	var paths []string
	if err := c.decode(&paths); err != nil {
		return nil, err
	}
	missing, existing := []string{}, []string{}
	for _, p := range paths {
		switch _, _, err := c.file(p); {
		case errors.Is(err, errFileMissing):
			missing = append(missing, p)
		case err != nil:
			return nil, err
		default:
			existing = append(existing, p)
		}
	}
	if err := c.ses.DeleteBatch(existing, compatNote, c.param("ack")); err != nil {
		return compatFailure(paths, "未删除任何文件：%v", err), nil
	}
	return missing, nil
}

func (c *compatCall) saveAs() (any, error) {
	out := strings.TrimSpace(c.param("filePath"))
	if !filepath.IsAbs(out) {
		return nil, errors.New("filePath 必须是磁盘上的绝对路径")
	}
	// pvfUtility overwrites silently. Here only other .pvf files can be replaced, and a backup is kept.
	_, err := c.ses.SafeRepack(ops.SafeRepackRequest{OutPath: out, Overwrite: strings.EqualFold(filepath.Ext(out), ".pvf"), Backup: true})
	return nil, err
}

func (c *compatCall) activeFile() (any, error) {
	if c.UIBridge == nil {
		return "", nil
	}
	return c.UIBridge.ActiveFile(), nil
}

func (c *compatCall) selectedFiles() (any, error) {
	files := []string{}
	if c.UIBridge != nil {
		files = append(files, c.UIBridge.SelectedFiles()...)
	}
	return files, nil
}

func (c *compatCall) focusedFile() (any, error) {
	if c.UIBridge != nil {
		if files := c.UIBridge.SelectedFiles(); len(files) > 0 {
			return files[0], nil
		}
	}
	return c.activeFile()
}

func (c *compatCall) goToNode() (any, error) {
	p, err := func() (string, error) {
		c.CallMu.Lock()
		defer c.CallMu.Unlock()
		_, p, err := c.file(c.param("filePath"))
		return p, err
	}()
	if err != nil {
		return nil, err
	}
	if c.UIBridge == nil {
		return "", nil
	}
	open := c.param("openTextDocument")
	c.UIBridge.FocusFile(p, open == "1" || strings.EqualFold(open, "true"))
	return nil, nil
}
