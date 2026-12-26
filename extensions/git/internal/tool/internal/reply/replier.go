package reply

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/port"
)

type Replier struct {
	deps port.Deps
}

func New(deps port.Deps) *Replier {
	return &Replier{deps: deps}
}
