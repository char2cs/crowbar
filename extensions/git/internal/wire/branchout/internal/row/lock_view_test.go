package row_test

import (
	"errors"
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
)

type scriptedLock struct {
	refused map[string]bool
	failure error
}

func (c scriptedLock) Check(
	owner string,
	operation scope.Operation,
) error {
	if c.failure != nil {
		return c.failure
	}
	if c.refused[owner] {
		return veto.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}

func TestLockViewReportsARefusedRenameAsLocked(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name       string
		refused    bool
		failure    error
		wantLocked bool
		wantErr    bool
	}{
		{"unlocked", false, nil, false, false},
		{"locked", true, nil, true, false},
		{"check failure", false, boom, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := row.LockView{Checker: scriptedLock{refused: map[string]bool{"wt": tc.refused}, failure: tc.failure}}
			locked, err := view.Locked("wt")
			if got := [2]bool{locked, err != nil}; got != [2]bool{tc.wantLocked, tc.wantErr} {
				t.Fatalf("Locked = %v, want %v", got, [2]bool{tc.wantLocked, tc.wantErr})
			}
		})
	}
}
