package idempotency

import (
	"errors"
	"fmt"
)

var ErrConflict = errors.New("idempotency key reused with a different request")

type ConflictError struct {
	Client string
	Key    string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("idempotency: client %s key %s: %s", e.Client, e.Key, ErrConflict)
}

func (e *ConflictError) Is(target error) bool {
	return target == ErrConflict
}
