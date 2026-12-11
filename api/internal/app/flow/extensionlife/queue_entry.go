package extensionlife

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type QueueEntry struct {
	Path    string
	Kind    QueueKind
	ID      domain.ExtensionID
	Release registry.Release
	Invalid error
}
