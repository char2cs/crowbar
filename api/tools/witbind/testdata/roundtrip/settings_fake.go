//go:build roundtrip

package roundtrip

import (
	"context"
)

type settingsFake struct{ v *Verifier }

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
	f.v.matches("settings.get", key, "k")
	return ptr("{}"), nil
}
