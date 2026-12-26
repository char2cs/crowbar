package net

import (
	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
)

type Imports struct {
	Release handover.Release
	Fetch   func(req witnet.Request) (
		response witnet.Response,
		failure *witnet.Error,
	)
}
