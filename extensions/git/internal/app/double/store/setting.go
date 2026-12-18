package store

import (
	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	fakesetting "github.com/char2cs/crowbar/extensions/git/internal/fake/setting"
	setting "github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"go.bytecodealliance.org/cm"
)

func SettingTable(source *fakesetting.Settings) setting.Imports {
	return setting.Imports{
		Get: func(key string) cm.Option[witsettings.JSON] {
			value, found := source.Get(key)
			if !found {
				return cm.None[witsettings.JSON]()
			}
			return cm.Some(witsettings.JSON(value))
		},
	}
}
