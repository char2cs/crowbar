package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Store interface {
	port.Store[Record, domain.ExtensionID]
	port.StoreAtomic[Record, domain.ExtensionID]
}
