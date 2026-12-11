package space_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReorderMovesAKnownSpace(t *testing.T) {
	t.Parallel()

	got, err := newRig(t, seeded("a", "b")).Reorder(context.Background(), "a", 1)

	require.NoError(t, err)
	assert.Equal(t, 1, got.Order)
}

func TestReorderRefusesAnUnknownSpace(t *testing.T) {
	t.Parallel()

	_, err := newRig(t, seeded("a", "b")).Reorder(context.Background(), "zzz", 1)

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
