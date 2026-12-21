//go:build testhooks

package option_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

type tickingClock struct {
	reads atomic.Int64
}

func (c *tickingClock) Now() time.Time {
	c.reads.Add(1)
	return time.Now()
}

func (*tickingClock) After(
	d time.Duration,
) <-chan time.Time {
	return time.After(d)
}

func (*tickingClock) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	return time.AfterFunc(delay, fire)
}

func (*tickingClock) ThreadCPU() (
	thread cpu.Thread,
	err error,
) {
	return cpu.New()
}

func TestNew_ReadsTimeFromTheInjectedClock(t *testing.T) {
	h := testutil.FixtureHome(t)
	clock := &tickingClock{}
	c, err := internal.New(t.Context(), "unix://"+testutil.ShortSocket(t), nil,
		option.WithHomeDir(h.Root()), option.WithClock(clock, clock))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	assert.Positive(t, clock.reads.Load())
}
