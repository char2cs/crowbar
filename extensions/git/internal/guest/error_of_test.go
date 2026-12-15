package guest_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestErrorOfMapsEveryVariantToTheGuestContract(t *testing.T) {
	cases := []struct {
		name    string
		failure types.Error
		want    guest.Error
	}{
		{"refused", types.ErrorDenied(types.DenialRefused("no")), guest.Refused("no")},
		{"needs approval", types.ErrorDenied(types.DenialNeedsApproval("fs:read-write")), guest.NeedsApproval("fs:read-write")},
		{"unavailable", types.ErrorUnavailable("down"), guest.Error{Kind: guest.KindUnavailable, Message: "down"}},
		{"invalid", types.ErrorInvalid("bad"), guest.Invalid("bad")},
		{"not found", types.ErrorNotFound("gone"), guest.Error{Kind: guest.KindNotFound, Message: "gone"}},
		{"conflict", types.ErrorConflict(7), guest.Error{Kind: guest.KindConflict, Revision: 7}},
		{"timeout", types.ErrorTimeout(), guest.Error{Kind: guest.KindTimeout}},
		{"cancelled", types.ErrorCancelled(), guest.Error{Kind: guest.KindCancelled}},
		{"failed", types.ErrorFailed("boom"), guest.Failed("boom")},
		{"full", types.ErrorFull(), guest.Error{Kind: guest.KindFull}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := guest.ErrorOf(tc.failure); got != tc.want {
				t.Fatalf("ErrorOf() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
