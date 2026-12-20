package wait

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type Wait struct {
	deps port.Deps
}

func New(deps port.Deps) *Wait {
	return &Wait{deps: deps}
}
