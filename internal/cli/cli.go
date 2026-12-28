package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"pvfforge/internal/app"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/pvf"
)

var Version = app.Version

const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error { return usageError{fmt.Sprintf(format, args...)} }

var errReported = errors.New("already reported")

type globals struct {
	pvf, ref, client, kb, session, encoding, config string
	json                                            bool
}

func (g *globals) register(fs *flag.FlagSet) {
	fs.StringVar(&g.pvf, "pvf", g.pvf, "primary Script.pvf `path`")
	fs.StringVar(&g.ref, "ref", g.ref, "read-only reference PVF `path`")
	fs.StringVar(&g.client, "client", g.client, "game client or ImagePacks2 `dir`")
	fs.StringVar(&g.kb, "kb", g.kb, "knowledge base `dir`")
	fs.StringVar(&g.session, "session", g.session, "staging session `dir` (default: one per PVF)")
	fs.StringVar(&g.encoding, "encoding", g.encoding, "PVF text encoding: auto|tw|cn|kr|jp|utf8")
	fs.StringVar(&g.config, "config", g.config, "config `file`")
	fs.BoolVar(&g.json, "json", g.json, "print JSON")
}

func (g *globals) load() (app.Config, error) {
	path := g.config
	if path == "" {
		path = app.DefaultConfigPath()
	}

	var file app.Config
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, &file)
	}
	if err != nil && (g.config != "" || !errors.Is(err, os.ErrNotExist)) {
		return app.Config{}, fmt.Errorf("config file %q: %w", path, err)
	}

	cfg := app.LoadConfig(path)
	override := func(dst *string, v string) {
		if v != "" {
			*dst = v
		}
	}
	override(&cfg.PVFPath, g.pvf)
	override(&cfg.RefPVFPath, g.ref)
	override(&cfg.ClientDir, g.client)
	override(&cfg.KBDir, g.kb)
	if file.PVFPath != "" && cfg.PVFPath != file.PVFPath {

		if os.Getenv("PVFFORGE_SESSION_DIR") == "" {
			cfg.SessionDir = ""
		}
		if os.Getenv("PVFFORGE_ENCODING") == "" {
			cfg.Encoding = pvf.EncodingAuto
		}
	}
	override(&cfg.SessionDir, g.session)
	if g.encoding != "" {
		if cfg.Encoding, err = pvf.ParseEncoding(g.encoding); err != nil {
			return app.Config{}, usageError{err.Error()}
		}
	}
	return cfg, nil
}

type env struct {
	globals
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
	out    *bufio.Writer
	ses    *ops.Session
}

func (e *env) emit(v any, text func(w io.Writer)) error {
	if !e.json {
		text(e.out)
		return nil
	}
	enc := json.NewEncoder(e.out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func (e *env) fail(err error, details any) {
	if !e.json {
		fmt.Fprintf(e.stderr, "pvfforge: %v\n", err)
		return
	}
	v := struct {
		Error   string `json:"error"`
		Details any    `json:"details,omitempty"`
	}{err.Error(), details}
	_ = e.emit(v, nil)
}

type command struct {
	name  string
	args  string
	short string

	setup func(fs *flag.FlagSet) func(e *env, args []string) error

	noSession bool

	ref bool
}

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	e := &env{stdin: stdin, stdout: stdout, stderr: stderr, out: bufio.NewWriter(stdout)}
	err := e.run(args)
	if ferr := e.out.Flush(); err == nil && ferr != nil {
		err = ferr
		fmt.Fprintf(stderr, "pvfforge: write output: %v\n", ferr)
	}
	var usage usageError
	switch {
	case err == nil:
		return exitOK
	case errors.As(err, &usage):
		return exitUsage
	}
	return exitError
}

func (e *env) run(args []string) error {
	cmd, rest, err := e.find(args)
	if err != nil {
		e.fail(err, nil)
		if !e.json {
			fmt.Fprintln(e.stderr, "Run 'pvfforge help' for the list of commands.")
		}
		return err
	}
	if cmd == nil {
		return nil
	}

	fs := flag.NewFlagSet(cmd.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	action := cmd.setup(fs)
	own := flagNames(fs)
	e.globals.register(fs)
	positional, err := parseInterspersed(fs, rest)
	if errors.Is(err, flag.ErrHelp) {
		cmd.printHelp(e.out, fs, own)
		return nil
	}
	if err != nil {
		err = usageError{err.Error()}
		e.fail(err, nil)
		return err
	}

	if !cmd.noSession {
		cfg, err := e.load()
		if err != nil {
			e.fail(err, nil)
			return err
		}
		e.ses = ops.NewSession(cfg, e.config)
		e.ses.SkipRef = !cmd.ref
		defer e.ses.Close()
	}
	err = action(e, positional)
	var usage usageError
	switch {
	case err == nil, errors.Is(err, errReported):
	case errors.As(err, &usage):
		e.fail(err, nil)
		if !e.json {
			fmt.Fprintf(e.stderr, "Usage: pvfforge %s %s\n", cmd.name, cmd.args)
		}
	default:
		e.fail(err, nil)
	}
	return err
}

func (e *env) find(args []string) (*command, []string, error) {
	next := func(args []string) ([]string, error) {
		fs := flag.NewFlagSet("pvfforge", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		e.globals.register(fs)
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		return fs.Args(), nil
	}
	rest, err := next(args)
	switch {
	case errors.Is(err, flag.ErrHelp), err == nil && len(rest) == 0:
		e.printUsage("")
		return nil, nil, nil
	case err != nil:
		if args[0] == "--version" || args[0] == "-version" || args[0] == "-v" {
			return lookup("version"), nil, nil
		}
		return nil, nil, usageError{err.Error()}
	}
	word := rest[0]
	if word == "help" {
		name := strings.Join(rest[1:], " ")
		if cmd := lookup(name); cmd != nil {
			return cmd, []string{"--help"}, nil
		}
		if name != "" && !isGroup(name) {
			return nil, nil, usagef("unknown command %q", name)
		}
		e.printUsage(name)
		return nil, nil, nil
	}
	if cmd := lookup(word); cmd != nil {
		return cmd, rest[1:], nil
	}
	if !isGroup(word) {
		return nil, nil, usagef("unknown command %q", word)
	}
	rest, err = next(rest[1:])
	switch {
	case errors.Is(err, flag.ErrHelp):
		e.printUsage(word)
		return nil, nil, nil
	case err != nil:
		return nil, nil, usageError{err.Error()}
	case len(rest) == 0:
		return nil, nil, usagef("%s needs a subcommand: %s", word, strings.Join(subcommands(word), ", "))
	}
	if cmd := lookup(word + " " + rest[0]); cmd != nil {
		return cmd, rest[1:], nil
	}
	return nil, nil, usagef("unknown command %q (available: %s)", word+" "+rest[0], strings.Join(subcommands(word), ", "))
}

func lookup(name string) *command {
	for i := range commands {
		if commands[i].name == name {
			return &commands[i]
		}
	}
	return nil
}

func isGroup(word string) bool { return len(subcommands(word)) > 0 }

func subcommands(group string) []string {
	var out []string
	for _, c := range commands {
		if sub, ok := strings.CutPrefix(c.name, group+" "); ok {
			out = append(out, sub)
		}
	}
	return out
}

func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if consumed := len(args) - len(rest); consumed > 0 && args[consumed-1] == "--" {
			return append(positional, rest...), nil
		}
		if len(rest) == 0 {
			return positional, nil
		}
		positional, args = append(positional, rest[0]), rest[1:]
	}
}

func flagNames(fs *flag.FlagSet) map[string]bool {
	names := map[string]bool{}
	fs.VisitAll(func(f *flag.Flag) { names[f.Name] = true })
	return names
}

func (c *command) printHelp(w io.Writer, fs *flag.FlagSet, own map[string]bool) {
	fmt.Fprintf(w, "%s\n\nUsage: pvfforge %s", c.short, c.name)
	if c.args != "" {
		fmt.Fprint(w, " "+c.args)
	}
	fmt.Fprintln(w)
	section := func(title string, want bool) {
		first := true
		fs.VisitAll(func(f *flag.Flag) {
			if own[f.Name] != want {
				return
			}
			if first {
				fmt.Fprintf(w, "\n%s:\n", title)
				first = false
			}
			value, usage := flag.UnquoteUsage(f)
			fmt.Fprintf(w, "  %-28s %s\n", strings.TrimSpace("--"+f.Name+" "+value), usage)
		})
	}
	section("Flags", true)
	section("Global flags", false)
}

func (e *env) printUsage(group string) {
	w := e.out
	if group == "" {
		fmt.Fprintf(w, "pvfforge %s - inspect and safely edit DNF Script.pvf archives\n\n", Version)
		fmt.Fprintf(w, "Usage: pvfforge [global flags] <command> [flags] [arguments]\n")
	}
	fmt.Fprintf(w, "\nCommands:\n")
	for _, c := range commands {
		if group == "" || strings.HasPrefix(c.name, group+" ") {
			fmt.Fprintf(w, "  %-20s %s\n", c.name, c.short)
		}
	}
	fmt.Fprint(w, `
Global flags (anywhere on the command line):
  --pvf path           primary Script.pvf               PVFFORGE_PVF
  --ref path           read-only reference PVF          PVFFORGE_REF_PVF
  --client dir         game client or ImagePacks2       PVFFORGE_CLIENT_DIR
  --kb dir             knowledge base                   PVFFORGE_KB_DIR
  --session dir        staging session                  PVFFORGE_SESSION_DIR
  --encoding name      auto|tw|cn|kr|jp|utf8            PVFFORGE_ENCODING
  --config file        config file, default:
`)
	fmt.Fprintf(w, "                       %s\n", app.DefaultConfigPath())
	fmt.Fprint(w, `  --json               print JSON

Edits are staged and never touch the original PVF; 'repack' writes a new one.
'slim pvf' and 'slim client' only report unless told to stage or export; add --dry-run to preview that.
JSON arguments also accept @file, or - for standard input.
Run 'pvfforge help <command>' for its flags.
`)
}

func exactly(args []string, what string) (string, error) {
	switch {
	case len(args) == 0:
		return "", usagef("%s is required", what)
	case len(args) > 1:
		return "", usagef("unexpected argument %q", args[1])
	}
	return args[0], nil
}

func none(args []string) error {
	if len(args) > 0 {
		return usagef("unexpected argument %q", args[0])
	}
	return nil
}

func (e *env) jsonArg(flagName, v string) ([]byte, error) {
	var data []byte
	var err error
	switch {
	case v == "-":
		data, err = io.ReadAll(e.stdin)
	case strings.HasPrefix(v, "@"):
		data, err = os.ReadFile(v[1:])
	default:
		return []byte(v), nil
	}
	if err != nil {
		return nil, fmt.Errorf("--%s: %w", flagName, err)
	}
	return []byte(strings.TrimPrefix(string(data), "\ufeff")), nil
}

func jsonList[T any](e *env, flagName, v string) ([]T, error) {
	if v == "" {
		return nil, nil
	}
	data, err := e.jsonArg(flagName, v)
	if err != nil {
		return nil, err
	}
	list, err := ops.DecodeList[T](data)
	if err != nil {
		return nil, usagef("--%s: %v", flagName, err)
	}
	return list, nil
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
