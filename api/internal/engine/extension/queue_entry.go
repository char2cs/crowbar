package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type QueueEntry struct {
	Path    string
	Kind    QueueKind
	ID      extension.ID
	Release registry.Release
	Invalid error
}
