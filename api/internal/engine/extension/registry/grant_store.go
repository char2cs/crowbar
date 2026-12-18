package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type GrantStore interface {
	store.Store[Book, domain.ExtensionID]
	store.StoreAtomic[Book, domain.ExtensionID]
}
