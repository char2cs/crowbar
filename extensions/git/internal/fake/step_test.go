package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestStepAnswersOnlyTheExactCommand(t *testing.T) {
	step := fake.Step{Template: "git", Args: []string{"status", "--porcelain=v2"}, Stdout: "ok"}
	cases := []struct {
		name    string
		command fake.Command
		want    bool
	}{
		{name: "same template and args", command: fake.Command{Template: "git", Args: []string{"status", "--porcelain=v2"}}, want: true},
		{name: "other template", command: fake.Command{Template: "gh", Args: []string{"status", "--porcelain=v2"}}},
		{name: "other args", command: fake.Command{Template: "git", Args: []string{"status"}}},
		{name: "extra args", command: fake.Command{Template: "git", Args: []string{"status", "--porcelain=v2", "-z"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scripted := fake.NewScripted(fake.NewFaults())
			scripted.Script(step)
			_, err := scripted.Run(tc.command)
			requireEqual(t, err == nil, tc.want)
		})
	}
}

func TestStepOutputBecomesChunks(t *testing.T) {
	cases := []struct {
		name       string
		step       fake.Step
		wantStdout string
		wantStderr string
		wantExit   int32
	}{
		{name: "stdout only", step: fake.Step{Template: "git", Stdout: "out"}, wantStdout: "out"},
		{name: "stderr and exit code", step: fake.Step{Template: "git", Stderr: "fatal", Exit: 128}, wantStderr: "fatal", wantExit: 128},
		{name: "silent success", step: fake.Step{Template: "git"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scripted := fake.NewScripted(fake.NewFaults())
			scripted.Script(tc.step)
			child, err := scripted.Run(fake.Command{Template: "git"})
			requireNoError(t, err)
			stdout, stderr := child.Output()
			exit, _ := child.Wait()
			requireEqual(t, string(stdout), tc.wantStdout)
			requireEqual(t, string(stderr), tc.wantStderr)
			requireEqual(t, exit, tc.wantExit)
		})
	}
}
