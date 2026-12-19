package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type GrantStore interface {
	port.Store[Book, extension.ID]
	port.StoreAtomic[Book, extension.ID]
}
