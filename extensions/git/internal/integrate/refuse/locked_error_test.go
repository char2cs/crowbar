package refuse_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
)

type lockedErrorReadsAsItsReasonCase struct {
	name   string
	reason string
}

func (tc lockedErrorReadsAsItsReasonCase) run(t *testing.T) {
	if got := (refuse.LockedError{Reason: tc.reason}).Error(); got != tc.reason {
		t.Fatalf("error = %q, want %q", got, tc.reason)
	}
}

func TestLockedErrorReadsAsItsReason(t *testing.T) {
	cases := []lockedErrorReadsAsItsReasonCase{
		{name: "a reason", reason: "workspace locked"},
		{name: "no reason", reason: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
