package constraint

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Store struct {
	mu      sync.Mutex
	records port.Store[Record, string]
}

func New(
	records port.Store[Record, string],
) *Store {
	return &Store{records: records}
}
