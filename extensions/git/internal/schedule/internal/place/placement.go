package place

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
)

type placement struct {
	deps  port.Deps
	pulls pull.Poller
}

func New(
	deps port.Deps,
	pulls pull.Poller,
) Handler {
	return &placement{deps: deps, pulls: pulls}
}
