package diff_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

const emptyRepoStderr = "fatal: your current branch 'main' does not have any commits yet"

func messages(commits []commit.Commit) (subjects []string) {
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

func isEmptyList(commits []commit.Commit) bool {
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

const (
	goodRecord = "\x1eaaaa\naa\nsubject\nbody line\nsecond line\n\x1fAda\nada@example.test\n2026-01-02T03:04:05+01:00\n"
	recordDate = "2026-01-02T03:04:05+01:00"
)

func encoded(
	t *testing.T,
	commits []commit.Commit,
) string {
	t.Helper()
	raw, err := codec.EncodeJSON(commits)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return string(raw)
}

func recordTime(t *testing.T) time.Time {
	t.Helper()
	date, err := time.Parse(time.RFC3339, recordDate)
	if err != nil {
		t.Fatalf("date: %v", err)
	}
	return date
}

type recordCase struct {
	name   string
	stdout string
	want   func(date time.Time) []commit.Commit
}

func (tc recordCase) run(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{Stdout: tc.stdout})
	got, err := diff.New(git).Log("/repo", 10, 0)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	want := tc.want(recordTime(t))
	if encoded(t, got) != encoded(t, want) {
		t.Fatalf("commits = %s, want %s", encoded(t, got), encoded(t, want))
	}
}

func fullCommit(date time.Time) []commit.Commit {
	return []commit.Commit{{
		Hash: "aaaa", ShortHash: "aa", Message: "subject", Description: "body line\nsecond line",
		Author: "Ada", Email: "ada@example.test", Date: date,
	}}
}

func bodilessCommit(date time.Time) []commit.Commit {
	return []commit.Commit{{Hash: "aaaa", ShortHash: "aa", Message: "subject", Author: "Ada", Date: date}}
}

func noCommits(time.Time) []commit.Commit {
	return []commit.Commit{}
}

func TestLogParsesRecords(t *testing.T) {
	cases := []recordCase{
		{name: "full record", stdout: goodRecord, want: fullCommit},
		{
			name:   "record without a body",
			stdout: "\x1eaaaa\naa\nsubject\n\n\x1fAda\n\n" + recordDate + "\n",
			want:   bodilessCommit,
		},
		{name: "empty records are skipped", stdout: "\x1e\n" + goodRecord, want: fullCommit},
		{name: "no output", want: noCommits},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type malformedCase struct {
	name   string
	stdout string
}

func (tc malformedCase) run(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{Stdout: tc.stdout})
	if _, err := diff.New(git).Log("/repo", 10, 0); err == nil {
		t.Fatal("log accepted a malformed record")
	}
}

func TestLogRejectsMalformedRecords(t *testing.T) {
	cases := []malformedCase{
		{name: "missing field separator", stdout: "\x1eaaaa\naa\nsubject\nbody\n"},
		{name: "too few body lines", stdout: "\x1eaaaa\naa\n\x1fAda\nada\n" + recordDate + "\n"},
		{name: "too few meta lines", stdout: "\x1eaaaa\naa\nsubject\n\n\x1fAda\n"},
		{name: "bad date", stdout: "\x1eaaaa\naa\nsubject\n\n\x1fAda\nada\nyesterday\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
