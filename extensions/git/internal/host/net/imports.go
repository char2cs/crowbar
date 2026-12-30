package net

import (
	witnet "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/guest/handover"
)

type Imports struct {
	Release handover.Release
	Fetch   func(req witnet.Request) (
		response witnet.Response,
		failure *witnet.Error,
	)
}
