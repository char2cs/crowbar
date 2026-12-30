package setting

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/guest/handover"

	witsettings "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/settings"
)

type Imports struct {
	Release handover.Release
	Get     func(key string) cm.Option[witsettings.JSON]
}
