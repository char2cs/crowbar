package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Store interface {
	store.Store[Record, domain.ExtensionID]
	store.StoreAtomic[Record, domain.ExtensionID]
}
