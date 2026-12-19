package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type GrantStore interface {
	store.Keyed[Book, extension.ID]
	store.Atomic[Book, extension.ID]
}
