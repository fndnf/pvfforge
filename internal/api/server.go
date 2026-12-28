// Package api serves an open PVF over plain HTTP: a REST API below /api/v1/ and a compatible
// implementation of the pvfUtility WebApi below /Api/PvfUtiltiy/.
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"pvfforge/internal/app"
	"pvfforge/internal/kb"
	"pvfforge/internal/mcp"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/npk"
	"pvfforge/internal/workspace"
)

const maxBody = 64 << 20

// CallEvent describes one finished request.
type CallEvent struct {
	Time     time.Time
	Method   string
	Endpoint string // canonical path without the query, e.g. /api/v1/stage/edit
	Duration time.Duration
	Status   int
	OK       bool
	Mutated  bool // the staging session changed
	Err      string
}

// UIBridge connects the API to a user interface. Its methods are called from request goroutines.
type UIBridge interface {
	// ActiveFile returns the path of the document being edited, or "".
	ActiveFile() string
	// SelectedFiles returns the files selected in the file list or tree.
	SelectedFiles() []string
	// FocusFile reveals a file and, if openDoc is set, opens it.
	FocusFile(path string, openDoc bool)
}

type Options struct {
	Session *ops.Session
	Version string

	// Token, if set, is required for everything except the OpenAPI document.
	Token string

	// ReadOnly refuses every endpoint that stages or writes anything.
	ReadOnly bool

	// AllowRepack enables the endpoints that write a new PVF to disk.
	AllowRepack bool

	// CallMu serializes the use of Session. Share it with everything else using the same session.
	CallMu *sync.Mutex

	OnCall   func(CallEvent)
	UIBridge UIBridge
}

type server struct {
	Options
	routes  map[string]*route
	openAPI func() ([]byte, error)
}

// Handler serves /api/v1/, /api/pvfutiltiy/ (as pvfUtility spells it) and /api/pvfutility/ in any letter case.
// Like the MCP server it turns on the strict guards of the session.
func Handler(opts Options) http.Handler {
	if opts.Session == nil {
		panic("api: Options.Session is required")
	}
	if opts.CallMu == nil {
		opts.CallMu = new(sync.Mutex)
	}
	opts.Session.StrictGuards = true
	s := &server{Options: opts, routes: map[string]*route{}}
	for i := range v1Routes {
		s.routes[v1Routes[i].path] = &v1Routes[i]
	}
	s.openAPI = sync.OnceValues(func() ([]byte, error) { return openAPIDocument(opts.Version) })
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimRight(strings.ToLower(r.URL.Path), "/")
	if name, ok := strings.CutPrefix(p+"/", v1Prefix+"/"); ok {
		s.serveV1(w, r, "/"+strings.TrimSuffix(name, "/"))
		return
	}
	for _, prefix := range []string{"/api/pvfutiltiy/", "/api/pvfutility/"} {
		if name, ok := strings.CutPrefix(p+"/", prefix); ok {
			s.serveCompat(w, r, strings.TrimSuffix(name, "/"))
			return
		}
	}
	s.serve(w, r, endpoint{name: r.URL.Path}, v1Failure, func([]byte) reply {
		return v1Failure(unknownEndpoint(r.URL.Path))
	})
}

// endpoint is what serve needs to know to admit a request.
type endpoint struct {
	name    string
	methods []string // any if empty

	mutates bool // stages or writes something
	repack  bool // writes a PVF to disk
	public  bool // needs no token
	noLock  bool // does not use the session
}

// reply is a finished response. It is encoded while the session is locked, so nothing shared escapes.
type reply struct {
	status      int
	contentType string
	cache       string
	body        []byte
	err         string
}

func (s *server) serve(w http.ResponseWriter, r *http.Request, ep endpoint, failure func(*apiError) reply, run func(body []byte) reply) {
	ev := CallEvent{Time: time.Now(), Method: r.Method, Endpoint: ep.name}
	var rep reply
	if body, denied := s.admit(w, r, ep); denied != nil {
		rep = failure(denied)
	} else {
		rep = s.call(ep, &ev, body, failure, run)
	}
	ev.Duration, ev.Status, ev.Err, ev.OK = time.Since(ev.Time), rep.status, rep.err, rep.err == ""
	if s.OnCall != nil {
		s.OnCall(ev)
	}

	h := w.Header()
	h.Set("Content-Type", rep.contentType)
	h.Set("X-Content-Type-Options", "nosniff")
	if rep.cache == "" {
		rep.cache = "no-store"
	}
	h.Set("Cache-Control", rep.cache)
	w.WriteHeader(rep.status)
	_, _ = w.Write(rep.body)
}

// admit applies the access rules and reads the body, before the session is locked.
func (s *server) admit(w http.ResponseWriter, r *http.Request, ep endpoint) ([]byte, *apiError) {
	if !ep.public && !mcp.Authorized(r, s.Token) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		return nil, fail(http.StatusUnauthorized, "unauthorized", "missing or invalid API token; send Authorization: Bearer <token> or X-API-Key: <token>")
	}
	method := r.Method
	if method == http.MethodHead {
		method = http.MethodGet
	}
	if len(ep.methods) > 0 && !slices.Contains(ep.methods, method) {
		allow := strings.Join(ep.methods, ", ")
		w.Header().Set("Allow", allow)
		return nil, fail(http.StatusMethodNotAllowed, "method_not_allowed", "%s supports only %s", ep.name, allow)
	}
	if ep.mutates {
		if s.ReadOnly {
			return nil, fail(http.StatusForbidden, "read_only", "the server is read-only")
		}
		// A website can trigger GET writes such as DeleteFile with a mere <img>, for which browsers send no Origin.
		if site := r.Header.Get("Sec-Fetch-Site"); r.Header.Get("Origin") == "" && (site == "cross-site" || site == "same-site") {
			return nil, fail(http.StatusForbidden, "cross_site", "cross-site requests may not change anything")
		}
	}
	if ep.repack && !s.AllowRepack {
		return nil, fail(http.StatusForbidden, "repack_disabled", "writing a PVF is disabled; start the server with --allow-repack")
	}
	if r.Method != http.MethodPost {
		return nil, nil
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return nil, fail(http.StatusRequestEntityTooLarge, "too_large", "the request body exceeds %d bytes", maxBody)
	case err != nil:
		return nil, fail(http.StatusBadRequest, "bad_request", "read request body: %v", err)
	}
	return bytes.TrimPrefix(body, []byte("\ufeff")), nil
}

func (s *server) call(ep endpoint, ev *CallEvent, body []byte, failure func(*apiError) reply, run func([]byte) reply) (rep reply) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("api: panic in %s: %v\n%s", ep.name, r, debug.Stack())
			rep = failure(fail(http.StatusInternalServerError, "internal", "internal error in %s: %v", ep.name, r))
		}
	}()
	if ep.noLock {
		return run(body)
	}
	s.CallMu.Lock()
	defer s.CallMu.Unlock()
	if ep.mutates {
		before := s.lastOperation()
		defer func() { ev.Mutated = s.lastOperation() != before }()
	}
	return run(body)
}

// lastOperation identifies the state of the staging session: every change appends to its history.
func (s *server) lastOperation() string {
	ws, err := s.Session.Workspace()
	if err != nil {
		return ""
	}
	h := ws.History()
	if len(h) == 0 {
		return ""
	}
	return h[len(h)-1].ID
}

// apiError is an error with an HTTP status and a stable code.
type apiError struct {
	status  int
	code    string
	message string
	details any
}

func (e *apiError) Error() string { return e.message }

func fail(status int, code, format string, args ...any) *apiError {
	return &apiError{status: status, code: code, message: fmt.Sprintf(format, args...)}
}

func badRequest(format string, args ...any) *apiError {
	return fail(http.StatusBadRequest, "bad_request", format, args...)
}

func notFound(format string, args ...any) *apiError {
	return fail(http.StatusNotFound, "not_found", format, args...)
}

func unknownEndpoint(name string) *apiError {
	return fail(http.StatusNotFound, "unknown_endpoint", "unknown endpoint %s; see %s/openapi.json", name, v1Prefix)
}

func classify(err error) *apiError {
	var known *apiError
	if errors.As(err, &known) {
		return known
	}
	e := &apiError{message: err.Error()}
	var guard *workspace.GuardError
	var script *workspace.ScriptError
	var disk *fs.PathError
	is := func(targets ...error) bool {
		return slices.ContainsFunc(targets, func(t error) bool { return errors.Is(err, t) })
	}
	switch {
	case errors.As(err, &guard):
		e.status, e.code, e.details = http.StatusUnprocessableEntity, guard.Code, guard
	case errors.As(err, &script):
		e.status, e.code, e.details = http.StatusUnprocessableEntity, "compile_error", script
	case is(workspace.ErrValidation):
		e.status, e.code = http.StatusUnprocessableEntity, "validation_failed"
	case is(app.ErrNoWorkspace, app.ErrNoClient, app.ErrNoKB, workspace.ErrNoReference):
		e.status, e.code = http.StatusConflict, "not_configured"
	case is(workspace.ErrSessionConflict, workspace.ErrRollbackConflict, workspace.ErrBaseMismatch):
		e.status, e.code = http.StatusConflict, "conflict"
	case errors.As(err, &disk):
		e.status, e.code = http.StatusInternalServerError, "io_error"
	case is(ops.ErrNotFound, kb.ErrNotFound, npk.ErrImageNotFound, npk.ErrFrameIndex, workspace.ErrNotStaged, fs.ErrNotExist):
		e.status, e.code = http.StatusNotFound, "not_found"
	default:
		e.status, e.code = http.StatusBadRequest, "bad_request"
	}
	return e
}

func encodeJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	err := enc.Encode(v)
	return buf.Bytes(), err
}
