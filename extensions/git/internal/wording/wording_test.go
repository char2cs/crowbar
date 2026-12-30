package wording_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/wording"
)

type sentenceCase struct {
	name   string
	output string
	want   string
}

func (tc sentenceCase) check(t *testing.T) {
	if got := wording.Sentence(tc.output); got != tc.want {
		t.Fatalf("got %q, want %q", got, tc.want)
	}
}

func TestSentenceIsWhatGitSaid(t *testing.T) {
	cases := []sentenceCase{
		{"fatal line", "Preparing worktree\nfatal: 'x' is locked", "'x' is locked"},
		{"error line", "error: pathspec did not match", "pathspec did not match"},
		{"first line", "conflict in a.txt\nmore", "conflict in a.txt"},
		{"nothing", "", "Git could not finish this. Crowbar's log says why."},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
