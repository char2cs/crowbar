package status

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

const gitTemplate = "git"

type ExecGit struct {
	exec *process.Exec
}

func NewExecGit(repo *fake.Repo) *ExecGit {
	return &ExecGit{exec: repo.Process()}
}

func (g *ExecGit) Run(
	dir string,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	return g.Feed(dir, nil, args...)
}

func (g *ExecGit) Feed(
	dir string,
	input []byte,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir, Stdin: input})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type ScriptedGit struct {
	replies map[string]cli.Result
	failure error
}

func NewScriptedGit(replies map[string]cli.Result) *ScriptedGit {
	return &ScriptedGit{replies: replies}
}

func NewFailingGit(failure error) *ScriptedGit {
	return &ScriptedGit{failure: failure}
}

func (g *ScriptedGit) Feed(
	dir string,
	_ []byte,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	return g.Run(dir, args...)
}

func (g *ScriptedGit) Run(
	_ string,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	if g.failure != nil {
		return cli.Result{}, g.failure
	}
	reply, found := g.replies[strings.Join(args, " ")]
	if !found {
		return cli.Result{ExitCode: 1}, nil
	}
	return reply, nil
}

type Notes struct {
	Messages []string
}

func (n *Notes) Warn(message string) {
	n.Messages = append(n.Messages, message)
}
