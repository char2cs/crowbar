package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type GrantStore interface {
	store.Keyed[Book, domain.ExtensionID]
	store.Atomic[Book, domain.ExtensionID]
}
