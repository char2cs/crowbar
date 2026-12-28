package selection_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/selection"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
)

func (tc selectionCase) leaving(t *testing.T) {
	repo := newRepo(t)
	tc.setup(repo)
	leaving, err := selection.Leaving(gitport.Git{Exec: repo.Process()}, repo.Dir(), tc.asked)
	if err != nil || !slices.Equal(leaving, tc.want) {
		t.Fatalf("leaving %q, %v; want %q", leaving, err, tc.want)
	}
}

func TestLeavingIsWhatIsStagedOfTheSkippedFiles(t *testing.T) {
	cases := []selectionCase{
		{name: "nothing skipped", setup: stagedRemoval},
		{name: "a skipped file that is not staged", setup: unstagedEdit, asked: []string{"a"}},
		{name: "a staged file nobody was offered", setup: stagedRemoval, asked: []string{"b"}},
		{name: "a path is matched whole", setup: stagedRemoval, asked: []string{"ab"}, want: []string{"ab"}},
		{
			name:  "both names of a rename",
			setup: func(repo *fake.Repo) { repo.Git("mv", "a", "c") },
			asked: []string{"c", "a"},
			want:  []string{"c", "a"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.leaving)
	}
}

func conflict(
	repo *fake.Repo,
	joining ...string,
) {
	repo.Git("checkout", "--quiet", "-b", "other")
	repo.Write("a", "theirs\n")
	repo.Write("b", "theirs\n")
	repo.Git("commit", "--quiet", "-am", "theirs")
	repo.Git("checkout", "--quiet", "-")
	repo.Write("a", "ours\n")
	repo.Git("commit", "--quiet", "-am", "ours")
	_, _ = gitport.Git{Exec: repo.Process()}.Run(repo.Dir(), append(joining, "other")...)
}

func TestLeavingRefusesAPartOfAMerge(t *testing.T) {
	for _, joining := range []string{"merge", "cherry-pick"} {
		repo := newRepo(t)
		conflict(repo, joining)
		_, err := selection.Leaving(gitport.Git{Exec: repo.Process()}, repo.Dir(), []string{"b"})
		if err == nil || !strings.Contains(err.Error(), "merge is in progress") {
			t.Fatalf("%s: err = %v", joining, err)
		}
	}
}
