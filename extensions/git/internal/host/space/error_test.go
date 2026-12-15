package space_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

type failureCase struct {
	name    string
	failure types.Error
	want    guest.Error
}

func (c failureCase) run(t *testing.T) {
	_, err := space.New(tableOver(sampleSpaces(), c.failure)).Get("s9")
	requireFailure(t, err, c.want)
}

func TestFailuresDecodeToGuestErrors(t *testing.T) {
	cases := []failureCase{
		{name: "refused", failure: types.ErrorDenied(types.DenialRefused("no")), want: guest.Error{Kind: guest.KindRefused, Message: "no"}},
		{name: "needs approval", failure: types.ErrorDenied(types.DenialNeedsApproval("fs")), want: guest.Error{Kind: guest.KindNeedsApproval, Message: "fs"}},
		{name: "unavailable", failure: types.ErrorUnavailable("down"), want: guest.Error{Kind: guest.KindUnavailable, Message: "down"}},
		{name: "invalid", failure: types.ErrorInvalid("bad"), want: guest.Error{Kind: guest.KindInvalid, Message: "bad"}},
		{name: "not found", failure: types.ErrorNotFound("gone"), want: guest.Error{Kind: guest.KindNotFound, Message: "gone"}},
		{name: "failed", failure: types.ErrorFailed("exit"), want: guest.Error{Kind: guest.KindFailed, Message: "exit"}},
		{name: "conflict", failure: types.ErrorConflict(3), want: guest.Error{Kind: guest.KindConflict, Revision: 3}},
		{name: "timeout", failure: types.ErrorTimeout(), want: guest.Error{Kind: guest.KindTimeout}},
		{name: "cancelled", failure: types.ErrorCancelled(), want: guest.Error{Kind: guest.KindCancelled}},
		{name: "full", failure: types.ErrorFull(), want: guest.Error{Kind: guest.KindFull}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
