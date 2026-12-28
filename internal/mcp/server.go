package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"pvfforge/internal/mcp/ops"
)

var protocolVersions = []string{"2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25"}

const (
	codeParse            = -32700
	codeInvalidRequest   = -32600
	codeMethodNotFound   = -32601
	codeInvalidParams    = -32602
	codeInternal         = -32603
	codeResourceNotFound = -32002
)

const maxMessage = 64 << 20

const instructions = `PvfForge edits DNF Script.pvf archives in an isolated staging session (the original PVF is never modified).
Before editing: pvf_guide(task) -> pvf_trace(item) -> read a real sample -> stage edits -> pvf_diff -> pvf_validate.
Invariants:
1. Effects often live outside the item body: [appendage]->.apd, [passive object]->.obj->.act/.atk/.ani. Read linked assets before editing; never duplicate an existing appendage stat on the item body.
2. .apd/.obj/.act/.atk/.ani are shared assets. To change one item without affecting others, use pvf_fork_asset. Never pass ack to edit a shared asset in place unless the user explicitly requested a global change.
3. equipment and stackable share one item ID namespace (use pvf_lookup_codes to check/allocate free codes); other registries have separate ID spaces.
4. Repeated scalar sections (e.g. [need material], [price]) follow last-wins semantics; inspect signals.duplicate_sections and pass duplicates:"collapse" when patching them.
5. Evidence priority: observed current PVF samples > local knowledge base (kb_*) > model memory. Never guess undocumented fields from English names.
6. pvf_validate passing means structural safety, not in-game balance or visual correctness. Virtual paths are lower case with forward slashes.`

type CallLog struct {
	Time     time.Time
	Tool     string
	Duration time.Duration
	OK       bool
	Err      string
}

type Options struct {
	Version string

	Log *log.Logger

	OnToolCall func(CallLog)

	Toolsets []string

	AllowRepack bool

	// ReadOnly removes every tool that stages, writes or opens anything.
	ReadOnly bool
}

type Server struct {
	ses        *ops.Session
	version    string
	log        *log.Logger
	onToolCall func(CallLog)
	tools      []*tool

	mu       sync.Mutex
	out      io.Writer
	outErr   error
	pending  map[string]int
	canceled map[string]bool
}

func NewServer(ses *ops.Session, opts Options) *Server {
	if opts.Log == nil {
		opts.Log = log.New(io.Discard, "", 0)
	}
	if ses != nil {
		ses.StrictGuards = true
	}
	return &Server{
		ses: ses, version: opts.Version, log: opts.Log, onToolCall: opts.OnToolCall, tools: buildToolsFor(ses, opts),
		pending: map[string]int{}, canceled: map[string]bool{},
	}
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  *string         `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string { return e.Message }

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

var nullID = json.RawMessage("null")

func failure(id json.RawMessage, code int, format string, args ...any) *response {
	return &response{JSONRPC: "2.0", ID: id, Error: &rpcError{code, fmt.Sprintf(format, args...)}}
}

func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func (s *Server) Serve(in io.Reader, out io.Writer) error {
	s.mu.Lock()
	s.out, s.outErr = out, nil
	s.mu.Unlock()

	jobs := make(chan func(), 1024)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for job := range jobs {
			job()
		}
	}()

	r := bufio.NewReaderSize(in, 64<<10)
	var err error
	for {
		var line []byte
		var tooLong bool
		line, tooLong, err = readLine(r)
		if tooLong {
			s.write(failure(nullID, codeInvalidRequest, "message exceeds %d bytes", maxMessage))
		} else if line = bytes.TrimSpace(bytes.TrimPrefix(line, []byte("\ufeff"))); len(line) > 0 {
			s.receive(line, jobs)
		}
		if err != nil || s.writeErr() != nil {
			break
		}
	}
	close(jobs)
	<-done
	if err != nil && err != io.EOF {
		return fmt.Errorf("read request: %w", err)
	}
	return s.writeErr()
}

func readLine(r *bufio.Reader) (line []byte, tooLong bool, err error) {
	for {
		part, err := r.ReadSlice('\n')
		if !tooLong {
			line = append(line, part...)
			if len(line) > maxMessage {
				line, tooLong = nil, true
			}
		}
		if err != bufio.ErrBufferFull {
			return line, tooLong, err
		}
	}
}

func (s *Server) writeErr() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.outErr
}

func (s *Server) write(v any) {
	data, err := marshal(v)
	if err != nil {
		s.log.Printf("encode response: %v", err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.outErr != nil {
		return
	}
	if _, err := s.out.Write(append(data, '\n')); err != nil {
		s.outErr = fmt.Errorf("write response: %w", err)
	}
}

func (s *Server) receive(line []byte, jobs chan<- func()) {
	if line[0] != '[' {
		s.dispatch(line, jobs, func(r *response) { s.write(r) })
		return
	}
	var batch []json.RawMessage
	if err := json.Unmarshal(line, &batch); err != nil {
		s.write(failure(nullID, codeParse, "parse error: %v", err))
		return
	}
	if len(batch) == 0 {
		s.write(failure(nullID, codeInvalidRequest, "empty batch"))
		return
	}
	var mu sync.Mutex
	var replies []*response
	collect := func(r *response) {
		mu.Lock()
		defer mu.Unlock()
		replies = append(replies, r)
	}
	for _, m := range batch {
		s.dispatch(m, jobs, collect)
	}
	jobs <- func() {
		mu.Lock()
		defer mu.Unlock()
		if len(replies) > 0 {
			s.write(replies)
		}
	}
}

func (s *Server) dispatch(msg []byte, jobs chan<- func(), reply func(*response)) {
	var req request
	if err := json.Unmarshal(msg, &req); err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			reply(failure(nullID, codeParse, "parse error: %v", err))
		} else {
			reply(failure(nullID, codeInvalidRequest, "invalid request: %v", err))
		}
		return
	}
	if req.Method == nil {
		var other struct{ Result, Error json.RawMessage }
		_ = json.Unmarshal(msg, &other)
		if other.Result == nil && other.Error == nil {
			reply(failure(nullID, codeInvalidRequest, "invalid request: method is missing"))
		}
		return
	}
	if len(req.ID) == 0 {
		s.notification(*req.Method, req.Params)
		return
	}
	if c := req.ID[0]; c != '"' && c != '-' && (c < '0' || c > '9') {
		reply(failure(nullID, codeInvalidRequest, "invalid request: id must be a string or number"))
		return
	}

	run := func() {
		result, err := s.handle(*req.Method, req.Params)
		if err != nil {
			var rpc *rpcError
			if !errors.As(err, &rpc) {
				rpc = &rpcError{codeInternal, err.Error()}
			}
			reply(&response{JSONRPC: "2.0", ID: req.ID, Error: rpc})
			return
		}
		reply(&response{JSONRPC: "2.0", ID: req.ID, Result: result})
	}
	if *req.Method != "tools/call" && *req.Method != "resources/read" {
		run()
		return
	}
	id := string(req.ID)
	s.mu.Lock()
	s.pending[id]++
	s.mu.Unlock()
	jobs <- func() {
		s.mu.Lock()
		canceled := s.canceled[id]
		if s.pending[id]--; s.pending[id] <= 0 {
			delete(s.pending, id)
		}
		delete(s.canceled, id)
		s.mu.Unlock()
		if !canceled {
			run()
		}
	}
}

func (s *Server) notification(method string, params json.RawMessage) {
	if method != "notifications/cancelled" {
		return
	}
	var p struct {
		RequestID json.RawMessage `json:"requestId"`
	}
	if json.Unmarshal(params, &p) != nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if id := string(p.RequestID); s.pending[id] > 0 {
		s.canceled[id] = true
	}
}

func (s *Server) handle(method string, params json.RawMessage) (any, error) {
	switch method {
	case "initialize":
		return s.initialize(params)
	case "ping":
		return struct{}{}, nil
	case "tools/list":
		return map[string]any{"tools": s.tools}, nil
	case "tools/call":
		return s.callTool(params)
	case "resources/list":
		return map[string]any{"resources": resources}, nil
	case "resources/templates/list":
		return map[string]any{"resourceTemplates": []any{}}, nil
	case "resources/read":
		return s.readResource(params)
	case "prompts/list":
		return map[string]any{"prompts": prompts}, nil
	case "prompts/get":
		return s.getPrompt(params)
	}
	return nil, &rpcError{codeMethodNotFound, fmt.Sprintf("method not found: %s", method)}
}

func (s *Server) initialize(params json.RawMessage) (any, error) {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
		ClientInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"clientInfo"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, &rpcError{codeInvalidParams, "invalid initialize params: " + err.Error()}
		}
	}
	version := p.ProtocolVersion
	switch {
	case version == "":
		version = protocolVersions[0]
	case !slices.Contains(protocolVersions, version):
		version = protocolVersions[len(protocolVersions)-1]
	}
	s.log.Printf("client %q %s connected, protocol %s", p.ClientInfo.Name, p.ClientInfo.Version, version)
	return map[string]any{
		"protocolVersion": version,
		"capabilities": map[string]any{
			"tools":     map[string]any{"listChanged": false},
			"resources": map[string]any{"subscribe": false, "listChanged": false},
			"prompts":   map[string]any{"listChanged": false},
		},
		"serverInfo":   map[string]any{"name": "pvfforge", "title": "PvfForge", "version": s.version},
		"instructions": instructions,
	}, nil
}

type toolResult struct {
	Content []content `json:"content"`
	IsError bool      `json:"isError"`
}

func (s *Server) callTool(params json.RawMessage) (any, error) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, &rpcError{codeInvalidParams, "tools/call needs params with name and arguments"}
	}
	i := slices.IndexFunc(s.tools, func(t *tool) bool { return t.Name == p.Name })
	if i < 0 {
		return nil, &rpcError{codeInvalidParams, fmt.Sprintf("unknown tool: %q", p.Name)}
	}
	start := time.Now()
	res, err := s.runTool(s.tools[i], p.Arguments)
	if s.onToolCall != nil {
		entry := CallLog{Time: start, Tool: p.Name, Duration: time.Since(start), OK: err == nil}
		if err != nil {
			entry.Err = err.Error()
		}
		s.onToolCall(entry)
	}
	if err != nil {
		s.log.Printf("%s: %v", p.Name, err)
		out := toolResult{IsError: true, Content: []content{{Type: "text", Text: err.Error()}}}
		if res != nil {
			if details, merr := marshal(res); merr == nil {
				out.Content = append(out.Content, content{Type: "text", Text: string(details)})
			}
		}
		return out, nil
	}
	if blocks, ok := res.([]content); ok {
		return toolResult{Content: blocks}, nil
	}
	text, err := marshal(res)
	if err != nil {
		return toolResult{IsError: true, Content: []content{{Type: "text", Text: "encode result: " + err.Error()}}}, nil
	}
	return toolResult{Content: []content{{Type: "text", Text: string(text)}}}, nil
}

func (s *Server) runTool(t *tool, args json.RawMessage) (res any, err error) {
	defer s.recoverInto(t.Name, &err)
	return t.call(s.ses, args)
}

func (s *Server) recoverInto(what string, err *error) {
	if r := recover(); r != nil {
		s.log.Printf("panic in %s: %v\n%s", what, r, debug.Stack())
		*err = fmt.Errorf("internal error in %s: %v", what, r)
	}
}

type resource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MimeType    string `json:"mimeType"`
}

var resources = []resource{
	{"pvfforge://info", "PVF info", "Loaded PVF, registries, categories, knowledge base and client packs.", "application/json"},
	{"pvfforge://status", "Staging status", "Files staged for the next repack.", "application/json"},
	{"pvfforge://diff", "Staged diff", "Unified diff of all staged changes against the original PVF.", "text/x-diff"},
}

func (s *Server) readResource(params json.RawMessage) (_ any, err error) {
	var p struct {
		URI string `json:"uri"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.URI == "" {
		return nil, &rpcError{codeInvalidParams, "resources/read needs params with uri"}
	}
	i := slices.IndexFunc(resources, func(r resource) bool { return r.URI == p.URI })
	if i < 0 {
		return nil, &rpcError{codeResourceNotFound, "resource not found: " + p.URI}
	}
	defer s.recoverInto(p.URI, &err)
	var text string
	switch p.URI {
	case "pvfforge://diff":
		text, err = s.diffText()
	case "pvfforge://status":
		text, err = toJSON(s.ses.Status())
	default:
		text, err = toJSON(s.ses.Info())
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"contents": []any{
		map[string]string{"uri": p.URI, "mimeType": resources[i].MimeType, "text": text},
	}}, nil
}

func toJSON[T any](v T, err error) (string, error) {
	if err != nil {
		return "", err
	}
	data, err := marshal(v)
	return string(data), err
}

func (s *Server) diffText() (string, error) {
	res, err := s.ses.Diff(ops.DiffRequest{})
	if err != nil {
		return "", err
	}
	clipDiffs(res.Diffs)
	var sb strings.Builder
	for _, d := range res.Diffs {
		if d.Unified != "" {
			sb.WriteString(strings.TrimSuffix(d.Unified, "\n") + "\n")
		} else {
			fmt.Fprintf(&sb, "# %s %s: %s\n", d.Status, d.Path, d.Note)
		}
	}
	return sb.String(), nil
}
