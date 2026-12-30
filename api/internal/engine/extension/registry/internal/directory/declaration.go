package directory

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

type Declaration struct {
	Offer     contribution.Offer
	Available bool
	Sequence  int
	Bundled   bool
}
