package exclusive_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/exclusive"
)

const deadline = 5 * time.Second

func TestGate_SealWaitsForRunningCalls(t *testing.T) {
	var gate exclusive.Gate
	leave, err := gate.Enter(context.Background())
	require.NoError(t, err)
	sealed := make(chan error, 1)

	go func() { sealed <- gate.Seal(context.Background()) }()
	leave()

	select {
	case err := <-sealed:
		require.NoError(t, err)
	case <-time.After(deadline):
		require.Fail(t, "seal did not return after the call left")
	}
}

func TestGate_EnterWaitsForTheExclusiveRunToOpen(t *testing.T) {
	var gate exclusive.Gate
	require.NoError(t, gate.Seal(context.Background()))
	entered := make(chan error, 1)

	go func() {
		leave, err := gate.Enter(context.Background())
		if err == nil {
			leave()
		}
		entered <- err
	}()
	gate.Open()

	select {
	case err := <-entered:
		require.NoError(t, err)
	case <-time.After(deadline):
		require.Fail(t, "enter did not return after the gate opened")
	}
}

func TestGate_EnterGivesUpWithItsContext(t *testing.T) {
	var gate exclusive.Gate
	require.NoError(t, gate.Seal(context.Background()))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := gate.Enter(ctx)

	require.ErrorIs(t, err, context.Canceled)
}
