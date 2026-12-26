package inbox

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Entry struct {
	Path    string
	Kind    Kind
	ID      extension.ID
	Release registry.Release
	Invalid error
}
