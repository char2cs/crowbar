package merge_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type commitCase struct {
	name       string
	setup      func(f *fixture)
	chosen     []string
	staged     []string
	body       string
	wantErr    error
	wantFiles  []string
	wantStatus string
}

func (tc commitCase) run(t *testing.T) {
	f := newFixture(t)
	tc.setup(f)
	err := f.service.Commit(merge.CommitRequest{
		Dir:     f.parent(),
		Chosen:  tc.chosen,
		Staged:  tc.staged,
		Subject: "subject",
		Body:    tc.body,
	})
	if !sameError(err, tc.wantErr) {
		t.Fatalf("err = %v, want %v", err, tc.wantErr)
	}
	if tc.wantErr != nil {
		return
	}
	files := strings.Fields(f.in(f.parent(), "show", "--name-only", "--format=", "HEAD"))
	slices.Sort(files)
	if !slices.Equal(files, tc.wantFiles) {
		t.Fatalf("committed %v, want %v", files, tc.wantFiles)
	}
	if status := f.in(f.parent(), "status", "--porcelain"); status != tc.wantStatus {
		t.Fatalf("status = %q, want %q", status, tc.wantStatus)
	}
	requireBody(t, f, tc.body)
}

func requireBody(
	t *testing.T,
	f *fixture,
	body string,
) {
	t.Helper()
	if body != "" && !strings.Contains(f.in(f.parent(), "log", "-1", "--format=%b"), body) {
		t.Fatalf("body %q missing", body)
	}
}

func stageUnchosen(f *fixture) {
	f.write(f.parent(), "a.txt", "changed\n")
	f.write(f.parent(), "b.txt", "b\n")
	f.write(f.parent(), "c.txt", "c\n")
	f.in(f.parent(), "add", "c.txt")
}

func stageChosen(f *fixture) {
	f.write(f.parent(), "b.txt", "b\n")
	f.in(f.parent(), "add", "b.txt")
}

func modifyTracked(f *fixture) {
	f.write(f.parent(), "a.txt", "changed\n")
}

func leaveClean(*fixture) {}

func TestCommit(t *testing.T) {
	cases := []commitCase{
		{
			name:       "stages chosen paths and unstages the rest",
			setup:      stageUnchosen,
			chosen:     []string{"a.txt", "b.txt"},
			staged:     []string{"c.txt"},
			wantFiles:  []string{"a.txt", "b.txt"},
			wantStatus: "?? c.txt",
		},
		{
			name:      "keeps a staged path that is chosen",
			setup:     stageChosen,
			chosen:    []string{"b.txt"},
			staged:    []string{"b.txt"},
			wantFiles: []string{"b.txt"},
		},
		{
			name:      "writes the body",
			setup:     modifyTracked,
			chosen:    []string{"a.txt"},
			body:      "details",
			wantFiles: []string{"a.txt"},
		},
		{
			name:    "nothing chosen and nothing staged",
			setup:   leaveClean,
			wantErr: merge.ErrNothingToCommit,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
