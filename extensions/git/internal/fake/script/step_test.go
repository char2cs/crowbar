package script_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/script"
)

func TestStepAnswersOnlyTheExactCommand(t *testing.T) {
	step := script.Step{Template: "git", Args: []string{"status", "--porcelain=v2"}, Stdout: "ok"}
	cases := []struct {
		name    string
		command process.Command
		want    bool
	}{
		{name: "same template and args", command: process.Command{Template: "git", Args: []string{"status", "--porcelain=v2"}}, want: true},
		{name: "other template", command: process.Command{Template: "gh", Args: []string{"status", "--porcelain=v2"}}},
		{name: "other args", command: process.Command{Template: "git", Args: []string{"status"}}},
		{name: "extra args", command: process.Command{Template: "git", Args: []string{"status", "--porcelain=v2", "-z"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scripted := script.NewScripted(fault.NewFaults())
			scripted.Script(step)
			_, err := scripted.Run(tc.command)
			expect.Equal(t, err == nil, tc.want)
		})
	}
}

func TestStepOutputBecomesChunks(t *testing.T) {
	cases := []struct {
		name       string
		step       script.Step
		wantStdout string
		wantStderr string
		wantExit   int32
	}{
		{name: "stdout only", step: script.Step{Template: "git", Stdout: "out"}, wantStdout: "out"},
		{name: "stderr and exit code", step: script.Step{Template: "git", Stderr: "fatal", Exit: 128}, wantStderr: "fatal", wantExit: 128},
		{name: "silent success", step: script.Step{Template: "git"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scripted := script.NewScripted(fault.NewFaults())
			scripted.Script(tc.step)
			child, err := scripted.Run(process.Command{Template: "git"})
			expect.NoError(t, err)
			stdout, stderr := child.Output()
			exit, _ := child.Wait()
			expect.Equal(t, string(stdout), tc.wantStdout)
			expect.Equal(t, string(stderr), tc.wantStderr)
			expect.Equal(t, exit, tc.wantExit)
		})
	}
}
