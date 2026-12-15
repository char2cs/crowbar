package net_test

import (
	"errors"
	"testing"

	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	hostnet "github.com/char2cs/crowbar/extensions/git/internal/host/net"
)

type decodeCase struct {
	name    string
	failure types.Error
	want    guest.ErrorKind
}

func (c decodeCase) run(t *testing.T) {
	table := hostnet.Imports{
		Fetch: func(witnet.Request) (
			response witnet.Response,
			failure *witnet.Error,
		) {
			return witnet.Response{}, &c.failure
		},
	}
	var decoded guest.Error
	_, err := hostnet.New(table).Fetch(forge.FetchRequest{})
	requireEqual(t, errors.As(err, &decoded), true)
	requireEqual(t, decoded.Kind, c.want)
}

func TestDecodeErrorMapsEveryVariantToTheGuestContract(t *testing.T) {
	cases := []decodeCase{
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
