package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
)

func Check(
	contributions Set,
) error {
	return set.Check(contributions)
}

func DeclaredIDs(
	declared Set,
) (
	ids []string,
) {
	return set.DeclaredIDs(declared)
}
