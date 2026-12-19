package constraint

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Store struct {
	mu      sync.Mutex
	records store.Keyed[Record, string]
}

func New(
	records store.Keyed[Record, string],
) *Store {
	return &Store{records: records}
}
