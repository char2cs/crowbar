package decorate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/port"
)

type Deps struct {
	Decorations port.Decorations
	Settings    port.Settings
	Marked      port.Marked
}
