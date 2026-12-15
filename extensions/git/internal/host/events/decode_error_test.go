package event_test

import (
	"errors"
	"testing"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	event "github.com/char2cs/crowbar/extensions/git/internal/host/events"
	"go.bytecodealliance.org/cm"
)

func decodedKind(
	failure types.Error,
) guest.ErrorKind {
	emitter := event.New(event.Imports{
		Emit: func(
			string,
			witevents.JSON,
		) emitResult {
			return cm.Err[emitResult](failure)
		},
	})
	var decoded guest.Error
	if !errors.As(emitter.Emit("x", "{}"), &decoded) {
		return ""
	}
	return decoded.Kind
}

func TestDecodeErrorMapsEveryVariantToTheGuestContract(t *testing.T) {
	cases := []struct {
		name    string
		failure types.Error
		want    guest.ErrorKind
	}{
		{"refused", types.ErrorDenied(types.DenialRefused("loop")), guest.KindRefused},
		{"needs approval", types.ErrorDenied(types.DenialNeedsApproval("process:git")), guest.KindNeedsApproval},
		{"unavailable", types.ErrorUnavailable("down"), guest.KindUnavailable},
		{"invalid", types.ErrorInvalid("bad"), guest.KindInvalid},
		{"not found", types.ErrorNotFound("gone"), guest.KindNotFound},
		{"conflict", types.ErrorConflict(7), guest.KindConflict},
		{"timeout", types.ErrorTimeout(), guest.KindTimeout},
		{"cancelled", types.ErrorCancelled(), guest.KindCancelled},
		{"failed", types.ErrorFailed("boom"), guest.KindFailed},
		{"full", types.ErrorFull(), guest.KindFull},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, decodedKind(tc.failure), tc.want)
		})
	}
}
