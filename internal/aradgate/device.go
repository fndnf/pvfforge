package aradgate

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

var (
	ErrLoginDenied  = errors.New("the login was denied in AradGate")
	ErrLoginExpired = errors.New("the confirmation code has expired")
)

// Scopes are what PvfForge asks for.
var Scopes = []string{"ops:pvf", "ops:channel"}

// DeviceAuth is a login that waits for approval in the browser.
type DeviceAuth struct {
	UserCode        string
	VerificationURL string
	ExpiresIn       time.Duration
	Interval        time.Duration

	deviceCode string
}

type Grant struct {
	Status    string     `json:"status"`
	Token     string     `json:"token"`
	TokenID   string     `json:"token_id"`
	Name      string     `json:"name"`
	Scopes    []string   `json:"scopes"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func (c *Client) StartDeviceAuth(ctx context.Context, deviceName string, scopes []string) (*DeviceAuth, error) {
	var r struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURL string `json:"verification_url"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int    `json:"expires_in"`
		IntervalSeconds int    `json:"interval_seconds"`
		Interval        int    `json:"interval"`
	}
	in := map[string]any{"device_name": deviceName, "requested_scopes": scopes}
	if err := c.call(ctx, quickTimeout, http.MethodPost, "/api/v1/cli-auth/start", nil, in, &r); err != nil {
		return nil, err
	}
	if r.VerificationURL == "" {
		r.VerificationURL = r.VerificationURI
	}
	if r.IntervalSeconds <= 0 {
		r.IntervalSeconds = r.Interval
	}
	if r.IntervalSeconds <= 0 {
		r.IntervalSeconds = 3
	}
	if r.ExpiresIn <= 0 {
		r.ExpiresIn = 600
	}
	// The URL is handed to the system, which would also open files and other apps.
	u, err := url.Parse(r.VerificationURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || r.DeviceCode == "" || r.UserCode == "" {
		return nil, &APIError{Status: http.StatusOK, Code: "INVALID_RESPONSE", Message: "the server sent an invalid device authorization"}
	}
	return &DeviceAuth{
		UserCode: r.UserCode, VerificationURL: u.String(), deviceCode: r.DeviceCode,
		ExpiresIn: time.Duration(r.ExpiresIn) * time.Second, Interval: time.Duration(r.IntervalSeconds) * time.Second,
	}, nil
}

func (c *Client) PollDeviceAuth(ctx context.Context, d *DeviceAuth) (*Grant, error) {
	var g Grant
	if err := c.call(ctx, quickTimeout, http.MethodPost, "/api/v1/cli-auth/poll", nil, map[string]string{"device_code": d.deviceCode}, &g); err != nil {
		return nil, err
	}
	return &g, nil
}

// WaitDeviceAuth polls until the login is approved, denied or expired.
func (c *Client) WaitDeviceAuth(ctx context.Context, d *DeviceAuth) (*Grant, error) {
	expired := time.NewTimer(d.ExpiresIn)
	defer expired.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-expired.C:
			return nil, ErrLoginExpired
		case <-time.After(d.Interval):
		}
		g, err := c.PollDeviceAuth(ctx, d)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			var e *APIError
			if errors.As(err, &e) && e.Status < 500 && e.Status != http.StatusTooManyRequests {
				return nil, err
			}
			continue
		}
		switch g.Status {
		case "pending":
		case "approved":
			if g.Token == "" {
				return nil, ErrLoginExpired
			}
			return g, nil
		case "denied":
			return nil, ErrLoginDenied
		default:
			return nil, ErrLoginExpired
		}
	}
}
