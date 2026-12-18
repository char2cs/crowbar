package rig

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type lockCase struct {
	name  string
	check lockChecker
	want  func(error) bool
}

func (tc lockCase) run(t *testing.T) {
	if err := tc.check.Check("a", lock.Operation("")); !tc.want(err) {
		t.Fatalf("Check = %v", err)
	}
}

func isRefused(err error) bool {
	var refused lock.RefusedError
	return errors.As(err, &refused)
}

func TestLockCheckerRefusesListedOwnersAndSurfacesFailures(t *testing.T) {
	failure := errors.New("boom")
	cases := []lockCase{
		{"allowed", lockChecker{Refused: map[string]bool{}}, func(err error) bool { return err == nil }},
		{"refused", lockChecker{Refused: map[string]bool{"a": true}}, isRefused},
		{"failure", lockChecker{Failure: failure}, func(err error) bool { return errors.Is(err, failure) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
