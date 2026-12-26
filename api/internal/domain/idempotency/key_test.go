package idempotency_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestNewIdempotencyKey(t *testing.T) {
	for _, raw := range []string{"req-1", "0b5c2f64-1f7a"} {
		t.Run(raw, func(t *testing.T) {
			got, err := idempotency.NewKey(raw)
			require.NoError(t, err)
			assert.Equal(t, raw, got.String())
		})
	}
}

func TestNewIdempotencyKey_Invalid(t *testing.T) {
	for _, raw := range []string{""} {
		t.Run("empty", func(t *testing.T) {
			_, err := idempotency.NewKey(raw)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

func TestAttemptKey(t *testing.T) {
	tests := []struct {
		name        string
		operationID string
		attempt     int
		want        string
	}{
		{"first retry", "op-1", 1, "op-1/attempt-1"},
		{"later retry", "9f1c", 12, "9f1c/attempt-12"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, idempotency.AttemptKey(tc.operationID, tc.attempt).String())
		})
	}
}
