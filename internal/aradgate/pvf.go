package aradgate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	versionsPath = "/api/v1/ops/pvf/versions"

	// Live is the version ID of the PVF that the game server uses.
	Live = "live"

	ActionDeploy   = "deploy"
	ActionRollback = "rollback"
)

type Version struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	SHA256    string    `json:"sha256"`
	SizeBytes int64     `json:"size_bytes"`
	Note      string    `json:"note"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type LivePVF struct {
	Exists     bool       `json:"exists"`
	Path       string     `json:"path"`
	SHA256     string     `json:"sha256,omitempty"`
	SizeBytes  int64      `json:"size_bytes,omitempty"`
	ModifiedAt *time.Time `json:"modified_at,omitempty"`
	VersionID  string     `json:"version_id,omitempty"`
	Error      string     `json:"error,omitempty"`
}

type VersionList struct {
	Versions []Version `json:"versions"`
	Live     LivePVF   `json:"live"`
}

func (c *Client) Versions(ctx context.Context) (*VersionList, error) {
	l := VersionList{}
	if err := c.call(ctx, listTimeout, http.MethodGet, versionsPath, nil, nil, &l); err != nil {
		return nil, err
	}
	if l.Versions == nil {
		l.Versions = []Version{}
	}
	return &l, nil
}

type counter struct {
	done, total int64
	report      ProgressFunc
}

func (p *counter) Write(b []byte) (int, error) {
	p.done += int64(len(b))
	if p.report != nil {
		p.report(p.done, p.total)
	}
	return len(b), nil
}

func copyHashed(w io.Writer, r io.Reader, p *counter) (sum string, err error) {
	h := sha256.New()
	// The wrapper hides ReadFrom and WriteTo, which would ignore the buffer.
	_, err = io.CopyBuffer(struct{ io.Writer }{io.MultiWriter(w, h, p)}, struct{ io.Reader }{r}, make([]byte, 256<<10))
	return hex.EncodeToString(h.Sum(nil)), err
}

// Upload archives the PVF at path as a new version without deploying it.
func (c *Client) Upload(ctx context.Context, path, filename, note string, progress ProgressFunc) (*Version, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() == 0 {
		return nil, fmt.Errorf("%s is not a regular, non-empty file", path)
	}
	if filename == "" {
		filename = filepath.Base(path)
	}

	pr, pw := io.Pipe()
	form := multipart.NewWriter(pw)
	var sum string
	var readErr error
	written := make(chan struct{})
	go func() {
		defer close(written)
		pw.CloseWithError(func() error {
			if err := form.WriteField("note", note); err != nil {
				return err
			}
			part, err := form.CreateFormFile("file", filename)
			if err != nil {
				return err
			}
			if sum, err = copyHashed(part, f, &counter{total: fi.Size(), report: progress}); err != nil {
				if !errors.Is(err, io.ErrClosedPipe) {
					readErr = err
				}
				return err
			}
			if err := form.WriteField("sha256", sum); err != nil {
				return err
			}
			return form.Close()
		}())
	}()
	resp, err := c.send(ctx, http.MethodPost, versionsPath, nil, pr, map[string]string{
		"Content-Type": form.FormDataContentType(),
		// Lets the server refuse the token before the PVF is sent.
		"Expect": "100-continue",
	})
	_ = pr.Close()
	<-written
	if err != nil {
		if readErr != nil && ctx.Err() == nil {
			return nil, fmt.Errorf("read %s: %w", path, readErr)
		}
		return nil, err
	}
	var v Version
	if err := decode(resp, &v); err != nil {
		return nil, err
	}
	if v.ID == "" || !strings.EqualFold(v.SHA256, sum) {
		return nil, fmt.Errorf("AradGate archived something else: version %q has SHA-256 %q, sent %s", v.ID, v.SHA256, sum)
	}
	return &v, nil
}

type Download struct {
	VersionID string `json:"version_id"`
	Path      string `json:"path"`
	SizeBytes int64  `json:"size_bytes"`
	SHA256    string `json:"sha256"`
	// Verified is false if the server gave no checksum to compare with.
	Verified bool `json:"verified"`
}

// Download saves a version, or Live, at dest. An existing file is replaced only by a complete, verified one.
func (c *Client) Download(ctx context.Context, id, dest string, progress ProgressFunc) (_ *Download, err error) {
	target, err := versionPath(id, "download")
	if err != nil {
		return nil, err
	}
	if dest, err = filepath.Abs(dest); err != nil {
		return nil, err
	}
	resp, err := c.send(ctx, http.MethodGet, target, nil, nil, map[string]string{
		"Accept":          "application/octet-stream",
		"Accept-Encoding": "identity",
	})
	if err != nil {
		var e *APIError
		if errors.As(err, &e) && e.Status == http.StatusNotFound && e.Code != "PVF_NOT_FOUND" {
			e.Message += "; this AradGate may be too old to offer PVF downloads"
		}
		return nil, err
	}
	defer resp.Body.Close()
	if mt, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")); mt != "application/octet-stream" {
		return nil, &APIError{Status: resp.StatusCode, Code: "INVALID_RESPONSE", Message: fmt.Sprintf("the server sent %q instead of a PVF", mt)}
	}
	want := etagSHA256(resp.Header.Get("ETag"))

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(filepath.Dir(dest), ".pvfforge-*.tmp")
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
		_ = os.Remove(f.Name())
	}()
	p := &counter{total: resp.ContentLength, report: progress}
	sum, err := copyHashed(f, resp.Body, p)
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case err != nil:
		return nil, fmt.Errorf("the download was interrupted: %w", err)
	case p.done == 0:
		return nil, errors.New("the server sent an empty file")
	case want != "" && want != sum:
		return nil, fmt.Errorf("the download is damaged: SHA-256 %s, expected %s", sum, want)
	}
	if err := errors.Join(f.Sync(), f.Close(), os.Chmod(f.Name(), 0o644)); err != nil {
		return nil, err
	}
	if err := os.Rename(f.Name(), dest); err != nil {
		return nil, fmt.Errorf("move the download to %q (is it open in another program?): %w", dest, err)
	}
	return &Download{VersionID: id, Path: dest, SizeBytes: p.done, SHA256: sum, Verified: want != ""}, nil
}

func etagSHA256(etag string) string {
	etag = strings.ToLower(strings.Trim(strings.TrimPrefix(strings.TrimSpace(etag), "W/"), `"`))
	if raw, err := hex.DecodeString(etag); err != nil || len(raw) != sha256.Size {
		return ""
	}
	return etag
}

func versionPath(id, action string) (string, error) {
	if id == "" || strings.Trim(id, ".") == "" {
		return "", errors.New("a version ID is required")
	}
	return versionsPath + "/" + url.PathEscape(id) + "/" + action, nil
}

type Restart struct {
	OK        bool            `json:"ok"`
	Mode      string          `json:"mode,omitempty"`
	Completed bool            `json:"completed"`
	ExitCode  int             `json:"exit_code,omitempty"`
	Output    string          `json:"output,omitempty"`
	Warnings  []string        `json:"warnings,omitempty"`
	Code      string          `json:"code,omitempty"`
	Error     string          `json:"error,omitempty"`
	Details   json.RawMessage `json:"details,omitempty"`
}

type DeployResult struct {
	Action          string   `json:"action"`
	Version         Version  `json:"version"`
	BackupVersionID string   `json:"backup_version_id,omitempty"`
	BackupCreated   bool     `json:"backup_created"`
	PreviousSHA256  string   `json:"previous_sha256,omitempty"`
	LiveSHA256      string   `json:"live_sha256"`
	IndexTriggered  bool     `json:"index_triggered"`
	Restart         *Restart `json:"restart,omitempty"`
}

type DeployPlan struct {
	DryRun        bool            `json:"dry_run"`
	Action        string          `json:"action"`
	AffectedCount int             `json:"affected_count"`
	Warnings      []string        `json:"warnings"`
	Preview       json.RawMessage `json:"preview,omitempty"`
}

func (c *Client) act(ctx context.Context, action, id string, restart, dryRun bool, out any) error {
	target, err := versionPath(id, action)
	if err != nil {
		return err
	}
	err = c.call(ctx, deployTimeout, http.MethodPost, target, nil, map[string]bool{"restart_channel": restart, "dry_run": dryRun}, out)
	var e *APIError
	refused := errors.As(err, &e) && e.Status != http.StatusBadGateway && e.Status != http.StatusGatewayTimeout
	if err != nil && !dryRun && !refused {
		return fmt.Errorf("%w; the server may still have finished the %s, check the live version before repeating it", err, action)
	}
	return err
}

// Deploy makes a version live, after the server backed up the current one. A failed restart is
// reported in the result, not as an error.
func (c *Client) Deploy(ctx context.Context, id string, restart bool) (*DeployResult, error) {
	var r DeployResult
	if err := c.act(ctx, ActionDeploy, id, restart, false, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Rollback makes an earlier version live again.
func (c *Client) Rollback(ctx context.Context, id string, restart bool) (*DeployResult, error) {
	var r DeployResult
	if err := c.act(ctx, ActionRollback, id, restart, false, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Plan reports what Deploy or Rollback would do, without changing anything.
func (c *Client) Plan(ctx context.Context, action, id string, restart bool) (*DeployPlan, error) {
	if action != ActionDeploy && action != ActionRollback {
		return nil, fmt.Errorf("unknown action %q", action)
	}
	var p DeployPlan
	if err := c.act(ctx, action, id, restart, true, &p); err != nil {
		return nil, err
	}
	if !p.DryRun {
		return nil, fmt.Errorf("AradGate did not treat the %s as a dry run; check the live version", action)
	}
	return &p, nil
}
