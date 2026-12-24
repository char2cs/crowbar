package status_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

type mergedCase struct {
	name        string
	after       func(repo *fake.Repo)
	want        string
	wantCommits bool
}

func commitFile(
	repo *fake.Repo,
	name string,
) {
	repo.Write(name, name+"\n")
	repo.Git("add", name)
	repo.Git("commit", "--quiet", "-m", name)
}

func squashedIntoMain(repo *fake.Repo) {
	repo.Git("switch", "--quiet", "main")
	repo.Git("merge", "--squash", "feature")
	repo.Git("commit", "--quiet", "-m", "squash")
	repo.Git("switch", "--quiet", "feature")
}

func revertedInMain(repo *fake.Repo) {
	repo.Git("switch", "--quiet", "main")
	repo.Git("revert", "--no-edit", "HEAD")
	repo.Git("switch", "--quiet", "feature")
}

func committedInMain(
	repo *fake.Repo,
	name string,
	content ...string,
) {
	repo.Git("switch", "--quiet", "main")
	repo.Write(name, strings.Join(append(content, name), "\n")+"\n")
	repo.Git("add", name)
	repo.Git("commit", "--quiet", "-m", "parent "+name)
	repo.Git("switch", "--quiet", "feature")
}

func (tc mergedCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	names := map[string]string{"fork": repo.Git("rev-parse", "HEAD")}
	repo.Git("switch", "--quiet", "-c", "feature")
	commitFile(repo, "one")
	names["merged"] = repo.Git("rev-parse", "HEAD")
	squashedIntoMain(repo)
	names["parent"] = repo.Git("rev-parse", "main")
	reader := status.New(status.NewExecGit(repo), &status.Notes{})
	if err := reader.MarkMerged(repo.Dir(), "main", status.Landing{Tip: names["merged"], Parent: names["parent"]}); err != nil {
		t.Fatal(err)
	}
	tc.after(repo)
	got, err := reader.ForkPoint(repo.Dir(), "main")
	if err != nil {
		t.Fatal(err)
	}
	if got.Commit != names[tc.want] || got.HasCommits != tc.wantCommits {
		t.Fatalf("fork point = %+v, want %s %s commits %v", got, tc.want, names[tc.want], tc.wantCommits)
	}
}

func TestForkPointAfterASquashMerge(t *testing.T) {
	cases := []mergedCase{
		{name: "moves to what was merged", after: func(*fake.Repo) {}, want: "merged"},
		{
			name:        "goes back once the parent drops the merge",
			after:       func(repo *fake.Repo) { repo.Git("branch", "--force", "main", "main~1") },
			want:        "fork",
			wantCommits: true,
		},
		{
			name:        "goes back once the parent reverts the merge",
			after:       revertedInMain,
			want:        "fork",
			wantCommits: true,
		},
		{
			name: "stays back once the parent writes over the reverted lines",
			after: func(repo *fake.Repo) {
				revertedInMain(repo)
				committedInMain(repo, "one", "rewritten")
			},
			want:        "fork",
			wantCommits: true,
		},
		{
			name: "stays there when the parent writes over a revert taken back",
			after: func(repo *fake.Repo) {
				revertedInMain(repo)
				revertedInMain(repo)
				committedInMain(repo, "one", "rewritten")
			},
			want: "merged",
		},
		{
			name: "moves there again once the revert is reverted",
			after: func(repo *fake.Repo) {
				revertedInMain(repo)
				revertedInMain(repo)
			},
			want: "merged",
		},
		{
			name:  "stays there under parent work elsewhere",
			after: func(repo *fake.Repo) { committedInMain(repo, "other") },
			want:  "merged",
		},
		{
			name:  "stays there under parent work over the merged lines",
			after: func(repo *fake.Repo) { committedInMain(repo, "one", "rewritten") },
			want:  "merged",
		},
		{
			name:        "stays there under new commits",
			after:       func(repo *fake.Repo) { commitFile(repo, "two") },
			want:        "merged",
			wantCommits: true,
		},
		{
			name:        "is ignored once the branch is rewritten",
			after:       func(repo *fake.Repo) { repo.Git("commit", "--quiet", "--amend", "-m", "rewritten") },
			want:        "fork",
			wantCommits: true,
		},
		{
			name:        "gives way to a later parent merged into the branch",
			after:       func(repo *fake.Repo) { repo.Git("merge", "--quiet", "--no-edit", "main") },
			want:        "parent",
			wantCommits: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestMarkMergedReportsFailures(t *testing.T) {
	failure := errors.New("spawn failed")
	err := status.New(status.NewFailingGit(failure), &status.Notes{}).MarkMerged("/repo", "main", status.Landing{Tip: "abc", Parent: "def"})
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v", err)
	}
	if err = status.New(status.NewScriptedGit(nil), &status.Notes{}).MarkMerged("/repo", "main", status.Landing{Tip: "abc", Parent: "def"}); err == nil {
		t.Fatal("a refused update-ref must fail")
	}
}

type countingGit struct {
	git      *status.ExecGit
	compared *int
}

func (g countingGit) Feed(
	dir string,
	input []byte,
	args ...string,
) (
	cli.Result,
	error,
) {
	return g.git.Feed(dir, input, args...)
}

func (g countingGit) Run(
	dir string,
	args ...string,
) (
	cli.Result,
	error,
) {
	if args[0] == "merge-tree" {
		*g.compared++
	}
	return g.git.Run(dir, args...)
}

func TestReadingAFolderComparesContentOncePerPairOfTips(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("switch", "--quiet", "-c", "feature")
	commitFile(repo, "one")
	tip := repo.Git("rev-parse", "HEAD")
	squashedIntoMain(repo)
	compared := 0
	reader := status.New(countingGit{git: status.NewExecGit(repo), compared: &compared}, &status.Notes{})
	landing := status.Landing{Tip: tip, Parent: repo.Git("rev-parse", "main")}
	if err := reader.MarkMerged(repo.Dir(), "main", landing); err != nil {
		t.Fatal(err)
	}
	read := func(want ...any) {
		t.Helper()
		snap, err := reader.Read(repo.Dir(), "main")
		if err != nil {
			t.Fatal(err)
		}
		got := []any{snap.HasCommits, snap.Added, compared}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("commits, added, comparisons = %v, want %v", got, want)
		}
	}

	read(false, 0, 1)
	read(false, 0, 1)
	revertedInMain(repo)
	read(true, 1, 2)
	read(true, 1, 2)
}

func TestAReadStandsWhenItsAnswerCannotBeKept(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("switch", "--quiet", "-c", "feature")
	commitFile(repo, "one")
	tip := repo.Git("rev-parse", "HEAD")
	squashedIntoMain(repo)
	notes := &status.Notes{}
	reader := status.New(status.NewExecGit(repo), notes)
	landing := status.Landing{Tip: tip, Parent: repo.Git("rev-parse", "main")}
	if err := reader.MarkMerged(repo.Dir(), "main", landing); err != nil {
		t.Fatal(err)
	}
	lock := repo.Git("rev-parse", "--git-path", "refs/worktree/crowbar/merged/main/checked/"+tip+"/held.lock")
	lock = filepath.Join(repo.Dir(), lock)
	if err := os.MkdirAll(filepath.Dir(lock), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	snap, err := reader.Read(repo.Dir(), "main")

	held := !snap.HasCommits && len(notes.Messages) == 1
	if err != nil || !held {
		t.Fatalf("snapshot = %+v, %v, notes = %v", snap, err, notes.Messages)
	}
}
