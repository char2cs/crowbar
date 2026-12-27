package origin

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/seat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
)

type originSyncer struct {
	deps  port.Deps
	seats seat.Finder
}

func New(
	deps port.Deps,
	seats seat.Finder,
) Syncer {
	return &originSyncer{deps: deps, seats: seats}
}
