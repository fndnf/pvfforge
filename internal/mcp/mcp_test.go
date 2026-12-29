package mcp

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"pvfforge/internal/app"
	"pvfforge/internal/index"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/mcp/ops/opstest"
	"pvfforge/internal/pvf"
	"pvfforge/internal/pvfpkg"
	"pvfforge/internal/slimming"
	"pvfforge/internal/workspace"
)

type client struct {
	t    *testing.T
	in   io.WriteCloser
	out  *bufio.Reader
	id   int
	done chan error
}

func connect(t *testing.T, cfg app.Config) *client {
	t.Helper()
	return connectOpts(t, cfg, Options{Version: "test"})
}

func connectOpts(t *testing.T, cfg app.Config, opts Options) *client {
	t.Helper()
	if opts.Version == "" {
		opts.Version = "test"
	}
	ses := ops.NewSession(cfg, "")
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	c := &client{t: t, in: inW, out: bufio.NewReader(outR), done: make(chan error, 1)}
	go func() {
		err := NewServer(ses, opts).Serve(inR, outW)
		outW.Close()
		c.done <- err
	}()
	t.Cleanup(func() {
		inW.Close()
		go io.Copy(io.Discard, outR)
		if err := <-c.done; err != nil {
			t.Errorf("Serve: %v", err)
		}
		if err := ses.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return c
}

type reply struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

func (c *client) send(line string) {
	c.t.Helper()
	if _, err := io.WriteString(c.in, line); err != nil {
		c.t.Fatal(err)
	}
}

func (c *client) receive() reply {
	c.t.Helper()
	line, err := c.out.ReadBytes('\n')
	if err != nil {
		c.t.Fatalf("read reply: %v", err)
	}
	var r reply
	if err := json.Unmarshal(line, &r); err != nil {
		c.t.Fatalf("invalid reply %q: %v", line, err)
	}
	if r.JSONRPC != "2.0" || (r.Result == nil) == (r.Error == nil) {
		c.t.Fatalf("malformed reply %s", line)
	}
	return r
}

func (c *client) request(method string, params any) reply {
	c.t.Helper()
	c.id++
	msg, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.id, "method": method, "params": params})
	if err != nil {
		c.t.Fatal(err)
	}
	c.send(string(msg) + "\r\n")
	r := c.receive()
	if string(r.ID) != fmt.Sprint(c.id) {
		c.t.Fatalf("reply to %s has id %s, want %d", method, r.ID, c.id)
	}
	return r
}

func (c *client) tool(name string, args map[string]any) toolResult {
	c.t.Helper()
	r := c.request("tools/call", map[string]any{"name": name, "arguments": args})
	if r.Error != nil {
		c.t.Fatalf("%s: protocol error %+v", name, r.Error)
	}
	var res toolResult
	if err := json.Unmarshal(r.Result, &res); err != nil || len(res.Content) == 0 {
		c.t.Fatalf("%s: bad result %s (%v)", name, r.Result, err)
	}
	return res
}

type args = map[string]any

func call[T any](c *client, name string, a args) T {
	c.t.Helper()
	res := c.tool(name, a)
	if res.IsError {
		c.t.Fatalf("%s(%v) failed: %s", name, a, res.Content[0].Text)
	}
	var v T
	if err := json.Unmarshal([]byte(res.Content[0].Text), &v); err != nil {
		c.t.Fatalf("%s: %v in %s", name, err, res.Content[0].Text)
	}
	return v
}

func (c *client) callError(want, name string, a args) toolResult {
	c.t.Helper()
	res := c.tool(name, a)
	if !res.IsError || !strings.Contains(res.Content[0].Text, want) {
		c.t.Errorf("%s(%v) = %+v, want an error containing %q", name, a, res, want)
	}
	return res
}

func serve(t *testing.T, cfg app.Config, in string) string {
	t.Helper()
	ses := ops.NewSession(cfg, "")
	defer ses.Close()
	var out bytes.Buffer
	if err := NewServer(ses, Options{}).Serve(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestInitialize(t *testing.T) {
	c := connect(t, app.Config{})
	for asked, want := range map[string]string{
		"2024-11-05": "2024-11-05", "2025-03-26": "2025-03-26", "2025-06-18": "2025-06-18", "": "2024-11-05",
		"2099-01-01": protocolVersions[len(protocolVersions)-1],
	} {
		r := c.request("initialize", args{"protocolVersion": asked, "capabilities": args{}, "clientInfo": args{"name": "t", "version": "1"}})
		var res struct {
			ProtocolVersion string
			Capabilities    map[string]any
			ServerInfo      struct{ Name, Version string }
			Instructions    string
		}
		if err := json.Unmarshal(r.Result, &res); err != nil {
			t.Fatal(err)
		}
		if res.ProtocolVersion != want || res.Capabilities["tools"] == nil || res.Capabilities["resources"] == nil ||
			res.ServerInfo.Name != "pvfforge" || res.ServerInfo.Version != "test" || res.Instructions == "" {
			t.Errorf("initialize %q = %+v", asked, res)
		}
	}
	c.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n")
	if r := c.request("ping", nil); string(r.Result) != "{}" {
		t.Errorf("ping = %s", r.Result)
	}
	var plist struct{ Prompts []promptDef }
	if err := json.Unmarshal(c.request("prompts/list", nil).Result, &plist); err != nil || len(plist.Prompts) != 3 {
		t.Errorf("prompts/list = %+v (%v)", plist, err)
	}
	if r := c.request("prompts/get", args{"name": "edit_item", "arguments": args{"item": "sword", "task": "equipment"}}); r.Error != nil || !strings.Contains(string(r.Result), "pvf_trace") {
		t.Errorf("prompts/get = %+v", r)
	}
	if r := c.request("nonexistent/method", nil); r.Error == nil || r.Error.Code != codeMethodNotFound {
		t.Errorf("unknown method = %+v", r)
	}
}

func TestToolList(t *testing.T) {
	c := connect(t, app.Config{})
	rawList := c.request("tools/list", args{}).Result
	if len(rawList) > 44000 {
		t.Errorf("core tools/list schema payload too large: %d bytes (budget 44000)", len(rawList))
	}
	var list struct {
		Tools []struct {
			Name, Description string
			InputSchema       struct {
				Type       string
				Properties map[string]map[string]any
				Required   []string
			}
			Annotations map[string]bool
		}
	}
	if err := json.Unmarshal(rawList, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Tools) > 31 {
		t.Errorf("core tool count = %d, exceeds core budget 31", len(list.Tools))
	}
	writes := strings.Fields(`pvf_open pvf_ref_port pvf_stage_edit pvf_stage_patch_fields pvf_stage_patch_lst pvf_stage_delete
		pvf_fork_asset pvf_create_item pvf_clone_item pvf_batch_edit pvf_rollback pvf_repack pvf_stage_slim pvf_export_client_slim
		pvf_pkg_export pvf_pkg_import pvf_pkg_from_loose`)
	var names []string
	for _, tl := range list.Tools {
		names = append(names, tl.Name)
		readOnly := !slices.Contains(writes, tl.Name)
		if tl.Annotations["readOnlyHint"] != readOnly {
			t.Errorf("%s: readOnlyHint = %v", tl.Name, !readOnly)
		}
		if tl.Description == "" || tl.InputSchema.Type != "object" || tl.InputSchema.Properties == nil || len(tl.Annotations) != 4 {
			t.Errorf("incomplete tool %+v", tl)
		}
		for p, s := range tl.InputSchema.Properties {
			if s["type"] == nil || s["description"] == "" {
				t.Errorf("%s.%s is undocumented: %v", tl.Name, p, s)
			}
		}
		for _, r := range tl.InputSchema.Required {
			if tl.InputSchema.Properties[r] == nil {
				t.Errorf("%s requires unknown property %s", tl.Name, r)
			}
		}
	}
	wantCore := strings.Fields(`pvf_open pvf_info pvf_guide pvf_trace pvf_list_files pvf_read_file pvf_item_detail pvf_search
		pvf_lookup_codes pvf_find_references pvf_tag_info pvf_stage_edit pvf_stage_patch_fields pvf_stage_patch_lst
		pvf_stage_delete pvf_fork_asset pvf_create_item pvf_clone_item pvf_batch_edit pvf_status pvf_diff
		pvf_validate pvf_rollback kb_search kb_show kb_nut_api pvf_read_icon pvf_pkg_inspect pvf_pkg_export pvf_pkg_import pvf_pkg_from_loose`)
	if !slices.Equal(names, wantCore) {
		t.Errorf("core tools = %q\nwant %q", names, wantCore)
	}

	cRef := connect(t, app.Config{RefPVFPath: "ref.pvf"})
	var refList struct{ Tools []struct{ Name string } }
	if err := json.Unmarshal(cRef.request("tools/list", args{}).Result, &refList); err != nil {
		t.Fatal(err)
	}
	if len(refList.Tools) != len(wantCore)+2 || len(refList.Tools) > 33 {
		t.Errorf("core+ref tool count = %d, want %d (<=33)", len(refList.Tools), len(wantCore)+2)
	}

	cRepack := connectOpts(t, app.Config{}, Options{AllowRepack: true})
	var repList struct {
		Tools []struct {
			Name        string
			InputSchema struct{ Properties map[string]any }
		}
	}
	if err := json.Unmarshal(cRepack.request("tools/list", args{}).Result, &repList); err != nil {
		t.Fatal(err)
	}
	foundRepack := false
	for _, tl := range repList.Tools {
		if tl.Name == "pvf_repack" {
			foundRepack = true
			if tl.InputSchema.Properties["force"] != nil || tl.InputSchema.Properties["replace_original"] != nil {
				t.Errorf("pvf_repack must not expose force or replace_original: %v", tl.InputSchema.Properties)
			}
		}
	}
	if !foundRepack {
		t.Error("expected pvf_repack when AllowRepack=true")
	}
}

func TestSchemasMatchTypes(t *testing.T) {
	jsonNames := func(typ reflect.Type) (names []string) {
		for f := range typ.Fields() {
			if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name != "" && name != "-" {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		return names
	}
	for typ, s := range foreignSchemas {
		var props []string
		for name := range s["properties"].(schema) {
			props = append(props, name)
		}
		slices.Sort(props)
		if want := jsonNames(typ); !slices.Equal(props, want) {
			t.Errorf("schema of %v has %q, type has %q", typ, props, want)
		}
	}
	a := slices.DeleteFunc(jsonNames(reflect.TypeFor[ops.SearchRequest]()), func(s string) bool { return s == "source" })
	if b := jsonNames(reflect.TypeFor[index.SearchQuery]()); !slices.Equal(a, b) {
		t.Errorf("SearchRequest (minus source) has %q, index.SearchQuery has %q", a, b)
	}
}

func TestFraming(t *testing.T) {
	cfg := opstest.New(t).Config()
	in := strings.Join([]string{
		"\ufeff" + `{"jsonrpc":"2.0","id":"a","method":"ping"}` + "\r",
		"", " \r",
		`{not json`,
		`{"jsonrpc":"2.0","id":2}`,
		`{"jsonrpc":"2.0","id":null,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":7,"result":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/unknown"}`,
		`[]`,
		`[{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"pvf_status"}},{"jsonrpc":"2.0","method":"notifications/initialized"},{"jsonrpc":"2.0","id":4,"method":"ping"}]`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"nope"}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"pvf_read_file","arguments":{"path":"sqr/a.nut"}}}`,
	}, "\n")
	out := serve(t, cfg, in)

	got := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if strings.HasPrefix(line, "[") {
			var batch []reply
			if err := json.Unmarshal([]byte(line), &batch); err != nil || len(batch) != 2 {
				t.Errorf("batch reply %s (%v)", line, err)
			}
			continue
		}
		var r reply
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		state := "ok"
		if r.Error != nil {
			state = fmt.Sprint(r.Error.Code)
		}
		got[string(r.ID)] += state + " "
	}
	want := map[string]string{`"a"`: "ok ", "null": "-32700 -32600 -32600 -32600 ", "5": "-32602 ", "6": "ok "}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("replies = %v\nwant %v\n%s", got, want, out)
	}
}

func TestReadLineLimit(t *testing.T) {
	r := bufio.NewReaderSize(io.MultiReader(io.LimitReader(repeat('x'), maxMessage+10), strings.NewReader("\nnext\n")), 64<<10)
	if line, tooLong, err := readLine(r); !tooLong || len(line) != 0 || err != nil {
		t.Errorf("oversized line: %d bytes, %v, %v", len(line), tooLong, err)
	}
	if line, tooLong, err := readLine(r); tooLong || string(line) != "next\n" || err != nil {
		t.Errorf("following line: %q, %v, %v", line, tooLong, err)
	}
}

type repeat byte

func (b repeat) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(b)
	}
	return len(p), nil
}

func TestCancelAndPanic(t *testing.T) {
	s := NewServer(ops.NewSession(app.Config{}, ""), Options{})
	var out bytes.Buffer
	s.out = &out
	jobs := make(chan func(), 10)
	s.receive([]byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"pvf_status"}}`), jobs)
	s.receive([]byte(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`), jobs)
	s.receive([]byte(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":99}}`), jobs)
	(<-jobs)()
	if out.Len() != 0 || len(s.pending) != 0 || len(s.canceled) != 0 {
		t.Errorf("canceled call: output %q, pending %v, canceled %v", out.String(), s.pending, s.canceled)
	}

	s.tools[0].call = func(*ops.Session, json.RawMessage) (any, error) { panic("boom") }
	res, err := s.callTool([]byte(`{"name":"pvf_open"}`))
	if r, ok := res.(toolResult); err != nil || !ok || !r.IsError || !strings.Contains(r.Content[0].Text, "boom") {
		t.Errorf("panicking tool = %+v, %v", res, err)
	}
}

func TestToolErrors(t *testing.T) {
	c := connect(t, app.Config{})
	c.callError("pvf_open", "pvf_status", nil)
	if res := call[struct{ Hits []map[string]any }](c, "kb_search", args{"query": "暴击率", "limit": 2}); len(res.Hits) == 0 {
		t.Errorf("expected embedded KB fallback to return hits, got %+v", res)
	}
	c.callError("knowledge base", "pvf_open", args{"kb_dir": filepath.Join(t.TempDir(), "missing-kb")})
	c.callError("client_dir", "pvf_read_icon", args{"icon_path": "a.img"})
	c.callError("nothing to open", "pvf_open", args{})
	c.callError("pvf_path is required", "pvf_open", args{"encoding": "tw"})
	c.callError("nope.pvf", "pvf_open", args{"pvf_path": "nope.pvf"})

	e := opstest.New(t)
	c = connectOpts(t, app.Config{PVFPath: e.PVF, SessionDir: e.Session}, Options{Toolsets: []string{"core", "ref"}, AllowRepack: true})
	c.callError("missing required argument path", "pvf_read_file", args{})
	c.callError("bogus", "pvf_read_file", args{"path": "x", "bogus": 1})
	c.callError("does not exist", "pvf_read_file", args{"path": "x"})
	c.callError("int32", "pvf_lookup_codes", args{"code": "abc"})
	c.callError("reference PVF", "pvf_ref_diff", nil)
	c.callError("line", "pvf_stage_edit", args{"path": opstest.Sword, "text": "#PVF_File\n[name]\n`x"})
	c.callError("exactly one", "pvf_rollback", args{"all": true, "path": "x"})
	c.callError("missing required argument out_path", "pvf_repack", args{})
	c.callError("already registered", "pvf_clone_item", args{"source": opstest.Sword, "code": 10002})
	c.callError("refusing to edit every file", "pvf_batch_edit", args{"patches": []args{{"section": "[name]"}}})
	if s := call[ops.StatusWithHistory](c, "pvf_status", nil); !s.Clean {
		t.Errorf("failed edits left changes: %+v", s)
	}
}

func TestWorkflow(t *testing.T) {
	e := opstest.New(t)
	c := connectOpts(t, app.Config{}, Options{Toolsets: []string{"core", "ref"}, AllowRepack: true})
	opened := call[ops.InfoResult](c, "pvf_open", args{"pvf_path": e.PVF, "ref_pvf_path": e.Ref, "client_dir": e.Client, "kb_dir": e.KB, "session_dir": e.Session})
	if !opened.KBLoaded || !opened.ClientLoaded || opened.FileCount != 11 {
		t.Errorf("pvf_open = %+v", opened)
	}
	if info := call[ops.InfoResult](c, "pvf_info", nil); len(info.Registries) != 3 || info.Format != pvf.FormatLegacy || len(info.Warnings) != 0 || info.WorkflowHint == "" {
		t.Errorf("pvf_info = %+v", info)
	}

	if g := call[ops.GuideResult](c, "pvf_guide", args{"task": "equipment"}); g.Task != "equipment" || !strings.Contains(g.Content, "pvf_trace") {
		t.Errorf("pvf_guide = %+v", g)
	}
	if tr := call[ops.TraceResult](c, "pvf_trace", args{"item": opstest.Sword}); tr.Target.Path != opstest.Sword || tr.Target.Code != 10001 {
		t.Errorf("pvf_trace = %+v", tr)
	}
	if r := call[ops.KBHits](c, "kb_search", args{"query": "暴击率"}); len(r.Hits) != 1 {
		t.Errorf("kb_search = %+v", r)
	}
	if r := call[ops.KBRecord](c, "kb_show", args{"kb_id": "doc_1", "offset": 1, "max_chars": 2}); r.Body != "击率" || !r.Partial || r.BodyChars != 8 {
		t.Errorf("kb_show = %+v", r)
	}
	if r := call[ops.NutResult](c, "kb_nut_api", args{"query": "坐标"}); len(r.Entries) != 1 {
		t.Errorf("kb_nut_api = %+v", r)
	}
	if r := call[ops.TagInfoResult](c, "pvf_tag_info", args{"tag": "[minimum level]", "ext": ".equ"}); r.Status != "documented" || r.Observed == nil || r.Observed.FileCount == 0 || len(r.Documented) == 0 {
		t.Errorf("pvf_tag_info = %+v", r)
	}
	if r := call[ops.ListResult](c, "pvf_list_files", args{"prefix": "sqr/"}); r.Total != 1 {
		t.Errorf("pvf_list_files = %+v", r)
	}
	if r := call[ops.ReadResult](c, "pvf_read_file", args{"path": opstest.Sword, "start_line": 3, "max_lines": 2}); r.Text != "[name]\r\n`無影劍`\r\n" || !r.Partial {
		t.Errorf("pvf_read_file = %+v", r)
	}
	if r := call[ops.ReadResult](c, "pvf_read_file", args{"path": opstest.Sword, "view": "outline"}); r.View != "outline" || len(r.Outline) == 0 {
		t.Errorf("pvf_read_file outline = %+v", r)
	}
	found := call[index.SearchResult](c, "pvf_search", args{"query": "無影", "category": "equipment"})
	if found.Total != 1 {
		t.Fatalf("pvf_search = %+v", found)
	}
	if r := call[ops.LookupCodesResult](c, "pvf_lookup_codes", args{"code": 10001}); r.OccupiedCount != 1 || len(r.Entries) != 1 || len(r.Entries[0].Matches) != 2 {
		t.Errorf("pvf_lookup_codes = %+v", r)
	}
	if r := call[ops.LookupCodesResult](c, "pvf_lookup_codes", args{"registry": "equipment", "find_free": 2, "start_code": 10001}); len(r.FreeCodes) != 2 || r.FreeCodes[0] != 10004 {
		t.Errorf("pvf_lookup_codes find_free = %+v", r)
	}
	if r := call[ops.RefsResult](c, "pvf_find_references", args{"target": 10003}); len(r.Hits) == 0 || r.Hits[0].SourcePath != opstest.Shop {
		t.Errorf("pvf_find_references = %+v", r)
	}

	clone := call[workspace.CreateItemResult](c, "pvf_clone_item", args{"source": 10001, "name": "新劍", "patches": []args{{"section": "[rarity]", "ints": []int{3}}}})
	if clone.Code != 10004 || clone.Path != "equipment/weapon/sword_10004.equ" {
		t.Errorf("pvf_clone_item = %+v", clone)
	}
	st := call[ops.StageResult](c, "pvf_stage_patch_fields", args{"path": clone.Path, "patches": []args{
		{"section": "[minimum level]", "ints": []int{60}},
		{"section": "[skill levelup]", "values": []args{{"string": "[swordman]"}, {"int": 5}, {"int": 2}}, "closed": true},
	}})
	if !st.Changed || st.Diff == nil || st.Diff.Status != "added" {
		t.Errorf("pvf_stage_patch_fields = %+v", st)
	}
	item := call[ops.ItemResult](c, "pvf_item_detail", args{"item": clone.Path})
	if s := item.Summary; s.Name != "新劍" || s.MinLevel != 60 || s.Rarity != 3 || s.Code != 10004 {
		t.Errorf("pvf_item_detail = %+v", s)
	}
	call[ops.StageResult](c, "pvf_stage_edit", args{"path": opstest.Script, "text": "local x = 3;\n", "note": "tune"})
	created := call[workspace.CreateItemResult](c, "pvf_create_item", args{"registry": "stackable", "path": "box.stk", "script_text": "#PVF_File\n[name]\n`禮盒`\n[basic explain]\n`第一行\n第二行`\n"})
	if r := call[ops.ReadResult](c, "pvf_read_file", args{"path": created.Path}); !strings.Contains(r.Text, "第一行\r\n第二行") {
		t.Errorf("multi-line string kept bare LF: %q", r.Text)
	}
	call[ops.StageResult](c, "pvf_stage_patch_lst", args{"lst_path": "equipment", "ops": []args{{"action": "delete", "code": 10002}}})
	call[ops.StageResult](c, "pvf_stage_delete", args{"path": opstest.Axe})
	batch := args{"query": args{"registry": "equipment"}, "patches": []args{{"section": "[weight]", "ints": []int{1}}}, "dry_run": true}
	if r := call[ops.BatchResult](c, "pvf_batch_edit", batch); r.ChangedCount != 2 || len(r.Diffs) != 2 || r.OpID != "" {
		t.Errorf("dry-run pvf_batch_edit = %+v", r)
	}
	delete(batch, "dry_run")
	batch["confirm_matched"] = 2
	call[ops.BatchResult](c, "pvf_batch_edit", batch)

	if r := call[index.SearchResult](c, "pvf_search", args{"source": "ref", "query": "長槍"}); r.Total != 1 {
		t.Errorf("pvf_search ref = %+v", r)
	}
	if r := call[index.ArchiveDiffSummary](c, "pvf_ref_diff", args{"path_prefix": "equipment/weapon/"}); r.AddedInRef != 2 {
		t.Errorf("pvf_ref_diff = %+v", r)
	}
	if r := call[ops.ReadResult](c, "pvf_read_file", args{"source": "ref", "path": opstest.RefSpear}); !strings.Contains(r.Text, "長槍") {
		t.Errorf("pvf_read_file ref = %+v", r)
	}
	if r := call[workspace.PortResult](c, "pvf_ref_port", args{"item": opstest.RefSpear, "dry_run": true}); !r.DryRun || len(r.Copied) != 2 {
		t.Errorf("pvf_ref_port dry_run = %+v", r)
	}
	port := call[workspace.PortResult](c, "pvf_ref_port", args{"item": opstest.RefSpear})
	if !port.CodeRemapped || len(port.Copied) != 2 {
		t.Errorf("pvf_ref_port = %+v", port)
	}

	diff := call[ops.DiffResult](c, "pvf_diff", args{"path": clone.Path})
	if diff.Total != 1 || !strings.Contains(diff.Diffs[0].Unified, "+`新劍`") {
		t.Errorf("pvf_diff = %+v", diff)
	}
	if r := call[workspace.ValidationReport](c, "pvf_validate", nil); !r.OK {
		t.Errorf("pvf_validate = %+v", r)
	}
	out := filepath.Join(e.Dir, "New.pvf")
	if r := call[workspace.RepackResult](c, "pvf_repack", args{"out_path": out}); r.FileCount != 14 {
		t.Errorf("pvf_repack = %+v", r)
	}
	c.callError("source PVF", "pvf_repack", args{"out_path": e.PVF, "overwrite": true})

	status := call[ops.StatusWithHistory](c, "pvf_status", nil)
	if len(status.RecentOperations) != 8 || status.RecentOperations[len(status.RecentOperations)-1].ID != port.OpID {
		t.Errorf("pvf_status recent_operations = %+v", status.RecentOperations)
	}
	call[workspace.WorkspaceStatus](c, "pvf_rollback", args{"op_id": port.OpID})
	c.callError("does not exist", "pvf_read_file", args{"path": opstest.RefSpear})
	if s := call[workspace.WorkspaceStatus](c, "pvf_rollback", args{"all": true}); !s.Clean {
		t.Errorf("pvf_rollback = %+v", s)
	}

	session2 := filepath.Join(e.Dir, "session2")
	again := call[ops.InfoResult](c, "pvf_open", args{"pvf_path": out, "ref_pvf_path": "", "session_dir": session2})
	if again.SessionDir != session2 || again.RefPVFPath != "" || !again.KBLoaded || !again.StagingClean {
		t.Errorf("second pvf_open = %+v", again)
	}
	if r := call[ops.ItemResult](c, "pvf_item_detail", args{"item": 10004}); r.Summary.Name != "新劍" || len(r.SkillBonuses) != 1 {
		t.Errorf("reopened clone = %+v", r)
	}
	c.callError("Script.pvf", "pvf_open", args{"pvf_path": filepath.Join(e.Dir, "gone", "Script.pvf")})
	if s := call[workspace.WorkspaceStatus](c, "pvf_status", nil); s.BasePath != out {
		t.Errorf("a failed pvf_open closed the archive: %+v", s)
	}
}

func TestReadIcon(t *testing.T) {
	c := connect(t, opstest.New(t).Config())
	check := func(a args, width int) {
		t.Helper()
		res := c.tool("pvf_read_icon", a)
		if res.IsError || len(res.Content) != 2 || res.Content[0].Type != "image" || res.Content[0].MimeType != "image/png" {
			t.Fatalf("pvf_read_icon(%v) = %+v", a, res)
		}
		data, err := base64.StdEncoding.DecodeString(res.Content[0].Data)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil || img.Bounds().Dx() != width {
			t.Errorf("%v: bounds %v, %v", a, img.Bounds(), err)
		}
		var meta ops.IconResult
		if err := json.Unmarshal([]byte(res.Content[1].Text), &meta); err != nil || meta.Width != width || meta.NPK != "sprite_item.NPK" || meta.CanvasWidth != 50 {
			t.Errorf("metadata %s (%v)", res.Content[1].Text, err)
		}
	}
	check(args{"item_path": opstest.Sword}, 2)
	check(args{"item_path": 10001, "frame_index": 0}, 1)
	check(args{"icon_path": "Item/Sword.img", "frame_index": 1}, 2)
	c.callError("either", "pvf_read_icon", args{})
	c.callError("not found", "pvf_read_icon", args{"icon_path": "item/none.img"})
}

func TestReadANI(t *testing.T) {
	e := opstest.NewAssets(t)
	c := connectOpts(t, e.Config(), Options{Toolsets: []string{"all"}})
	r := call[ops.ReadResult](c, "pvf_read_file", args{"path": opstest.BinaryAni})
	if !r.BinaryANI || r.Note == "" || r.IsScript || !strings.HasPrefix(r.Text, "#PVF_File") || !strings.Contains(r.Text, "`Item/Lost.img`") {
		t.Errorf("pvf_read_file = %+v", r)
	}
	if r := call[ops.ReadResult](c, "pvf_read_file", args{"path": opstest.BinaryAni, "max_lines": 3}); !r.Partial || r.TotalLines < 20 {
		t.Errorf("partial read = %+v", r)
	}
	if r := call[ops.ReadResult](c, "pvf_read_file", args{"path": opstest.TextAni}); r.BinaryANI || !r.IsScript {
		t.Errorf("compiled animation = %+v", r)
	}
	c.callError("binary asset", "pvf_read_file", args{"path": opstest.Binary})
	c.callError("cannot be parsed", "pvf_read_file", args{"path": opstest.BrokenAni})
	if !strings.Contains(r.Note, "staged back") {
		t.Errorf("note = %q", r.Note)
	}

	a := call[ops.ANIResult](c, "pvf_read_ani", args{"path": opstest.BinaryAni})
	if a.Format != "binary" || a.FrameCount != 3 || a.DurationMs != 450 || !a.Loop || len(a.Images) != 2 || a.Text != r.Text || a.Render != nil || a.Animation != nil {
		t.Errorf("pvf_read_ani = %+v", a)
	}
	res := c.tool("pvf_read_ani", args{"path": opstest.TextAni, "render_frame": 0})
	if res.IsError || len(res.Content) != 2 || res.Content[0].Type != "image" || res.Content[0].MimeType != "image/png" {
		t.Fatalf("rendered pvf_read_ani = %+v", res)
	}
	data, _ := base64.StdEncoding.DecodeString(res.Content[0].Data)
	if img, err := png.Decode(bytes.NewReader(data)); err != nil || img.Bounds().Dx() != 2 {
		t.Errorf("rendered frame: %v", err)
	}
	a = ops.ANIResult{}
	if err := json.Unmarshal([]byte(res.Content[1].Text), &a); err != nil || a.Format != "script" || a.Render == nil || a.Render.Width != 2 || a.Render.OffsetX != 5+3 || a.Render.DelayMs != 80 {
		t.Errorf("metadata %s (%v)", res.Content[1].Text, err)
	}

	if a := call[ops.ANIResult](c, "pvf_read_ani", args{"path": opstest.BinaryAni, "render_frame": 2}); !strings.Contains(a.RenderError, "client lacks") || a.Text == "" {
		t.Errorf("missing image = %+v", a)
	}
	if a := call[ops.ANIResult](c, "pvf_read_ani", args{"path": opstest.BinaryAni, "render_frame": -1}); a.RenderError != "" || a.Render != nil {
		t.Errorf("render_frame -1 = %+v", a)
	}
	c.callError("3 frames", "pvf_read_ani", args{"path": opstest.BinaryAni, "render_frame": 3})
	c.callError("not an .ani", "pvf_read_ani", args{"path": opstest.Sword})
	c.callError("does not exist", "pvf_read_ani", args{"path": "x.ani"})

	edited := strings.Replace(r.Text, "150", "90", 1)
	c.callError("[FRAME MAX]", "pvf_stage_edit", args{"path": opstest.BinaryAni, "text": strings.Replace(edited, "[FRAME MAX]\r\n\t3", "[FRAME MAX]\r\n\t4", 1), "ack": "x"})
	for _, p := range []string{"passiveobject/new.ani", "passiveobject/new2.ani"} {
		call[ops.StageResult](c, "pvf_stage_edit", args{"path": p, "text": edited})
		if got := call[ops.ReadResult](c, "pvf_read_file", args{"path": p}); !got.BinaryANI || got.Text != edited {
			t.Errorf("staged %s = %+v", p, got)
		}
	}

	c = connectOpts(t, app.Config{PVFPath: e.PVF, RefPVFPath: e.PVF, SessionDir: filepath.Join(e.Dir, "session2")}, Options{Toolsets: []string{"all"}})
	if ref := call[ops.ReadResult](c, "pvf_read_file", args{"source": "ref", "path": opstest.BinaryAni}); !ref.BinaryANI || ref.Text != r.Text {
		t.Errorf("pvf_read_file ref = %+v", ref)
	}
	c.callError("binary asset", "pvf_read_file", args{"source": "ref", "path": opstest.Binary})
	if a := call[ops.ANIResult](c, "pvf_read_ani", args{"path": opstest.BinaryAni, "render_frame": 0}); !strings.Contains(a.RenderError, "client_dir") || a.FrameCount != 3 {
		t.Errorf("without a client = %+v", a)
	}
}

func TestNPKList(t *testing.T) {
	c := connectOpts(t, opstest.NewAssets(t).Config(), Options{Toolsets: []string{"all"}})
	all := call[ops.NPKListResult](c, "pvf_npk_list", nil)
	if all.Total != 4 || all.NPKCount != 3 || len(all.Images) != 4 {
		t.Fatalf("pvf_npk_list = %+v", all)
	}
	if a, b := all.Images[0], all.Images[1]; a.NPK != "!patch.NPK" || a.Shadowed || a.Frames != 2 || b.NPK != "sprite_item.NPK" || !b.Shadowed || b.Path != a.Path {
		t.Errorf("shadowed copy = %+v", all.Images)
	}
	if r := call[ops.NPKListResult](c, "pvf_npk_list", args{"filter": `Unused\`, "offset": 1, "limit": 1}); r.Total != 2 || r.NPKMatch != 1 || len(r.Images) != 1 || r.Images[0].Path != "sprite/unused/b.img" {
		t.Errorf("filtered by path = %+v", r)
	}
	if r := call[ops.NPKListResult](c, "pvf_npk_list", args{"filter": "!PATCH"}); r.Total != 1 {
		t.Errorf("filtered by archive = %+v", r)
	}
	if r := call[ops.NPKListResult](c, "pvf_npk_list", args{"filter": "nothing"}); r.Total != 0 || r.Images == nil {
		t.Errorf("no match = %+v", r)
	}
}

func TestReadStructured(t *testing.T) {
	c := connect(t, opstest.NewAssets(t).Config())
	read := func(a args, kind, want string) ops.StructuredResult {
		t.Helper()
		a["view"] = "structured"
		rr := call[ops.ReadResult](c, "pvf_read_file", a)
		if rr.Structured == nil {
			t.Fatalf("%v returned nil structured: %+v", a, rr)
		}
		r := *rr.Structured
		if r.Kind != kind || !strings.Contains(string(r.Data), want) {
			t.Errorf("%v = %s %s, want %s", a, r.Kind, r.Data, want)
		}
		return r
	}
	read(args{"path": opstest.ItemShop}, "shop", `{"npc":26,"type":"[etc shop]","message":"","tabs":[{"name":"武器","items":[10001,-1]},{"name":"其他","items":[10003]}]`)
	read(args{"path": opstest.CustomShop}, "shop", `"items":[10002]`)
	read(args{"path": opstest.WorldDrop}, "world_drop", `{"tiers":[{"level":1,"param":0,"items":[{"code":10001,"weight":5},{"code":10003,"weight":7}]},{"level":2`)
	if r := read(args{"path": opstest.WorldDrop, "select": "tiers.0.items", "offset": 1}, "world_drop", `[{"code":10003,"weight":7}]`); r.Truncated["tiers.0.items"] != 2 {
		t.Errorf("truncated = %v", r.Truncated)
	}
	box := read(args{"path": opstest.GiftBox}, "gift_box", `"pools":[{"kind":"[etc]","draws":1,`)
	if box.Truncated["pools.0.items"] != 60 || strings.Count(string(box.Data), `"code"`) != 50+1 {
		t.Errorf("gift box: truncated %v, data %s", box.Truncated, box.Data)
	}
	if r := read(args{"path": opstest.GiftBox, "select": "pools.0.items", "limit": 1000}, "gift_box", `"weight":69`); len(r.Truncated) != 0 {
		t.Errorf("full list still truncated: %v", r.Truncated)
	}
	read(args{"path": opstest.WorldDrop, "select": "tiers.1.level"}, "world_drop", "2")
	read(args{"path": opstest.Sword, "kind": "gift_box"}, "gift_box", `"pools":[]`)
	c.callError("available: tiers", "pvf_read_file", args{"view": "structured", "path": opstest.WorldDrop, "select": "nope"})
	c.callError("2 elements", "pvf_read_file", args{"view": "structured", "path": opstest.WorldDrop, "select": "tiers.2"})
	c.callError("no known structure", "pvf_read_file", args{"view": "structured", "path": opstest.Sword})
	c.callError("no known structure", "pvf_read_file", args{"view": "structured", "path": opstest.OrphanAct})
	c.callError("unknown kind", "pvf_read_file", args{"view": "structured", "path": opstest.ItemShop, "kind": "x"})
	c.callError("not a script", "pvf_read_file", args{"view": "structured", "path": opstest.Script, "kind": "shop"})
	c.callError("does not exist", "pvf_read_file", args{"view": "structured", "path": "x"})
}

func TestSlimPVF(t *testing.T) {
	e := opstest.NewAssets(t)
	c := connectOpts(t, e.Config(), Options{Toolsets: []string{"all"}})
	source, err := os.ReadFile(e.PVF)
	if err != nil {
		t.Fatal(err)
	}
	analyze := func(a args) ops.PVFAnalysis {
		t.Helper()
		return call[ops.PVFAnalysis](c, "pvf_analyze_pvf", a)
	}
	all := analyze(nil)
	if all.SafeCount != 2 || all.ZombiesTotal != 1 || all.ZombiesRemovable != 1 || all.ZombieLstEntries[0].Code != 10099 || all.OrphansTotal != len(all.Orphans) ||
		all.OrphansTotal != all.SafeCount+all.ReviewCount || !all.StringTableChecked {
		t.Fatalf("pvf_analyze_pvf = %+v", all)
	}
	if r := analyze(args{"tier": "safe", "offset": 1, "limit": 1, "no_string_table": true}); r.OrphansTotal != 2 || len(r.Orphans) != 1 || r.Orphans[0].Path != opstest.ItemShop ||
		len(r.ZombieLstEntries) != 0 || r.ZombiesTotal != 1 || r.StringTableChecked {
		t.Errorf("safe tier = %+v", r)
	}
	if r := analyze(args{"tier": "review"}); r.OrphansTotal != r.ReviewCount || !slices.ContainsFunc(r.Orphans, func(o slimming.OrphanFile) bool { return o.Path == opstest.OrphanAct }) {
		t.Errorf("review tier = %+v", r)
	}
	if r := analyze(args{"tier": "protected"}); r.OrphansTotal != r.ProtectedSkippedCount || !slices.ContainsFunc(r.Orphans, func(o slimming.OrphanFile) bool { return o.Path == opstest.Protected && o.Size > 0 }) {
		t.Errorf("protected tier = %+v", r)
	}
	if r := analyze(args{"keep_paths": []string{opstest.ItemShop}, "keep_prefixes": []string{"equipment/"}}); r.SafeCount != 0 {
		t.Errorf("kept files are listed: %+v", r)
	}
	c.callError("unknown tier", "pvf_analyze_pvf", args{"tier": "x"})

	c.callError("nothing selected", "pvf_stage_slim", args{"dry_run": true})
	c.callError("protected", "pvf_stage_slim", args{"orphans": []string{opstest.Protected}, "include_safe_orphans": true})
	c.callError("protected", "pvf_stage_slim", args{"orphans": []string{opstest.OrphanSword}, "keep_prefixes": []string{"equipment/"}})
	c.callError("cannot be deleted", "pvf_stage_slim", args{"orphans": []string{"stringtable.bin"}})
	everything := args{"include_safe_orphans": true, "include_zombies": true, "dry_run": true}
	if r := call[ops.PVFSlimResult](c, "pvf_stage_slim", everything); !r.DryRun || r.DeletedCount != 2 || r.ZombiesRemovedCount != 1 || r.StagedFiles != 0 || r.ReclaimedBytes == 0 || len(r.OpIDs) != 0 {
		t.Errorf("dry-run pvf_stage_slim = %+v", r)
	}
	if s := call[workspace.WorkspaceStatus](c, "pvf_status", nil); !s.Clean {
		t.Fatalf("refused and dry runs staged something: %+v", s)
	}
	r := call[ops.PVFSlimResult](c, "pvf_stage_slim", args{"orphans": []string{opstest.OrphanAct, opstest.Sword}, "zombies": []args{{"lst_path": "equipment/equipment.lst", "code": 10099}}})
	if !slices.Equal(r.Deleted, []string{opstest.OrphanAct}) || r.ZombiesRemovedCount != 1 || r.SkippedCount != 1 || r.StagedFiles != 2 || len(r.OpIDs) != 2 {
		t.Errorf("explicit pvf_stage_slim = %+v", r)
	}
	delete(everything, "dry_run")
	if r := call[ops.PVFSlimResult](c, "pvf_stage_slim", everything); r.DeletedCount != 2 || r.ZombiesRemovedCount != 0 || r.StagedFiles != 4 {
		t.Errorf("pvf_stage_slim = %+v", r)
	}
	if r := call[ops.PVFSlimResult](c, "pvf_stage_slim", everything); r.DeletedCount != 0 || r.Deleted == nil || len(r.OpIDs) != 0 {
		t.Errorf("slimming a clean PVF = %+v", r)
	}
	if r := call[workspace.ValidationReport](c, "pvf_validate", nil); !r.OK {
		t.Errorf("pvf_validate = %+v", r)
	}
	if now, _ := os.ReadFile(e.PVF); !bytes.Equal(now, source) {
		t.Error("the source PVF was modified")
	}
}

func TestSlimClient(t *testing.T) {
	e := opstest.NewAssets(t)
	c := connectOpts(t, e.Config(), Options{Toolsets: []string{"all"}})
	r := call[ops.ClientAnalysis](c, "pvf_analyze_client", nil)
	if r.TotalClientNPKs != 3 || r.TotalClientIMGs != 4 || r.ReferencedCount != 2 || r.ReclaimableIMGsTotal != 2 || r.ReclaimableImages != nil ||
		len(r.ReclaimableNPKs) != 1 || !r.ReclaimableNPKs[0].Drop || r.ReclaimableNPKsTotal != 1 {
		t.Errorf("pvf_analyze_client = %+v", r)
	}
	if r.MissingTotal != 1 || r.MissingTemplates != 0 || r.MissingImages[0].Path != "sprite/item/lost.img" || !slices.Contains(r.MissingImages[0].Samples, opstest.BinaryAni) {
		t.Errorf("missing images = %+v", r.MissingImages)
	}
	if r := call[ops.ClientAnalysis](c, "pvf_analyze_client", args{"missing_only": true, "offset": 1}); r.MissingTotal != 1 || len(r.MissingImages) != 0 || r.ReclaimableNPKs != nil {
		t.Errorf("missing_only = %+v", r)
	}
	list := filepath.Join(e.Dir, "keep.txt")
	if err := os.WriteFile(list, []byte("sprite/unused/a.img\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := call[ops.ClientAnalysis](c, "pvf_analyze_client", args{"whitelist_path": list}); r.WhitelistedCount != 1 || r.ReclaimableIMGsTotal != 1 || r.ReclaimableNPKs[0].Drop {
		t.Errorf("with a whitelist = %+v", r)
	}
	if r := call[ops.ClientAnalysis](c, "pvf_analyze_client", args{"keep_prefixes": []string{"unused/"}}); r.ReclaimableIMGsTotal != 0 {
		t.Errorf("with a prefix = %+v", r)
	}
	c.callError("whitelist", "pvf_analyze_client", args{"whitelist_path": filepath.Join(e.Dir, "none.txt")})

	c.callError("output_dir", "pvf_export_client_slim", args{})
	c.callError("unknown export mode", "pvf_export_client_slim", args{"output_dir": "x", "mode": "x"})
	for _, dir := range []string{e.ImagePacks(), filepath.Join(e.ImagePacks(), "new")} {
		for _, mode := range []string{"slim", "patch"} {
			c.callError("inside the source", "pvf_export_client_slim", args{"output_dir": dir, "mode": mode})
		}
	}
	out := filepath.Join(e.Dir, "slim")
	want := call[slimming.ClientExportResult](c, "pvf_export_client_slim", args{"output_dir": out, "whitelist_path": list, "dry_run": true})
	if want.Mode != slimming.ExportSlim || want.CopiedNPKs != 2 || want.RepackedNPKs != 1 || want.Images != 3 {
		t.Errorf("dry-run export = %+v", want)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a dry run created the output directory")
	}
	got := call[slimming.ClientExportResult](c, "pvf_export_client_slim", args{"output_dir": out, "whitelist_path": list})
	if got.OutputBytes != want.OutputBytes || got.Files != 3 {
		t.Errorf("export = %+v, dry run %+v", got, want)
	}
	call[ops.InfoResult](c, "pvf_open", args{"client_dir": out})
	if r := call[ops.NPKListResult](c, "pvf_npk_list", args{"filter": "unused/"}); r.Total != 1 || r.Images[0].Path != "sprite/unused/a.img" {
		t.Errorf("exported client = %+v", r)
	}
}

func TestResources(t *testing.T) {
	c := connect(t, opstest.New(t).Config())
	var list struct{ Resources []resource }
	if err := json.Unmarshal(c.request("resources/list", nil).Result, &list); err != nil || len(list.Resources) != 3 {
		t.Fatalf("resources/list = %+v, %v", list, err)
	}
	call[ops.StageResult](c, "pvf_stage_patch_fields", args{"path": opstest.Axe, "patches": []args{{"section": "[name]", "strings": []string{"新斧"}}}})
	for uri, want := range map[string]string{"pvfforge://info": `"registries"`, "pvfforge://status": opstest.Axe, "pvfforge://diff": "+`新斧`"} {
		var res struct {
			Contents []struct{ URI, MimeType, Text string }
		}
		r := c.request("resources/read", args{"uri": uri})
		if err := json.Unmarshal(r.Result, &res); err != nil || len(res.Contents) != 1 || res.Contents[0].URI != uri || !strings.Contains(res.Contents[0].Text, want) {
			t.Errorf("%s = %s %+v", uri, r.Result, r.Error)
		}
	}
	if r := c.request("resources/read", args{"uri": "pvfforge://nope"}); r.Error == nil || r.Error.Code != codeResourceNotFound {
		t.Errorf("unknown resource = %+v", r)
	}
	if r := c.request("resources/templates/list", nil); !strings.Contains(string(r.Result), "[]") {
		t.Errorf("templates = %s", r.Result)
	}
}

func TestSharedSession(t *testing.T) {
	cfg := opstest.New(t).Config()
	a, b := connect(t, cfg), connect(t, cfg)
	patch := func(c *client, p, name string) {
		t.Helper()
		call[ops.StageResult](c, "pvf_stage_patch_fields", args{"path": p, "patches": []args{{"section": "[name]", "strings": []string{name}}}})
	}
	call[workspace.WorkspaceStatus](b, "pvf_status", nil)
	patch(a, opstest.Sword, "甲")
	if r := call[ops.ItemResult](b, "pvf_item_detail", args{"item": opstest.Sword}); r.Summary.Name != "甲" {
		t.Errorf("b does not see a's edit: %+v", r.Summary)
	}
	patch(b, opstest.Axe, "乙")
	patch(a, opstest.Potion, "丙")
	if s := call[workspace.WorkspaceStatus](b, "pvf_status", nil); len(s.Files) != 3 {
		t.Errorf("status = %+v", s)
	}
}

func TestRealAgentWorkflow(t *testing.T) {
	pvfPath, kbDir, clientDir := os.Getenv("PVFFORGE_TEST_PVF"), os.Getenv("PVFFORGE_TEST_KB"), os.Getenv("PVFFORGE_TEST_CLIENT_DIR")
	if pvfPath == "" {
		t.Skip("PVFFORGE_TEST_PVF not set")
	}
	before, err := os.Stat(pvfPath)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	c := connect(t, app.Config{})
	step := time.Now()
	lap := func(what string) {
		t.Logf("%-28s %v", what, time.Since(step).Round(time.Millisecond))
		step = time.Now()
	}

	c.request("initialize", args{"protocolVersion": "2025-03-26"})
	open := args{"pvf_path": pvfPath, "session_dir": filepath.Join(dir, "session")}
	if kbDir != "" {
		open["kb_dir"] = kbDir
	}
	if clientDir != "" {
		open["client_dir"] = clientDir
	}
	call[ops.InfoResult](c, "pvf_open", open)
	lap("pvf_open")
	info := call[ops.InfoResult](c, "pvf_info", nil)
	lap("pvf_info (index)")
	if info.FileCount < 100000 || info.Encoding != pvf.EncodingTW || info.Categories["equipment"] < 10000 {
		t.Fatalf("pvf_info = %+v", info)
	}

	if kbDir != "" {
		hits := call[ops.KBHits](c, "kb_search", args{"query": "装备 暴击率"})
		if len(hits.Hits) == 0 {
			t.Fatal("kb_search found nothing")
		}
		call[ops.KBRecord](c, "kb_show", args{"kb_id": hits.Hits[0].KBID})
		if r := call[ops.KBHits](c, "kb_field_help", args{"tag": "[minimum level]"}); len(r.Hits) == 0 {
			t.Error("kb_field_help found nothing")
		}
		if r := call[ops.NutResult](c, "kb_nut_api", args{"query": "攻击"}); len(r.Entries) == 0 {
			t.Error("kb_nut_api found nothing")
		}
		lap("kb_*")
	}

	src := call[ops.ItemResult](c, "pvf_item_detail", args{"item": 10018})
	if src.Summary.IconPath == "" {
		t.Fatalf("pvf_item_detail = %+v", src)
	}
	if r := call[index.SearchResult](c, "pvf_search", args{"query": "羊毛", "category": "equipment", "max_level": 30}); r.Total == 0 {
		t.Error("pvf_search found nothing")
	}
	lap("pvf_search, pvf_item_detail")
	if r := call[ops.RefsResult](c, "pvf_find_references", args{"target": 10018, "limit": 20}); len(r.Hits) == 0 {
		t.Error("pvf_find_references found nothing")
	}
	lap("pvf_find_references")
	if clientDir != "" {
		res := c.tool("pvf_read_icon", args{"item_path": src.Summary.Path})
		if res.IsError || res.Content[0].Type != "image" {
			t.Fatalf("pvf_read_icon = %+v", res.Content)
		}
		data, _ := base64.StdEncoding.DecodeString(res.Content[0].Data)
		if img, err := png.Decode(bytes.NewReader(data)); err != nil || img.Bounds().Dx() < 8 {
			t.Errorf("icon: %v", err)
		}
		t.Logf("icon: %s", res.Content[1].Text)
		lap("pvf_read_icon")
	}

	clone := call[workspace.CreateItemResult](c, "pvf_clone_item", args{"source": 10018, "name": "測試背心", "note": "agent test"})
	call[ops.StageResult](c, "pvf_stage_patch_fields", args{"path": clone.Path, "patches": []args{
		{"section": "[minimum level]", "ints": []int{33}}, {"section": "[rarity]", "ints": []int{4}},
	}})
	lap("clone and patch")
	if r := call[ops.DiffResult](c, "pvf_diff", nil); r.Total != 2 || len(r.Diffs[0].Codes)+len(r.Diffs[1].Codes) != 1 {
		t.Errorf("pvf_diff = %+v", r)
	}
	if r := call[workspace.ValidationReport](c, "pvf_validate", nil); !r.OK {
		t.Fatalf("pvf_validate = %+v", r)
	}
	lap("diff and validate")
	out := filepath.Join(dir, "Script_new.pvf")
	if r := call[workspace.RepackResult](c, "pvf_repack", args{"out_path": out}); r.FileCount != info.FileCount+1 {
		t.Errorf("pvf_repack = %+v", r)
	}
	lap("pvf_repack")
	if s := call[workspace.WorkspaceStatus](c, "pvf_rollback", args{"all": true}); !s.Clean {
		t.Errorf("pvf_rollback = %+v", s)
	}

	call[ops.InfoResult](c, "pvf_open", args{"pvf_path": out, "session_dir": filepath.Join(dir, "session2")})
	it := call[ops.ItemResult](c, "pvf_item_detail", args{"item": clone.Path}).Summary
	if it.Name != "測試背心" || it.MinLevel != 33 || it.Rarity != 4 || it.Code != clone.Code {
		t.Errorf("reopened clone = %+v", it)
	}
	lap("reopen and inspect")
	call[ops.InfoResult](c, "pvf_open", args{"pvf_path": pvfPath, "ref_pvf_path": out, "session_dir": filepath.Join(dir, "session3")})
	if r := call[index.ArchiveDiffSummary](c, "pvf_ref_diff", args{"path_prefix": "equipment/"}); r.AddedInRef != 1 || r.Modified != 1 {
		t.Errorf("pvf_ref_diff = %+v", r)
	}
	if r := call[workspace.PortResult](c, "pvf_ref_port", args{"item": clone.Path}); r.Code != clone.Code {
		t.Errorf("pvf_ref_port = %+v", r)
	}
	lap("ref diff and port")

	after, err := os.Stat(pvfPath)
	if err != nil || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("the source PVF was touched (%v)", err)
	}
}

func TestPackageTools(t *testing.T) {
	f := opstest.New(t)
	c := connect(t, f.Config())

	pkgPath := filepath.Join(f.Dir, "sword.pvfpkg.zip")
	exp := call[workspace.ExportPackageResult](c, "pvf_pkg_export", args{
		"items":    []any{opstest.Sword},
		"out_path": pkgPath,
		"author":   "tester",
	})
	if exp.OutPath != pkgPath || len(exp.Manifest.Entries) != 1 || exp.Manifest.Entries[0].Code != 10001 {
		t.Fatalf("pvf_pkg_export = %+v", exp)
	}

	ins := call[pvfpkg.InspectSummary](c, "pvf_pkg_inspect", args{"package_path": pkgPath})
	if ins.PVFFileCount != 1 || ins.EntryCount != 1 || ins.Manifest.Author != "tester" {
		t.Fatalf("pvf_pkg_inspect = %+v", ins)
	}

	dry := call[workspace.ImportPackageResult](c, "pvf_pkg_import", args{
		"package_path": pkgPath,
		"dry_run":      true,
	})
	if !dry.DryRun || len(dry.Entries) != 1 || !dry.Entries[0].CodeRemapped || !dry.Entries[0].PathRemapped {
		t.Fatalf("pvf_pkg_import dry_run = %+v", dry)
	}

	imp := call[workspace.ImportPackageResult](c, "pvf_pkg_import", args{
		"package_path": pkgPath,
	})
	if imp.OpID == "" || len(imp.Entries) != 1 || !imp.Entries[0].CodeRemapped {
		t.Fatalf("pvf_pkg_import = %+v", imp)
	}
	if v := call[workspace.ValidationReport](c, "pvf_validate", nil); !v.OK {
		t.Fatalf("pvf_validate after import = %+v", v)
	}
	if s := call[workspace.WorkspaceStatus](c, "pvf_rollback", args{"op_id": imp.OpID}); !s.Clean {
		t.Fatalf("expected clean after rollback, got %+v", s)
	}

	// Test package guide + loose folder scan -> pack -> import with auto_convert_zh!
	g := call[ops.GuideResult](c, "pvf_guide", args{"task": "散装"})
	if g.Task != "package" || !strings.Contains(g.Content, "pvf_pkg_from_loose") {
		t.Fatalf("pvf_guide(散装) = %+v", g)
	}
	looseDir := filepath.Join(f.Dir, "loose_mod")
	if err := os.MkdirAll(filepath.Join(looseDir, "equipment", "weapon"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(looseDir, "equipment", "weapon", "cn_sword.equ"),
		[]byte("[name]\r\n`无影剑`\r\n[rarity]\r\n4\r\n[minimum level]\r\n55\r\n[equipment type]\r\n`[weapon]`\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	scanned := call[ops.PkgFromLooseResult](c, "pvf_pkg_from_loose", args{"input_path": looseDir})
	if scanned.Mode != "scan" || scanned.Scan == nil || len(scanned.Scan.PVFFiles) != 1 {
		t.Fatalf("pvf_pkg_from_loose scan = %+v", scanned)
	}
	loosePkg := filepath.Join(f.Dir, "loose.pvfpkg.zip")
	packed := call[ops.PkgFromLooseResult](c, "pvf_pkg_from_loose", args{"input_path": looseDir, "out_path": loosePkg})
	if packed.Mode != "pack" || packed.Packed == nil || packed.Packed.OutPath != loosePkg {
		t.Fatalf("pvf_pkg_from_loose pack = %+v", packed)
	}
	impZH := call[workspace.ImportPackageResult](c, "pvf_pkg_import", args{"package_path": loosePkg, "auto_convert_zh": true})
	if impZH.ConvertedZHCount < 2 || impZH.OpID == "" {
		t.Fatalf("pvf_pkg_import auto_convert_zh = %+v", impZH)
	}
}
