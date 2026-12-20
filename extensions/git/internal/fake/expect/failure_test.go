package expect_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

type kindAndConflictCheckTheFakeErrorCase struct {
	name       string
	check      func(expect.Reporter, error)
	err        error
	wantFailed bool
}

func (tc kindAndConflictCheckTheFakeErrorCase) run(t *testing.T) {
	rec := &recorder{}
	tc.check(rec, tc.err)
	if rec.failed != tc.wantFailed {
		t.Fatalf("failed = %v (%s)", rec.failed, rec.message)
	}
}

func TestKindAndConflictCheckTheFakeError(t *testing.T) {
	conflict := fault.Error{Kind: fault.KindConflict, Revision: 3}
	tests := []kindAndConflictCheckTheFakeErrorCase{
		{name: "kind matches", check: func(
			r expect.Reporter,
			err error,
		) {
			expect.Kind(r, err, fault.KindConflict)
		}, err: conflict},
		{name: "kind differs", check: func(
			r expect.Reporter,
			err error,
		) {
			expect.Kind(r, err, fault.KindNotFound)
		}, err: conflict, wantFailed: true},
		{name: "foreign error", check: func(
			r expect.Reporter,
			err error,
		) {
			expect.Kind(r, err, fault.KindConflict)
		}, err: errors.New("x"), wantFailed: true},
		{name: "revision matches", check: func(
			r expect.Reporter,
			err error,
		) {
			expect.Conflict(r, err, 3)
		}, err: conflict},
		{name: "revision differs", check: func(
			r expect.Reporter,
			err error,
		) {
			expect.Conflict(r, err, 4)
		}, err: conflict, wantFailed: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
