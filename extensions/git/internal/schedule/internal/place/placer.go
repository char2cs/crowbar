package place

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
)

type Placer struct {
	deps  port.Deps
	pulls *pull.Puller
}

func New(
	deps port.Deps,
	pulls *pull.Puller,
) *Placer {
	return &Placer{deps: deps, pulls: pulls}
}
