package lease_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type tickClock struct {
	at    time.Time
	ticks chan time.Time
}

func (c tickClock) Now() time.Time {
	return c.at
}

func (c tickClock) After(
	_ time.Duration,
) <-chan time.Time {
	return c.ticks
}

func TestStart_LapsesDueLeasesOnEachTick(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, _ := NewOps(t)
	started := MustStart(t, ops, NewClock(), SpecOf(LeaseID))
	later := tickClock{at: started.CreatedAt.Add(domainoperation.DefaultLeaseTerm), ticks: make(chan time.Time)}
	reports := make(chan error, 1)
	stop, err := lease.Start(ctx, lease.New(ops, later), later, func(err error) { reports <- err })
	require.NoError(t, err)

	later.ticks <- later.at
	later.ticks <- later.at
	stop()

	assert.Equal(t, domainoperation.Lapsed, MustFind(t, ops, LeaseID).State)
	assert.Empty(t, reports)
}
