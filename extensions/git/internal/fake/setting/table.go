package setting

import (
	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	hostsetting "github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"go.bytecodealliance.org/cm"
)

func Table(source *Settings) hostsetting.Imports {
	return hostsetting.Imports{
		Get: func(key string) cm.Option[witsettings.JSON] {
			value, found := source.Get(key)
			if !found {
				return cm.None[witsettings.JSON]()
			}
			return cm.Some(witsettings.JSON(value))
		},
	}
}
