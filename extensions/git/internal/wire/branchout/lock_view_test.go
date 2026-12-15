package branchout_test

import (
	"errors"
	"testing"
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
			r := newRig(t)
			r.locks.refused["wt"] = tc.refused
			r.locks.failure = tc.failure
			locked, err := r.deps().Locks.Locked("wt")
			requireEqual(t, [2]bool{locked, err != nil}, [2]bool{tc.wantLocked, tc.wantErr})
		})
	}
}
