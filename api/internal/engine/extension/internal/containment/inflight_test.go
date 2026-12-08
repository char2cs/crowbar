package containment_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

func readMarker(
	t *testing.T,
	root *os.Root,
) containment.InflightMarker {
	t.Helper()
	marker, err := containment.ReadInflightMarker(root)
	require.NoError(t, err)
	return marker
}

func TestInflightRewritesOnlyOnZeroOneTransitions(t *testing.T) {
	root := openRoot(t)
	flight := containment.NewInflight(root)

	require.NoError(t, flight.Enter(git))
	require.Equal(t, []domain.ExtensionID{git}, readMarker(t, root).IDs)

	require.NoError(t, root.Remove(containment.InflightFile))
	require.NoError(t, flight.Enter(git))
	_, err := root.Stat(containment.InflightFile)
	require.ErrorIs(t, err, os.ErrNotExist)

	require.NoError(t, flight.Leave(git))
	_, err = root.Stat(containment.InflightFile)
	require.ErrorIs(t, err, os.ErrNotExist)

	require.NoError(t, flight.Leave(git))
	require.Equal(t, containment.InflightMarker{}, readMarker(t, root))
}

func TestInflightNamesEveryExtensionWithACall(t *testing.T) {
	root := openRoot(t)
	flight := containment.NewInflight(root)

	require.NoError(t, flight.Enter(other))
	require.NoError(t, flight.Enter(git))
	require.Equal(t, []domain.ExtensionID{git, other}, readMarker(t, root).IDs)

	require.NoError(t, flight.Leave(other))
	require.Equal(t, []domain.ExtensionID{git}, readMarker(t, root).IDs)
}

func TestInflightLeaveWithoutEnterWritesNothing(t *testing.T) {
	root := openRoot(t)

	require.NoError(t, containment.NewInflight(root).Leave(git))

	_, err := root.Stat(containment.InflightFile)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestInflightCleanMarkSurvivesTheDrain(t *testing.T) {
	root := openRoot(t)
	flight := containment.NewInflight(root)
	require.NoError(t, flight.Enter(git))

	require.NoError(t, flight.MarkClean())
	require.NoError(t, flight.Leave(git))
	require.NoError(t, flight.Enter(other))

	require.True(t, readMarker(t, root).Clean)
}

func TestInflightReportsWriteFailure(t *testing.T) {
	flight := containment.NewInflight(closedRoot(t))

	require.Error(t, flight.Enter(git))
	require.Error(t, flight.MarkClean())
}
