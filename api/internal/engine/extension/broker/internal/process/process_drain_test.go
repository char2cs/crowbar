package process_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestDrainLetsProcessesFinish(t *testing.T) {
	limits := testLimits()
	limits.DrainWait = waitDeadline
	fx := newFixture(t, limits)
	gate := newGate(t)
	proc := fx.run(t, fx.shell(ownerA, `read line < "$1"; exit 4`, gate))

	drained := make(chan struct{})
	go func() {
		fx.runner.Drain(context.Background(), process.StopScope{Owner: ownerA})
		close(drained)
	}()
	openGate(t, gate)
	<-drained
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Equal(t, 4, code)
}

func TestDrainStopsStragglers(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, readyHold, newGate(t)))
	_, err := proc.Read(context.Background())
	require.NoError(t, err)

	fx.runner.Drain(context.Background(), process.StopScope{})
	_, err = proc.Wait(context.Background())
	require.ErrorIs(t, err, model.ErrCancelled)
}

func TestDrainStopsWhenItsContextEnds(t *testing.T) {
	limits := testLimits()
	limits.DrainWait = waitDeadline
	fx := newFixture(t, limits)
	proc := fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fx.runner.Drain(ctx, process.StopScope{})
	_, err := proc.Wait(context.Background())
	require.ErrorIs(t, err, model.ErrCancelled)
}
