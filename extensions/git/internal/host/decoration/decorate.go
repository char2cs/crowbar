package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/adapter"
	hostdecorationsurface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"

	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

type Decorate interface {
	Set(target domaintarget.Target, name string, items []view.Decoration) error
	Clear(target domaintarget.Target, name string) error
}

func NewDecorate(imports hostdecorationsurface.Imports) Decorate {
	return adapter.Decorator{Store: hostdecorationsurface.Client{Imports: imports}}
}
