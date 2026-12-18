package row_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
)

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
			r := rig.New(t)
			r.Locks.Refused["wt"] = tc.refused
			r.Locks.Failure = tc.failure
			locked, err := r.Deps().Locks.Locked("wt")
			rig.RequireEqual(t, [2]bool{locked, err != nil}, [2]bool{tc.wantLocked, tc.wantErr})
		})
	}
}
