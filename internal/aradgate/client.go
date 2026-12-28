// Package aradgate is a client for the AradGate gateway and ops platform.
package aradgate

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
	"strconv"
	"strings"
	"time"
)

const (
	quickTimeout = 45 * time.Second
	// The server hashes the live PVF, up to 2 GB, before it lists the versions.
	listTimeout   = 5 * time.Minute
	deployTimeout = 15 * time.Minute

	maxJSONBody = 16 << 20
)

// ProgressFunc is called while a file is transferred. total is -1 if unknown.
type ProgressFunc func(done, total int64)

// APIError is an answer other than success from the server.
type APIError struct {
	Status  int             `json:"status"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Details json.RawMessage `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("AradGate: %s (%s, HTTP %d)", e.Message, e.Code, e.Status)
}

// IsAuth reports whether err means that the token is missing, invalid or lacks a scope.
func IsAuth(err error) bool {
	var e *APIError
	return errors.As(err, &e) && (e.Status == http.StatusUnauthorized || e.Status == http.StatusForbidden)
}

type Client struct {
	base, token string
	http        *http.Client
}

// ParseURL checks and normalizes the address of a gateway.
func ParseURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("invalid AradGate URL; use a form such as https://gate.example.com")
	}
	u.Host = strings.ToLower(u.Host)
	return strings.TrimRight(u.String(), "/"), nil
}

// Unencrypted reports whether the token would cross a network in plain text.
func Unencrypted(base string) bool {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "http" {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return u.Hostname() != "localhost" && (ip == nil || !ip.IsLoopback())
}

// New returns a client. The token may be empty for the device login only.
func New(baseURL, token string) (*Client, error) {
	base, err := ParseURL(baseURL)
	if err != nil {
		return nil, err
	}
	token = strings.TrimSpace(token)
	if strings.ContainsFunc(token, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return nil, errors.New("the AradGate token contains invalid characters")
	}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DialContext = (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	t.ExpectContinueTimeout = 5 * time.Second
	return &Client{base: base, token: token, http: &http.Client{
		Transport: t,
		// net/http would replay a redirected POST as a GET.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (c *Client) BaseURL() string { return c.base }

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body io.Reader, header map[string]string) (*http.Response, error) {
	target := c.base + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "pvfforge")
	req.Header.Set("Accept", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			return nil, ctx.Err()
		case ctx.Err() != nil:
			return nil, fmt.Errorf("AradGate at %s did not answer in time: %w", c.base, ctx.Err())
		}
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, fmt.Errorf("cannot reach AradGate at %s: %w", c.base, err)
	}
	if resp.StatusCode/100 == 2 {
		return resp, nil
	}
	defer resp.Body.Close()
	return nil, c.apiError(resp)
}

func (c *Client) apiError(resp *http.Response) *APIError {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var body struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Error   string          `json:"error"`
		Details json.RawMessage `json:"details"`
	}
	_ = json.Unmarshal(c.redact(raw), &body)
	e := &APIError{Status: resp.StatusCode, Code: body.Code, Message: body.Message, Details: body.Details}
	if e.Message == "" {
		e.Message = body.Error
	}
	if resp.StatusCode/100 == 3 {
		e.Code, e.Message = "REDIRECTED", "the server redirects elsewhere; use its final address"
		if u, err := resp.Location(); err == nil {
			e.Message += " (" + u.Scheme + "://" + u.Host + ")"
		}
	}
	if e.Code == "" {
		e.Code = "HTTP_ERROR"
	}
	if e.Message == "" {
		e.Message = "unexpected response " + strconv.Itoa(resp.StatusCode) + " " + http.StatusText(resp.StatusCode)
	}
	return e
}

func (c *Client) redact(raw []byte) []byte {
	if c.token == "" {
		return raw
	}
	return bytes.ReplaceAll(raw, []byte(c.token), []byte("***"))
}

func (c *Client) call(ctx context.Context, timeout time.Duration, method, path string, query url.Values, in, out any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var body io.Reader
	header := map[string]string{}
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body, header["Content-Type"] = bytes.NewReader(raw), "application/json"
	}
	resp, err := c.send(ctx, method, path, query, body, header)
	if err != nil {
		return err
	}
	return decode(resp, out)
}

func decode(resp *http.Response, out any) error {
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxJSONBody))
	if err != nil {
		return fmt.Errorf("the answer of AradGate was interrupted: %w", err)
	}
	if json.Unmarshal(raw, out) != nil {
		return &APIError{Status: resp.StatusCode, Code: "INVALID_RESPONSE",
			Message: "the answer is not what AradGate sends; check that the URL points to an AradGate server"}
	}
	return nil
}

type Actor struct {
	Type      string     `json:"type,omitempty"`
	Name      string     `json:"name"`
	Scopes    []string   `json:"scopes"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func (c *Client) Me(ctx context.Context) (*Actor, error) {
	var a Actor
	if err := c.call(ctx, quickTimeout, http.MethodGet, "/api/v1/auth/me", nil, nil, &a); err != nil {
		return nil, err
	}
	return &a, nil
}
