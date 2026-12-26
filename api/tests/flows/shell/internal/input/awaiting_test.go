package input_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/input"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

type targetComingUp struct {
	refusals int
	message  string
	sent     int
}

func (t *targetComingUp) Call(
	context.Context,
	string,
	map[string]any,
) (
	wire.Reply,
	error,
) {
	t.sent++
	if t.sent <= t.refusals {
		return wire.Reply{}, &wire.RefusedError{Op: "click", Message: t.message}
	}
	return wire.Reply{}, nil
}

func clickOn(
	driver *targetComingUp,
	wait time.Duration,
) error {
	return input.NewClicks(driver, time.Millisecond, wait).Click(context.Background(), "go", "", 0)
}

func dragOn(
	driver *targetComingUp,
	wait time.Duration,
) error {
	return input.NewDrags(driver, time.Millisecond, wait).Drag(context.Background(), "go", "to")
}

func TestPointerStepsWaitForTheirTargetToRender(t *testing.T) {
	tests := []struct {
		name     string
		act      func(*targetComingUp, time.Duration) error
		refusals int
		wantSent int
	}{
		{name: "click rendered at once", act: clickOn, refusals: 0, wantSent: 1},
		{name: "click rendered after a navigation", act: clickOn, refusals: 3, wantSent: 4},
		{name: "drag rendered at once", act: dragOn, refusals: 0, wantSent: 1},
		{name: "drag rendered after a navigation", act: dragOn, refusals: 3, wantSent: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driver := &targetComingUp{refusals: tc.refusals, message: `"go" is not rendered`}
			require.NoError(t, tc.act(driver, time.Second))
			require.Equal(t, tc.wantSent, driver.sent)
		})
	}
}

func TestPointerStepsGiveUpWhenTheTargetNeverRenders(t *testing.T) {
	driver := &targetComingUp{refusals: 1 << 30, message: `"go" is not rendered`}
	err := clickOn(driver, 30*time.Millisecond)
	var refused *wire.RefusedError
	require.ErrorAs(t, err, &refused)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestPointerStepsDoNotRetryOtherRefusals(t *testing.T) {
	driver := &targetComingUp{refusals: 1 << 30, message: "window closed"}
	require.Error(t, clickOn(driver, time.Second))
	require.Equal(t, 1, driver.sent)
}

func TestPointerStepsNameTheMissingTargetWhenTheDriverStalls(t *testing.T) {
	driver := &stallingDriver{stalled: errors.New("i/o timeout")}
	err := input.NewClicks(driver, time.Millisecond, 20*time.Millisecond).Click(t.Context(), "gear", "", 0)
	require.ErrorIs(t, err, driver.stalled)
	require.ErrorContains(t, err, "is not rendered")
}

type stallingDriver struct {
	refused bool
	stalled error
}

func (d *stallingDriver) Call(
	ctx context.Context,
	_ string,
	_ map[string]any,
) (
	wire.Reply,
	error,
) {
	if !d.refused {
		d.refused = true
		return wire.Reply{}, &wire.RefusedError{Op: "click", Message: `"gear" is not rendered`}
	}
	<-ctx.Done()
	return wire.Reply{}, d.stalled
}
