package setting

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
)

type Imports struct {
	Release handover.Release
	Get     func(key string) cm.Option[witsettings.JSON]
}
