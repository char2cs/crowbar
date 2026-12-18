package telemetry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/telemetryfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
)

func TestFanoutDeliversInOrderToEverySubscriber(t *testing.T) {
	fan, publisher := telemetry.NewFanout(8)
	first, second := fan.Subscribe(), fan.Subscribe()

	publisher.Publish("t1", telemetryfix.Report(), 7)
	publisher.Retract("t1", 9)

	for _, events := range []<-chan telemetry.FanoutEvent{first, second} {
		published := <-events
		require.NotNil(t, published.Telemetry)
		assert.Equal(t, "t1", published.Telemetry.ThreadID)
		assert.Equal(t, int64(7), published.Telemetry.Revision)
		require.NotNil(t, published.Telemetry.Report)
		assert.Equal(t, telemetryfix.Report(), *published.Telemetry.Report)
		retracted := <-events
		require.NotNil(t, retracted.Telemetry)
		assert.Equal(t, int64(9), retracted.Telemetry.Revision)
		assert.Nil(t, retracted.Telemetry.Report)
	}
}

func TestFanoutUnsubscribeClosesAndStopsDelivery(t *testing.T) {
	fan, publisher := telemetry.NewFanout(8)
	gone, kept := fan.Subscribe(), fan.Subscribe()

	fan.Unsubscribe(gone)
	fan.Unsubscribe(gone)
	publisher.Retract("t1", 1)

	_, open := <-gone
	assert.False(t, open)
	assert.NotNil(t, (<-kept).Telemetry)
}

func TestFanoutDropsASubscriberThatFallsBehindTheCapacity(t *testing.T) {
	fan, publisher := telemetry.NewFanout(2)
	slow, fast := fan.Subscribe(), fan.Subscribe()

	publisher.Retract("t1", 1)
	publisher.Retract("t1", 1)
	<-fast
	<-fast
	publisher.Retract("t1", 1)

	_, open := <-slow
	assert.True(t, open)
	_, open = <-slow
	assert.True(t, open)
	_, open = <-slow
	assert.False(t, open)
	assert.NotNil(t, (<-fast).Telemetry)
}
