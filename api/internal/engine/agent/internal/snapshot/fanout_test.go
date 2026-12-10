package snapshot_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
)

var (
	_ snapshot.Announcer          = (*snapshot.Fanout)(nil)
	_ snapshot.TelemetryPublisher = (*snapshot.Fanout)(nil)
)

func TestFanoutDeliversInOrderToEverySubscriber(t *testing.T) {
	fan := snapshot.NewFanout(8)
	first, second := fan.Subscribe(), fan.Subscribe()

	fan.Announce(snapshot.Announcement{Deleted: true})
	fan.Publish("t1", report(), 7)
	fan.Retract("t1", 9)

	for _, events := range []<-chan snapshot.FanoutEvent{first, second} {
		announced := <-events
		require.NotNil(t, announced.Announcement)
		assert.True(t, announced.Announcement.Deleted)
		published := <-events
		require.NotNil(t, published.Telemetry)
		assert.Equal(t, "t1", published.Telemetry.ThreadID)
		assert.Equal(t, int64(7), published.Telemetry.Revision)
		require.NotNil(t, published.Telemetry.Report)
		assert.Equal(t, report(), *published.Telemetry.Report)
		retracted := <-events
		require.NotNil(t, retracted.Telemetry)
		assert.Equal(t, int64(9), retracted.Telemetry.Revision)
		assert.Nil(t, retracted.Telemetry.Report)
	}
}

func TestFanoutUnsubscribeClosesAndStopsDelivery(t *testing.T) {
	fan := snapshot.NewFanout(8)
	gone, kept := fan.Subscribe(), fan.Subscribe()

	fan.Unsubscribe(gone)
	fan.Unsubscribe(gone)
	fan.Announce(snapshot.Announcement{})

	_, open := <-gone
	assert.False(t, open)
	assert.NotNil(t, (<-kept).Announcement)
}

func TestFanoutDropsASubscriberThatFallsBehindTheCapacity(t *testing.T) {
	fan := snapshot.NewFanout(2)
	slow, fast := fan.Subscribe(), fan.Subscribe()

	fan.Announce(snapshot.Announcement{})
	fan.Announce(snapshot.Announcement{})
	<-fast
	<-fast
	fan.Announce(snapshot.Announcement{})

	_, open := <-slow
	assert.True(t, open)
	_, open = <-slow
	assert.True(t, open)
	_, open = <-slow
	assert.False(t, open)
	assert.NotNil(t, (<-fast).Announcement)
}
