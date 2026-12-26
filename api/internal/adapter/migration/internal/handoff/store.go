package handoff

import (
	"context"
)

type Store interface {
	Put(ctx context.Context, key string, value []byte) error
}
