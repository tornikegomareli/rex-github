// rexgithub is the helper program of the rex-github plugin.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/tornikegomareli/rex-github/internal/prs"
	"github.com/tornikegomareli/rex-github/internal/rex"
)

const usage = `usage:
  rexgithub                                  show a repository's pull requests and issues, and the panes whose agents work on them
  rexgithub scope BLOCK                      make the inbox show the repository of BLOCK's folder
  rexgithub diff --dir D [--remote R] REPO NUMBER
  rexgithub pause                            keep the Rex app from moving the next pane for a second`

func main() {
	args := os.Args[1:]
	var err error
	switch {
	case len(args) == 0:
		err = prs.Run(prs.Options{Self: os.Getenv("REX_BLOCK")})
	case args[0] == "scope" && len(args) == 2:
		err = prs.SetScope(args[1])
	case args[0] == "diff":
		fs := flag.NewFlagSet("diff", flag.ExitOnError)
		dir := fs.String("dir", ".", "a clone of the repository")
		remote := fs.String("remote", "origin", "the remote of the repository on GitHub")
		fs.Parse(args[1:])
		number, nerr := strconv.Atoi(fs.Arg(1))
		if fs.NArg() != 2 || nerr != nil {
			exit(2, usage)
		}
		err = prs.Diff(*dir, *remote, fs.Arg(0), number)
	case args[0] == "pause":
		rex.PauseMotion()()
	case args[0] == "resume":
		// PauseMotion starts this to restore the settings it turned off.
		rex.Resume(args[1:], time.Second)
	default:
		exit(2, usage)
	}
	if err != nil {
		exit(1, "rexgithub: "+err.Error())
	}
}

func exit(code int, msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(code)
}
