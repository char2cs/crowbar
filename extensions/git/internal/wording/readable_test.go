package wording_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/wording"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

type readableCase struct {
	name string
	err  error
	want string
}

func (tc readableCase) check(t *testing.T) {
	if got := wording.Readable(tc.err); got != tc.want {
		t.Fatalf("got %q, want %q", got, tc.want)
	}
}

func TestReadableSpeaksOfGit(t *testing.T) {
	cases := []readableCase{
		{"a timeout", problem.Error{Kind: problem.KindTimeout}, "Git took too long to answer."},
		{"a chain", errors.New("a: b: c"), "Git could not finish this. Crowbar's log says why."},
		{"a message", problem.Failed("disk full"), "disk full"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
