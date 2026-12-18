package idempotency

import (
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

const Retention = 24 * time.Hour

type Store struct {
	records store.Store[Record, string]
	clock   Clock
	flights singleflight.Group
}

func New(
	records store.Store[Record, string],
	clock Clock,
) *Store {
	return &Store{records: records, clock: clock}
}
