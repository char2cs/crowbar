//go:build testhooks

package clock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestManualTimer_StopAndReset(
	t *testing.T,
) {
	clock := newManualClock()
	fired := make(chan struct{}, 2)
	timer := clock.AfterFunc(farFuture, func() { fired <- struct{}{} })

	assert.True(t, timer.Stop())
	assert.False(t, timer.Stop())
	clock.Advance(2 * farFuture)
	assert.Empty(t, fired)

	assert.False(t, timer.Reset(farFuture))
	assert.True(t, timer.Reset(farFuture))
	clock.Advance(2 * farFuture)
	assert.Len(t, fired, 1)
}

func TestManualTimer_FiresOnRealTime(
	_ *testing.T,
) {
	clock := newManualClock()
	fired := make(chan struct{}, 1)
	clock.AfterFunc(time.Millisecond, func() { fired <- struct{}{} })

	<-fired
}
