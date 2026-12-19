package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Store interface {
	port.Store[Record, extension.ID]
	port.StoreAtomic[Record, extension.ID]
}
