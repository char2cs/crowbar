package failure_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/failure"
)

type decodeCase struct {
	name    string
	failure types.Error
	want    guest.Error
}

func (tc decodeCase) run(t *testing.T) {
	if got := failure.Decode(tc.failure); got != tc.want {
		t.Fatalf("got %+v, want %+v", got, tc.want)
	}
}

func TestDecodeMapsHostErrorsToGuestKinds(t *testing.T) {
	cases := []decodeCase{
		{"refused", types.ErrorDenied(types.DenialRefused("no grant")), guest.Refused("no grant")},
		{"needs approval", types.ErrorDenied(types.DenialNeedsApproval("process:git")), guest.NeedsApproval("process:git")},
		{"unavailable", types.ErrorUnavailable("gone"), guest.Error{Kind: guest.KindUnavailable, Message: "gone"}},
		{"invalid", types.ErrorInvalid("bad"), guest.Invalid("bad")},
		{"not found", types.ErrorNotFound("none"), guest.Error{Kind: guest.KindNotFound, Message: "none"}},
		{"conflict", types.ErrorConflict(7), guest.Error{Kind: guest.KindConflict, Message: "conflict", Revision: 7}},
		{"timeout", types.ErrorTimeout(), guest.Error{Kind: guest.KindTimeout, Message: "timeout"}},
		{"cancelled", types.ErrorCancelled(), guest.Error{Kind: guest.KindCancelled, Message: "cancelled"}},
		{"failed", types.ErrorFailed("boom"), guest.Failed("boom")},
		{"full", types.ErrorFull(), guest.Error{Kind: guest.KindFull, Message: "full"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
