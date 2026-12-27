package budget

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	meterPause  = "pause"
	meterResume = "resume"
	meterStop   = "stop"
)

type meterStep struct {
	advance time.Duration
	wall    time.Duration
	action  string
}

func playMeter(
	clock *manualClock,
	meter *budgetMeter,
	steps []meterStep,
) {
	for _, step := range steps {
		clock.Advance(step.advance)
		clock.AdvanceWall(step.wall)
		switch step.action {
		case meterPause:
			meter.pause()
		case meterResume:
			meter.resume()
		case meterStop:
			meter.stop()
		}
	}
}

func TestBudgetMeter(t *testing.T) {
	tests := []struct {
		name      string
		limit     time.Duration
		steps     []meterStep
		wantCause error
	}{
		{
			name:      "fires at the limit",
			limit:     time.Second,
			steps:     []meterStep{{advance: time.Second}},
			wantCause: ErrCPUBudget,
		},
		{
			name:  "quiet below the limit",
			limit: time.Second,
			steps: []meterStep{{advance: 999 * time.Millisecond}},
		},
		{
			name:  "a pause starts a fresh stretch",
			limit: time.Second,
			steps: []meterStep{
				{advance: 900 * time.Millisecond, action: meterPause},
				{advance: time.Hour, action: meterResume},
				{advance: 900 * time.Millisecond, action: meterPause},
				{advance: time.Hour, action: meterResume},
				{advance: 900 * time.Millisecond},
			},
		},
		{
			name:  "one stretch past the limit fires after a pause",
			limit: time.Second,
			steps: []meterStep{
				{advance: 400 * time.Millisecond, action: meterPause},
				{advance: time.Hour, action: meterResume},
				{advance: time.Second},
			},
			wantCause: ErrCPUBudget,
		},
		{
			name:  "wall time without cpu time never fires",
			limit: time.Second,
			steps: []meterStep{{wall: time.Hour}, {wall: time.Hour}},
		},
		{
			name:  "descheduled stretch then cpu past the limit fires",
			limit: time.Second,
			steps: []meterStep{
				{wall: time.Hour},
				{advance: 600 * time.Millisecond},
				{advance: 400 * time.Millisecond},
			},
			wantCause: ErrCPUBudget,
		},
		{
			name:  "stopped meter never fires",
			limit: time.Second,
			steps: []meterStep{
				{action: meterStop},
				{action: meterPause},
				{action: meterResume},
				{advance: time.Hour},
			},
		},
		{
			name:  "no limit never fires",
			limit: 0,
			steps: []meterStep{
				{action: meterPause},
				{action: meterResume},
				{action: meterStop},
				{advance: time.Hour},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			verifyMeter(t, test.limit, test.steps, test.wantCause)
		})
	}
}

func verifyMeter(
	t *testing.T,
	limit time.Duration,
	steps []meterStep,
	wantCause error,
) {
	t.Helper()
	clock := newManualClock()
	ctx, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)
	meter, err := newBudgetMeter(clock, clock, limit, cancel)
	require.NoError(t, err)
	playMeter(clock, meter, steps)
	if wantCause != nil {
		require.ErrorIs(t, context.Cause(ctx), wantCause)
		return
	}
	require.NoError(t, ctx.Err())
}

func TestBudgetMeterThreadCPUFailure(t *testing.T) {
	errRead := errors.New("clock read failed")
	clock := newManualClock()
	clock.usedErr = errRead
	_, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)
	meter, err := newBudgetMeter(clock, clock, time.Second, cancel)
	require.ErrorIs(t, err, errRead)
	require.Nil(t, meter)
}
