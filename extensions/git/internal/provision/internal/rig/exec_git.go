package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
)

type ExecGit struct {
	Exec    *process.Exec
	Failure error
}

func (g *ExecGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if g.Failure != nil {
		return cli.Result{}, g.Failure
	}
	child, err := g.Exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

func startOf(parent lineage.Parent) string {
	if parent.Branch == "" {
		return "HEAD"
	}
	return parent.Branch
}
