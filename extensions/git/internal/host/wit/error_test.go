package wit_test

import (
	"errors"
	"testing"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

func TestErrorMapsEveryHostFailureToAGuestError(t *testing.T) {
	cases := []failureCase{
		{"refused", types.ErrorDenied(types.DenialRefused("no")), guest.Error{Kind: guest.KindRefused, Message: "no"}},
		{"needs approval", types.ErrorDenied(types.DenialNeedsApproval("fs")), guest.Error{Kind: guest.KindNeedsApproval, Message: "fs"}},
		{"unavailable", types.ErrorUnavailable("down"), guest.Error{Kind: guest.KindUnavailable, Message: "down"}},
		{"invalid", types.ErrorInvalid("bad"), guest.Error{Kind: guest.KindInvalid, Message: "bad"}},
		{"not found", types.ErrorNotFound("gone"), guest.Error{Kind: guest.KindNotFound, Message: "gone"}},
		{"failed", types.ErrorFailed("exit"), guest.Error{Kind: guest.KindFailed, Message: "exit"}},
		{"conflict", types.ErrorConflict(3), guest.Error{Kind: guest.KindConflict, Revision: 3}},
		{"timeout", types.ErrorTimeout(), guest.Error{Kind: guest.KindTimeout}},
		{"cancelled", types.ErrorCancelled(), guest.Error{Kind: guest.KindCancelled}},
		{"full", types.ErrorFull(), guest.Error{Kind: guest.KindFull}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type failureCase struct {
	name    string
	failure types.Error
	want    guest.Error
}

func (tc failureCase) check(t *testing.T) {
	var got guest.Error
	if !errors.As(wit.Error(tc.failure), &got) || got != tc.want {
		t.Fatalf("error = %+v, want %+v", got, tc.want)
	}
}

func TestUnitReturnsNilOnSuccessAndTheMappedFailureOtherwise(t *testing.T) {
	if err := wit.Unit(cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})); err != nil {
		t.Fatalf("success = %v", err)
	}
	failed := wit.Unit(cm.Err[cm.Result[types.Error, struct{}, types.Error]](types.ErrorFull()))
	var got guest.Error
	if !errors.As(failed, &got) || got.Kind != guest.KindFull {
		t.Fatalf("failure = %v", failed)
	}
}
