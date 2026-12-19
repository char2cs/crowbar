package wait

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type Waiter struct {
	deps port.Deps
}

func New(deps port.Deps) *Waiter {
	return &Waiter{deps: deps}
}
