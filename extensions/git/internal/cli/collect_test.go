package cli_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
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
