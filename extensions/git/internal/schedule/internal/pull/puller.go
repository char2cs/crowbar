package pull

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/port"
)

type Puller struct {
	deps port.Deps
}

func New(deps port.Deps) *Puller {
	return &Puller{deps: deps}
}
