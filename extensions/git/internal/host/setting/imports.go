package setting

import (
	"go.bytecodealliance.org/cm"

	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
)

type Imports struct {
	Get func(key string) cm.Option[witsettings.JSON]
}
