package process_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/tests/fake/process"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type execCase struct {
	name       string
	command    fakeprocess.Command
	wantStdout string
	wantStderr string
	wantExit   int32
	wantKind   fault.ErrorKind
}

func (c execCase) run(t *testing.T) {
	child, err := fakeprocess.NewExec(fault.NewFaults(), t.TempDir()).Run(c.command)
	if c.wantKind != "" {
		expect.Kind(t, err, c.wantKind)
		return
	}
	expect.NoError(t, err)
	stdout, stderr := child.Output()
	exit, _ := child.Wait()
	expect.Equal(t, strings.HasPrefix(string(stdout), c.wantStdout), true)
	expect.Equal(t, strings.TrimSpace(string(stderr)), c.wantStderr)
	expect.Equal(t, exit, c.wantExit)
}

func TestExecRunsRealCommands(t *testing.T) {
	timeout := uint32(50)
	env := []view.Pair{{Key: "FIXTURE", Value: "yes"}}
	cases := []execCase{
		{name: "stdout and success", command: fakeprocess.Command{Template: "git", Args: []string{"--version"}}, wantStdout: "git version"},
		{name: "stdin reaches the process", command: fakeprocess.Command{Template: "sh", Args: []string{"-c", "cat"}, Stdin: []byte("piped")}, wantStdout: "piped"},
		{name: "environment is passed", command: fakeprocess.Command{Template: "sh", Args: []string{"-c", "printf %s \"$FIXTURE\""}, Env: env}, wantStdout: "yes"},
		{name: "cwd is honoured", command: fakeprocess.Command{Template: "sh", Args: []string{"-c", "pwd"}, Cwd: "/"}, wantStdout: "/"},
		{name: "non-zero exit is a result not an error", command: fakeprocess.Command{Template: "sh", Args: []string{"-c", "echo bad >&2; exit 3"}}, wantStderr: "bad", wantExit: 3},
		{name: "missing binary is unavailable", command: fakeprocess.Command{Template: "crowbar-no-such-binary"}, wantKind: fault.KindUnavailable},
		{name: "deadline is a timeout", command: fakeprocess.Command{Template: "sh", Args: []string{"-c", "while :; do :; done"}, TimeoutMs: &timeout}, wantKind: fault.KindTimeout},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestExecRecordsCommandsAndHonoursFaults(t *testing.T) {
	faults := fault.NewFaults()
	process := fakeprocess.NewExec(faults, t.TempDir())
	faults.Inject(fault.CallProcessRun, fault.NewError(fault.KindDeniedRefused, "grant"), 1)
	_, err := process.Run(fakeprocess.Command{Template: "git"})
	expect.Kind(t, err, fault.KindDeniedRefused)
	command := fakeprocess.Command{Template: "git", Args: []string{"--version"}}
	_, err = process.Run(command)
	expect.NoError(t, err)
	expect.Equal(t, process.Commands(), []fakeprocess.Command{command})
}
