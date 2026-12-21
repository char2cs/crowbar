package exclusion_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLiveParksPreemptCancelsOpenParks(t *testing.T) {
	parks := exclusion.NewParks()
	park, closePark := parks.Open(context.Background(), "t1")
	other, closeOther := parks.Open(context.Background(), "t2")
	defer closeOther()

	release := parks.Preempt("t1")
	<-park.Done()
	require.NoError(t, other.Err())
	require.ErrorIs(t, parks.Err(park, errors.New("boom")), record.ErrStopped)

	closePark()
	release()
	release()
}

func TestLiveParksErrKeepsUnrelatedErrors(t *testing.T) {
	parks := exclusion.NewParks()
	park, closePark := parks.Open(context.Background(), "t1")
	defer closePark()
	want := errors.New("boom")
	assert.Equal(t, want, parks.Err(park, want))
}

func TestLiveParksOpenWaitsForPreemptRelease(t *testing.T) {
	parks := exclusion.NewParks()
	release := parks.Preempt("t1")

	opened := make(chan struct{})
	go func() {
		_, closePark := parks.Open(context.Background(), "t1")
		closePark()
		close(opened)
	}()
	release()
	<-opened
}

func TestLiveParksOpenReturnsWhenCallerCancels(t *testing.T) {
	parks := exclusion.NewParks()
	release := parks.Preempt("t1")
	defer release()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	park, closePark := parks.Open(ctx, "t1")
	defer closePark()
	require.ErrorIs(t, park.Err(), context.Canceled)
}
