package workingside_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/workingside"
)

type reading struct {
	text    string
	present bool
	err     error
	calls   int
}

func (r *reading) Read(
	string,
	string,
) (
	string,
	bool,
	error,
) {
	r.calls++
	return r.text, r.present, r.err
}

type fallbackSideFallsBackToGitOnlyWhenTheGrantDoesNotReachCase struct {
	name      string
	filesErr  error
	wantText  string
	wantGit   int
	wantError bool
}

func (tc fallbackSideFallsBackToGitOnlyWhenTheGrantDoesNotReachCase) run(t *testing.T) {
	files := &reading{text: "files", present: true, err: tc.filesErr}
	git := &reading{text: "git", present: true}
	text, present, err := workingside.NewSide(files, git).Read("/r", "f")
	failed := text != tc.wantText || !present || (err != nil) != tc.wantError || git.calls != tc.wantGit
	if failed {
		t.Fatalf("Read = %q %v %v, git calls %d", text, present, err, git.calls)
	}
}

func TestWorkingSideFallsBackToGitOnlyWhenTheGrantDoesNotReach(t *testing.T) {
	tests := []fallbackSideFallsBackToGitOnlyWhenTheGrantDoesNotReachCase{
		{name: "files readable", wantText: "files", wantGit: 0},
		{name: "refused", filesErr: problem.Refused("no"), wantText: "git", wantGit: 1},
		{name: "needs approval", filesErr: problem.Error{Kind: problem.KindNeedsApproval}, wantText: "git", wantGit: 1},
		{name: "other failure", filesErr: errors.New("io"), wantText: "files", wantGit: 0, wantError: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
