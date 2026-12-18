package diff_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

const (
	goodRecord = "\x1eaaaa\naa\nsubject\nbody line\nsecond line\n\x1fAda\nada@example.test\n2026-01-02T03:04:05+01:00\n"
	recordDate = "2026-01-02T03:04:05+01:00"
)

func encoded(
	t *testing.T,
	commits []diff.Commit,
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
	want   func(date time.Time) []diff.Commit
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

func fullCommit(date time.Time) []diff.Commit {
	return []diff.Commit{{
		Hash: "aaaa", ShortHash: "aa", Message: "subject", Description: "body line\nsecond line",
		Author: "Ada", Email: "ada@example.test", Date: date,
	}}
}

func bodilessCommit(date time.Time) []diff.Commit {
	return []diff.Commit{{Hash: "aaaa", ShortHash: "aa", Message: "subject", Author: "Ada", Date: date}}
}

func noCommits(time.Time) []diff.Commit {
	return []diff.Commit{}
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
