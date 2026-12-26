package removal_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/removal"
)

type world struct {
	deleted   []string
	deleteErr error
}

func (w *world) Delete(
	_ context.Context,
	id string,
) error {
	w.deleted = append(w.deleted, id)
	return w.deleteErr
}

func TestDeleteRefusesAnEmptyID(t *testing.T) {
	t.Parallel()

	w := &world{}

	err := removal.New(w).Delete(context.Background(), "")

	require.ErrorIs(t, err, spaceargument.ErrIDEmpty)
	assert.Empty(t, w.deleted)
}

func TestDeleteGoesThroughTheStructureFlowOnly(t *testing.T) {
	t.Parallel()

	w := &world{}

	err := removal.New(w).Delete(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, []string{"a"}, w.deleted)
}

func TestDeleteWrapsTheFlowError(t *testing.T) {
	t.Parallel()

	refused := errors.New("work at risk")
	w := &world{deleteErr: refused}

	err := removal.New(w).Delete(context.Background(), "a")

	assert.ErrorIs(t, err, refused)
}
