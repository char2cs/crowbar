package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const BundledID = registry.ReservedID

var (
	ErrStillOn = registry.ErrStillOn
	ErrBundled = registry.ErrBundled
)

func ExitOf(
	message string,
) int {
	return registry.ExitOf(message)
}
