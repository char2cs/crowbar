package net

import (
	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
)

type Imports struct {
	Fetch func(req witnet.Request) (
		response witnet.Response,
		failure *witnet.Error,
	)
}
