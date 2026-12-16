//go:build tinygo

package importset

import (
	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	"github.com/char2cs/crowbar/extensions/git/internal/host/setting"
)

func settingImports() setting.Imports {
	return setting.Imports{
		Get: witsettings.Get,
	}
}
