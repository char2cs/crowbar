package hold_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

var errWait = errors.New("wait failed")

func TestLiveHoldOutside(t *testing.T) {
	tests := []struct {
		name    string
		waitErr error
	}{
		{"waited and relocked", nil},
		{"wait failed", errWait},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			holds := newHolds()
			hold, park, err := holds.Acquire(context.Background(), "t1")
			require.NoError(t, err)

			freed := make(chan error, 1)
			err = hold.Outside(park, probeFreed(holds, freed, tc.waitErr))
			require.ErrorIs(t, err, tc.waitErr)
			require.NoError(t, <-freed)
			hold.Release()
		})
	}
}

func probeFreed(
	holds *threadhold.Holds,
	freed chan<- error,
	waitErr error,
) func() error {
	return func() error {
		other, _, err := holds.Acquire(context.Background(), "t1")
		freed <- err
		other.Release()
		return waitErr
	}
}
