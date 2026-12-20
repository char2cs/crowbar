package resolve

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type Resolve struct {
	deps port.Deps
}

func New(deps port.Deps) *Resolve {
	return &Resolve{deps: deps}
}
