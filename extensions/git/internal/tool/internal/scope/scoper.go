package scope

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type Scoper struct {
	deps port.Deps
}

func New(deps port.Deps) *Scoper {
	return &Scoper{deps: deps}
}
