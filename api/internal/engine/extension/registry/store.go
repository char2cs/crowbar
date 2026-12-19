package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Store interface {
	store.Keyed[Record, extension.ID]
	store.Atomic[Record, extension.ID]
}
