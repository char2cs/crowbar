package sidebar

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWatchedNeedsTheSpaceStream(t *testing.T) {
	held := sidebar{open: &fakeSession{}, where: sessionTarget()}
	_, err := watched(context.Background(), held, gitActive)
	require.ErrorIs(t, err, errNoStream)
}

func TestOnlyAWatchingMeasurementOpensTheSpaceStream(t *testing.T) {
	held := sidebar{open: &fakeSession{}, where: sessionTarget()}
	_, err := watching(gitActive)(context.Background(), held)
	require.ErrorIs(t, err, errNoStream)
}

func TestEndedEarlyReportsAStreamThatStopped(t *testing.T) {
	boom := errors.New("boom")
	running := make(chan error)
	require.NoError(t, endedEarly(running))
	ended := make(chan error, 1)
	ended <- boom
	require.ErrorIs(t, endedEarly(ended), boom)
}
