package list

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type List struct {
	deps port.Deps
}

func New(deps port.Deps) *List {
	return &List{deps: deps}
}
