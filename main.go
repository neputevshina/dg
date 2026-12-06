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
const usage = `gi: a dilletante's git
github.com/neputevshina/gi

Usage: 
	gi clone <url>
	gi commit <message> [--amend <timestamp>]
	gi add <filename>...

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
				fmt.Fprintln(os.Stderr, `gi: Timestamp for --amend is not integer.`)
				fmt.Fprintln(os.Stderr)
				fmt.Fprintln(os.Stderr, `Please see gi -h to get usage information.`)
				os.Exit(1)
			}
			j := time.Now().Unix()
			if abs(int64(i)-j) > 5 {
				fmt.Fprintln(os.Stderr, `gi: Denied “git commit --amend” to preserve idempotence.`)
				fmt.Fprintln(os.Stderr)
				fmt.Fprintln(os.Stderr, "The difference between current timestamp and argument of "+
					"--amend can't be more than 5 seconds.")
				fmt.Fprintln(os.Stderr, "You probably should setup a hot key to insert it for you.")
				fmt.Fprintln(os.Stderr)
				fmt.Fprintln(os.Stderr, "NEVER use --amend with $(date +%s), it destroys the point of using “gi”.")
				os.Exit(0)
			}
			call(`git`, `commit`, `--amend`, `-a`, `-m`, tree[`<message>`].(string))
			fmt.Println(`Cooldown after 5s unsafe operation...`)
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
