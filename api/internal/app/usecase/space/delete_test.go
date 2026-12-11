package space_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteGoesThroughTheStructureFlowOnly(t *testing.T) {
	t.Parallel()

	w := seeded("a")

	err := newRig(t, w).Delete(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, []string{"a"}, w.deleted)
	assert.Len(t, w.spaces, 1)
}

func TestDeleteWrapsTheFlowError(t *testing.T) {
	t.Parallel()

	refused := errors.New("work at risk")
	w := seeded("a")
	w.deleteErr = refused

	err := newRig(t, w).Delete(context.Background(), "a")

	assert.ErrorIs(t, err, refused)
}
