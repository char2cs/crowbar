package activation

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/entry"
)

type Turn struct {
	Extension domain.ExtensionID
	Decision  entry.Decision
	Providers []string
}
