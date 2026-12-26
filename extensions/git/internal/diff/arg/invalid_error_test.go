package arg_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
)

type invalidErrorCase struct {
	name   string
	reason string
	want   string
}

func (tc invalidErrorCase) run(t *testing.T) {
	if got := (arg.InvalidError{Reason: tc.reason}).Error(); got != tc.want {
		t.Fatalf("error = %q, want %q", got, tc.want)
	}
}

func TestInvalidErrorNamesTheReason(t *testing.T) {
	cases := []invalidErrorCase{
		{name: "reason is prefixed", reason: "ref is required", want: "diff: ref is required"},
		{name: "empty reason", reason: "", want: "diff: "},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
