package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type GrantStore interface {
	port.Store[Book, domain.ExtensionID]
	port.StoreAtomic[Book, domain.ExtensionID]
}
