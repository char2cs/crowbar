package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestReadWorld_HoldsEveryChatAndOperationOfTheHome(t *testing.T) {
	t.Parallel()
	root, counts := probe.Small(t)
	h, err := home.At(root)
	require.NoError(t, err)

	w := migration.ReadWorld(t, h)

	chats, err := w.Chats(t.Context(), h)
	require.NoError(t, err)
	require.Len(t, chats, counts.Threads+counts.Skipped)
	operations, err := w.Operations(t.Context(), h)
	require.NoError(t, err)
	require.Len(t, operations, counts.FailedOperations+counts.DroppedOperations)
}
