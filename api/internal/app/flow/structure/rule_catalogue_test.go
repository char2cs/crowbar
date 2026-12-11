package structure_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

func TestMoveFolder_OwnerOffKeepsOwnedRowsStill(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		parent string
	}{
		{"an owned folder", "wt", "ufolder"},
		{"a drop into an owned folder", "ufolder2", "ufolder"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := dragWorld()
			w.extensions.catalogue = catalogueOn(otherOwner)

			_, err := w.mover().MoveFolder(context.Background(), structure.MoveFolderRequest{Space: spaceID, ID: tc.id, Parent: tc.parent})

			require.Error(t, err)
			require.ErrorIs(t, err, structure.ErrOwnerOff)
			assert.Empty(t, w.repo.trace)
			assert.Empty(t, w.extensions.calls)
		})
	}
}
