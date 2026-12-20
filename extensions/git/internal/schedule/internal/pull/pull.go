package pull

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/port"
)

type Pull struct {
	deps port.Deps
}

func New(deps port.Deps) *Pull {
	return &Pull{deps: deps}
}
