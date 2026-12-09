package diff_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

const emptyRepoStderr = "fatal: your current branch 'main' does not have any commits yet"

func messages(commits []diff.Commit) (subjects []string) {
	for _, commit := range commits {
		subjects = append(subjects, commit.Message)
	}
	return subjects
}

type logCase struct {
	name  string
	limit int
	skip  int
	want  []string
}

func (tc logCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "second", "-m", "details\nmore")
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "third")
	commits, err := diff.New(diff.NewExecGit(repo)).Log(repo.Dir(), tc.limit, tc.skip)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	if got := messages(commits); !slices.Equal(got, tc.want) {
		t.Fatalf("messages = %v, want %v", got, tc.want)
	}
}

func TestLog(t *testing.T) {
	cases := []logCase{
		{name: "newest first", limit: 10, want: []string{"third", "second", "first"}},
		{name: "limit", limit: 2, want: []string{"third", "second"}},
		{name: "skip", limit: 10, skip: 1, want: []string{"second", "first"}},
		{name: "skip past the end", limit: 10, skip: 9},
		{name: "zero limit uses the default", want: []string{"third", "second", "first"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestLogFillsEveryField(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "second", "-m", "details\nmore")
	commits, err := diff.New(diff.NewExecGit(repo)).Log(repo.Dir(), 1, 0)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	hash := repo.Git("rev-parse", "HEAD")
	commit := commits[0]
	if commit.Hash != hash {
		t.Fatalf("hash = %q, want %q", commit.Hash, hash)
	}
	if commit.ShortHash == "" || !strings.HasPrefix(hash, commit.ShortHash) {
		t.Fatalf("short hash = %q, want a prefix of %q", commit.ShortHash, hash)
	}
	if commit.Description != "details\nmore" {
		t.Fatalf("description = %q", commit.Description)
	}
	if commit.Author == "" || commit.Date.IsZero() {
		t.Fatalf("commit = %+v", commit)
	}
}

func TestLogAsksGitForTheWindow(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{})
	if _, err := diff.New(git).Log("/repo", 0, 5); err != nil {
		t.Fatalf("log: %v", err)
	}
	if call := git.Calls()[0]; !strings.HasPrefix(call, "log --skip=5 --max-count=50 --format=") {
		t.Fatalf("git ran %q", call)
	}
}

func isEmptyList(commits []diff.Commit) bool {
	return commits != nil && len(commits) == 0
}

type logFailureCase struct {
	name      string
	git       *diff.ScriptedGit
	wantEmpty bool
	wantErr   bool
}

func (tc logFailureCase) run(t *testing.T) {
	commits, err := diff.New(tc.git).Log("/repo", 10, 0)
	if (err != nil) != tc.wantErr {
		t.Fatalf("error = %v, want error %v", err, tc.wantErr)
	}
	if tc.wantEmpty && !isEmptyList(commits) {
		t.Fatalf("commits = %#v, want an empty list", commits)
	}
}

func TestLogFailures(t *testing.T) {
	cases := []logFailureCase{
		{
			name:      "repository without commits",
			git:       diff.NewFixedGit(cli.Result{ExitCode: 128, Stderr: emptyRepoStderr}),
			wantEmpty: true,
		},
		{
			name:    "other git failure",
			git:     diff.NewFixedGit(cli.Result{ExitCode: 128, Stderr: "fatal: not a repository"}),
			wantErr: true,
		},
		{
			name:    "process failure",
			git:     diff.NewBrokenGit(errors.New("spawn failed")),
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
