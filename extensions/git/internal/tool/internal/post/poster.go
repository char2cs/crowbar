package post

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type Poster struct {
	deps port.Deps
}

func New(deps port.Deps) *Poster {
	return &Poster{deps: deps}
}
