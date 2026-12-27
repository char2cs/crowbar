package diff

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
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

func (g *ExecGit) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Run(dir, args...)
	return process.Replay(out, result, err)
}

type RecordingGit struct {
	inner port.Streams
	calls []string
}

func NewRecordingGit(inner port.Streams) *RecordingGit {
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

func (g *RecordingGit) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Run(dir, args...)
	return process.Replay(out, result, err)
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

func (g *ScriptedGit) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Run(dir, args...)
	return process.Replay(out, result, err)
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

const (
	LargeFiles  = 10_000
	largeChunks = 100
	LargePath   = "packages/generated.json"
	largeLine   = `+{"row": 6834, "name": "generated \"6834\" value", "tags": ["a", "b"]}` + "\n"
)

type LargeGit struct{}

func largeName(index int) string {
	return fmt.Sprintf("packages/module-%03d/generated/file-%05d.json", index%97, index)
}

func perFile(line func(name string) string) string {
	var text strings.Builder
	for index := range LargeFiles {
		text.WriteString(line(largeName(index)))
	}
	return text.String()
}

func (LargeGit) Run(
	_ string,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	if slices.Contains(args, arg.NumstatFlag) {
		return cli.Result{Stdout: perFile(func(name string) string { return "12\t1\t" + name + "\x00" })}, nil
	}
	if slices.Contains(args, arg.NameStatusFlag) {
		return cli.Result{Stdout: perFile(func(name string) string { return "M\x00" + name + "\x00" })}, nil
	}
	if slices.Contains(args, arg.RevParseOp) {
		return cli.Result{Stdout: "head\n"}, nil
	}
	return cli.Result{}, nil
}

func (LargeGit) Stream(
	_ string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if args[len(args)-1] == arg.PathsFollow {
		return cli.Result{}, writeEach(out, LargeFiles, func(index int) string {
			name := largeName(index)
			return "diff --git a/" + name + " b/" + name + "\n--- a/" + name + "\n+++ b/" + name +
				"\n@@ -1,1 +1,13 @@\n-b\n" + strings.Repeat(largeLine, 13)
		})
	}
	header := fmt.Sprintf("diff --git a/%[1]s b/%[1]s\n--- /dev/null\n+++ b/%[1]s\n@@ -0,0 +1,90000 @@\n", LargePath)
	if _, err = io.WriteString(out, header); err != nil {
		return cli.Result{}, err
	}
	chunk := strings.Repeat(largeLine, 900)
	return cli.Result{}, writeEach(out, largeChunks, func(int) string { return chunk })
}

func writeEach(
	out io.Writer,
	count int,
	text func(index int) string,
) (
	err error,
) {
	for index := range count {
		_, err = io.WriteString(out, text(index))
		if errors.Is(err, output.ErrEnough) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}
