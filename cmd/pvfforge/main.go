package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"pvfforge/internal/cli"
	"pvfforge/internal/gui"
	"pvfforge/internal/pvf"
)

func main() {
	args := os.Args[1:]
	if shouldRunGUI(args) {
		runGUI(args)
		return
	}
	os.Exit(cli.Run(args, os.Stdin, os.Stdout, os.Stderr))
}

func shouldRunGUI(args []string) bool {
	if len(args) == 0 {
		return true
	}
	valueFlags := map[string]bool{
		"--pvf": true, "-pvf": true,
		"--ref": true, "-ref": true,
		"--client": true, "-client": true,
		"--kb": true, "-kb": true,
		"--session": true, "-session": true,
		"--encoding": true, "-encoding": true,
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-h" || a == "--help" || a == "-v" || a == "--version" {
			return false
		}
		if strings.HasPrefix(a, "-") {
			if eq := strings.IndexByte(a, '='); eq > 0 {
				if !valueFlags[a[:eq]] {
					return false
				}
				continue
			}
			if valueFlags[a] {
				i++
				continue
			}
			return false
		}

		return false
	}
	return true
}

func runGUI(args []string) {
	fs := flag.NewFlagSet("pvfforge", flag.ExitOnError)
	var f gui.Flags
	var enc string
	fs.StringVar(&f.PVF, "pvf", "", "primary Script.pvf")
	fs.StringVar(&f.Ref, "ref", "", "read-only reference PVF")
	fs.StringVar(&f.Client, "client", "", "game client or ImagePacks2 directory")
	fs.StringVar(&f.KB, "kb", "", "local knowledge base directory")
	fs.StringVar(&f.Session, "session", "", "staging session directory")
	fs.StringVar(&enc, "encoding", "", "PVF text encoding: auto|tw|cn|kr|jp|utf8")
	_ = fs.Parse(args)

	if enc != "" {
		parsed, err := pvf.ParseEncoding(enc)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		f.Encoding = parsed
	}
	if err := gui.Run(f); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
