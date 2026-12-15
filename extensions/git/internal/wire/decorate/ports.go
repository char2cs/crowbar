package decorate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

type Ports struct {
	Decorations decoration.Decorate
	Settings    setting.Reader
	Marked      storage.Marked
}

func NewDeps(ports Ports) decorate.Deps {
	return decorate.Deps{
		Decorations: ports.Decorations,
		Settings:    ports.Settings,
		Marked:      ports.Marked,
	}
}
