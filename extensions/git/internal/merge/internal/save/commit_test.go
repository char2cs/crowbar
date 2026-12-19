package save_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/check"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/save"
)

type commitCase struct {
	Name       string
	setup      func(f fixture.Fixture)
	chosen     []string
	staged     []string
	body       string
	WantErr    error
	wantFiles  []string
	wantStatus string
}

func (tc commitCase) Run(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	tc.setup(f)
	err := f.Service().Commit(save.CommitRequest{
		Dir:     f.Parent(),
		Chosen:  tc.chosen,
		Staged:  tc.staged,
		Subject: "subject",
		Body:    tc.body,
	})
	if !check.SameError(err, tc.WantErr) {
		t.Fatalf("err = %v, want %v", err, tc.WantErr)
	}
	if tc.WantErr != nil {
		return
	}
	files := strings.Fields(f.In(f.Parent(), "show", "--name-only", "--format=", "HEAD"))
	slices.Sort(files)
	if !slices.Equal(files, tc.wantFiles) {
		t.Fatalf("committed %v, want %v", files, tc.wantFiles)
	}
	if status := f.In(f.Parent(), "status", "--porcelain"); status != tc.wantStatus {
		t.Fatalf("status = %q, want %q", status, tc.wantStatus)
	}
	requireBody(t, f, tc.body)
}

func requireBody(
	t *testing.T,
	f fixture.Fixture,
	body string,
) {
	t.Helper()
	if body != "" && !strings.Contains(f.In(f.Parent(), "log", "-1", "--format=%b"), body) {
		t.Fatalf("body %q missing", body)
	}
}

func stageUnchosen(f fixture.Fixture) {
	f.Write(f.Parent(), "a.txt", "changed\n")
	f.Write(f.Parent(), "b.txt", "b\n")
	f.Write(f.Parent(), "c.txt", "c\n")
	f.In(f.Parent(), "add", "c.txt")
}

func stageChosen(f fixture.Fixture) {
	f.Write(f.Parent(), "b.txt", "b\n")
	f.In(f.Parent(), "add", "b.txt")
}

func modifyTracked(f fixture.Fixture) {
	f.Write(f.Parent(), "a.txt", "changed\n")
}

func leaveClean(fixture.Fixture) {}

func TestCommit(t *testing.T) {
	cases := []commitCase{
		{
			Name:       "stages chosen paths and unstages the rest",
			setup:      stageUnchosen,
			chosen:     []string{"a.txt", "b.txt"},
			staged:     []string{"c.txt"},
			wantFiles:  []string{"a.txt", "b.txt"},
			wantStatus: "?? c.txt",
		},
		{
			Name:      "keeps a staged path that is chosen",
			setup:     stageChosen,
			chosen:    []string{"b.txt"},
			staged:    []string{"b.txt"},
			wantFiles: []string{"b.txt"},
		},
		{
			Name:      "writes the body",
			setup:     modifyTracked,
			chosen:    []string{"a.txt"},
			body:      "details",
			wantFiles: []string{"a.txt"},
		},
		{
			Name:    "nothing chosen and nothing staged",
			setup:   leaveClean,
			WantErr: fault.ErrNothingToCommit,
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
