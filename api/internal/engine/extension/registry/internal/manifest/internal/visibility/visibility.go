package visibility

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func Check(
	key string,
	value List,
	allowed ...string,
) error {
	if len(value) == 0 {
		return refuse.Missing(key)
	}
	return refuse.Names(key, value, allowed...)
}
