package fake_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type execCase struct {
	name       string
	command    fake.Command
	wantStdout string
	wantStderr string
	wantExit   int32
	wantKind   fake.ErrorKind
}

func (c execCase) run(t *testing.T) {
	child, err := fake.NewExec(fake.NewFaults(), t.TempDir()).Run(c.command)
	if c.wantKind != "" {
		requireKind(t, err, c.wantKind)
		return
	}
	requireNoError(t, err)
	stdout, stderr := child.Output()
	exit, _ := child.Wait()
	requireEqual(t, strings.HasPrefix(string(stdout), c.wantStdout), true)
	requireEqual(t, strings.TrimSpace(string(stderr)), c.wantStderr)
	requireEqual(t, exit, c.wantExit)
}

func TestExecRunsRealCommands(t *testing.T) {
	timeout := uint32(50)
	env := []fake.Pair{{Key: "FIXTURE", Value: "yes"}}
	cases := []execCase{
		{name: "stdout and success", command: fake.Command{Template: "git", Args: []string{"--version"}}, wantStdout: "git version"},
		{name: "stdin reaches the process", command: fake.Command{Template: "cat", Stdin: []byte("piped")}, wantStdout: "piped"},
		{name: "environment is passed", command: fake.Command{Template: "sh", Args: []string{"-c", "printf %s \"$FIXTURE\""}, Env: env}, wantStdout: "yes"},
		{name: "cwd is honoured", command: fake.Command{Template: "pwd", Cwd: "/"}, wantStdout: "/"},
		{name: "non-zero exit is a result not an error", command: fake.Command{Template: "sh", Args: []string{"-c", "echo bad >&2; exit 3"}}, wantStderr: "bad", wantExit: 3},
		{name: "missing binary is unavailable", command: fake.Command{Template: "crowbar-no-such-binary"}, wantKind: fake.KindUnavailable},
		{name: "deadline is a timeout", command: fake.Command{Template: "sh", Args: []string{"-c", "while :; do :; done"}, TimeoutMs: &timeout}, wantKind: fake.KindTimeout},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestExecRecordsCommandsAndHonoursFaults(t *testing.T) {
	faults := fake.NewFaults()
	process := fake.NewExec(faults, t.TempDir())
	faults.Inject(fake.CallProcessRun, fake.NewError(fake.KindDeniedRefused, "grant"), 1)
	_, err := process.Run(fake.Command{Template: "git"})
	requireKind(t, err, fake.KindDeniedRefused)
	command := fake.Command{Template: "git", Args: []string{"--version"}}
	_, err = process.Run(command)
	requireNoError(t, err)
	requireEqual(t, process.Commands(), []fake.Command{command})
}
