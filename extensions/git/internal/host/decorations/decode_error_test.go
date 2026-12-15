package decoration_test

import (
	"errors"
	"testing"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decorations"
	"go.bytecodealliance.org/cm"
)

type decodeCase struct {
	name    string
	failure types.Error
	want    guest.ErrorKind
}

func (c decodeCase) run(t *testing.T) {
	table := decoration.Imports{
		Clear: func(
			witdecorations.Target,
			string,
		) outcome {
			return cm.Err[outcome](c.failure)
		},
	}
	var decoded guest.Error
	requireEqual(t, errors.As(decoration.NewBadges(table).Clear("f1"), &decoded), true)
	requireEqual(t, decoded.Kind, c.want)
}

func TestDecodeErrorMapsEveryVariantToTheGuestContract(t *testing.T) {
	cases := []decodeCase{
		{"refused", types.ErrorDenied(types.DenialRefused("loop")), guest.KindRefused},
		{"needs approval", types.ErrorDenied(types.DenialNeedsApproval("fs:read-write")), guest.KindNeedsApproval},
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
		t.Run(tc.name, tc.run)
	}
}
