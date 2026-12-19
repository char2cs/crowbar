package resolve

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type Resolver struct {
	deps port.Deps
}

func New(deps port.Deps) *Resolver {
	return &Resolver{deps: deps}
}
