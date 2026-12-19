package lease_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/probe"
	operationlease "github.com/char2cs/crowbar/api/internal/app/repository/operation/lease"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestLease(t *testing.T) {
	t.Parallel()

	tests := []leaseCase{
		{name: "renew keeps it running", act: "renew", wantState: domainoperation.Running},
		{name: "lapse ends it", act: "lapse", wantState: domainoperation.Lapsed},
		{name: "lapse all held ends it", act: "all", wantState: domainoperation.Lapsed},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type leaseCase struct {
	name      string
	act       string
	wantState domainoperation.State
}

func (c leaseCase) run(
	lease operationlease.Lease,
) (
	err error,
) {
	ctx := context.Background()
	switch c.act {
	case "renew":
		_, err = lease.Renew(ctx, probe.FirstID)
	case "lapse":
		_, err = lease.Lapse(ctx, probe.FirstID, "timed out")
	default:
		err = lease.LapseAllHeld(ctx, "Crowbar restarted")
	}
	return err
}

func (c leaseCase) check(t *testing.T) {
	t.Parallel()

	repo, lease, _ := probe.StartedLease(t)

	require.NoError(t, c.run(lease))

	got, err := repo.Get(context.Background(), probe.FirstID)
	require.NoError(t, err)
	assert.Equal(t, c.wantState, got.State)
}

func TestFinishAfterLapseIsStale(t *testing.T) {
	t.Parallel()

	repo, lease, _ := probe.StartedLease(t)
	_, err := lease.Lapse(context.Background(), probe.FirstID, "timed out")
	require.NoError(t, err)

	_, err = repo.Finish(context.Background(), probe.FirstID)

	assert.Equal(t, problem.Problem{Code: problem.InvalidArgument, Message: "stale"}, problem.Of(err))
}

func TestStartExpiryLapsesDueLeases(t *testing.T) {
	t.Parallel()

	repo, _, db := probe.StartedLease(t)
	later := probe.TickClock{At: probe.LeaseEpoch().Add(domainoperation.DefaultLeaseTerm), Ticks: make(chan time.Time)}
	reports := make(chan error, 1)
	stop, err := operationlease.StartExpiry(context.Background(), db, later, func(err error) { reports <- err })
	require.NoError(t, err)

	later.Ticks <- later.At
	later.Ticks <- later.At
	stop()

	got, err := repo.Get(context.Background(), probe.FirstID)
	require.NoError(t, err)
	assert.Equal(t, domainoperation.Lapsed, got.State)
	assert.Empty(t, reports)
}
