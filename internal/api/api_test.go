package api_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"pvfforge/internal/api"
	"pvfforge/internal/app"
	"pvfforge/internal/mcp"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/mcp/ops/opstest"
)

type client struct {
	t      *testing.T
	base   string
	header http.Header
}

type response struct {
	status int
	header http.Header
	body   []byte
}

func session(t *testing.T, cfg app.Config) *ops.Session {
	t.Helper()
	svc := app.New(cfg, "")
	t.Cleanup(func() { svc.Close() })
	if err := svc.OpenFromConfig(); err != nil {
		t.Fatal(err)
	}
	return ops.NewSessionFromService(svc)
}

func start(t *testing.T, cfg app.Config, opts api.Options) *client {
	t.Helper()
	opts.Session, opts.Version = session(t, cfg), "1.2.3"
	srv := httptest.NewServer(api.Handler(opts))
	t.Cleanup(srv.Close)
	return &client{t: t, base: srv.URL, header: http.Header{}}
}

func (c *client) do(method, target string, body any) response {
	c.t.Helper()
	var r io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		r = strings.NewReader(b)
	default:
		data, err := json.Marshal(b)
		if err != nil {
			c.t.Fatal(err)
		}
		r = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, c.base+target, r)
	if err != nil {
		c.t.Fatal(err)
	}
	for k, v := range c.header {
		req.Header[k] = v
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return response{resp.StatusCode, resp.Header, data}
}

type obj = map[string]any
type list = []any

func q(pairs ...string) string {
	v := url.Values{}
	for i := 0; i < len(pairs); i += 2 {
		v.Set(pairs[i], pairs[i+1])
	}
	return "?" + v.Encode()
}

// v1 returns "data" of a successful request.
func (c *client) v1(method, target string, body any) any {
	c.t.Helper()
	r := c.do(method, "/api/v1"+target, body)
	var env struct {
		OK   bool
		Data any
	}
	if err := json.Unmarshal(r.body, &env); err != nil || r.status != 200 || !env.OK || env.Data == nil {
		c.t.Fatalf("%s %s: %d %s", method, target, r.status, r.body)
	}
	return env.Data
}

func (c *client) get(target string) any            { c.t.Helper(); return c.v1("GET", target, nil) }
func (c *client) post(target string, body any) any { c.t.Helper(); return c.v1("POST", target, body) }
func (c *client) want(target, path string, val any) {
	c.t.Helper()
	c.check(target, c.get(target), path, val)
}

// at follows a dot path such as items.0.name.
func at(v any, path string) any {
	for _, key := range strings.Split(path, ".") {
		switch x := v.(type) {
		case obj:
			v = x[key]
		case list:
			var i int
			if _, err := fmt.Sscan(key, &i); err != nil || i >= len(x) {
				return nil
			}
			v = x[i]
		default:
			return nil
		}
	}
	return v
}

func (c *client) check(what string, data any, path string, want any) {
	c.t.Helper()
	if n, ok := want.(int); ok {
		want = float64(n)
	}
	if got := at(data, path); !reflect.DeepEqual(got, want) {
		c.t.Errorf("%s: %s = %v, want %v\n%v", what, path, got, want, data)
	}
}

type failure struct {
	OK          bool
	Error, Code string
	Details     any
}

func (c *client) fails(status int, code, method, target string, body any) failure {
	c.t.Helper()
	r := c.do(method, "/api/v1"+target, body)
	var f failure
	if err := json.Unmarshal(r.body, &f); err != nil || r.status != status || f.Code != code || f.OK || f.Error == "" {
		c.t.Errorf("%s %s: %d %s, want %d %s", method, target, r.status, r.body, status, code)
	}
	return f
}

func (c *client) picture(target string) {
	c.t.Helper()
	r := c.do("GET", target, nil)
	if r.status != 200 || r.header.Get("Content-Type") != "image/png" || r.header.Get("Cache-Control") != "public, max-age=300" {
		c.t.Fatalf("%s: %d %v %.200s", target, r.status, r.header, r.body)
	}
	if _, err := png.Decode(bytes.NewReader(r.body)); err != nil {
		c.t.Errorf("%s: %v", target, err)
	}
}

func TestV1Read(t *testing.T) {
	c := start(t, opstest.New(t).Config(), api.Options{})
	c.want("/info", "file_count", 11)
	c.want("/files?prefix=equipment/&ext=.equ,.ani", "total", 2)
	c.want("/files?contains=SWORD", "paths", list{opstest.Sword})
	c.want("/files?limit=1&offset=1&ext=equ", "paths", list{opstest.Sword})
	c.want("/files?prefix=nothing/", "paths", list{})
	c.want("/file?max_lines=1&path=Equipment%5CWeapon%5Csword.equ", "text", "#PVF_File\r\n")
	c.want("/search"+q("q", "无影"), "items.0.path", opstest.Sword)
	c.want("/search?category=equipment&rarity=2", "items.0.path", opstest.Axe)
	c.want("/search?category=equipment&min_level=40&max_level=60&equip_type=weapon", "total", 1)
	c.want("/search"+q("tag", "[icon]", "tag_value", "sword"), "total", 1)
	c.want("/item?path="+opstest.Sword, "summary.code", 10001)
	c.want("/item?code=10001&category=equipment", "summary.path", opstest.Sword)
	c.want("/item?code=10003", "summary.path", opstest.Potion)
	c.want("/lookup?code=10001", "total", 2)
	c.want("/lookup?code=10001&category=monster", "items.0.path", opstest.Monster)
	c.want("/refs?target=10003&prefix=etc/", "hits.0.source_path", opstest.Shop)
	c.get("/deps?max_depth=2&path=" + opstest.Sword)
	c.want("/tree", "files", 11)
	c.want("/tree?prefix=Equipment/&depth=2", "nodes.0.path", "equipment/weapon")
	c.want("/tree?prefix=equipment&depth=2", "nodes.0.children.0.name", "axe.equ")
	c.want("/npk/list?filter=sword", "total", 1)
	c.want("/kb/search"+q("q", "暴击率"), "hits.0.kb_id", "doc_1")
	c.want("/kb/doc?id=doc_1", "kb_id", "doc_1")
	c.want("/kb/nut"+q("q", "坐标"), "entries.0.name", "sq_GetX")
	c.get("/kb/field" + q("q", "[minimum level]"))
	c.want("/staging/status", "clean", true)
	c.want("/staging/validate", "ok", true)

	c.fails(400, "bad_request", "GET", "/file", nil)
	c.fails(400, "bad_request", "GET", "/files?limit=ten", nil)
	c.fails(400, "bad_request", "GET", "/item", nil)
	c.fails(400, "bad_request", "GET", "/search?category=nope", nil)
	c.fails(404, "not_found", "GET", "/file?path=no/such.equ", nil)
	c.fails(404, "not_found", "GET", "/item?code=99999", nil)
	c.fails(404, "not_found", "GET", "/tree?prefix=no/such", nil)
	c.fails(404, "not_found", "GET", "/kb/doc?id=nope", nil)
	c.fails(404, "unknown_endpoint", "GET", "/nope", nil)
	c.fails(405, "method_not_allowed", "POST", "/files", nil)
	c.fails(405, "method_not_allowed", "GET", "/stage/edit", nil)
}

func TestV1Media(t *testing.T) {
	c := start(t, opstest.NewAssets(t).Config(), api.Options{})
	c.picture("/api/v1/icon?frame=1&path=item/sword.img")
	c.picture("/API/V1/Icon?file=" + opstest.Sword)
	c.picture("/api/v1/ani/frame?frame=1&path=" + opstest.BinaryAni)

	pic := c.get("/icon?path=item/sword.img&frame=1&format=base64")
	raw := c.do("GET", "/api/v1/icon?path=item/sword.img&frame=1", nil).body
	b64 := base64.StdEncoding.EncodeToString(raw)
	c.check("icon", pic, "base64", b64)
	c.check("icon", pic, "data_uri", "data:image/png;base64,"+b64)
	c.check("icon", pic, "width", 2)

	c.want("/ani?path="+opstest.BinaryAni, "frame_count", 3)
	c.want("/file/structured?kind=shop&path="+opstest.ItemShop, "kind", "shop")
	c.want("/file/structured?path="+opstest.GiftBox, "kind", "gift_box")
	if pvf := c.get("/slim/pvf?tier=all"); !strings.Contains(fmt.Sprint(pvf), opstest.OrphanSword) {
		t.Errorf("slim/pvf = %v", pvf)
	}
	c.get("/slim/client")

	c.fails(404, "not_found", "GET", "/icon?path=item/none.img", nil)
	c.fails(404, "not_found", "GET", "/icon?frame=99&path=item/sword.img", nil)
	c.fails(404, "not_found", "GET", "/ani/frame?frame=3&path="+opstest.BinaryAni, nil)
	c.fails(400, "bad_request", "GET", "/icon", nil)
	c.fails(400, "bad_request", "GET", "/icon?format=gif&path=item/sword.img", nil)
	c.fails(400, "bad_request", "GET", "/slim/client?whitelist=/no/such/file", nil)
}

func TestV1NotConfigured(t *testing.T) {
	cfg := opstest.New(t).Config()
	cfg.ClientDir = ""
	c := start(t, cfg, api.Options{})
	c.fails(409, "not_configured", "GET", "/icon?path=item/sword.img", nil)
}

func TestV1Staging(t *testing.T) {
	e := opstest.New(t)
	before, err := os.ReadFile(e.PVF)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var events []api.CallEvent
	c := start(t, e.Config(), api.Options{AllowRepack: true, OnCall: func(ev api.CallEvent) {
		mu.Lock()
		events = append(events, ev)
		mu.Unlock()
	}})
	last := func() api.CallEvent {
		mu.Lock()
		defer mu.Unlock()
		return events[len(events)-1]
	}

	c.post("/stage/edit", obj{"path": opstest.Script, "text": "local x = 3;\n", "note": "tune"})
	if ev := last(); !ev.Mutated || !ev.OK || ev.Endpoint != "/api/v1/stage/edit" || ev.Method != "POST" || ev.Status != 200 {
		t.Errorf("event = %+v", ev)
	}
	c.want("/file?path="+opstest.Script, "text", "local x = 3;\r\n")
	if ev := last(); ev.Mutated {
		t.Errorf("a read mutated: %+v", ev)
	}
	c.post("/stage/patch-fields", obj{"path": opstest.Potion, "patches": list{obj{"section": "[weight]", "ints": list{7}}}})
	clone := c.post("/stage/clone-item", obj{"source": 10001, "name": "新劍"})
	c.check("clone", clone, "code", 10004)
	c.want("/search"+q("q", "新劍"), "total", 1)
	c.check("create", c.post("/stage/create-item", obj{"registry": "stackable", "path": "box.stk", "script_text": "#PVF_File\n[name]\n`禮盒`\n"}), "path", "stackable/box.stk")
	c.check("batch", c.post("/stage/batch", obj{"query": obj{"registry": "equipment"}, "dry_run": true,
		"patches": list{obj{"section": "[weight]", "ints": list{1}}}}), "changed_count", 3)
	if last().Mutated {
		t.Error("a dry run mutated")
	}
	c.post("/stage/patch-lst", obj{"lst_path": "equipment", "ops": list{obj{"action": "delete", "code": 10002}}})
	c.post("/stage/delete", obj{"path": opstest.Axe})
	c.want("/staging/diff?path="+opstest.Script, "total", 1)
	c.want("/staging/validate", "ok", true)

	out := filepath.Join(e.Dir, "Out.pvf")
	c.post("/repack", obj{"out_path": out})
	if _, err := os.Stat(out); err != nil {
		t.Error(err)
	}
	c.fails(400, "bad_request", "POST", "/repack", obj{"out_path": "relative.pvf"})
	c.fails(409, "destination_refused", "POST", "/repack", obj{"out_path": out})
	c.fails(409, "destination_refused", "POST", "/repack", obj{"out_path": e.PVF, "overwrite": true})
	if after, err := os.ReadFile(e.PVF); err != nil || !bytes.Equal(before, after) {
		t.Error("the source PVF changed")
	}

	c.check("rollback", c.post("/staging/rollback", obj{"all": true}), "clean", true)
	c.want("/staging/diff", "total", 0)

	c.fails(400, "bad_request", "POST", "/stage/edit", "{")
	c.fails(400, "bad_request", "POST", "/stage/edit", obj{"path": opstest.Script})
	c.fails(400, "bad_request", "POST", "/stage/edit", obj{"path": opstest.Script, "text": "x", "typo": 1})
	c.fails(404, "not_found", "POST", "/stage/delete", obj{"path": "no/such.equ"})
	if ev := last(); ev.OK || ev.Err == "" || ev.Status != 404 {
		t.Errorf("event = %+v", ev)
	}
}

func TestV1Guards(t *testing.T) {
	c := start(t, opstest.New(t).Config(), api.Options{})
	bad := c.fails(422, "compile_error", "POST", "/stage/edit", obj{"path": opstest.Axe, "text": "#PVF_File\r\n[name]\r\nunquoted\r\n"})
	if bad.Details == nil {
		t.Errorf("compile error has no details: %+v", bad)
	}

	r := c.do("POST", "/api/v1/stage/edit", obj{"path": opstest.Sword, "text": "#PVF_File\r\n[name]\r\n`x`\r\n"})
	var guard failure
	if err := json.Unmarshal(r.body, &guard); err != nil || r.status != 422 {
		t.Fatalf("dropping sections: %d %s", r.status, r.body)
	}
	if at(guard.Details, "code") != guard.Code || len(at(guard.Details, "dropped_sections").(list)) == 0 {
		t.Errorf("guard = %+v", guard)
	}
	c.want("/staging/status", "clean", true)

	if ack, _ := at(guard.Details, "ack").(string); ack != "" {
		c.post("/stage/edit", obj{"path": opstest.Sword, "text": "#PVF_File\r\n[name]\r\n`x`\r\n", "ack": ack})
	}
}

func TestAccess(t *testing.T) {
	const token = "s3cret"
	c := start(t, opstest.New(t).Config(), api.Options{Token: token, ReadOnly: true, AllowRepack: true})
	if r := c.do("GET", "/api/v1/openapi.json", nil); r.status != 200 {
		t.Errorf("openapi.json needs a token: %d", r.status)
	}
	edit := obj{"path": opstest.Script, "text": "x"}
	for _, h := range []http.Header{{}, {"Authorization": {"Bearer wrong"}}, {"Authorization": {token}}, {"X-Api-Key": {token + "x"}}} {
		c.header = h
		c.fails(401, "unauthorized", "GET", "/info", nil)
		c.fails(401, "unauthorized", "POST", "/stage/edit", edit)
		if r := c.do("GET", "/Api/PvfUtiltiy/getVersion", nil); r.status != 401 {
			t.Errorf("compat with %v: %d", h, r.status)
		}
	}
	for _, h := range []http.Header{{"Authorization": {"bearer " + token}}, {"X-Api-Key": {token}}} {
		c.header = h
		c.get("/info")
		c.compat("GET", "getVersion", nil)
		for _, p := range []string{"edit", "patch-fields", "patch-lst", "delete", "create-item", "clone-item", "fork-asset", "batch"} {
			c.fails(403, "read_only", "POST", "/stage/"+p, edit)
		}
		c.fails(403, "read_only", "POST", "/staging/rollback", obj{"all": true})
		c.fails(403, "read_only", "POST", "/repack", obj{"out_path": "/x.pvf"})
		for _, a := range []string{"POST ImportFile", "POST ImportFiles", "GET DeleteFile", "POST DeleteFile", "POST DeleteFiles", "GET SaveAsPvfFile"} {
			method, name, _ := strings.Cut(a, " ")
			if r := c.do(method, "/api/pvfutility/"+name+"?filePath="+opstest.Script, nil); r.status != 403 || !strings.Contains(string(r.body), `"IsError":true`) {
				t.Errorf("read-only %s: %d %s", a, r.status, r.body)
			}
		}
	}
	c.want("/staging/status", "clean", true)
}

func TestRepackGateAndCrossSite(t *testing.T) {
	e := opstest.New(t)
	c := start(t, e.Config(), api.Options{})
	out := filepath.Join(e.Dir, "Out.pvf")
	c.fails(403, "repack_disabled", "POST", "/repack", obj{"out_path": out})
	if r := c.do("GET", "/Api/PvfUtiltiy/SaveAsPvfFile"+q("filePath", out), nil); r.status != 403 {
		t.Errorf("SaveAsPvfFile: %d %s", r.status, r.body)
	}
	c.header.Set("Sec-Fetch-Site", "cross-site")
	if r := c.do("GET", "/Api/PvfUtiltiy/DeleteFile?filePath="+opstest.Script, nil); r.status != 403 {
		t.Errorf("cross-site DeleteFile: %d %s", r.status, r.body)
	}
}

func TestOpenAPI(t *testing.T) {
	c := start(t, opstest.New(t).Config(), api.Options{})
	r := c.do("GET", "/api/v1/openapi.json", nil)
	var doc obj
	if err := json.Unmarshal(r.body, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["openapi"] != "3.1.0" || at(doc, "info.title") == nil || doc["info"].(obj)["version"] != "1.2.3" {
		t.Errorf("openapi %v, info %v", doc["openapi"], doc["info"])
	}

	paths := doc["paths"].(obj)
	for _, p := range strings.Fields(`info openapi.json files file file/structured search item lookup refs deps tree icon npk/list ani ani/frame
		kb/search kb/doc kb/nut kb/field staging/status staging/diff staging/validate stage/edit stage/patch-fields stage/patch-lst stage/delete
		stage/create-item stage/clone-item stage/batch staging/rollback repack slim/pvf slim/client`) {
		if paths["/api/v1/"+p] == nil && paths["/"+p] == nil {
			t.Errorf("%s is not documented", p)
		}
	}
	ids := map[string]bool{}
	for p, item := range paths {
		for method, v := range item.(obj) {
			op := v.(obj)
			id, _ := op["operationId"].(string)
			if id == "" || ids[id] || op["summary"] == "" || op["responses"].(obj)["200"] == nil {
				t.Errorf("%s %s = %v", method, p, op)
			}
			ids[id] = true
		}
	}

	// Every reference resolves.
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case obj:
			if ref, ok := x["$ref"].(string); ok {
				var target any = doc
				for _, key := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
					m, _ := target.(obj)
					target = m[key]
				}
				if target == nil {
					t.Errorf("dangling %s", ref)
				}
			}
			for _, child := range x {
				walk(child)
			}
		case list:
			for _, child := range x {
				walk(child)
			}
		}
	}
	walk(doc)
}

type compatEnvelope struct {
	Data    any
	IsError bool
	Msg     *string
	ErrorId int
}

func (c *client) rawCompat(method, target string, body any) compatEnvelope {
	c.t.Helper()
	r := c.do(method, "/Api/PvfUtiltiy/"+target, body)
	var env compatEnvelope
	dec := json.NewDecoder(bytes.NewReader(r.body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&env); err != nil || r.status != 200 {
		c.t.Fatalf("%s: %d %s", target, r.status, r.body)
	}
	return env
}

func (c *client) compat(method, target string, body any) any {
	c.t.Helper()
	env := c.rawCompat(method, target, body)
	if env.IsError || env.ErrorId != 0 {
		c.t.Fatalf("%s: %+v %s", target, env, *env.Msg)
	}
	return env.Data
}

func (c *client) compatFails(method, target string, body any, msg string) compatEnvelope {
	c.t.Helper()
	env := c.rawCompat(method, target, body)
	if !env.IsError || env.ErrorId != 1 || env.Msg == nil || !strings.Contains(*env.Msg, msg) {
		c.t.Errorf("%s: %+v, want an error with %q", target, env, msg)
	}
	return env
}

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %#v\nwant %#v", what, got, want)
	}
}

func TestCompatShape(t *testing.T) {
	c := start(t, opstest.New(t).Config(), api.Options{})
	for _, p := range []string{"/Api/PvfUtiltiy/getVersion", "/Api/PvfUtility/GetVersion", "/api/pvfutiltiy/GETVERSION", "/api/pvfutility/getversion/"} {
		r := c.do("GET", p, nil)
		if got := strings.TrimSpace(string(r.body)); r.status != 200 || got != `{"Data":"2023.3.9.1","IsError":false,"Msg":null,"ErrorId":0}` {
			t.Errorf("%s: %d %s", p, r.status, got)
		}
	}
	r := c.do("GET", "/Api/PvfUtiltiy/FileIsExists?filePath=no/such", nil)
	if got := strings.TrimSpace(string(r.body)); got != `{"Data":null,"IsError":true,"Msg":"文件不存在","ErrorId":1}` {
		t.Errorf("FileIsExists: %s", got)
	}
	if r := c.do("GET", "/Api/PvfUtiltiy/nope", nil); r.status != 404 {
		t.Errorf("unknown action: %d", r.status)
	}
	if r := c.do("GET", "/Api/PvfUtiltiy/SearchPvf", nil); r.status != 405 {
		t.Errorf("GET SearchPvf: %d", r.status)
	}
}

func TestCompatRead(t *testing.T) {
	e := opstest.New(t)
	c := start(t, e.Config(), api.Options{})
	get := func(target string) any { t.Helper(); return c.compat("GET", target, nil) }

	equal(t, "GetPvfPackFilePath", get("GetPvfPackFilePath"), e.PVF)
	equal(t, "getPvfRootDirectory", get("getPvfRootDirectory"), list{"equipment", "etc", "monster", "sprite", "sqr", "stackable"})
	lst := get("GetAllLstFileList").(list)
	if len(lst) != 3 || !slices.Contains(lst, any("equipment/equipment.lst")) {
		t.Errorf("GetAllLstFileList = %v", lst)
	}
	equal(t, "GetFileList 1", get("GetFileList?dirName=equipment&returnType=1&fileType=.equ"), list{opstest.Axe, opstest.Sword})
	equal(t, "GetFileList 0", get("getfilelist?DIRNAME=Equipment/&fileType=equ&returnType=0"), opstest.Axe+"\r\n"+opstest.Sword)
	equal(t, "GetFileList boundary", get("GetFileList?dirName=equip&returnType=1"), list{})
	if all := get("GetFileList?returnType=1").(list); len(all) != 11 {
		t.Errorf("GetFileList of everything = %v", all)
	}
	c.compatFails("GET", "GetFileList?returnType=7", nil, "returnType")

	get("FileIsExists?filePath=" + opstest.Sword)
	get("folderExists?filePath=equipment/weapon/")
	c.compatFails("GET", "folderExists?filePath=equipment/weap", nil, "文件不存在")

	text := get("GetFileContent?useCompatibleDecompiler=false&encodingType=TW&filePath=" + opstest.Sword).(string)
	if !strings.HasPrefix(text, "#PVF_File\r\n") || !strings.Contains(text, "`無影劍`") {
		t.Errorf("GetFileContent = %q", text)
	}
	for _, enc := range []string{"", "null", "CN", "UTF8"} {
		if got := get("GetFileContent?encodingType=" + enc + "&filePath=" + opstest.Script); got != "// item 10001\r\nlocal x = 1;\r\n" {
			t.Errorf("GetFileContent %s = %q", enc, got)
		}
	}
	c.compatFails("GET", "GetFileContent?encodingType=EBCDIC&filePath="+opstest.Script, nil, "encodingType")
	c.compatFails("GET", "GetFileContent?filePath=no/such", nil, "文件不存在")
	c.compatFails("GET", "GetFileContent", nil, "filePath")

	env := c.rawCompat("POST", "GetFileContents", obj{"FileList": list{opstest.Sword, "no/such"}, "UseCompatibleDecompiler": true, "EncodingType": nil})
	equal(t, "GetFileContents", env.Data, obj{"FileContentData": obj{opstest.Sword: text}})
	if env.IsError || env.Msg == nil || !strings.Contains(*env.Msg, "no/such") {
		t.Errorf("GetFileContents = %+v", env)
	}

	equal(t, "GetItemInfo", get("GetItemInfo?filePath="+opstest.Sword), obj{"ItemName": "無影劍", "ItemCode": 10001.0})
	equal(t, "GetItemInfos", c.compat("POST", "GetItemInfos", list{opstest.Axe}), obj{opstest.Axe: obj{"ItemName": "巨斧", "ItemCode": 10002.0}})
	sword := obj{"FilePath": opstest.Sword, "ItemName": "無影劍"}
	for _, names := range []string{"", "equipment", "stackable,equipment", "equipment/equipment.lst"} {
		equal(t, "ItemCodeToFileInfo "+names, get("ItemCodeToFileInfo?itemCode=10001&lstNames="+names), sword)
	}
	equal(t, "ItemCodeToFileInfo monster", at(get("ItemCodeToFileInfo?itemCode=10001&lstNames=monster"), "FilePath"), opstest.Monster)
	c.compatFails("GET", "ItemCodeToFileInfo?itemCode=5&lstNames=equipment", nil, "5")
	c.compatFails("GET", "ItemCodeToFileInfo?itemCode=x", nil, "itemCode")
	c.compatFails("GET", "ItemCodeToFileInfo?itemCode=10001&lstNames=nope", nil, "nope")
	equal(t, "ItemCodesToFileInfos", c.compat("POST", "ItemCodesToFileInfos", obj{"lstNames": list{"equipment"}, "ItemCodes": list{10001, 5}}),
		obj{"Infos": obj{"10001": sword}})
	equal(t, "FileListToLstRows", c.compat("POST", "FileListToLstRows", list{opstest.Sword, opstest.Potion, opstest.Script}),
		obj{"equipment/equipment.lst": obj{"10001": "weapon/sword.equ"}, "stackable/stackable.lst": obj{"10003": "potion.stk"}})
	info := get("getLstFileInfo?filePath=equipment/equipment.lst").(obj)
	equal(t, "getLstFileInfo", info["10001"], obj{
		"PathHeader": "equipment", "ItemPath": "weapon/sword.equ", "FullPath": opstest.Sword, "ItemName": "無影劍", "ItemCode": 10001.0,
	})
	c.compatFails("GET", "getLstFileInfo?filePath="+opstest.Sword, nil, "lst")
	if table := get("getStringTable").(list); !slices.Contains(table, any("無影劍")) {
		t.Errorf("getStringTable = %v", table)
	}

	icon := base64.StdEncoding.EncodeToString(c.do("GET", "/api/v1/icon?file="+opstest.Sword, nil).body)
	equal(t, "getFileIcon", get("getFileIcon?filePath="+opstest.Sword), "data:image/png;base64,"+icon)
	equal(t, "filesToIconBase64", c.compat("POST", "filesToIconBase64", list{opstest.Sword, opstest.Axe}), obj{opstest.Sword: icon})
	c.compatFails("POST", "GetItemInfos", "{", "JSON")
}

func TestCompatFileData(t *testing.T) {
	c := start(t, opstest.NewAssets(t).Config(), api.Options{})
	c.compat("POST", "ImportFile?filePath=etc/tree.etc", "#PVF_File\r\n[outer]\r\n1\t2.5\r\n[inner]\r\n`text`\r\n[/inner]\r\n[open]\r\n3\r\n[/outer]\r\n[last]\r\n<7::key`連結`>\r\n")
	section := func(name string, closed bool, children ...any) obj {
		return obj{"SectionName": name, "IsSection": true, "HasEndSection": closed, "DataType": 5.0, "Value": nil, "Children": append(list{}, children...)}
	}
	value := func(typ float64, v string) obj {
		return obj{"SectionName": nil, "IsSection": false, "HasEndSection": false, "DataType": typ, "Value": v, "Children": list{}}
	}
	got := c.compat("GET", "getFileData?filePath=etc/tree.etc", nil).(list)
	if len(got) != 2 {
		t.Fatalf("getFileData = %v", got)
	}
	equal(t, "getFileData", got[0], section("[outer]", true, value(2, "1"), value(4, "2.5"),
		section("[inner]", true, value(7, "`text`")), section("[open]", false, value(2, "3"))))
	link := at(got, "1.Children").(list)
	if len(link) != 1 || at(link, "0.DataType") != 10.0 || !strings.HasPrefix(at(link, "0.Value").(string), "<7::key`") {
		t.Errorf("string link = %v", link)
	}
	c.compatFails("GET", "getFileData?filePath="+opstest.Script, nil, "脚本")

	if text := c.compat("GET", "GetFileContent?filePath="+opstest.BinaryAni, nil).(string); !strings.Contains(text, "[FRAME MAX]") {
		t.Errorf("animation = %q", text)
	}
}

func TestCompatSearch(t *testing.T) {
	c := start(t, opstest.New(t).Config(), api.Options{})
	for _, tc := range []struct {
		req  obj
		want list
	}{
		{obj{"Keyword": "SWORD", "Type": 0}, list{opstest.Sword}},
		{obj{"Keyword": "s", "Type": 0, "IsStartMatch": true, "SearchFolder": "equipment"}, list{opstest.Sword}},
		{obj{"Keyword": `^(axe|slime)\.`, "Type": 0, "UseRegularExpression": true}, list{opstest.Axe, opstest.Monster}},
		{obj{"Keyword": "無影"}, list{opstest.Sword}},
		{obj{"Keyword": "影劍", "Type": 1, "IsStartMatch": true}, list{}},
		{obj{"Keyword": "無影", "Type": 1, "IsStartMatch": true}, list{opstest.Sword}},
		{obj{"Keyword": `\b100(01|03)\b`, "Type": 1, "UseRegularExpression": true, "FileTypesString": ".shp;.nut"}, list{opstest.Shop, opstest.Script}},
		{obj{"Keyword": "[name]", "SearchFolder": "stackable/", "FileTypesString": "stk"}, list{opstest.Potion}},
		{obj{"Keyword": "nowhere to be found"}, list{}},
	} {
		equal(t, fmt.Sprint(tc.req), c.compat("POST", "SearchPvf", tc.req), tc.want)
	}
	c.compatFails("POST", "SearchPvf", obj{"Keyword": "(", "UseRegularExpression": true}, "正则")
	c.compatFails("POST", "SearchPvf", obj{"Keyword": ""}, "Keyword")
}

func TestCompatWrite(t *testing.T) {
	e := opstest.New(t)
	before, err := os.ReadFile(e.PVF)
	if err != nil {
		t.Fatal(err)
	}
	c := start(t, e.Config(), api.Options{AllowRepack: true})
	read := func(p string) any { t.Helper(); return c.compat("GET", "GetFileContent?filePath="+p, nil) }

	c.compat("POST", "ImportFile?filePath="+opstest.Script, "local raw = 1;\r\n")
	equal(t, "raw import", read(opstest.Script), "local raw = 1;\r\n")
	quoted, _ := json.Marshal("local quoted = \"中\";\r\n")
	c.compat("POST", "ImportFile?filePath="+opstest.Script, string(quoted))
	equal(t, "quoted import", read(opstest.Script), "local quoted = \"中\";\r\n")
	c.compatFails("POST", "ImportFile?filePath="+opstest.Axe, "#PVF_File\r\n[name]\r\n`open\r\n", "")
	c.compatFails("POST", "ImportFile?filePath="+opstest.Axe, "", "空")
	c.compatFails("POST", "ImportFile", "x", "filePath")

	equal(t, "ImportFiles", c.compat("POST", "ImportFiles", list{
		obj{"FilePath": "sqr/b.nut", "FileContent": "b"}, obj{"FilePath": "etc/new.etc", "FileContent": "#PVF_File\r\n[x]\r\n1\r\n"},
	}), list{})
	c.compat("GET", "FileIsExists?filePath=etc/new.etc", nil)
	c.compatFails("POST", "ImportFiles", list{
		obj{"FilePath": "sqr/c.nut", "FileContent": "c"}, obj{"FilePath": opstest.Axe, "FileContent": "#PVF_File\r\n`open\r\n"},
	}, "未导入")
	c.compatFails("GET", "FileIsExists?filePath=sqr/c.nut", nil, "文件不存在")
	equal(t, "ImportFiles []", c.compat("POST", "ImportFiles", list{}), list{})

	c.compat("GET", "DeleteFile?filePath=sqr/b.nut", nil)
	c.compatFails("POST", "DeleteFile?filePath=sqr/b.nut", nil, "文件不存在")
	equal(t, "DeleteFiles", c.compat("POST", "DeleteFiles", list{"etc/new.etc", "no/such"}), list{"no/such"})
	c.compatFails("GET", "FileIsExists?filePath=etc/new.etc", nil, "文件不存在")
	c.want("/staging/status", "clean", false)

	out := filepath.Join(e.Dir, "Saved.pvf")
	c.compat("GET", "SaveAsPvfFile"+q("filePath", out), nil)
	c.compat("GET", "SaveAsPvfFile"+q("filePath", out), nil)
	c.compatFails("GET", "SaveAsPvfFile?filePath=saved.pvf", nil, "绝对路径")
	c.compatFails("GET", "SaveAsPvfFile"+q("filePath", e.PVF), nil, "")
	if after, err := os.ReadFile(e.PVF); err != nil || !bytes.Equal(before, after) {
		t.Error("the source PVF changed")
	}
	saved := opstest.Env{PVF: out, Session: filepath.Join(e.Dir, "session2")}
	again := start(t, saved.Config(), api.Options{})
	equal(t, "saved script", again.compat("GET", "GetFileContent?filePath="+opstest.Script, nil), "local quoted = \"中\";\r\n")
}

type bridge struct {
	mu      sync.Mutex
	focused []string
}

func (b *bridge) ActiveFile() string      { return opstest.Sword }
func (b *bridge) SelectedFiles() []string { return []string{opstest.Axe, opstest.Potion} }
func (b *bridge) FocusFile(p string, open bool) {
	b.mu.Lock()
	b.focused = append(b.focused, fmt.Sprint(p, " ", open))
	b.mu.Unlock()
}

func TestCompatUI(t *testing.T) {
	cfg := opstest.New(t).Config()
	c := start(t, cfg, api.Options{})
	for _, a := range []string{"GetActiveDocumentFilePath", "GetTreeListFocusedFilePath", "GetSearchPanelTreeListFocusedFilePath"} {
		equal(t, a, c.compat("GET", a, nil), "")
	}
	for _, a := range []string{"GetTreeSelectedFiles", "GetSearchPanelSelectedFiles"} {
		equal(t, a, c.compat("GET", a, nil), list{})
	}
	equal(t, "goToTreeListNode", c.compat("GET", "goToTreeListNode?filePath="+opstest.Sword, nil), "")

	b := &bridge{}
	cfg = opstest.New(t).Config()
	c = start(t, cfg, api.Options{UIBridge: b})
	equal(t, "active", c.compat("GET", "GetActiveDocumentFilePath", nil), opstest.Sword)
	equal(t, "focused", c.compat("GET", "GetTreeListFocusedFilePath", nil), opstest.Axe)
	equal(t, "selected", c.compat("GET", "GetTreeSelectedFiles", nil), list{opstest.Axe, opstest.Potion})
	c.compat("GET", "goToTreeListNode?openTextDocument=true&filePath="+opstest.Sword, nil)
	c.compat("GET", "goToTreeListNode?filePath="+opstest.Axe, nil)
	c.compatFails("GET", "goToTreeListNode?filePath=no/such", nil, "文件不存在")
	equal(t, "FocusFile", b.focused, []string{opstest.Sword + " true", opstest.Axe + " false"})
}

// REST, pvfUtility and MCP requests share a server and a session.
func TestSharedServer(t *testing.T) {
	ses := session(t, opstest.New(t).Config())
	hs := mcp.NewHTTPServer(mcp.NewServer(ses, mcp.Options{Version: "test"}))
	hs.SetExtraHandler(api.Handler(api.Options{Session: ses, CallMu: hs.CallMutex()}))
	if err := hs.Start(0); err != nil {
		t.Fatal(err)
	}
	defer hs.Stop()

	var wg sync.WaitGroup
	fetch := func(method, target, body, want string) {
		wg.Go(func() {
			req, _ := http.NewRequest(method, hs.BaseURL()+target, strings.NewReader(body))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			defer resp.Body.Close()
			data, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != 200 || !strings.Contains(string(data), want) {
				t.Errorf("%s %s: %d %.300s", method, target, resp.StatusCode, data)
			}
		})
	}
	for i := range 12 {
		p := fmt.Sprintf("sqr/n%d.nut", i)
		fetch("GET", "/api/v1/search?q=10001", "", opstest.Sword)
		fetch("POST", "/api/v1/stage/edit", fmt.Sprintf(`{"path":%q,"text":"x"}`, p), `"ok":true`)
		fetch("POST", "/Api/PvfUtiltiy/SearchPvf", `{"Keyword":"10001"}`, opstest.Shop)
		fetch("POST", "/Api/PvfUtiltiy/ImportFile?filePath=etc/"+fmt.Sprint(i)+".etc", "#PVF_File\r\n[name]\r\n`n`\r\n", `"IsError":false`)
		fetch("POST", "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"pvf_status","arguments":{}}}`, "base_path")
		fetch("POST", "/mcp", fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"pvf_stage_edit","arguments":{"path":"sqr/m%d.nut","text":"y"}}}`, i), "op-")
	}
	wg.Wait()
	ws, err := ses.Workspace()
	if err != nil {
		t.Fatal(err)
	}
	if n := len(ws.History()); n != 36 {
		t.Errorf("%d operations, want 36", n)
	}
}
