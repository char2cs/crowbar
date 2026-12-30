package setting

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/guest/handover"

	hostsetting "github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	witsettings "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/settings"
)

func Table(source *Fake) hostsetting.Imports {
	return hostsetting.Imports{
		Release: handover.Free,
		Get: func(key string) cm.Option[witsettings.JSON] {
			value, found := source.Get(key)
			if !found {
				return cm.None[witsettings.JSON]()
			}
			return cm.Some(witsettings.JSON(value))
		},
	}
}
