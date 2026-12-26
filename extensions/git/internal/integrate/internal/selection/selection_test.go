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
	merging   bool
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
	if args[0] == "rev-parse" && !g.merging {
		return cli.Result{ExitCode: 1}, nil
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
	skipped []string
	adding  []string
	leaving []string
	failure string
}

func (tc splitCase) run(t *testing.T) {
	adding, leaving, err := selection.Split(tc.git, "/r", tc.chosen, tc.skipped)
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

func spec(path string) string {
	return ":(top,literal)" + path
}

func staged(records ...string) cli.Result {
	return cli.Result{Stdout: strings.Join(records, "\x00") + "\x00"}
}

func TestSplit(t *testing.T) {
	broken := cli.Result{ExitCode: 128, Stderr: "fatal: broken"}
	cases := []splitCase{
		{name: "nothing staged", chosen: []string{"a"}, adding: []string{spec("a")}},
		{
			name:    "a copy leaves only the new file behind",
			git:     scriptedGit{staged: staged("C75", "a", "b")},
			chosen:  []string{"a"},
			skipped: []string{"b"},
			adding:  []string{spec("a")},
			leaving: []string{spec("b")},
		},
		{
			name:    "a skipped rename leaves both names",
			git:     scriptedGit{staged: staged("R100", "old", "new", "D", "gone")},
			chosen:  []string{"x"},
			skipped: []string{"new", "gone"},
			adding:  []string{spec("x")},
			leaving: []string{spec("new"), spec("old"), spec("gone")},
		},
		{name: "a staged change that was not offered stays", git: scriptedGit{staged: staged("M", "a")}},
		{
			name:    "a part of a merge",
			git:     scriptedGit{staged: staged("M", "a"), merging: true},
			skipped: []string{"a"},
			failure: "merge is in progress",
		},
		{
			name:    "a part of an unmerged index",
			git:     scriptedGit{staged: staged("U", "a")},
			skipped: []string{"a"},
			failure: "merge is in progress",
		},
		{name: "a staged read that cannot run", git: scriptedGit{failOn: "diff"}, failure: "read staged files"},
		{name: "a staged read git refuses", git: scriptedGit{staged: broken}, failure: "fatal: broken"},
		{
			name:    "a merge look that cannot run",
			git:     scriptedGit{staged: staged("M", "a"), failOn: "rev-parse"},
			skipped: []string{"a"},
			failure: "merge in progress",
		},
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
