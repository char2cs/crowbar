package refuse_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
)

func TestLockedErrorReadsAsItsReason(t *testing.T) {
	cases := []struct {
		name   string
		reason string
	}{
		{name: "a reason", reason: "workspace locked"},
		{name: "no reason", reason: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := (refuse.LockedError{Reason: tc.reason}).Error(); got != tc.reason {
				t.Fatalf("error = %q, want %q", got, tc.reason)
			}
		})
	}
}
