package cleanup

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
)

type Cleaner struct {
	deps port.Deps
}

func New(deps port.Deps) *Cleaner {
	return &Cleaner{deps: deps}
}
