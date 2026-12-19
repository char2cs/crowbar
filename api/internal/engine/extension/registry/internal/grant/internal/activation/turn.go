package activation

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/entry"
)

type Turn struct {
	Extension extension.ID
	Decision  entry.Decision
	Providers []string
}
