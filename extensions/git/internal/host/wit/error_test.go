package wit_test

import (
	"errors"
	"testing"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

func TestErrorMapsEveryHostFailureToAGuestError(t *testing.T) {
	cases := []failureCase{
		{"refused", types.ErrorDenied(types.DenialRefused("no")), problem.Error{Kind: problem.KindRefused, Message: "no"}},
		{"needs approval", types.ErrorDenied(types.DenialNeedsApproval("fs")), problem.Error{Kind: problem.KindNeedsApproval, Message: "fs"}},
		{"unavailable", types.ErrorUnavailable("down"), problem.Error{Kind: problem.KindUnavailable, Message: "down"}},
		{"invalid", types.ErrorInvalid("bad"), problem.Error{Kind: problem.KindInvalid, Message: "bad"}},
		{"not found", types.ErrorNotFound("gone"), problem.Error{Kind: problem.KindNotFound, Message: "gone"}},
		{"failed", types.ErrorFailed("exit"), problem.Error{Kind: problem.KindFailed, Message: "exit"}},
		{"conflict", types.ErrorConflict(3), problem.Error{Kind: problem.KindConflict, Revision: 3}},
		{"timeout", types.ErrorTimeout(), problem.Error{Kind: problem.KindTimeout}},
		{"cancelled", types.ErrorCancelled(), problem.Error{Kind: problem.KindCancelled}},
		{"full", types.ErrorFull(), problem.Error{Kind: problem.KindFull}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type failureCase struct {
	name    string
	failure types.Error
	want    problem.Error
}

func (tc failureCase) check(t *testing.T) {
	var got problem.Error
	if !errors.As(wit.Error(tc.failure), &got) || got != tc.want {
		t.Fatalf("error = %+v, want %+v", got, tc.want)
	}
}

func TestUnitReturnsNilOnSuccessAndTheMappedFailureOtherwise(t *testing.T) {
	if err := wit.Unit(cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})); err != nil {
		t.Fatalf("success = %v", err)
	}
	failed := wit.Unit(cm.Err[cm.Result[types.Error, struct{}, types.Error]](types.ErrorFull()))
	var got problem.Error
	if !errors.As(failed, &got) || got.Kind != problem.KindFull {
		t.Fatalf("failure = %v", failed)
	}
}
