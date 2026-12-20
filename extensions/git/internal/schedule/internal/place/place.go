package place

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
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
