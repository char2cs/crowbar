package idempotency

import (
	"context"
	"errors"
	"time"

	domain "github.com/char2cs/crowbar/api/internal/domain/idempotency"
)

const (
	TTL = 24 * time.Hour

	byKey         = "client = ? AND key = ?"
	expiredByKey  = "client = ? AND key = ? AND expires_at <= ?"
	expiredBefore = "expires_at <= ?"
)

var ErrNotReserved = errors.New("idempotency key is not reserved")

type Store interface {
	Begin(
		ctx context.Context,
		client string,
		key string,
		digest string,
	) (
		Begin,
		error,
	)
	Reserve(
		ctx context.Context,
		client string,
		key string,
	) (
		domain.Outcome,
		error,
	)
	Complete(
		ctx context.Context,
		client string,
		key string,
		result []byte,
	) error
	Expire(
		ctx context.Context,
	) (
		int64,
		error,
	)
}
