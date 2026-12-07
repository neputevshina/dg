package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/docopt/docopt.go"
)

type CommandCommit struct{}

func (c *CommandCommit) Usage() string {
	return `
Commit changes.

Usage:
	dg commit <message> [--amend <timestamp>]
`[1:]
}

// TODO
/*
	`clone`: `Clone a repository resolving all submodules.

Usage:
	dg clone <url>
`,
`track`: `Track new files in the repository.

Usage:
	dg track <filename>...
`,
	`diff`: `Show the differences between commits.

Usage:
	dg diff <commit1> [<commit2>] [-- <path>...]
`,
*/

func (c *CommandCommit) Run(tree docopt.Opts, _ CommandEtc) {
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
of using dg.`[1:])
			os.Exit(0)
		}
		call(`git`, `commit`, `--amend`, `-a`, `-m`, tree[`<message>`].(string))
		fmt.Println(`Cooldown 5s after unsafe operation...`)
		time.Sleep(5 * time.Second)
		os.Exit(0)
	}
	call(`git`, `commit`, `-a`, `-m`, tree[`<message>`].(string))
}
