package idempotency

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
)

type Store interface {
	Replay(
		ctx context.Context,
		key WriteKey,
		args []byte,
	) (
		result []byte,
		found bool,
		err error,
	)

	Remember(
		ctx context.Context,
		key WriteKey,
		args []byte,
		result []byte,
	) error

	Call(
		ctx context.Context,
		key idempotency.Key,
		run Run,
	) (
		[]byte,
		error,
	)
}
