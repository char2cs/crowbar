package script

import (
	"errors"
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type lockCase struct {
	name  string
	check Lock
	want  func(error) bool
}

func (tc lockCase) run(t *testing.T) {
	if err := tc.check.Check("a", scope.Operation("")); !tc.want(err) {
		t.Fatalf("Check = %v", err)
	}
}

func isRefused(err error) bool {
	var refused veto.RefusedError
	return errors.As(err, &refused)
}

func TestLockCheckerRefusesListedOwnersAndSurfacesFailures(t *testing.T) {
	failure := errors.New("boom")
	cases := []lockCase{
		{"allowed", Lock{Refused: map[string]bool{}}, func(err error) bool { return err == nil }},
		{"refused", Lock{Refused: map[string]bool{"a": true}}, isRefused},
		{"failure", Lock{Failure: failure}, func(err error) bool { return errors.Is(err, failure) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
