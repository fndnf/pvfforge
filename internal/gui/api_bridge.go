package gui

import (
	"fmt"
	"strings"
	"time"

	"pvfforge/internal/api"
	"pvfforge/internal/mcp"
	"pvfforge/internal/pvf"
)

// apiBridge lets HTTP clients see and move the selection. Signals belong to the UI thread, so every method runs there.
type apiBridge struct{ a *App }

var _ api.UIBridge = apiBridge{}

// Stopping the server blocks the UI thread for at most 2 seconds; a waiting request gives up before that.
const bridgeTimeout = 1500 * time.Millisecond

func onUI[T any](a *App, fn func() T) T {
	done := make(chan T, 1)
	a.c.Post(func() { done <- fn() })
	select {
	case v := <-done:
		return v
	case <-time.After(bridgeTimeout):
		var none T
		return none
	}
}

func (b apiBridge) ActiveFile() string {
	return onUI(b.a, func() string {
		if d := b.a.browse.cur.Peek(); d != nil {
			return d.path
		}
		return ""
	})
}

func (b apiBridge) SelectedFiles() []string {
	return onUI(b.a, func() []string {
		br := &b.a.browse
		sel := rowPath(br.selRow.Peek())
		if br.mode.Peek() == modeTree {
			sel = br.selNode.Peek()
		}
		if sel == "" || strings.HasSuffix(sel, "/") {
			return nil
		}
		return []string{sel}
	})
}

func (b apiBridge) FocusFile(path string, openDoc bool) {
	b.a.c.Post(func() {
		if openDoc {
			b.a.jumpToBrowsePath(path)
		} else {
			b.a.revealFolder(path)
		}
	})
}

// revealFolder shows the folder of a file in the tree and leaves the open document alone.
func (a *App) revealFolder(pvfPath string) {
	b := &a.browse
	folder := ""
	for i, r := range pvf.NormalizePath(pvfPath) {
		if r == '/' {
			folder = pvf.NormalizePath(pvfPath)[:i+1]
			b.expanded.Add(folder)
		}
	}
	a.page.Set(pageBrowse)
	b.treeQuery.Set("")
	b.mode.Set(modeTree)
	b.selNode.Set(folder)
}

func (a *App) logAPICall(ev api.CallEvent) {
	a.c.Post(func() {
		a.mcp.log(mcp.CallLog{Time: ev.Time, Tool: ev.Method + " " + ev.Endpoint, Duration: ev.Duration, OK: ev.OK, Err: ev.Err})
		if ev.Mutated {
			a.onExternalMCPMutation(ev.Endpoint)
		}
	})
}

func (a *App) apiBaseURL() string { return strings.TrimSuffix(a.mcpHTTPURL(), "/mcp") }

func (a *App) apiCurlExample() string {
	auth := ""
	if tok := strings.TrimSpace(a.mcp.token.Get()); tok != "" {
		auth = fmt.Sprintf(` -H "Authorization: Bearer %s"`, tok)
	}
	return strings.NewReplacer("BASE", a.apiBaseURL(), "AUTH", auth).Replace(`# 搜索物品（名称、路径或代码）
curlAUTH "BASE/api/v1/search?q=10001&category=equipment&limit=5"

# 渲染客户端图标为 PNG
curlAUTH -o icon.png "BASE/api/v1/icon?path=item/weapon/swordman/sswd.img&frame=0"

# 完整接口定义（OpenAPI 3.1）
curlAUTH "BASE/api/v1/openapi.json"

# pvfUtility 兼容接口：现有插件只需改 IP 与端口
curlAUTH "BASE/Api/PvfUtiltiy/getVersion"`)
}

func (a *App) apiPythonExample() string {
	tok := strings.TrimSpace(a.mcp.token.Get())
	if tok == "" {
		return strings.ReplaceAll(`import json
from urllib.parse import urlencode
from urllib.request import urlopen

BASE = "BASE_URL"

def get(endpoint, **params):
    return urlopen(f"{BASE}{endpoint}?{urlencode(params)}").read()

for item in json.loads(get("/api/v1/search", q="无影剑", limit=5))["data"]["items"]:
    print(item["code"], item["name"], item["path"])

with open("icon.png", "wb") as f:
    f.write(get("/api/v1/icon", path="item/weapon/swordman/sswd.img", frame=0))

print(len(json.loads(get("/api/v1/openapi.json"))["paths"]), "endpoints")
print(json.loads(get("/Api/PvfUtiltiy/getVersion"))["Data"])`, "BASE_URL", a.apiBaseURL())
	}
	return strings.NewReplacer("BASE_URL", a.apiBaseURL(), "TOKEN_VAL", tok).Replace(`import json
from urllib.parse import urlencode
from urllib.request import Request, urlopen

BASE = "BASE_URL"
HEADERS = {"Authorization": "Bearer TOKEN_VAL"}

def get(endpoint, **params):
    req = Request(f"{BASE}{endpoint}?{urlencode(params)}", headers=HEADERS)
    return urlopen(req).read()

for item in json.loads(get("/api/v1/search", q="无影剑", limit=5))["data"]["items"]:
    print(item["code"], item["name"], item["path"])

with open("icon.png", "wb") as f:
    f.write(get("/api/v1/icon", path="item/weapon/swordman/sswd.img", frame=0))

print(len(json.loads(get("/api/v1/openapi.json"))["paths"]), "endpoints")
print(json.loads(get("/Api/PvfUtiltiy/getVersion"))["Data"])`)
}
