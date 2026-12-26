package decorate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
)

func NewDeps(ports Ports) decorate.Deps {
	return decorate.Deps{
		Decorations: ports.Decorations,
		Settings:    ports.Settings,
		Marked:      ports.Marked,
	}
}
