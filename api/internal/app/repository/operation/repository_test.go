package operation_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRepository_CloseStopsTheExpiryTimerThatLapsesDueLeases(t *testing.T) {
	t.Parallel()

	repo, _, db := StartedLease(t)
	later := TickClock{At: LeaseEpoch().Add(domainoperation.DefaultLeaseTerm), Ticks: make(chan time.Time)}
	reports := make(chan error, 1)
	expiring, err := operation.New(context.Background(), db, later, func(err error) { reports <- err })
	require.NoError(t, err)

	later.Ticks <- later.At
	later.Ticks <- later.At
	expiring.Close()

	got, err := repo.Get(context.Background(), FirstID)
	require.NoError(t, err)
	assert.Equal(t, domainoperation.Lapsed, got.State)
	assert.Empty(t, reports)
}

var (
	_ newthread.SubmitIntents    = (*intent.Keeper)(nil)
	_ newthread.RetryIntents     = (*intent.Keeper)(nil)
	_ newthread.RetryAttempts    = (*intent.Keeper)(nil)
	_ reconcile.BootOpUnfinished = (*intent.Keeper)(nil)
)

func intentRepo(
	t *testing.T,
) (
	repo *Repository,
	keeper *lease.Keeper,
	intents *intent.Keeper,
) {
	t.Helper()
	repo, keeper, _ = StartedLease(t)
	return repo, keeper, repo.Roles.Intents
}

func TestIntentRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, _, intents := intentRepo(t)
	want := fact.Intent{
		Origin:        event.UserOrigin(),
		Action:        &call.Action{ID: "git.remove-done", Target: "folder-1", Values: []byte(`{"force":true}`)},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
	}

	require.NoError(t, intents.Store(ctx, FirstID, want))
	got, err := intents.Load(ctx, FirstID)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestSaveStateIsScopedToItsOperation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _, intents := intentRepo(t)
	_, err := repo.Start(ctx, Spec(SecondID, "folder-2"))
	require.NoError(t, err)

	require.NoError(t, intents.SaveState(ctx, FirstID, json.RawMessage(`{"checked":true}`)))
	first, err := intents.State(ctx, FirstID)
	require.NoError(t, err)
	second, err := intents.State(ctx, SecondID)
	require.NoError(t, err)

	assert.JSONEq(t, `{"checked":true}`, string(first))
	assert.Empty(t, second)
}

func TestBeginAttemptWhileOneRuns(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, keeper, intents := intentRepo(t)
	_, err := keeper.Lapse(ctx, FirstID, "Crowbar restarted")
	require.NoError(t, err)

	first, err := intents.BeginAttempt(ctx, FirstID)
	require.NoError(t, err)
	again, err := intents.BeginAttempt(ctx, FirstID)
	require.NoError(t, err)

	assert.Equal(t, FirstID+"/attempt-2", first.String())
	assert.Equal(t, first, again)
}

func TestLapsedThreadCreateStaysOpen(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, keeper, intents := intentRepo(t)
	create := fact.Spec{
		ID:      SecondID,
		Kind:    domainoperation.ThreadCreate,
		Subject: fact.Subject{Space: Space, Folder: "folder-2", Thread: ThreadID},
	}
	_, err := repo.Start(ctx, create)
	require.NoError(t, err)
	require.NoError(t, intents.Store(ctx, SecondID, fact.Intent{
		Origin: event.UserOrigin(),
		Action: &call.Action{ID: "git.remove-done", Target: "folder-2"},
	}))
	_, err = keeper.Lapse(ctx, SecondID, "Crowbar restarted")
	require.NoError(t, err)

	byThread, err := intents.OpenByThread(ctx, ThreadID)
	require.NoError(t, err)
	unfinished, err := intents.Unfinished(ctx)
	require.NoError(t, err)
	holder, err := intents.HoldingFolder(ctx, "folder-1")
	require.NoError(t, err)
	hidden, err := intents.HiddenTargets(ctx)
	require.NoError(t, err)

	require.Len(t, byThread, 1)
	assert.Equal(t, SecondID, byThread[0].ID)
	assert.Equal(t, domainoperation.Lapsed, byThread[0].State)
	assert.Len(t, unfinished, 2)
	assert.Nil(t, holder)
	assert.Empty(t, hidden)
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
	keeper *lease.Keeper,
) (
	err error,
) {
	ctx := context.Background()
	switch c.act {
	case "renew":
		_, err = keeper.Renew(ctx, FirstID)
	case "lapse":
		_, err = keeper.Lapse(ctx, FirstID, "timed out")
	default:
		err = keeper.LapseAllHeld(ctx, "Crowbar restarted")
	}
	return err
}

func (c leaseCase) check(t *testing.T) {
	t.Parallel()

	repo, keeper, _ := StartedLease(t)

	require.NoError(t, c.run(keeper))

	got, err := repo.Get(context.Background(), FirstID)
	require.NoError(t, err)
	assert.Equal(t, c.wantState, got.State)
}

func TestFinishAfterLapseIsStale(t *testing.T) {
	t.Parallel()

	repo, keeper, _ := StartedLease(t)
	_, err := keeper.Lapse(context.Background(), FirstID, "timed out")
	require.NoError(t, err)

	_, err = repo.Finish(context.Background(), FirstID)

	assert.Equal(t, problem.Problem{Code: problem.InvalidArgument, Message: "stale"}, problem.Of(err))
}

func TestNewRefusesAClosedDatabase(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	sql, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sql.Close())

	_, err = operation.New(context.Background(), db, TickClock{}, func(error) {})

	require.Error(t, err)
}

func stateOf(
	t *testing.T,
	repo *Repository,
) domainoperation.Operation {
	t.Helper()
	got, err := repo.Get(context.Background(), FirstID)
	require.NoError(t, err)
	require.NotNil(t, got)
	return *got
}

func TestLease_AHeldOperationIsRenewedInsteadOfLapsing(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, keeper, _ := StartedLease(t)
	first := keeper.Hold(FirstID)
	second := keeper.Hold(FirstID)
	past := LeaseEpoch().Add(domainoperation.DefaultLeaseTerm + time.Minute)

	require.NoError(t, keeper.Expire(ctx, past))
	renewed := stateOf(t, repo)
	first()
	first()
	require.NoError(t, keeper.Expire(ctx, renewed.Lease.Until))
	stillHeld := stateOf(t, repo)
	second()
	require.NoError(t, keeper.Expire(ctx, stillHeld.Lease.Until))

	assert.Equal(t, domainoperation.Running, renewed.State)
	assert.Equal(t, past.Add(domainoperation.DefaultLeaseTerm), renewed.Lease.Until.UTC())
	assert.Equal(t, domainoperation.Running, stillHeld.State)
	assert.Equal(t, domainoperation.Lapsed, stateOf(t, repo).State)
}

func TestLease_AHoldDoesNotSurviveARestartSweep(t *testing.T) {
	t.Parallel()

	repo, keeper, _ := StartedLease(t)
	defer keeper.Hold(FirstID)()

	require.NoError(t, keeper.LapseAllHeld(context.Background(), "Crowbar restarted"))

	assert.Equal(t, domainoperation.Lapsed, stateOf(t, repo).State)
}

func TestRepository_TheExpiryTimerKeepsAHeldLeaseAlive(t *testing.T) {
	t.Parallel()

	repo, _, db := StartedLease(t)
	later := TickClock{At: LeaseEpoch().Add(domainoperation.DefaultLeaseTerm), Ticks: make(chan time.Time)}
	reports := make(chan error, 1)
	expiring, err := operation.New(context.Background(), db, later, func(err error) { reports <- err })
	require.NoError(t, err)
	defer expiring.Lease.Hold(FirstID)()

	later.Ticks <- later.At
	later.Ticks <- later.At
	expiring.Close()

	assert.Equal(t, domainoperation.Running, stateOf(t, repo).State)
	assert.Empty(t, reports)
}
