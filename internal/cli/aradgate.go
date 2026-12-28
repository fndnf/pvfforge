package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"pvfforge/internal/app"
	"pvfforge/internal/aradgate"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/workspace"
)

var openBrowser = func(url string) error {
	name, args := "xdg-open", []string{url}
	switch runtime.GOOS {
	case "darwin":
		name = "open"
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	}
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func aradGateCommands() []command {
	return []command{
		{name: "aradgate login", args: "<url>", short: "Connect to an AradGate server by approving this device in the browser", setup: func(fs *flag.FlagSet) func(*env, []string) error {
			noBrowser := fs.Bool("no-browser", false, "only print the link")
			return interruptible(func(ctx context.Context, e *env, args []string) error {
				url, err := exactly(args, "the URL of the AradGate server")
				if err != nil {
					return err
				}
				return aradLogin(ctx, e, url, !*noBrowser)
			})
		}},
		{name: "aradgate status", short: "Show the login, the live PVF and the health of the channel", setup: func(*flag.FlagSet) func(*env, []string) error {
			return interruptible(aradStatus)
		}},
		{name: "aradgate versions", short: "List the live PVF and the archived versions", setup: func(*flag.FlagSet) func(*env, []string) error {
			return interruptible(func(ctx context.Context, e *env, args []string) error {
				c, err := e.aradGate(args)
				if err != nil {
					return err
				}
				return show(e, printVersions)(c.Versions(ctx))
			})
		}},
		{name: "aradgate pull", args: "[--version live|<id>] --out <dest.pvf>", short: "Download a PVF from AradGate and verify its SHA-256", setup: setupAradPull},
		{name: "aradgate push", args: "[--note <text>] [--deploy [--restart]] [--file <existing.pvf>]", short: "Repack the staged changes and upload them to AradGate", setup: setupAradPush},
		{name: "aradgate rollback", args: "<version_id>", short: "Make an archived version live again", setup: setupAradRollback},
		{name: "aradgate logs", short: "Print the log of the game channel", setup: setupAradLogs},
	}
}

func interruptible(run func(ctx context.Context, e *env, args []string) error) func(*env, []string) error {
	return func(e *env, args []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		context.AfterFunc(ctx, stop)
		return run(ctx, e, args)
	}
}

// aradGate returns a client for commands without positional arguments.
func (e *env) aradGate(args []string) (*aradgate.Client, error) {
	if err := none(args); err != nil {
		return nil, err
	}
	return app.ResolveAradGate(e.ses.Config(), e.config).Client()
}

func (e *env) notef(format string, args ...any) { fmt.Fprintf(e.stderr, format+"\n", args...) }

// progress reports every tenth of a transfer.
func (e *env) progress(verb string) aradgate.ProgressFunc {
	if e.json {
		return nil
	}
	var last int64
	return func(done, total int64) {
		if total <= 0 {
			return
		}
		if step := done * 10 / total; step > last {
			last = step
			e.notef("%s %d%% (%.1f of %.1f MB)", verb, step*10, float64(done)/(1<<20), float64(total)/(1<<20))
		}
	}
}

func aradLogin(ctx context.Context, e *env, url string, browser bool) error {
	c, err := aradgate.New(url, "")
	if err != nil {
		return usageError{err.Error()}
	}
	if aradgate.Unencrypted(c.BaseURL()) {
		e.notef("warning: %s is not encrypted; use https:// outside a trusted network", c.BaseURL())
	}
	d, err := c.StartDeviceAuth(ctx, "PvfForge", aradgate.Scopes)
	if err != nil {
		return err
	}
	e.notef("Confirmation code: %s\nOpen this link:    %s", d.UserCode, d.VerificationURL)
	if browser && openBrowser(d.VerificationURL) != nil {
		e.notef("The browser could not be started; open the link yourself.")
	}
	e.notef("Compare the code and approve the login. Waiting ...")
	g, err := c.WaitDeviceAuth(ctx, d)
	if err != nil {
		return err
	}
	conn, err := app.SaveAradGate(e.config, c.BaseURL(), g.Token)
	if err != nil {
		return fmt.Errorf("approved, but the login could not be saved; revoke %q in AradGate and try again: %w", g.Name, err)
	}
	if os.Getenv(app.EnvAradGateURL) != "" || os.Getenv(app.EnvAradGateToken) != "" {
		e.notef("note: %s and %s take precedence over this login", app.EnvAradGateURL, app.EnvAradGateToken)
	}
	res := struct {
		URL       string     `json:"url"`
		Name      string     `json:"name"`
		Scopes    []string   `json:"scopes"`
		ExpiresAt *time.Time `json:"expires_at,omitempty"`
	}{conn.URL, g.Name, g.Scopes, g.ExpiresAt}
	return e.emit(res, func(w io.Writer) {
		fmt.Fprintf(w, "Connected to %s as %s (%s)\n", res.URL, res.Name, strings.Join(res.Scopes, ", "))
	})
}

type aradStatusResult struct {
	URL      string                  `json:"url"`
	Actor    *aradgate.Actor         `json:"actor"`
	Live     *aradgate.LivePVF       `json:"live,omitempty"`
	Versions int                     `json:"versions"`
	Channel  *aradgate.ChannelStatus `json:"channel,omitempty"`
	Warnings []string                `json:"warnings,omitempty"`
}

func aradStatus(ctx context.Context, e *env, args []string) error {
	c, err := e.aradGate(args)
	if err != nil {
		return err
	}
	res := aradStatusResult{URL: c.BaseURL()}
	if res.Actor, err = c.Me(ctx); err != nil {
		return err
	}
	if l, err := c.Versions(ctx); err != nil {
		res.Warnings = append(res.Warnings, "PVF: "+err.Error())
	} else {
		res.Live, res.Versions = &l.Live, len(l.Versions)
	}
	if res.Channel, err = c.ChannelStatus(ctx); err != nil {
		res.Warnings = append(res.Warnings, "channel: "+err.Error())
	}
	return e.emit(res, func(w io.Writer) {
		field(w, "Server", "%s", res.URL)
		field(w, "Login", "%s (%s)", res.Actor.Name, strings.Join(res.Actor.Scopes, ", "))
		if res.Live != nil {
			field(w, "Live PVF", "%s", liveLine(res.Live))
			field(w, "Archived", "%d versions", res.Versions)
		}
		if ch := res.Channel; ch != nil {
			field(w, "Channel", "%s %s %s", ch.Container.Name, ch.Container.Status, ch.Container.Error)
			db := "connected"
			if !ch.Database.Connected {
				db = "not connected " + ch.Database.Error
			}
			field(w, "MySQL", "%s", db)
		}
		printWarnings(w, res.Warnings)
	})
}

func liveLine(l *aradgate.LivePVF) string {
	switch {
	case l.Error != "":
		return l.Error
	case !l.Exists:
		return "none"
	}
	return fmt.Sprintf("sha256 %s, %d bytes, version %s", l.SHA256, l.SizeBytes, orNone(l.VersionID))
}

func printVersions(w io.Writer, l *aradgate.VersionList) {
	fmt.Fprintf(w, "live  %s\n", liveLine(&l.Live))
	for _, v := range l.Versions {
		mark := " "
		if v.IsActive {
			mark = "*"
		}
		fmt.Fprintf(w, "%s %s  %s  %.12s  %d bytes  %s\n", mark, v.ID, v.CreatedAt.Local().Format("2006-01-02 15:04"), v.SHA256, v.SizeBytes, oneLine(v.Note, 80))
	}
}

func setupAradPull(fs *flag.FlagSet) func(*env, []string) error {
	version := fs.String("version", aradgate.Live, "`id` of an archived version, or live")
	out := fs.String("out", "", "destination `file`")
	overwrite := fs.Bool("overwrite", false, "allow replacing an existing file, but never the PVF or reference PVF in use")
	return interruptible(func(ctx context.Context, e *env, args []string) error {
		if err := none(args); err != nil {
			return err
		}
		if *out == "" {
			return usagef("--out is required")
		}
		c, err := e.aradGate(nil)
		if err != nil {
			return err
		}
		if err := e.ses.Config().CheckDownloadDest(*out); err != nil {
			return err
		}
		if _, err := os.Stat(*out); err == nil && !*overwrite {
			return fmt.Errorf("%q already exists; choose another --out or pass --overwrite", *out)
		}
		return show(e, func(w io.Writer, d *aradgate.Download) {
			field(w, "Written", "%s", d.Path)
			field(w, "Contents", "%d bytes, sha256 %s", d.SizeBytes, d.SHA256)
			if !d.Verified {
				fmt.Fprintln(w, "warning: the server sent no checksum, so the file could not be verified")
			}
		})(c.Download(ctx, *version, *out, e.progress("Downloaded")))
	})
}

type aradPushResult struct {
	Version         *aradgate.Version      `json:"version"`
	Applied         int                    `json:"applied"`
	BackupVersionID string                 `json:"backup_version_id,omitempty"`
	Deploy          *aradgate.DeployResult `json:"deploy,omitempty"`
}

func setupAradPush(fs *flag.FlagSet) func(*env, []string) error {
	var note string
	noteSet := false
	fs.Func("note", "`text` shown next to the version (default: the number of changes)", func(v string) error {
		note, noteSet = v, true
		return nil
	})
	file := fs.String("file", "", "upload this existing PVF `file` instead of the staged changes")
	deploy := fs.Bool("deploy", false, "make the version live after uploading; the server backs up the current PVF")
	restart := fs.Bool("restart", false, "restart the game channel after --deploy")
	force := fs.Bool("force", false, "upload even if validation finds errors")
	return interruptible(func(ctx context.Context, e *env, args []string) error {
		if err := none(args); err != nil {
			return err
		}
		if *restart && !*deploy {
			return usagef("--restart needs --deploy")
		}
		if *force && *file != "" {
			return usagef("--force has no effect with --file, which is not validated")
		}
		c, err := e.aradGate(nil)
		if err != nil {
			return err
		}
		var res aradPushResult
		src, filename := *file, ""
		if src == "" {
			dir, err := os.MkdirTemp("", "pvfforge-aradgate-*")
			if err != nil {
				return err
			}
			defer os.RemoveAll(dir)
			src = filepath.Join(dir, "Script.pvf")
			packed, err := e.repackForPush(src, *force)
			if err != nil {
				return err
			}
			res.Applied, filename = packed.Applied, filepath.Base(e.ses.Config().PVFPath)
			if !noteSet {
				note = app.PublishNote(packed.Applied)
			}
		}
		if res.Version, err = c.Upload(ctx, src, filename, note, e.progress("Uploaded")); err != nil {
			return err
		}
		if *deploy {
			if res.Deploy, err = c.Deploy(ctx, res.Version.ID, *restart); err != nil {
				e.fail(fmt.Errorf("uploaded as %s, but not deployed: %w", res.Version.ID, err), res)
				return errReported
			}
			res.BackupVersionID = res.Deploy.BackupVersionID
			if err := e.restartFailed(res.Deploy, res); err != nil {
				return err
			}
		}
		return e.emit(res, func(w io.Writer) {
			field(w, "Uploaded", "%s (%d bytes, sha256 %s)", res.Version.ID, res.Version.SizeBytes, res.Version.SHA256)
			if res.Deploy != nil {
				printDeploy(w, res.Deploy)
			}
		})
	})
}

func (e *env) repackForPush(dest string, force bool) (*workspace.RepackResult, error) {
	st, err := e.ses.Status()
	if err != nil {
		return nil, err
	}
	if st.Clean {
		return nil, errors.New("nothing is staged; use --file to upload an existing PVF")
	}
	if !e.json {
		e.notef("Repacking %d staged files ...", len(st.Files))
	}
	packed, err := e.ses.Repack(ops.RepackRequest{OutPath: dest, Force: force})
	if err != nil && packed != nil {
		e.fail(err, map[string]any{"validation": packed.Validation})
		if !e.json {
			printValidation(e.stderr, &packed.Validation)
		}
		return nil, errReported
	}
	return packed, err
}

func (e *env) restartFailed(d *aradgate.DeployResult, details any) error {
	if d.Restart == nil || d.Restart.OK {
		return nil
	}
	e.fail(fmt.Errorf("version %s is live, but the channel did not restart: %s; do not deploy it again", d.Version.ID, d.Restart.Error), details)
	if !e.json {
		printDeploy(e.stderr, d)
	}
	return errReported
}

func printDeploy(w io.Writer, d *aradgate.DeployResult) {
	field(w, "Live", "%s (sha256 %s)", d.Version.ID, d.LiveSHA256)
	field(w, "Backup", "%s", d.BackupVersionID)
	if d.IndexTriggered {
		field(w, "Item index", "rebuilding")
	}
	if r := d.Restart; r != nil {
		state := "failed: " + r.Error
		if r.OK {
			state = "restarted (" + r.Mode + ")"
			if !r.Completed {
				state = "restarting (" + r.Mode + "), not finished yet"
			}
		}
		field(w, "Channel", "%s", state)
	}
	if d.Action == aradgate.ActionDeploy && d.BackupVersionID != "" {
		field(w, "Undo", "pvfforge aradgate rollback %s", d.BackupVersionID)
	}
}

func setupAradRollback(fs *flag.FlagSet) func(*env, []string) error {
	restart := fs.Bool("restart", false, "restart the game channel afterwards")
	dryRun := fs.Bool("dry-run", false, "only show what the server would do")
	return interruptible(func(ctx context.Context, e *env, args []string) error {
		id, err := exactly(args, "a version ID")
		if err != nil {
			return err
		}
		c, err := e.aradGate(nil)
		if err != nil {
			return err
		}
		if *dryRun {
			return show(e, func(w io.Writer, p *aradgate.DeployPlan) {
				fmt.Fprintf(w, "%s would be live again; nothing was changed\n", id)
				printWarnings(w, p.Warnings)
			})(c.Plan(ctx, aradgate.ActionRollback, id, *restart))
		}
		res, err := c.Rollback(ctx, id, *restart)
		if err != nil {
			return err
		}
		if err := e.restartFailed(res, res); err != nil {
			return err
		}
		return show(e, printDeploy)(res, nil)
	})
}

func setupAradLogs(fs *flag.FlagSet) func(*env, []string) error {
	tail := fs.Int("tail", 200, "`number` of latest lines")
	follow := fs.Bool("follow", false, "keep printing new lines until interrupted; with --json one object per line")
	return interruptible(func(ctx context.Context, e *env, args []string) error {
		c, err := e.aradGate(args)
		if err != nil {
			return err
		}
		if *tail < 0 {
			return usagef("--tail must not be negative")
		}
		if !*follow {
			return show(e, func(w io.Writer, s *aradgate.LogSnapshot) {
				for _, l := range s.Lines {
					fmt.Fprintln(w, l.Line)
				}
			})(c.Logs(ctx, *tail))
		}
		err = c.FollowLogs(ctx, *tail, func(l aradgate.LogLine) error {
			if e.json {
				if err := json.NewEncoder(e.out).Encode(l); err != nil {
					return err
				}
			} else {
				fmt.Fprintln(e.out, l.Line)
			}
			return e.out.Flush()
		})
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil
		}
		return err
	})
}
