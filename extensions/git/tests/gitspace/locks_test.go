package gitspace_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/tests/gitspace"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestLocksRefuseWhatTheyAreToldTo(t *testing.T) {
	locks := &gitspace.Locks{Refused: map[string]bool{"a": true}}
	var refused veto.RefusedError
	if err := locks.Check("a", scope.Rename); !errors.As(err, &refused) {
		t.Fatalf("a = %v", err)
	}
	if err := locks.Check("b", scope.Rename); err != nil {
		t.Fatalf("b = %v", err)
	}
	locks.Failure = planner.ErrFault
	if err := locks.Check("a", scope.Rename); !errors.Is(err, planner.ErrFault) {
		t.Fatalf("a = %v", err)
	}
}
