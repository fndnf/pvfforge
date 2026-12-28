// Package aradgatetest is an AradGate server in memory for tests.
package aradgatetest

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	Token      = "ag_pat_c2VjcmV0-test"
	UserCode   = "ABCD-2345"
	deviceCode = "device-code-secret"
)

type version struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	SHA256    string    `json:"sha256"`
	SizeBytes int       `json:"size_bytes"`
	Note      string    `json:"note"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`

	data []byte
}

type Server struct {
	*httptest.Server

	mu       sync.Mutex
	live     []byte
	versions []*version
	calls    []string
	answers  map[string]http.HandlerFunc
	login    string
	restarts int
	logs     []string
}

// New starts a server with a live PVF that is not archived yet.
func New(t testing.TB, live []byte) *Server {
	t.Helper()
	s := &Server{live: live, login: "pending", answers: map[string]http.HandlerFunc{}, logs: []string{"\x1b[32mchannel start\x1b[0m", "GeoIP Allow Country Code"}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/cli-auth/start", s.start)
	mux.HandleFunc("POST /api/v1/cli-auth/poll", s.poll)
	for pattern, h := range map[string]http.HandlerFunc{
		"GET /api/v1/auth/me":                         s.me,
		"GET /api/v1/ops/pvf/versions":                s.list,
		"POST /api/v1/ops/pvf/versions":               s.upload,
		"GET /api/v1/ops/pvf/versions/{id}/download":  s.download,
		"POST /api/v1/ops/pvf/versions/{id}/{action}": s.act,
		"GET /api/v1/ops/channel/status":              s.channel,
		"GET /api/v1/ops/channel/logs":                s.channelLogs,
	} {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+Token {
				Fail(w, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
				return
			}
			h(w, r)
		})
	}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/v1/")
		s.mu.Lock()
		s.calls = append(s.calls, call)
		answer := s.answers[call]
		s.mu.Unlock()
		if answer != nil {
			answer(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

// Fail answers as AradGate does for errors.
func Fail(w http.ResponseWriter, status int, code, message string) {
	reply(w, status, map[string]any{"code": code, "message": message})
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func Sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// Answer replaces the answer to a call such as "GET auth/me"; nil restores it.
func (s *Server) Answer(call string, h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.answers[call] = h
}

// SetLogin sets what a poll answers: pending, approved, denied or expired.
func (s *Server) SetLogin(status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.login = status
}

func (s *Server) Live() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.live
}

func (s *Server) Restarts() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.restarts
}

// Called counts the calls with the prefix, such as "POST ops/pvf/versions".
func (s *Server) Called(prefix string) (n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

// Add archives a version and returns its ID.
func (s *Server) Add(data []byte, note string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.add(data, "Script.pvf", note).ID
}

func (s *Server) add(data []byte, filename, note string) *version {
	v := &version{ID: fmt.Sprintf("20260101-000000-%08x", len(s.versions)+1), Filename: filename, SHA256: Sum(data), SizeBytes: len(data),
		Note: note, CreatedAt: time.Date(2026, 1, 1, 0, 0, len(s.versions), 0, time.UTC), data: data}
	s.versions = append(s.versions, v)
	return v
}

func (s *Server) find(match func(*version) bool) *version {
	if i := slices.IndexFunc(s.versions, match); i >= 0 {
		return s.versions[i]
	}
	return nil
}

func (s *Server) start(w http.ResponseWriter, _ *http.Request) {
	reply(w, 200, map[string]any{"device_code": deviceCode, "user_code": UserCode, "verification_url": s.URL + "/cli-auth?code=" + UserCode, "expires_in": 600, "interval": 1})
}

func (s *Server) poll(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DeviceCode string `json:"device_code"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case in.DeviceCode != deviceCode:
		reply(w, 200, map[string]any{"status": "expired"})
	case s.login == "approved":
		reply(w, 200, map[string]any{"status": "approved", "token": Token, "token_id": "t1", "name": "PvfForge", "scopes": []string{"ops:pvf", "ops:channel"}, "expires_at": nil})
	default:
		reply(w, 200, map[string]any{"status": s.login})
	}
}

func (s *Server) me(w http.ResponseWriter, _ *http.Request) {
	reply(w, 200, map[string]any{"type": "token", "name": "PvfForge", "scopes": []string{"ops:pvf", "ops:channel"}, "expires_at": nil})
}

func (s *Server) list(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	live := map[string]any{"exists": s.live != nil, "path": "/data/Script.pvf"}
	if s.live != nil {
		live["sha256"], live["size_bytes"] = Sum(s.live), len(s.live)
	}
	versions := slices.Clone(s.versions)
	slices.Reverse(versions)
	reply(w, 200, map[string]any{"versions": versions, "live": live})
}

func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	form, err := r.MultipartReader()
	if err != nil {
		Fail(w, 400, "BAD_REQUEST", "no form")
		return
	}
	var order []string
	fields := map[string]string{}
	var data []byte
	filename := ""
	for {
		part, err := form.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return
		}
		raw, err := io.ReadAll(part)
		if err != nil {
			return
		}
		order = append(order, part.FormName())
		if part.FormName() == "file" {
			data, filename = raw, part.FileName()
		} else {
			fields[part.FormName()] = string(raw)
		}
	}
	if !slices.Equal(order, []string{"note", "file", "sha256"}) || fields["sha256"] != Sum(data) {
		Fail(w, 400, "CHECKSUM_MISMATCH", fmt.Sprintf("fields %v, sha256 %q", order, fields["sha256"]))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	reply(w, 201, s.add(data, filename, fields["note"]))
}

func (s *Server) download(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.live
	if id := r.PathValue("id"); id != "live" {
		v := s.find(func(v *version) bool { return v.ID == id })
		if v == nil {
			Fail(w, 404, "PVF_NOT_FOUND", "no such PVF")
			return
		}
		data = v.data
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("ETag", `"`+Sum(data)+`"`)
	w.Header().Set("Content-Length", fmt.Sprint(len(data)))
	_, _ = w.Write(data)
}

func (s *Server) act(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RestartChannel bool `json:"restart_channel"`
		DryRun         bool `json:"dry_run"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		Fail(w, 400, "BAD_REQUEST", err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, action := r.PathValue("id"), r.PathValue("action")
	v := s.find(func(v *version) bool { return v.ID == id })
	if v == nil {
		Fail(w, 404, "NOT_FOUND", "no such PVF version")
		return
	}
	if in.DryRun {
		reply(w, 200, map[string]any{"dry_run": true, "action": "pvf." + action, "affected_count": 1, "warnings": []string{"the live PVF will be backed up"}, "preview": map[string]any{"version": v}})
		return
	}
	out := map[string]any{"action": action, "version": v, "backup_created": false, "previous_sha256": Sum(s.live), "live_sha256": v.SHA256, "index_triggered": true}
	backup := s.find(func(v *version) bool { return v.SHA256 == Sum(s.live) })
	if backup == nil {
		backup, out["backup_created"] = s.add(s.live, "Script.pvf", "backup"), true
	}
	out["backup_version_id"] = backup.ID
	for _, other := range s.versions {
		other.IsActive = other == v
	}
	s.live = v.data
	if in.RestartChannel {
		s.restarts++
		out["restart"] = map[string]any{"ok": true, "mode": "exec", "completed": true, "exit_code": 0, "warnings": []string{}}
		s.logs = append(s.logs, fmt.Sprintf("restart %d with %s", s.restarts, cmp.Or(v.Note, v.ID)))
	}
	reply(w, 200, out)
}

func (s *Server) channel(w http.ResponseWriter, _ *http.Request) {
	reply(w, 200, map[string]any{
		"container": map[string]any{"name": "dnf", "available": true, "running": true, "status": "running"},
		"database":  map[string]any{"connected": true, "host": "127.0.0.1", "port": 3306, "latency_ms": 1.5},
	})
}

func (s *Server) channelLogs(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	logs := slices.Clone(s.logs)
	s.mu.Unlock()
	if r.URL.Query().Get("follow") != "true" {
		lines := []map[string]any{}
		for _, l := range logs {
			lines = append(lines, map[string]any{"stream": "stdout", "line": l})
		}
		reply(w, 200, map[string]any{"container": "dnf", "tail": 200, "lines": lines})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	_, _ = io.WriteString(w, ": ping\n\n")
	for _, l := range logs {
		raw, _ := json.Marshal(map[string]string{"stream": "stdout", "line": l})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
	}
	_, _ = io.WriteString(w, "event: end\ndata: {\"message\":\"log stream ended\"}\n\n")
}
