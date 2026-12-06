package store

import (
	"errors"
	"fmt"
)

var ErrIdempotencyConflict = errors.New("idempotency key reused with a different request")

type IdempotencyConflictError struct {
	Client string
	Key    string
}

func (e *IdempotencyConflictError) Error() string {
	return fmt.Sprintf("idempotency: client %s key %s: %s", e.Client, e.Key, ErrIdempotencyConflict)
}

func (e *IdempotencyConflictError) Is(target error) bool {
	return target == ErrIdempotencyConflict
}
