package status

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

const gitTemplate = "git"

type ExecGit struct {
	exec *fake.Exec
}

func NewExecGit(repo *fake.Repo) *ExecGit {
	return &ExecGit{exec: repo.Process()}
}

func (g *ExecGit) Run(
	dir string,
	args ...string,
) (
	out Output,
	err error,
) {
	child, err := g.exec.Run(fake.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return Output{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return Output{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type ScriptedGit struct {
	replies map[string]Output
	failure error
}

func NewScriptedGit(replies map[string]Output) *ScriptedGit {
	return &ScriptedGit{replies: replies}
}

func NewFailingGit(failure error) *ScriptedGit {
	return &ScriptedGit{failure: failure}
}

func (g *ScriptedGit) Run(
	_ string,
	args ...string,
) (
	out Output,
	err error,
) {
	if g.failure != nil {
		return Output{}, g.failure
	}
	reply, found := g.replies[strings.Join(args, " ")]
	if !found {
		return Output{ExitCode: 1}, nil
	}
	return reply, nil
}
