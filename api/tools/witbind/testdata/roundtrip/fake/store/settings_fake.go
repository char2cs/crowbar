//go:build roundtrip

package store

import (
	"context"

	rtsettings "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/settings"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"
)

type settingsFake struct{ v *verify.Verifier }

func NewSettings(v *verify.Verifier) rtsettings.Host {
	return settingsFake{v: v}
}

func (f settingsFake) Get(
	_ context.Context,
	key string,
) (
	*string,
	error,
) {
	if key == "none" {
		return nil, nil
	}
	f.v.Matches("settings.get", key, "k")
	return verify.Ptr("{}"), nil
}
