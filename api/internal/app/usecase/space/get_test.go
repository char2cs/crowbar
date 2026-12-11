package space_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestGetServesAKnownSpace(t *testing.T) {
	t.Parallel()

	got, err := newRig(t, seeded("a")).Get(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, "a", got.ID)
}

func TestGetRefusesAnUnknownSpace(t *testing.T) {
	t.Parallel()

	_, err := newRig(t, seeded("a")).Get(context.Background(), "zzz")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
