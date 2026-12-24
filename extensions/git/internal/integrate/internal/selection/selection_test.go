package selection_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/selection"
)

var errGit = errors.New("git")

type scriptedGit struct {
	staged    cli.Result
	untracked cli.Result
	failOn    string
}

func (g scriptedGit) Run(
	_ string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if args[0] == g.failOn {
		return cli.Result{}, errGit
	}
	if args[0] == "ls-files" {
		return g.untracked, nil
	}
	return g.staged, nil
}

type splitCase struct {
	name    string
	git     scriptedGit
	chosen  []string
	adding  []string
	leaving []string
	failure string
}

func (tc splitCase) run(t *testing.T) {
	adding, leaving, err := selection.Split(tc.git, "/r", tc.chosen)
	if tc.failure != "" {
		if err == nil || !strings.Contains(err.Error(), tc.failure) {
			t.Fatalf("err = %v, want %q", err, tc.failure)
		}
		return
	}
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if !slices.Equal(adding, tc.adding) || !slices.Equal(leaving, tc.leaving) {
		t.Fatalf("adding %q leaving %q, want %q and %q", adding, leaving, tc.adding, tc.leaving)
	}
}

func staged(records ...string) cli.Result {
	return cli.Result{Stdout: strings.Join(records, "\x00") + "\x00"}
}

func TestSplit(t *testing.T) {
	broken := cli.Result{ExitCode: 128, Stderr: "fatal: broken"}
	cases := []splitCase{
		{name: "nothing staged", chosen: []string{"a"}, adding: []string{"a"}},
		{
			name:    "a copy leaves only the new file behind",
			git:     scriptedGit{staged: staged("C75", "a", "b")},
			chosen:  []string{"a"},
			adding:  []string{"a"},
			leaving: []string{"b"},
		},
		{
			name:    "a rename nobody chose leaves both names",
			git:     scriptedGit{staged: staged("R100", "old", "new", "D", "gone")},
			chosen:  []string{"x"},
			adding:  []string{"x"},
			leaving: []string{"new", "old", "gone"},
		},
		{name: "a staged read that cannot run", git: scriptedGit{failOn: "diff"}, failure: "read staged files"},
		{name: "a staged read git refuses", git: scriptedGit{staged: broken}, failure: "fatal: broken"},
		{
			name:    "an untracked read git refuses",
			git:     scriptedGit{staged: staged("D", "a"), untracked: broken},
			chosen:  []string{"a"},
			failure: "fatal: broken",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
