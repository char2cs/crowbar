package intent_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	operationintent "github.com/char2cs/crowbar/api/internal/app/repository/operation/intent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/probe"
	operationlease "github.com/char2cs/crowbar/api/internal/app/repository/operation/lease"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
)

var (
	_ newthread.SubmitIntents    = operationintent.Keeper(nil)
	_ newthread.RetryIntents     = operationintent.Keeper(nil)
	_ newthread.RetryAttempts    = operationintent.Keeper(nil)
	_ reconcile.BootOpUnfinished = operationintent.Keeper(nil)
)

func intentRepo(
	t *testing.T,
) (
	repo *probe.Repository,
	lease operationlease.Lease,
	intents operationintent.Keeper,
) {
	t.Helper()
	repo, lease, db := probe.StartedLease(t)
	intents, err := operationintent.New(context.Background(), db, probe.TickClock{At: probe.LeaseEpoch()})
	require.NoError(t, err)
	return repo, lease, intents
}

func TestIntentRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, _, intents := intentRepo(t)
	want := fact.Intent{
		Origin:        origin.User(),
		Action:        &domainoperation.Action{ID: "git.remove-done", Target: "folder-1", Values: []byte(`{"force":true}`)},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
	}

	require.NoError(t, intents.Store(ctx, probe.FirstID, want))
	got, err := intents.Load(ctx, probe.FirstID)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestSaveStateIsScopedToItsOperation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _, intents := intentRepo(t)
	_, err := repo.Start(ctx, probe.Spec(probe.SecondID, "folder-2"))
	require.NoError(t, err)

	require.NoError(t, intents.SaveState(ctx, probe.FirstID, json.RawMessage(`{"checked":true}`)))
	first, err := intents.State(ctx, probe.FirstID)
	require.NoError(t, err)
	second, err := intents.State(ctx, probe.SecondID)
	require.NoError(t, err)

	assert.JSONEq(t, `{"checked":true}`, string(first))
	assert.Empty(t, second)
}

func TestBeginAttemptWhileOneRuns(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, lease, intents := intentRepo(t)
	_, err := lease.Lapse(ctx, probe.FirstID, "Crowbar restarted")
	require.NoError(t, err)

	first, err := intents.BeginAttempt(ctx, probe.FirstID)
	require.NoError(t, err)
	again, err := intents.BeginAttempt(ctx, probe.FirstID)
	require.NoError(t, err)

	assert.Equal(t, probe.FirstID+"/attempt-2", first.String())
	assert.Equal(t, first, again)
}

func TestLapsedThreadCreateStaysOpen(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, lease, intents := intentRepo(t)
	create := fact.Spec{
		ID:      probe.SecondID,
		Kind:    domainoperation.ThreadCreate,
		Subject: fact.Subject{Space: probe.Space, Folder: "folder-2", Thread: probe.ThreadID},
	}
	_, err := repo.Start(ctx, create)
	require.NoError(t, err)
	require.NoError(t, intents.Store(ctx, probe.SecondID, fact.Intent{
		Origin: origin.User(),
		Action: &domainoperation.Action{ID: "git.remove-done", Target: "folder-2"},
	}))
	_, err = lease.Lapse(ctx, probe.SecondID, "Crowbar restarted")
	require.NoError(t, err)

	byThread, err := intents.OpenByThread(ctx, probe.ThreadID)
	require.NoError(t, err)
	unfinished, err := intents.Unfinished(ctx)
	require.NoError(t, err)
	holder, err := intents.HoldingFolder(ctx, "folder-1")
	require.NoError(t, err)
	hidden, err := intents.HiddenTargets(ctx)
	require.NoError(t, err)

	require.Len(t, byThread, 1)
	assert.Equal(t, probe.SecondID, byThread[0].ID)
	assert.Equal(t, domainoperation.Lapsed, byThread[0].State)
	assert.Len(t, unfinished, 2)
	assert.Nil(t, holder)
	assert.Empty(t, hidden)
}
