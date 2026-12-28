package aradgate

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const (
	logsPath = "/api/v1/ops/channel/logs"

	maxLogEvent = 1 << 20
)

type ChannelStatus struct {
	Container struct {
		Name         string `json:"name"`
		Available    bool   `json:"available"`
		Running      bool   `json:"running"`
		Status       string `json:"status"`
		Health       string `json:"health,omitempty"`
		Image        string `json:"image,omitempty"`
		StartedAt    string `json:"started_at,omitempty"`
		RestartCount int    `json:"restart_count"`
		Error        string `json:"error,omitempty"`
	} `json:"container"`
	Database struct {
		Connected bool    `json:"connected"`
		Host      string  `json:"host"`
		Port      int     `json:"port"`
		LatencyMS float64 `json:"latency_ms"`
		Error     string  `json:"error,omitempty"`
	} `json:"database"`
}

func (c *Client) ChannelStatus(ctx context.Context) (*ChannelStatus, error) {
	var s ChannelStatus
	if err := c.call(ctx, quickTimeout, http.MethodGet, "/api/v1/ops/channel/status", nil, nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// LogLine is a line of the channel's log, without terminal control sequences.
type LogLine struct {
	TS     string `json:"ts,omitempty"`
	Stream string `json:"stream,omitempty"`
	Line   string `json:"line"`
}

var ansiSequence = regexp.MustCompile("\x1b(?:\\[[0-?]*[ -/]*[@-~]|\\][^\x07\x1b]*(?:\x07|\x1b\\\\)?|[@-Z\\\\^_])")

func (l *LogLine) UnmarshalJSON(raw []byte) error {
	var v struct {
		TS     string  `json:"ts"`
		Stream string  `json:"stream"`
		Line   *string `json:"line"`
		Text   string  `json:"text"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	if v.Line == nil {
		v.Line = &v.Text
	}
	*l = LogLine{TS: v.TS, Stream: v.Stream, Line: strings.Map(func(r rune) rune {
		if r != '\t' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, ansiSequence.ReplaceAllString(*v.Line, ""))}
	return nil
}

type LogSnapshot struct {
	Container string    `json:"container"`
	Tail      int       `json:"tail"`
	Lines     []LogLine `json:"lines"`
}

func (c *Client) Logs(ctx context.Context, tail int) (*LogSnapshot, error) {
	s := LogSnapshot{}
	if err := c.call(ctx, quickTimeout, http.MethodGet, logsPath, url.Values{"tail": {strconv.Itoa(tail)}}, nil, &s); err != nil {
		return nil, err
	}
	if s.Lines == nil {
		s.Lines = []LogLine{}
	}
	return &s, nil
}

// ErrLogStreamClosed means that the server ended a log stream before the channel did.
var ErrLogStreamClosed = errors.New("the server closed the log stream; it may be restarting, or the token was revoked")

// FollowLogs passes the last lines and every new one to fn until ctx is done, fn fails or the
// channel stops, in which case it returns nil.
func (c *Client) FollowLogs(ctx context.Context, tail int, fn func(LogLine) error) error {
	resp, err := c.send(ctx, http.MethodGet, logsPath, url.Values{"tail": {strconv.Itoa(tail)}, "follow": {"true"}}, nil,
		map[string]string{"Accept": "text/event-stream"})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if mt, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")); mt != "text/event-stream" {
		return &APIError{Status: resp.StatusCode, Code: "INVALID_RESPONSE", Message: "the server did not start a log stream"}
	}

	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64<<10), maxLogEvent)
	var event string
	var data []byte
	for sc.Scan() {
		if len(sc.Bytes()) > 0 {
			name, value, _ := bytes.Cut(sc.Bytes(), []byte(":"))
			value = bytes.TrimPrefix(value, []byte(" "))
			switch string(name) {
			case "event":
				event = string(value)
			case "data":
				if data != nil {
					data = append(data, '\n')
				}
				if data = append(data, value...); len(data) > maxLogEvent {
					return bufio.ErrTooLong
				}
			}
			continue
		}
		if data != nil {
			switch event {
			case "", "message":
				var l LogLine
				if err := json.Unmarshal(data, &l); err != nil {
					return fmt.Errorf("invalid log event: %w", err)
				}
				if err := fn(l); err != nil {
					return err
				}
			case "end":
				return nil
			case "stream-error":
				var m struct {
					Message string `json:"message"`
				}
				_ = json.Unmarshal(c.redact(data), &m)
				return fmt.Errorf("the log stream failed: %s", m.Message)
			}
		}
		event, data = "", nil
	}
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case sc.Err() != nil:
		return fmt.Errorf("the log stream was interrupted: %w", sc.Err())
	}
	return ErrLogStreamClosed
}
