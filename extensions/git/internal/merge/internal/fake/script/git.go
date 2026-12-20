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

func New(sc Script) Git {
	git := &scriptedGit{script: sc, present: map[string]bool{}, unmerged: sc.UnmergedBefore}
	for _, name := range sc.Existing {
		git.present[scriptGit+name] = true
	}
	return git
}
