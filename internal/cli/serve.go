package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"pvfforge/internal/api"
	"pvfforge/internal/mcp"
)

const tokenEnv = "PVFFORGE_API_TOKEN"

type serveOptions struct {
	host    string
	port    int
	token   string
	origins []string

	readOnly       bool
	allowRepack    bool
	insecureNoAuth bool
}

// check refuses settings that would let the network edit the PVF without a password.
func (o *serveOptions) check() error {
	if o.host = strings.Trim(strings.TrimSpace(o.host), "[]"); o.host == "" {
		o.host = "127.0.0.1"
	}
	o.token = strings.TrimSpace(o.token)
	if o.port < 0 || o.port > 65535 {
		return usagef("invalid --port %d", o.port)
	}
	if !mcp.IsLoopbackHost(o.host) && o.token == "" && !o.insecureNoAuth {
		return usagef("refusing to listen on %s without authentication: other machines could read and edit the PVF; "+
			"set --token or %s, or pass --allow-insecure-no-auth to accept the risk", o.host, tokenEnv)
	}
	return nil
}

type serveInfo struct {
	URL       string `json:"url"`
	REST      string `json:"rest_api"`
	OpenAPI   string `json:"openapi"`
	PvfUtil   string `json:"pvfutility_api"`
	MCP       string `json:"mcp"`
	Health    string `json:"health"`
	PVF       string `json:"pvf_path"`
	FileCount int    `json:"file_count"`

	Auth        bool `json:"auth"`
	ReadOnly    bool `json:"read_only"`
	AllowRepack bool `json:"allow_repack"`
}

func (i serveInfo) print(w io.Writer) {
	yes := func(b bool, on, off string) string {
		if b {
			return on
		}
		return off
	}
	pvf := "(none; open one with the MCP tool pvf_open)"
	if i.PVF != "" {
		pvf = fmt.Sprintf("%s (%d files)", i.PVF, i.FileCount)
	}
	fmt.Fprintf(w, "PvfForge %s is serving %s\n\n", Version, pvf)
	fmt.Fprintf(w, "  REST API    %s\n  OpenAPI     %s\n  pvfUtility  %s\n  MCP         %s\n  Health      %s\n\n", i.REST, i.OpenAPI, i.PvfUtil, i.MCP, i.Health)
	fmt.Fprintf(w, "  Auth: %s | Edits: %s | Repack: %s\n\nPress Ctrl+C to stop.\n",
		yes(i.Auth, "token required", "none"), yes(i.ReadOnly, "disabled (read-only)", "staged only"),
		yes(i.AllowRepack && !i.ReadOnly, "allowed (new files only)", "disabled"))
}

// serve runs the HTTP server until ctx is done.
func serve(ctx context.Context, e *env, opts serveOptions) error {
	if err := opts.check(); err != nil {
		return err
	}
	logger := log.New(e.stderr, "pvfforge serve: ", log.LstdFlags)
	info := serveInfo{Auth: opts.token != "", ReadOnly: opts.readOnly, AllowRepack: opts.allowRepack}

	if e.ses.Config().PVFPath == "" {
		logger.Print("no PVF configured; pass --pvf")
	} else {
		ws, err := e.ses.Workspace()
		if err != nil {
			return err
		}
		if _, err := ws.Index(); err != nil {
			return err
		}
		info.PVF, info.FileCount = ws.Archive().FilePath(), ws.FileCount()
	}
	if opts.token == "" && !mcp.IsLoopbackHost(opts.host) {
		logger.Printf("WARNING: everyone who can reach %s can use this server", opts.host)
	}

	origins := opts.origins
	if len(origins) == 0 {
		origins = e.ses.Config().MCPAllowedOrigins
	}
	srv := mcp.NewServer(e.ses, mcp.Options{Version: Version, Log: logger, AllowRepack: opts.allowRepack, ReadOnly: opts.readOnly})
	hs := mcp.NewHTTPServerWithOptions(srv, mcp.HTTPOptions{Host: opts.host, Token: opts.token, AllowedOrigins: origins})
	hs.SetExtraHandler(api.Handler(api.Options{
		Session: e.ses, Version: Version, Token: opts.token, ReadOnly: opts.readOnly, AllowRepack: opts.allowRepack,
		CallMu: hs.CallMutex(),
		OnCall: func(ev api.CallEvent) {
			switch {
			case !ev.OK:
				logger.Printf("%s %s: %d %s", ev.Method, ev.Endpoint, ev.Status, ev.Err)
			case ev.Mutated:
				logger.Printf("%s %s: staged", ev.Method, ev.Endpoint)
			}
		},
	}))
	if err := hs.Start(opts.port); err != nil {
		return err
	}

	info.URL = hs.BaseURL()
	info.REST, info.OpenAPI, info.PvfUtil = info.URL+"/api/v1/", info.URL+"/api/v1/openapi.json", info.URL+"/Api/PvfUtiltiy/"
	info.MCP, info.Health = hs.Endpoint(), info.URL+"/health"
	err := e.emit(info, info.print)
	if ferr := e.out.Flush(); err == nil {
		err = ferr
	}
	if err == nil {
		<-ctx.Done()
		logger.Print("shutting down")
	}
	if serr := hs.Stop(); serr != nil {
		logger.Printf("some requests did not finish in time: %v", serr)
	}
	// Running calls must finish before the session is closed. The lock is kept so that none starts afterwards.
	hs.CallMutex().Lock()
	return err
}

func setupServe(fs *flag.FlagSet) func(*env, []string) error {
	var opts serveOptions
	fs.StringVar(&opts.host, "host", "127.0.0.1", "`address` to listen on; anything but loopback needs --token")
	fs.IntVar(&opts.port, "port", 27810, "`port` to listen on, 0 for any free one")
	fs.StringVar(&opts.token, "token", "", "require this API `token` (default: $"+tokenEnv+")")
	fs.BoolVar(&opts.readOnly, "read-only", false, "refuse every request that stages or writes anything")
	fs.BoolVar(&opts.allowRepack, "allow-repack", false, "allow writing new PVF files (/api/v1/repack, SaveAsPvfFile, pvf_repack); never replaces the source PVF")
	fs.BoolVar(&opts.insecureNoAuth, "allow-insecure-no-auth", false, "allow a non-loopback --host without a token")
	fs.Func("allow-origin", "web `origin` allowed by CORS besides localhost, or *; repeatable (default: from the config file)", func(v string) error {
		opts.origins = append(opts.origins, strings.Split(v, ",")...)
		return nil
	})
	return func(e *env, args []string) error {
		if err := none(args); err != nil {
			return err
		}
		if opts.token == "" {
			opts.token = os.Getenv(tokenEnv)
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		// A second Ctrl+C kills the process if a request hangs.
		context.AfterFunc(ctx, stop)
		return serve(ctx, e, opts)
	}
}
