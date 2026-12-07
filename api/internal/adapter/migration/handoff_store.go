package migration

import "context"

type HandoffStore interface {
	Put(ctx context.Context, key string, value []byte) error
}
