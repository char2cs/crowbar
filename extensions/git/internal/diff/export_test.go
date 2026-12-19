package diff

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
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
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type RecordingGit struct {
	inner port.Git
	calls []string
}

func NewRecordingGit(inner port.Git) *RecordingGit {
	return &RecordingGit{inner: inner}
}

func (g *RecordingGit) Run(
	dir string,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	g.calls = append(g.calls, strings.Join(args, " "))
	return g.inner.Run(dir, args...)
}

func (g *RecordingGit) Calls() []string {
	return g.calls
}

type Reply func(args []string) (cli.Result, error)

type ScriptedGit struct {
	reply Reply
	calls []string
}

func NewFuncGit(reply Reply) *ScriptedGit {
	return &ScriptedGit{reply: reply}
}

func NewScriptedGit(replies map[string]cli.Result) *ScriptedGit {
	return NewFuncGit(keyedReplies(replies).reply)
}

func NewFixedGit(out cli.Result) *ScriptedGit {
	return NewFuncGit(fixedReply{out: out}.reply)
}

func NewBrokenGit(failure error) *ScriptedGit {
	return NewFuncGit(fixedReply{failure: failure}.reply)
}

func (g *ScriptedGit) Run(
	_ string,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	g.calls = append(g.calls, strings.Join(args, " "))
	return g.reply(args)
}

func (g *ScriptedGit) Calls() []string {
	return g.calls
}

type keyedReplies map[string]cli.Result

func (k keyedReplies) reply(args []string) (
	out cli.Result,
	err error,
) {
	out, found := k[strings.Join(args, " ")]
	if !found {
		return cli.Result{ExitCode: 1}, nil
	}
	return out, nil
}

type fixedReply struct {
	out     cli.Result
	failure error
}

func (f fixedReply) reply([]string) (
	out cli.Result,
	err error,
) {
	return f.out, f.failure
}
