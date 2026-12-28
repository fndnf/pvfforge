package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

func IsMutatingTool(name string) bool {
	switch name {
	case "pvf_open",
		"pvf_stage_edit",
		"pvf_stage_patch_fields",
		"pvf_stage_patch_lst",
		"pvf_stage_delete",
		"pvf_fork_asset",
		"pvf_create_item",
		"pvf_clone_item",
		"pvf_batch_edit",
		"pvf_ref_port",
		"pvf_stage_slim",
		"pvf_rollback",
		"pvf_repack":
		return true
	}
	return false
}

type HTTPOptions struct {
	AllowedOrigins []string
}

type HTTPServer struct {
	srv *Server

	mu             sync.Mutex
	callMu         sync.Mutex
	httpSrv        *http.Server
	listener       net.Listener
	addr           string
	allowedOrigins []string
}

func NewHTTPServer(srv *Server) *HTTPServer {
	return NewHTTPServerWithOptions(srv, HTTPOptions{})
}

func NewHTTPServerWithOptions(srv *Server, opts HTTPOptions) *HTTPServer {
	h := &HTTPServer{srv: srv}
	h.SetAllowedOrigins(opts.AllowedOrigins)
	return h
}

func (h *HTTPServer) SetAllowedOrigins(origins []string) {
	cleaned := cleanOrigins(origins)
	h.mu.Lock()
	h.allowedOrigins = cleaned
	h.mu.Unlock()
}

func (h *HTTPServer) AllowedOrigins() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.allowedOrigins) == 0 {
		return nil
	}
	out := make([]string, len(h.allowedOrigins))
	copy(out, h.allowedOrigins)
	return out
}

func (h *HTTPServer) Start(port int) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.httpSrv != nil {
		return nil
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", h.Handler())
	mux.Handle("/health", h.Handler())
	mux.Handle("/", h.Handler())

	hs := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	h.listener = ln
	h.httpSrv = hs
	h.addr = ln.Addr().String()

	go func() {
		_ = hs.Serve(ln)
	}()
	return nil
}

func (h *HTTPServer) Stop() error {
	h.mu.Lock()
	hs := h.httpSrv
	h.httpSrv = nil
	h.listener = nil
	h.addr = ""
	h.mu.Unlock()
	if hs == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return hs.Shutdown(ctx)
}

func (h *HTTPServer) Running() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.httpSrv != nil
}

func (h *HTTPServer) Endpoint() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.addr == "" {
		return ""
	}
	return "http://" + h.addr + "/mcp"
}

func (h *HTTPServer) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
			allowed, wildcard := h.checkOrigin(origin)
			if !allowed {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
			if wildcard {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Add("Vary", "Origin")
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Mcp-Session-Id, MCP-Protocol-Version")
			w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id")
		} else if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Mcp-Session-Id, MCP-Protocol-Version")
		}

		switch r.Method {
		case http.MethodOptions:
			w.WriteHeader(http.StatusNoContent)
			return

		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
			return

		case http.MethodGet:
			// Per MCP Streamable HTTP spec, GET with Accept: text/event-stream probes an SSE stream;
			// servers without SSE MUST respond with 405 Method Not Allowed.
			if r.URL.Path != "/health" && acceptsEventStream(r.Header.Get("Accept")) {
				w.Header().Set("Allow", "POST, DELETE, OPTIONS")
				http.Error(w, "SSE stream not supported", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":      "pvfforge",
				"version":   h.srv.version,
				"transport": "streamable-http",
				"endpoint":  "/mcp",
				"sse":       false,
				"tools":     len(h.srv.tools),
			})
			return

		case http.MethodPost:
			body, err := io.ReadAll(io.LimitReader(r.Body, maxMessage+1))
			if err != nil {
				http.Error(w, "read request body failed", http.StatusBadRequest)
				return
			}
			if len(body) > maxMessage {
				writeJSONRPC(w, failure(nullID, codeInvalidRequest, "message exceeds %d bytes", maxMessage))
				return
			}
			body = bytes.TrimSpace(bytes.TrimPrefix(body, []byte("\ufeff")))
			if len(body) == 0 {
				writeJSONRPC(w, failure(nullID, codeInvalidRequest, "empty request body"))
				return
			}

			reply, hasReply := h.handlePayload(body)
			if !hasReply {
				w.WriteHeader(http.StatusAccepted)
				return
			}
			writeJSONRPC(w, reply)
			return

		default:
			w.Header().Set("Allow", "GET, POST, DELETE, OPTIONS")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

func (h *HTTPServer) handlePayload(body []byte) (any, bool) {
	if body[0] != '[' {
		r, ok := h.handleOne(body)
		return r, ok
	}
	var batch []json.RawMessage
	if err := json.Unmarshal(body, &batch); err != nil {
		return failure(nullID, codeParse, "parse error: %v", err), true
	}
	if len(batch) == 0 {
		return failure(nullID, codeInvalidRequest, "empty batch"), true
	}
	var replies []*response
	for _, msg := range batch {
		if r, ok := h.handleOne(msg); ok {
			replies = append(replies, r)
		}
	}
	if len(replies) == 0 {
		return nil, false
	}
	return replies, true
}

func (h *HTTPServer) handleOne(msg []byte) (*response, bool) {
	var req request
	if err := json.Unmarshal(msg, &req); err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			return failure(nullID, codeParse, "parse error: %v", err), true
		}
		return failure(nullID, codeInvalidRequest, "invalid request: %v", err), true
	}
	if req.Method == nil {
		var other struct{ Result, Error json.RawMessage }
		_ = json.Unmarshal(msg, &other)
		if other.Result == nil && other.Error == nil {
			return failure(nullID, codeInvalidRequest, "invalid request: method is missing"), true
		}
		return nil, false
	}
	if len(req.ID) == 0 {
		h.srv.notification(*req.Method, req.Params)
		return nil, false
	}
	if c := req.ID[0]; c != '"' && c != '-' && (c < '0' || c > '9') {
		return failure(nullID, codeInvalidRequest, "invalid request: id must be a string or number"), true
	}

	method := strings.TrimSpace(*req.Method)
	if method == "tools/call" || method == "resources/read" {
		h.callMu.Lock()
		defer h.callMu.Unlock()
	}

	result, err := h.srv.handle(method, req.Params)
	if err != nil {
		var rpc *rpcError
		if !errors.As(err, &rpc) {
			rpc = &rpcError{codeInternal, err.Error()}
		}
		return &response{JSONRPC: "2.0", ID: req.ID, Error: rpc}, true
	}
	return &response{JSONRPC: "2.0", ID: req.ID, Result: result}, true
}

func writeJSONRPC(w http.ResponseWriter, v any) {
	data, err := marshal(v)
	if err != nil {
		http.Error(w, "encode response failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(append(data, '\n'))
}

func cleanOrigins(origins []string) []string {
	var out []string
	seen := make(map[string]struct{}, len(origins))
	for _, raw := range origins {
		o := strings.TrimSpace(raw)
		if o != "*" {
			o = strings.TrimRight(o, "/")
		}
		if o == "" {
			continue
		}
		key := strings.ToLower(o)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, o)
	}
	return out
}

func (h *HTTPServer) checkOrigin(origin string) (allowed, wildcard bool) {
	h.mu.Lock()
	origins := h.allowedOrigins
	h.mu.Unlock()

	for _, o := range origins {
		if o == "*" {
			return true, true
		}
	}
	if isLocalOrigin(origin) {
		return true, false
	}
	norm := normalizeOrigin(origin)
	for _, o := range origins {
		if normalizeOrigin(o) == norm {
			return true, false
		}
	}
	return false, false
}

func normalizeOrigin(origin string) string {
	origin = strings.TrimSpace(strings.TrimRight(origin, "/"))
	u, err := url.Parse(origin)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return strings.ToLower(origin)
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func isLocalOrigin(origin string) bool {
	u, err := url.Parse(strings.TrimSpace(origin))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func acceptsEventStream(accept string) bool {
	for _, part := range strings.Split(accept, ",") {
		media, params, _ := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(media), "text/event-stream") {
			continue
		}
		if strings.Contains(strings.ToLower(strings.ReplaceAll(params, " ", "")), "q=0") &&
			!strings.Contains(strings.ToLower(strings.ReplaceAll(params, " ", "")), "q=0.") {
			continue
		}
		return true
	}
	return false
}
