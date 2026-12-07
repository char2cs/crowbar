package command

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeTicker struct {
	now   time.Time
	ticks chan time.Time
}

func (f fakeTicker) Now() time.Time { return f.now }

func (f fakeTicker) After(
	_ time.Duration,
) <-chan time.Time {
	return f.ticks
}

type fakeExpirer struct {
	seen chan time.Time
	err  error
}

func (f fakeExpirer) Expire(
	_ context.Context,
	now time.Time,
) error {
	f.seen <- now
	return f.err
}

func TestLeaseTimer(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")
	tests := []timerCase{
		{name: "expires on each tick with the clock's time"},
		{name: "reports an expiry failure and keeps ticking", expireErr: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type timerCase struct {
	name      string
	expireErr error
}

func (c timerCase) check(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	ticker := fakeTicker{now: at, ticks: make(chan time.Time)}
	expirer := fakeExpirer{seen: make(chan time.Time), err: c.expireErr}
	reports := make(chan error, 2)
	timer := NewLeaseTimer(expirer, ticker, func(err error) { reports <- err })
	require.NoError(t, timer.Start(context.Background()))

	for range 2 {
		ticker.ticks <- at
		assert.Equal(t, at, <-expirer.seen)
		if c.expireErr != nil {
			assert.Equal(t, c.expireErr, <-reports)
		}
	}
	timer.Stop()

	assert.Empty(t, reports)
}

func TestLeaseTimerStartTwice(t *testing.T) {
	t.Parallel()

	ticker := fakeTicker{ticks: make(chan time.Time)}
	timer := NewLeaseTimer(fakeExpirer{seen: make(chan time.Time)}, ticker, func(error) {})
	require.NoError(t, timer.Start(context.Background()))

	err := timer.Start(context.Background())
	timer.Stop()
	timer.Stop()

	require.ErrorIs(t, err, ErrTimerRunning)
}
