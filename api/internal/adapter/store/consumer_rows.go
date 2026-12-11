package store

import (
	"context"
	"errors"
	"fmt"
)

var ErrConsumerTx = errors.New("transaction does not satisfy the consumer's transaction port")

type ConsumerRows[T any, K comparable, X any] struct {
	Reader[T, K]
	Writer[T, K]
	atomic Atomic[T, K]
}

func NewConsumerRows[T any, K comparable, X any](
	rows Store[T, K],
) *ConsumerRows[T, K, X] {
	return &ConsumerRows[T, K, X]{Reader: rows, Writer: rows, atomic: rows}
}

func (r *ConsumerRows[T, K, X]) Atomically(
	ctx context.Context,
	fn func(tx X) error,
) error {
	return r.atomic.Atomically(ctx, func(tx Tx[T, K]) error {
		consumerTx, ok := any(tx).(X)
		if !ok {
			return fmt.Errorf("store: %T: %w", tx, ErrConsumerTx)
		}
		return fn(consumerTx)
	})
}
