package pull

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
)

type forgePoller struct {
	deps port.Deps
}

func New(deps port.Deps) Poller {
	return &forgePoller{deps: deps}
}
