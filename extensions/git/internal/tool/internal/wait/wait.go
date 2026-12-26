package wait

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/port"
)

type Wait struct {
	deps port.Deps
}

func New(deps port.Deps) *Wait {
	return &Wait{deps: deps}
}
