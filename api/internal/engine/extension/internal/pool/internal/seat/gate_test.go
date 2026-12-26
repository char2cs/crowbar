package seat_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/seat"
)

const deadline = 5 * time.Second

func TestGate_SealWaitsForRunningCalls(t *testing.T) {
	var g seat.Gate
	leave, err := g.Enter(context.Background())
	require.NoError(t, err)
	sealed := make(chan error, 1)

	go func() { sealed <- g.Seal(context.Background()) }()
	leave()

	select {
	case err := <-sealed:
		require.NoError(t, err)
	case <-time.After(deadline):
		require.Fail(t, "seal did not return after the call left")
	}
}

func TestGate_EnterWaitsForTheExclusiveRunToOpen(t *testing.T) {
	var g seat.Gate
	require.NoError(t, g.Seal(context.Background()))
	entered := make(chan error, 1)

	go func() {
		leave, err := g.Enter(context.Background())
		if err == nil {
			leave()
		}
		entered <- err
	}()
	g.Open()

	select {
	case err := <-entered:
		require.NoError(t, err)
	case <-time.After(deadline):
		require.Fail(t, "enter did not return after the gate opened")
	}
}

func TestGate_EnterGivesUpWithItsContext(t *testing.T) {
	var g seat.Gate
	require.NoError(t, g.Seal(context.Background()))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := g.Enter(ctx)

	require.ErrorIs(t, err, context.Canceled)
}
