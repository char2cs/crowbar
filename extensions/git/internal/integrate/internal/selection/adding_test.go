package selection_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/selection"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
)

type selectionCase struct {
	name  string
	setup func(repo *fake.Repo)
	asked []string
	want  []string
}

func newRepo(t *testing.T) *fake.Repo {
	t.Helper()
	repo := fake.NewRepo(t)
	for _, name := range []string{"a", "ab", "b"} {
		repo.Write(name, name+"\n1\n2\n3\n")
	}
	repo.Git("add", ".")
	repo.Git("commit", "--quiet", "-m", "base")
	return repo
}

func (tc selectionCase) adding(t *testing.T) {
	repo := newRepo(t)
	tc.setup(repo)
	adding, err := selection.Adding(gitport.Git{Exec: repo.Process()}, repo.Dir(), tc.asked)
	if err != nil || !slices.Equal(adding, tc.want) {
		t.Fatalf("adding %q, %v; want %q", adding, err, tc.want)
	}
}

func unstagedEdit(repo *fake.Repo) {
	repo.Write("a", "edited\n")
}

func stagedRemoval(repo *fake.Repo) {
	repo.Git("rm", "--quiet", "a", "ab")
}

func TestAddingLeavesARemovalThatIsStagedAsItIs(t *testing.T) {
	cases := []selectionCase{
		{name: "nothing staged", setup: unstagedEdit, asked: []string{"a"}, want: []string{"a"}},
		{name: "a staged removal", setup: stagedRemoval, asked: []string{"a", "b"}, want: []string{"b"}},
		{
			name:  "a removed file that was written again",
			setup: func(repo *fake.Repo) { stagedRemoval(repo); repo.Write("a", "again\n") },
			asked: []string{"a", "ab"},
			want:  []string{"a"},
		},
		{
			name: "a removed file that is ignored now",
			setup: func(repo *fake.Repo) {
				repo.Write(".git/info/exclude", "a\n")
				repo.Git("rm", "--quiet", "--cached", "a")
			},
			asked: []string{"a", "b"},
			want:  []string{"b"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.adding)
	}
}
