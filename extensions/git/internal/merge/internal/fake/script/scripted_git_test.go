package script_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/script"
)

type runCase struct {
	name       string
	script     script.Script
	args       []string
	wantStdout string
	wantExit   int
}

func (tc runCase) run(t *testing.T) {
	git := script.New(tc.script)
	result, err := git.Run(script.Dir, tc.args...)
	failed := err != nil || result.Stdout != tc.wantStdout || result.ExitCode != tc.wantExit
	if failed {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
	if got := git.Calls(); len(got) != 1 {
		t.Fatalf("calls = %v", got)
	}
}

func TestRunAnswersScriptedCommands(t *testing.T) {
	cases := []runCase{
		{name: "git dir", args: []string{"rev-parse", "--git-dir"}, wantStdout: ".git\n"},
		{name: "head", args: []string{"rev-parse", "HEAD"}, wantStdout: "tip\n"},
		{name: "no unmerged files", args: []string{"ls-files", "--unmerged"}},
		{name: "unmerged files", script: script.Script{UnmergedBefore: true}, args: []string{"ls-files", "--unmerged"}, wantStdout: "100644 abc 1\ta.txt\n"},
		{name: "scripted merge failure", script: script.Script{Merge: script.Boom()}, args: []string{"merge", "--no-ff", "--no-edit", "--", "feat"}, wantExit: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
