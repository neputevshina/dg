package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/docopt/docopt.go"
	"golang.org/x/exp/constraints"
)

func call(p ...string) error {
	c := exec.Command(p[0], p[1:]...)
	c.Stderr = os.Stderr
	c.Stdout = os.Stdout

	for i, s := range p {
		if strings.Contains(s, ` `) {
			p[i] = `"` + s + `"`
		}
	}
	fmt.Println("\033[33m" + strings.Join(p, ` `) + "\033[0m")

	return c.Run()
}

// TODO See https://github.com/docopt/docopt/blob/master/examples/git/git.py
const usage = `dg: a dilettante's git
© 2026 neputevshina
github.com/neputevshina/dg

Usage: 
	dg <command> [<args>...]

Commands dg is overlaying are:
	clone 		Clone a repository resolving all submodules.
	commit		Commit changes.
	track		Track new files in the repository.
	diff		Show the differences between commits.
	help		Show this message or a help for a specific subcommand.

Commands dg is removing are:
	difftool → diff
	add → track

Every other command dg doesn't know about is bypaseed to git.
`

var registry = map[string]Command{
	`commit`: &CommandCommit{},
}

func nonusage(usage string) {
	fmt.Fprintln(os.Stderr, usage)
	os.Exit(1)
}

type CommandEtc struct {
}

type Command interface {
	Usage() string
	Run(tree docopt.Opts, _ CommandEtc)
}

func main() {
	par := func(usage string) *docopt.Parser {
		return &docopt.Parser{
			HelpHandler: func(err error, _ string) {
				if err != nil {
					nonusage(usage)
				} else {
					fmt.Println(usage)
					os.Exit(0)
				}
			},
		}
	}

	// Bodges because docopt itself can't do that.
	argsplit := -1
	for i, s := range os.Args {
		if _, ok := registry[s]; ok {
			argsplit = i
			break
		}
	}

	if argsplit < 0 {
		nonusage(usage)
	}
	tree, _ := par(usage).ParseArgs(usage, os.Args[1:argsplit+1], "")
	cmd := tree[`<command>`].(string)
	s, ok := registry[cmd]
	if !ok {
		nonusage(usage)
	}
	u := s.Usage()
	tree, _ = par(u).ParseArgs(u, os.Args[argsplit:], "")
	s.Run(tree, CommandEtc{})
}

func abs[T constraints.Signed | constraints.Float](a T) T {
	if a < 0 {
		return -a
	}
	return a
}

var println = fmt.Println
