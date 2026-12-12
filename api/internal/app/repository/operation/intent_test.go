package operation_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

var (
	_ newthread.CreateIntents    = (*command.IntentKeeper)(nil)
	_ newthread.SubmitIntents    = (*command.IntentKeeper)(nil)
	_ newthread.RetryIntents     = (*command.IntentKeeper)(nil)
	_ newthread.RetryAttempts    = (*command.IntentKeeper)(nil)
	_ reconcile.BootOpUnfinished = (*command.IntentKeeper)(nil)
	_ structure.RetryAttempts    = (*command.IntentKeeper)(nil)
)

const threadID = domain.ThreadID("thread-1")

func intentRepo(
	t *testing.T,
) (
	repo *repository,
	lease operation.Lease,
	intents *command.IntentKeeper,
) {
	t.Helper()
	repo, lease, db := startedLease(t)
	intents, err := operation.NewIntents(context.Background(), db, tickClock{at: leaseEpoch()})
	require.NoError(t, err)
	return repo, lease, intents
}

func TestIntentRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, _, intents := intentRepo(t)
	want := operation.Intent{
		Origin:        domain.UserOrigin(),
		Action:        &domainoperation.Action{ID: "git.remove-done", Target: "folder-1", Values: []byte(`{"force":true}`)},
		Consent:       domainoperation.DiscardWorkAtRisk,
		ResumeConsent: domainoperation.KeepWorkAtRisk,
	}

	require.NoError(t, intents.Store(ctx, firstID, want))
	got, err := intents.Load(ctx, firstID)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestSaveStateIsScopedToItsOperation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _, intents := intentRepo(t)
	_, err := repo.Start(ctx, spec(secondID, "folder-2"))
	require.NoError(t, err)

	require.NoError(t, intents.SaveState(ctx, firstID, json.RawMessage(`{"checked":true}`)))
	first, err := intents.State(ctx, firstID)
	require.NoError(t, err)
	second, err := intents.State(ctx, secondID)
	require.NoError(t, err)

	assert.JSONEq(t, `{"checked":true}`, string(first))
	assert.Empty(t, second)
}

func TestBeginAttemptWhileOneRuns(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, lease, intents := intentRepo(t)
	_, err := lease.Lapse(ctx, firstID, "Crowbar restarted")
	require.NoError(t, err)

	first, err := intents.BeginAttempt(ctx, firstID)
	require.NoError(t, err)
	again, err := intents.BeginAttempt(ctx, firstID)
	require.NoError(t, err)

	assert.Equal(t, firstID+"/attempt-2", first.String())
	assert.Equal(t, first, again)
}

func TestLapsedThreadCreateStaysOpen(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, lease, intents := intentRepo(t)
	create := operation.Spec{
		ID:      secondID,
		Kind:    domainoperation.ThreadCreate,
		Subject: operation.Subject{Space: space, Folder: "folder-2", Thread: threadID},
	}
	_, err := repo.Start(ctx, create)
	require.NoError(t, err)
	require.NoError(t, intents.Store(ctx, secondID, operation.Intent{
		Origin: domain.UserOrigin(),
		Action: &domainoperation.Action{ID: "git.remove-done", Target: "folder-2"},
	}))
	_, err = lease.Lapse(ctx, secondID, "Crowbar restarted")
	require.NoError(t, err)

	byThread, err := intents.OpenByThread(ctx, threadID)
	require.NoError(t, err)
	unfinished, err := intents.Unfinished(ctx)
	require.NoError(t, err)
	holder, err := intents.HoldingFolder(ctx, "folder-1")
	require.NoError(t, err)
	hidden, err := intents.HiddenTargets(ctx)
	require.NoError(t, err)

	require.Len(t, byThread, 1)
	assert.Equal(t, secondID, byThread[0].ID)
	assert.Equal(t, domainoperation.Lapsed, byThread[0].State)
	assert.Len(t, unfinished, 2)
	assert.Nil(t, holder)
	assert.Equal(t, []operation.Subject{{Space: space, Folder: "folder-2"}}, hidden)
}
