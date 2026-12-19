package process_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func slotLimits(
	perOwner int,
	total int,
) (
	limits brokermodel.Limits,
) {
	limits = testLimits()
	limits.PerOwner, limits.Total = perOwner, total
	return limits
}

type slotCase struct {
	name     string
	perOwner int
	total    int
	second   extension.ID
}

func checkWait(
	t *testing.T,
	tt slotCase,
) {
	t.Helper()
	fx := newFixture(t, slotLimits(tt.perOwner, tt.total))
	gate := newGate(t)
	first := fx.run(t, fx.shell(ownerA, holdScript, gate))

	ctx, cancel := context.WithTimeout(context.Background(), queueDeadline)
	defer cancel()
	_, err := fx.runner.Run(ctx, fx.shell(tt.second, `exit 0`))
	require.ErrorIs(t, err, model.ErrCancelled)

	openGate(t, gate)
	_, err = first.Wait(context.Background())
	require.NoError(t, err)
	first.Drop()
	next := fx.run(t, fx.shell(tt.second, `exit 0`))
	code, err := next.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
}

func TestRunWaitsForASlot(t *testing.T) {
	tests := []slotCase{
		{name: "per extension limit", perOwner: 1, total: 8, second: ownerA},
		{name: "total limit", perOwner: 8, total: 1, second: ownerB},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkWait(t, tt) })
	}
}

func TestRunOtherExtensionHasItsOwnSlots(t *testing.T) {
	fx := newFixture(t, slotLimits(1, 8))
	gate := newGate(t)
	fx.run(t, fx.shell(ownerA, holdScript, gate))
	other := fx.run(t, fx.shell(ownerB, `exit 0`))
	_, err := other.Wait(context.Background())
	require.NoError(t, err)
	openGate(t, gate)
}

func enqueue(
	t *testing.T,
	fx fixture,
	owner extension.ID,
	origin origin.Origin,
	admitted chan<- extension.ID,
) {
	t.Helper()
	spec := fx.shell(owner, `exit 0`)
	spec.Origin = origin
	go func() {
		proc, err := fx.runner.Run(context.Background(), spec)
		if err != nil {
			return
		}
		admitted <- owner
		proc.Drop()
	}()
}

func TestRunForegroundTakesTheNextSlot(t *testing.T) {
	fx := newFixture(t, slotLimits(8, 1))
	gate := newGate(t)
	holder := fx.run(t, fx.shell(ownerA, holdScript, gate))
	background, err := origin.New(origin.KindEvent, "tick")
	require.NoError(t, err)
	admitted := make(chan extension.ID, 2)

	enqueue(t, fx, ownerA, background, admitted)
	require.Eventually(t, func() bool { return fx.runner.Waiting() == 1 }, waitDeadline, waitInterval)
	enqueue(t, fx, ownerB, origin.User(), admitted)
	require.Eventually(t, func() bool { return fx.runner.Waiting() == 2 }, waitDeadline, waitInterval)

	openGate(t, gate)
	holder.Drop()
	require.Equal(t, ownerB, <-admitted)
	require.Equal(t, ownerA, <-admitted)
}
