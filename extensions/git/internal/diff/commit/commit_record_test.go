package commit_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
)

type parseCommitsCase struct {
	name    string
	output  string
	want    int
	wantErr bool
}

func (tc parseCommitsCase) run(t *testing.T) {
	got, err := commit.ParseCommits(tc.output)
	if (err != nil) != tc.wantErr || len(got) != tc.want {
		t.Fatalf("ParseCommits = %+v, %v", got, err)
	}
}

func TestParseCommits(t *testing.T) {
	record := commit.RecordSeparatorByte + "abc\nab\nsubject\n\nbody line" + commit.FieldSeparatorByte + "\nAda\nada@x.io\n2026-01-02T03:04:05Z\n"
	tests := []parseCommitsCase{
		{name: "empty", output: "", want: 0},
		{name: "one", output: record, want: 1},
		{name: "two", output: record + record, want: 2},
		{name: "missing field separator", output: commit.RecordSeparatorByte + "abc", wantErr: true},
		{name: "too few lines", output: commit.RecordSeparatorByte + "abc" + commit.FieldSeparatorByte + "x", wantErr: true},
		{name: "bad date", output: commit.RecordSeparatorByte + "a\nb\nc" + commit.FieldSeparatorByte + "\nn\ne\nnot-a-date", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestParseCommitsReadsEveryField(t *testing.T) {
	record := commit.RecordSeparatorByte + "abc\nab\nsubject\n\nbody line" + commit.FieldSeparatorByte + "\nAda\nada@x.io\n2026-01-02T03:04:05Z\n"
	got, err := commit.ParseCommits(record)
	if err != nil {
		t.Fatal(err)
	}
	want := commit.Commit{
		Hash: "abc", ShortHash: "ab", Message: "subject", Description: "body line",
		Author: "Ada", Email: "ada@x.io", Date: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("commit = %+v, want %+v", got, want)
	}
}
