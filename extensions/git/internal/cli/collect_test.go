package cli_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

type outputCase struct {
	name  string
	reply reply
	want  cli.Result
}

func (c outputCase) run(t *testing.T) {
	got, err := newRig(c.reply).runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: repoDir})
	requireNoError(t, err)
	requireEqual(t, got, c.want)
}

func TestRunnerReturnsOutputAndExit(t *testing.T) {
	cases := []outputCase{
		{name: "stdout", reply: stdoutOf("main\n"), want: cli.Result{Stdout: "main\n"}},
		{name: "interleaved streams", reply: reply{chunks: []spawn.Chunk{{Data: []byte("a")}, {Stderr: true, Data: []byte("warn")}, {Data: []byte("b")}}}, want: cli.Result{Stdout: "ab", Stderr: "warn"}},
		{name: "non zero exit is a result", reply: lockedReply("fatal"), want: cli.Result{Stderr: "fatal", ExitCode: 128}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRunnerHandsTheOutputOverAsItArrives(t *testing.T) {
	r := newRig(reply{chunks: []spawn.Chunk{{Data: []byte("a")}, {Stderr: true, Data: []byte("warn")}, {Data: []byte("b")}}})
	out := &arrivals{}

	got, err := r.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: repoDir, Stdout: out})

	requireNoError(t, err)
	requireEqual(t, got, cli.Result{Stderr: "warn"})
	requireEqual(t, out.chunks, []string{"a", "b"})
}

func TestRunnerStopsAProgramWhoseReaderHasEnough(t *testing.T) {
	r := newRig(stdoutOf("a"))

	got, err := r.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: repoDir, Stdout: &arrivals{failure: output.ErrEnough}})

	requireNoError(t, err)
	requireEqual(t, got, cli.Result{})
	requireEqual(t, r.process.killed, 1)
}

func TestRunnerFailsWhenTheOutputDoesNotFit(t *testing.T) {
	r := newRig(stdoutOf(strings.Repeat("x", 9<<20)))

	_, err := r.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: repoDir})

	requireIs(t, err, output.ErrTooLarge)
	requireEqual(t, r.process.killed, 1)
}

type arrivals struct {
	chunks  []string
	failure error
}

func (a *arrivals) Write(data []byte) (
	taken int,
	err error,
) {
	a.chunks = append(a.chunks, string(data))
	return len(data), a.failure
}

type errorCase struct {
	name       string
	reply      reply
	wantKilled int
}

func (c errorCase) run(t *testing.T) {
	r := newRig(c.reply)
	_, err := r.runner.Run(cli.Request{Template: cli.TemplateGh, Cwd: repoDir})
	requireIs(t, err, fault.NewError(fault.KindTimeout, "deadline"))
	requireEqual(t, r.process.killed, c.wantKilled)
}

func TestRunnerReturnsWrappedErrors(t *testing.T) {
	timeout := fault.NewError(fault.KindTimeout, "deadline")
	cases := []errorCase{
		{name: "run", reply: reply{runErr: timeout}},
		{name: "read kills the child", reply: reply{readErr: timeout}, wantKilled: 1},
		{name: "wait", reply: reply{waitErr: timeout}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
