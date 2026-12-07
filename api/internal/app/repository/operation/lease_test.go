package operation_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type tickClock struct {
	at    time.Time
	ticks chan time.Time
}

func (c tickClock) Now() time.Time { return c.at }

func (c tickClock) After(
	_ time.Duration,
) <-chan time.Time {
	return c.ticks
}

func startedLease(
	t *testing.T,
) (
	repo *repository,
	lease operation.Lease,
	db *gorm.DB,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	clock := tickClock{at: leaseEpoch()}
	reader, starter, progressor, settler, dismisser, err := operation.New(context.Background(), db, clock)
	require.NoError(t, err)
	lease, err = operation.NewLease(context.Background(), db, clock)
	require.NoError(t, err)
	repo = &repository{reader, starter, progressor, settler, dismisser}
	spec := operation.Spec{ID: firstID, Kind: kind, Subject: operation.Subject{Space: space}}
	_, err = repo.Start(context.Background(), spec)
	require.NoError(t, err)
	return repo, lease, db
}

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
	lease operation.Lease,
) (
	err error,
) {
	ctx := context.Background()
	switch c.act {
	case "renew":
		_, err = lease.Renew(ctx, firstID)
	case "lapse":
		_, err = lease.Lapse(ctx, firstID, "timed out")
	default:
		err = lease.LapseAllHeld(ctx, "Crowbar restarted")
	}
	return err
}

func (c leaseCase) check(t *testing.T) {
	t.Parallel()

	repo, lease, _ := startedLease(t)

	require.NoError(t, c.run(lease))

	got, err := repo.Get(context.Background(), firstID)
	require.NoError(t, err)
	assert.Equal(t, c.wantState, got.State)
}

func TestFinishAfterLapseIsStale(t *testing.T) {
	t.Parallel()

	repo, lease, _ := startedLease(t)
	_, err := lease.Lapse(context.Background(), firstID, "timed out")
	require.NoError(t, err)

	_, err = repo.Finish(context.Background(), firstID)

	assert.Equal(t, problem.Problem{Code: problem.InvalidArgument, Message: "stale"}, problem.Of(err))
}

func TestStartExpiryLapsesDueLeases(t *testing.T) {
	t.Parallel()

	repo, _, db := startedLease(t)
	later := tickClock{at: leaseEpoch().Add(domainoperation.DefaultLeaseTerm), ticks: make(chan time.Time)}
	reports := make(chan error, 1)
	stop, err := operation.StartExpiry(context.Background(), db, later, func(err error) { reports <- err })
	require.NoError(t, err)

	later.ticks <- later.at
	later.ticks <- later.at
	stop()

	got, err := repo.Get(context.Background(), firstID)
	require.NoError(t, err)
	assert.Equal(t, domainoperation.Lapsed, got.State)
	assert.Empty(t, reports)
}

func leaseEpoch() time.Time {
	return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
}
