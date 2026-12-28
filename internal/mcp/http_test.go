package mcp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"pvfforge/internal/app"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/mcp/ops/opstest"
)

func TestHTTPMCPSharedServiceAndCallbacks(t *testing.T) {
	fx := opstest.New(t)
	svc := app.New(fx.Config(), "")
	defer svc.Close()
	if err := svc.OpenFromConfig(); err != nil {
		t.Fatalf("OpenFromConfig: %v", err)
	}

	var mu sync.Mutex
	var logs []CallLog
	ses := ops.NewSessionFromService(svc)
	srv := NewServer(ses, Options{
		Version: "test",
		OnToolCall: func(c CallLog) {
			mu.Lock()
			logs = append(logs, c)
			mu.Unlock()
		},
	})

	hs := NewHTTPServer(srv)
	if err := hs.Start(0); err != nil {
		t.Fatalf("Start HTTP MCP: %v", err)
	}
	defer hs.Stop()

	endpoint := hs.Endpoint()
	if !strings.HasPrefix(endpoint, "http://127.0.0.1:") || !strings.HasSuffix(endpoint, "/mcp") {
		t.Fatalf("unexpected endpoint: %q", endpoint)
	}

	resp, err := http.Get(endpoint)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /mcp failed: err=%v status=%v", err, resp)
	}
	_ = resp.Body.Close()

	post := func(payload string) (int, map[string]any) {
		t.Helper()
		r, err := http.Post(endpoint, "application/json", bytes.NewBufferString(payload))
		if err != nil {
			t.Fatalf("POST /mcp: %v", err)
		}
		defer r.Body.Close()
		var out map[string]any
		if r.StatusCode == http.StatusOK {
			if err := json.NewDecoder(r.Body).Decode(&out); err != nil {
				t.Fatalf("decode JSON-RPC reply: %v", err)
			}
		}
		return r.StatusCode, out
	}

	code, initRes := post(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","clientInfo":{"name":"test","version":"1"}}}`)
	if code != http.StatusOK || initRes["error"] != nil {
		t.Fatalf("initialize failed: %d %+v", code, initRes)
	}
	code, _ = post(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if code != http.StatusAccepted {
		t.Fatalf("expected 202 for notification, got %d", code)
	}

	code, callRes := post(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"pvf_stage_patch_fields","arguments":{"path":"equipment/weapon/sword.equ","patches":[{"section":"[price]","ints":[99999]}],"note":"http-mcp-test"}}}`)
	if code != http.StatusOK || callRes["error"] != nil {
		t.Fatalf("pvf_stage_patch_fields failed: %d %+v", code, callRes)
	}
	if resMap, ok := callRes["result"].(map[string]any); !ok || resMap["isError"] == true {
		t.Fatalf("expected non-error tool result, got %+v", callRes)
	}

	ws, err := svc.Workspace()
	if err != nil {
		t.Fatalf("Workspace: %v", err)
	}
	if ws.Status().Clean {
		t.Fatal("expected shared GUI Workspace to immediately see staged change from HTTP MCP")
	}

	mu.Lock()
	gotLogs := len(logs)
	mu.Unlock()
	if gotLogs != 1 || logs[0].Tool != "pvf_stage_patch_fields" || !logs[0].OK {
		t.Fatalf("unexpected call logs: %+v", logs)
	}
}

func TestHTTPMCPStreamableSSEAndCORS(t *testing.T) {
	fx := opstest.New(t)
	svc := app.New(fx.Config(), "")
	defer svc.Close()
	if err := svc.OpenFromConfig(); err != nil {
		t.Fatalf("OpenFromConfig: %v", err)
	}

	ses := ops.NewSessionFromService(svc)
	hs := NewHTTPServer(NewServer(ses, Options{Version: "test"}))
	if err := hs.Start(0); err != nil {
		t.Fatalf("Start HTTP MCP: %v", err)
	}
	defer hs.Stop()

	endpoint := hs.Endpoint()
	baseURL := strings.TrimSuffix(endpoint, "/mcp")
	client := &http.Client{}

	req, _ := http.NewRequest(http.MethodGet, endpoint, nil)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET /mcp SSE probe: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for SSE GET /mcp, got %d", resp.StatusCode)
	}
	if allow := resp.Header.Get("Allow"); !strings.Contains(allow, "POST") {
		t.Fatalf("expected Allow header with POST, got %q", allow)
	}

	req, _ = http.NewRequest(http.MethodGet, baseURL+"/health", nil)
	req.Header.Set("Accept", "text/event-stream")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for GET /health, got %d", resp.StatusCode)
	}

	postWithOrigin := func(origin string) *http.Response {
		t.Helper()
		r, _ := http.NewRequest(http.MethodPost, endpoint, bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		r.Header.Set("Content-Type", "application/json")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		res, err := client.Do(r)
		if err != nil {
			t.Fatalf("POST with origin %q: %v", origin, err)
		}
		return res
	}

	res := postWithOrigin("")
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("no-origin status=%d acao=%q", res.StatusCode, res.Header.Get("Access-Control-Allow-Origin"))
	}

	res = postWithOrigin("http://localhost:3000")
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Fatalf("localhost origin status=%d acao=%q", res.StatusCode, res.Header.Get("Access-Control-Allow-Origin"))
	}

	res = postWithOrigin("https://evil.example.com")
	_ = res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for external origin, got %d", res.StatusCode)
	}

	res = postWithOrigin("null")
	_ = res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for null origin, got %d", res.StatusCode)
	}

	hs.SetAllowedOrigins([]string{"https://studio.example.com/"})
	res = postWithOrigin("https://studio.example.com")
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Access-Control-Allow-Origin") != "https://studio.example.com" {
		t.Fatalf("configured origin status=%d acao=%q", res.StatusCode, res.Header.Get("Access-Control-Allow-Origin"))
	}
	res = postWithOrigin("https://evil.example.com")
	_ = res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-matching origin, got %d", res.StatusCode)
	}

	hs.SetAllowedOrigins([]string{"*"})
	res = postWithOrigin("https://any.example.com")
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("wildcard origin status=%d acao=%q", res.StatusCode, res.Header.Get("Access-Control-Allow-Origin"))
	}
}

func TestHTTPExtraHandler(t *testing.T) {
	ses := ops.NewSession(opstest.New(t).Config(), "")
	defer ses.Close()
	hs := NewHTTPServerWithOptions(NewServer(ses, Options{ReadOnly: true, AllowRepack: true}), HTTPOptions{
		Host: "localhost",
		ExtraHandler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("extra " + r.URL.Path))
		}),
	})
	for _, tool := range hs.srv.tools {
		if IsMutatingTool(tool.Name) {
			t.Errorf("read-only server offers %s", tool.Name)
		}
	}
	if len(hs.srv.tools) == 0 || hs.BaseURL() != "" {
		t.Errorf("%d tools, BaseURL %q", len(hs.srv.tools), hs.BaseURL())
	}
	if err := hs.Start(0); err != nil {
		t.Fatal(err)
	}
	defer hs.Stop()

	do := func(method, path, host string, header ...string) (*http.Response, string) {
		t.Helper()
		req, err := http.NewRequest(method, hs.BaseURL()+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host
		for i := 0; i < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(resp.Body)
		return resp, buf.String()
	}
	for _, p := range []string{"/api/v1/x", "/Api/PvfUtiltiy/getVersion", "/API/"} {
		if _, body := do("GET", p, ""); body != "extra "+p {
			t.Errorf("%s = %q", p, body)
		}
	}
	if resp, _ := do("GET", "/api/v1/x", "evil.example"); resp.StatusCode != http.StatusForbidden {
		t.Errorf("rebound host: %d", resp.StatusCode)
	}
	if resp, _ := do("GET", "/api/v1/x", "", "Origin", "https://evil.example"); resp.StatusCode != http.StatusForbidden {
		t.Errorf("foreign origin: %d", resp.StatusCode)
	}
	resp, _ := do("OPTIONS", "/Api/v1/x", "", "Origin", "http://localhost:5173")
	if h := resp.Header.Get("Access-Control-Allow-Headers"); resp.StatusCode != 204 || !strings.Contains(h, "Authorization") || !strings.Contains(h, "X-API-Key") {
		t.Errorf("preflight: %d %q", resp.StatusCode, h)
	}
	_, body := do("GET", "/health", "")
	for _, want := range []string{`"rest_api":"/api/v1/"`, `"openapi":"/api/v1/openapi.json"`, `"pvfutility_api":"/Api/PvfUtiltiy/"`} {
		if !strings.Contains(body, want) {
			t.Errorf("/health has no %s: %s", want, body)
		}
	}
}

func TestHTTPToken(t *testing.T) {
	ses := ops.NewSession(opstest.New(t).Config(), "")
	defer ses.Close()
	hs := NewHTTPServerWithOptions(NewServer(ses, Options{}), HTTPOptions{Host: "0.0.0.0", Token: "tok"})
	if err := hs.Start(0); err != nil {
		t.Fatal(err)
	}
	defer hs.Stop()
	if !strings.HasPrefix(hs.BaseURL(), "http://127.0.0.1:") {
		t.Errorf("BaseURL = %q", hs.BaseURL())
	}
	for _, tc := range []struct {
		path, name, value string
		want              int
	}{
		{"/health", "", "", 200},
		{"/mcp", "", "", 401},
		{"/mcp", "Authorization", "Bearer nope", 401},
		{"/mcp", "Authorization", "Bearer tok", 200},
		{"/mcp", "X-API-Key", "tok", 200},
	} {
		req, _ := http.NewRequest("GET", hs.BaseURL()+tc.path, nil)
		if tc.name != "" {
			req.Header.Set(tc.name, tc.value)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("%s with %s %q: %d, want %d", tc.path, tc.name, tc.value, resp.StatusCode, tc.want)
		}
	}
	for host, want := range map[string]bool{"127.0.0.1": true, "localhost": true, "::1": true, "[::1]": true, "0.0.0.0": false, "::": false, "10.0.0.1": false, "": false} {
		if IsLoopbackHost(host) != want {
			t.Errorf("IsLoopbackHost(%q) = %v", host, !want)
		}
	}
}
