package origin

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
)

type originSyncer struct {
	deps port.Deps
}

func New(deps port.Deps) Syncer {
	return &originSyncer{deps: deps}
}
