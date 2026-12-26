package decoration

import (
	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

type Decorate interface {
	Set(target domaintarget.Target, name string, items []view.Decoration) error
	Clear(target domaintarget.Target, name string) error
}
