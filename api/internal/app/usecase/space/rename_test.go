package space_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/space"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRenameTrimsTheName(t *testing.T) {
	t.Parallel()

	got, err := newRig(t, seeded("a")).Rename(context.Background(), "a", " New ")

	require.NoError(t, err)
	assert.Equal(t, "New", got.Name)
}

func TestRenameRefusesABlankName(t *testing.T) {
	t.Parallel()

	_, err := newRig(t, seeded("a")).Rename(context.Background(), "a", "  ")

	require.ErrorIs(t, err, space.ErrNameEmpty)
}

func TestRenameRefusesAnUnknownSpace(t *testing.T) {
	t.Parallel()

	_, err := newRig(t, seeded("a")).Rename(context.Background(), "zzz", "New")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
