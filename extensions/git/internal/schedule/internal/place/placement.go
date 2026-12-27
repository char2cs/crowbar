package place

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/seat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
)

type placement struct {
	deps  port.Deps
	seats seat.Finder
	pulls pull.Poller
}

func New(
	deps port.Deps,
	seats seat.Finder,
	pulls pull.Poller,
) Handler {
	return &placement{deps: deps, seats: seats, pulls: pulls}
}
