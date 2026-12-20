package script

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
)

const (
	Dir       = "/repo"
	scriptGit = "/repo/.git/"
	MergeCmd  = "merge --no-ff --no-edit -- feat"
)

type Git interface {
	Run(
		dir string,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Stat(path string) (
		entry file.Entry,
		err error,
	)
	Calls() []string
}

func New(sc Script) (git Git) {
	scripted := &scriptedGit{script: sc, present: map[string]bool{}, unmerged: sc.UnmergedBefore}
	for _, name := range sc.Existing {
		scripted.present[scriptGit+name] = true
	}
	git = scripted
	return git
}

func Boom() cli.Result {
	return cli.Result{ExitCode: 1, Stderr: "fatal: boom"}
}

func CannotAbort() cli.Result {
	return cli.Result{ExitCode: 128, Stderr: "cannot abort"}
}
