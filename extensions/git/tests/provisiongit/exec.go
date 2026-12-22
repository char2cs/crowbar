package provisiongit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

const (
	GitTemplate  = "git"
	RepoPrefix   = "repo:"
	WorktreeMark = "/wt:"
	BranchMark   = "/branch:"
)

type Exec struct {
	Exec    *process.Exec
	Failure error
}

func (g *Exec) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if g.Failure != nil {
		return cli.Result{}, g.Failure
	}
	child, err := g.Exec.Run(process.Command{Template: GitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}
