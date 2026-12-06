package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestNewTraceID(t *testing.T) {
	for _, raw := range []string{"4bf92f3577b34da6", "t1"} {
		t.Run(raw, func(t *testing.T) {
			got, err := domain.NewTraceID(raw)
			require.NoError(t, err)
			assert.Equal(t, raw, got.String())
		})
	}
}

func TestNewTraceID_Invalid(t *testing.T) {
	for _, raw := range []string{""} {
		t.Run("empty", func(t *testing.T) {
			_, err := domain.NewTraceID(raw)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}
