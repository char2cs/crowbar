package list

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type Lister struct {
	deps port.Deps
}

func New(deps port.Deps) *Lister {
	return &Lister{deps: deps}
}
