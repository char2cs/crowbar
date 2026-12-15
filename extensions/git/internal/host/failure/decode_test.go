package failure_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/failure"
)

func TestDecodeMapsEveryHostErrorToItsGuestKind(t *testing.T) {
	cases := []struct {
		name string
		in   types.Error
		want guest.Error
	}{
		{"refused", types.ErrorDenied(types.DenialRefused("no")), guest.Refused("no")},
		{"needs approval", types.ErrorDenied(types.DenialNeedsApproval("fs")), guest.NeedsApproval("fs")},
		{"unavailable", types.ErrorUnavailable("down"), guest.Error{Kind: guest.KindUnavailable, Message: "down"}},
		{"invalid", types.ErrorInvalid("bad"), guest.Invalid("bad")},
		{"not found", types.ErrorNotFound("gone"), guest.Error{Kind: guest.KindNotFound, Message: "gone"}},
		{"conflict", types.ErrorConflict(7), guest.Error{Kind: guest.KindConflict, Message: "revision 7", Revision: 7}},
		{"timeout", types.ErrorTimeout(), guest.Error{Kind: guest.KindTimeout, Message: "timeout"}},
		{"cancelled", types.ErrorCancelled(), guest.Error{Kind: guest.KindCancelled, Message: "cancelled"}},
		{"full", types.ErrorFull(), guest.Error{Kind: guest.KindFull, Message: "full"}},
		{"failed", types.ErrorFailed("boom"), guest.Failed("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := failure.Decode(tc.in); got != tc.want {
				t.Fatalf("Decode() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
