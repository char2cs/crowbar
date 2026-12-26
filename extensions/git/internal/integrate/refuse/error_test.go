package refuse_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
)

type refusedErrorReadsAsItsReasonCase struct {
	name   string
	reason string
}

func (tc refusedErrorReadsAsItsReasonCase) run(t *testing.T) {
	if got := (refuse.Error{Reason: tc.reason}).Error(); got != tc.reason {
		t.Fatalf("error = %q, want %q", got, tc.reason)
	}
}

func TestRefusedErrorReadsAsItsReason(t *testing.T) {
	cases := []refusedErrorReadsAsItsReasonCase{
		{name: "a reason", reason: "parent is locked"},
		{name: "no reason", reason: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
