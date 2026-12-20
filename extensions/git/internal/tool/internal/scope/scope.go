package scope

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type Scope struct {
	deps port.Deps
}

func New(deps port.Deps) *Scope {
	return &Scope{deps: deps}
}
