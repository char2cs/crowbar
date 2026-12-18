package inflight_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
)

const (
	git   domain.ExtensionID = "git"
	other domain.ExtensionID = "other"
)

func readMarker(
	t *testing.T,
	root *os.Root,
) inflight.Marker {
	t.Helper()
	marker, err := inflight.ReadMarker(root)
	require.NoError(t, err)
	return marker
}

func TestInflightRewritesOnlyOnZeroOneTransitions(t *testing.T) {
	root := openRoot(t)
	flight := inflight.New(root)

	require.NoError(t, flight.Enter(git))
	require.Equal(t, []domain.ExtensionID{git}, readMarker(t, root).IDs)

	require.NoError(t, root.Remove(inflight.InflightFile))
	require.NoError(t, flight.Enter(git))
	_, err := root.Stat(inflight.InflightFile)
	require.ErrorIs(t, err, os.ErrNotExist)

	require.NoError(t, flight.Leave(git))
	_, err = root.Stat(inflight.InflightFile)
	require.ErrorIs(t, err, os.ErrNotExist)

	require.NoError(t, flight.Leave(git))
	require.Equal(t, inflight.Marker{}, readMarker(t, root))
}

func TestInflightNamesEveryExtensionWithACall(t *testing.T) {
	root := openRoot(t)
	flight := inflight.New(root)

	require.NoError(t, flight.Enter(other))
	require.NoError(t, flight.Enter(git))
	require.Equal(t, []domain.ExtensionID{git, other}, readMarker(t, root).IDs)

	require.NoError(t, flight.Leave(other))
	require.Equal(t, []domain.ExtensionID{git}, readMarker(t, root).IDs)
}

func TestInflightLeaveWithoutEnterWritesNothing(t *testing.T) {
	root := openRoot(t)

	require.NoError(t, inflight.New(root).Leave(git))

	_, err := root.Stat(inflight.InflightFile)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestInflightCleanMarkSurvivesTheDrain(t *testing.T) {
	root := openRoot(t)
	flight := inflight.New(root)
	require.NoError(t, flight.Enter(git))

	require.NoError(t, flight.MarkClean())
	require.NoError(t, flight.Leave(git))
	require.NoError(t, flight.Enter(other))

	require.True(t, readMarker(t, root).Clean)
}

func TestInflightReportsWriteFailure(t *testing.T) {
	flight := inflight.New(closedRoot(t))

	require.Error(t, flight.Enter(git))
	require.Error(t, flight.MarkClean())
}
