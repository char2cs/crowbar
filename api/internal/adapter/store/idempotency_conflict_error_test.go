package store_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store"
)

func TestIdempotencyConflictError(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		target error
		is     bool
	}{
		{
			name:   "matches the sentinel",
			err:    &store.IdempotencyConflictError{Client: "c1", Key: "k1"},
			target: store.ErrIdempotencyConflict,
			is:     true,
		},
		{
			name:   "matches through wrapping",
			err:    fmt.Errorf("wrap: %w", &store.IdempotencyConflictError{Client: "c1", Key: "k1"}),
			target: store.ErrIdempotencyConflict,
			is:     true,
		},
		{
			name:   "does not match another error",
			err:    &store.IdempotencyConflictError{Client: "c1", Key: "k1"},
			target: store.ErrIdempotencyNotReserved,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.is, errors.Is(tt.err, tt.target))
		})
	}
}

func TestIdempotencyConflictErrorMessage(t *testing.T) {
	err := &store.IdempotencyConflictError{Client: "c1", Key: "k1"}
	require.Contains(t, err.Error(), "c1")
	require.Contains(t, err.Error(), "k1")
}
