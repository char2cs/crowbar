package place

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
)

type Place struct {
	deps  port.Deps
	pulls *pull.Pull
}

func New(
	deps port.Deps,
	pulls *pull.Pull,
) *Place {
	return &Place{deps: deps, pulls: pulls}
}
