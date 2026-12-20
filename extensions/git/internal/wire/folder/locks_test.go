package folder_test

import (
	"errors"
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

type checker struct {
	failure error
}

func (c checker) Check(
	owner string,
	operation scope.Operation,
) error {
	return c.failure
}

type lockedCase struct {
	name    string
	failure error
	locked  bool
	want    error
}

func (tc lockedCase) run(t *testing.T) {
	locked, err := wire.NewLocks(checker{failure: tc.failure}).Locked("repo:/r/wt:/w")
	if locked != tc.locked || !errors.Is(err, tc.want) {
		t.Fatalf("locked = %v err = %v, want %v %v", locked, err, tc.locked, tc.want)
	}
}

func TestLocksReportTheLockedState(t *testing.T) {
	boom := errors.New("boom")
	cases := []lockedCase{
		{"unlocked", nil, false, nil},
		{"locked", veto.RefusedError{Operation: scope.Rename, Reason: "workspace is locked"}, true, nil},
		{"failed", boom, false, boom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
