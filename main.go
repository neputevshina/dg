package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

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
github.com/neputevshina/dg

Usage: 
	dg clone <url>
	dg commit <message> [--amend <timestamp>]
	dg add <filename>...

Options:
	-h, --help	Show this message.
`

func nonusage() {
	fmt.Fprintln(os.Stderr, usage)
	os.Exit(1)
}

func main() {
	docopt.DefaultParser = &docopt.Parser{
		HelpHandler: func(err error, _ string) {
			if err != nil {
				nonusage()
			} else {
				fmt.Println(usage)
				os.Exit(0)
			}
		},
	}
	tree, _ := docopt.ParseDoc(usage)
	switch {
	case tree[`commit`].(bool):
		if tree[`--amend`].(bool) {
			i, err := strconv.Atoi(tree[`<timestamp>`].(string))
			if err != nil {
				fmt.Fprintln(os.Stderr, `
dg: Timestamp for --amend is not an integer.

Please see dg -h to get usage information.`[1:])
				os.Exit(1)
			}
			j := time.Now().Unix()
			if abs(int64(i)-j) > 5 {
				fmt.Fprintln(os.Stderr, `
dg: Denied “git commit --amend” to preserve idempotence.

The difference between current timestamp and argument of 
--amend can't be more than 5 seconds.

You probably should setup a hot key to insert it for you.

NEVER use --amend with $(date +%s), it destroys the point 
of using “dg”.`[1:])
				os.Exit(0)
			}
			call(`git`, `commit`, `--amend`, `-a`, `-m`, tree[`<message>`].(string))
			fmt.Println(`Cooldown 5s after unsafe operation...`)
			time.Sleep(5 * time.Second)
			os.Exit(0)
		}
		call(`git`, `commit`, `-a`, `-m`, tree[`<message>`].(string))
	}
}

func abs[T constraints.Signed | constraints.Float](a T) T {
	if a < 0 {
		return -a
	}
	return a
}

var println = fmt.Println
