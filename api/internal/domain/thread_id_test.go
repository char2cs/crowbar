package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestNewThreadID(t *testing.T) {
	for _, raw := range []string{"0b5c2f64-1f7a", "t1"} {
		t.Run(raw, func(t *testing.T) {
			got, err := domain.NewThreadID(raw)
			require.NoError(t, err)
			assert.Equal(t, raw, got.String())
		})
	}
}

func TestNewThreadID_Invalid(t *testing.T) {
	for _, raw := range []string{""} {
		t.Run("empty", func(t *testing.T) {
			_, err := domain.NewThreadID(raw)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}
