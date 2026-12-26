package retrial_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

func TestRetryRun_FirstAttemptCallCarriesTheStoredOriginAndConsent(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	rig := newRetryRig(t, []request.Footer{owned})

	_, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	sent := rig.calls[0]
	assert.Equal(t, thread.ID(threadID), sent.Pending)
	assert.Empty(t, sent.RetryOf)
	assert.Empty(t, sent.RetryState)
	assert.Equal(t, idempotency.AttemptKey(threadID, 2), sent.Key)
	assert.Equal(t, event.UserOrigin(), sent.Origin)
	assert.Equal(t, consent.DiscardWorkAtRisk, sent.Consent)
	assert.JSONEq(t, `{"where":"new"}`, string(sent.Values))
}

func TestRetryRun_FolderAlreadyMadeRetriesItWithoutAPendingThread(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []request.Footer{owned})
	drawn := ownedFolder(t, drawnID, gitFolder, "drawn-key", domainfolder.Failed("boom"))
	rig.tree = insertFolder(t, rig.tree, domainfolder.Restore(drawn, domainfolder.ExtensionOwner(gitExt), threadID), 1)

	_, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	sent := rig.calls[0]
	assert.Empty(t, sent.Pending)
	assert.Equal(t, "drawn-key", sent.RetryOf)
	assert.JSONEq(t, `{"step":"added"}`, string(sent.RetryState))
	assert.JSONEq(t, `{}`, string(sent.Values))
}

func TestRetryRun_AnUnreadableTreeFailsTheThread(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []request.Footer{owned})
	rig.treeErr = errStore

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, errStore)
	assert.Empty(t, rig.calls)
	assert.Len(t, rig.failed, 1)
}

func TestRetryAnswer_PullsAnswersThatNeverArrivedAndStoresThem(t *testing.T) {
	t.Parallel()
	pulled := request.Footer{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	rig := newRetryRig(t, nil)
	rig.pulled[gitExt] = pulled

	_, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"begin", "revive", "pull:git", "store", "submit:git", "progress:git/git.new-thread", "place:git", "start"}, rig.log)
	assert.Contains(t, string(rig.stored[0].Action.Values), `"footer":[{"ext":"git"`)
	assert.Equal(t, consent.DiscardWorkAtRisk, rig.stored[0].Consent)
	assert.Equal(t, event.UserOrigin(), rig.stored[0].Origin)
}

func TestRetryAnswer_AnIntentThatCannotBeStoredFailsTheThread(t *testing.T) {
	t.Parallel()
	rig := newRetryRig(t, nil)
	rig.pulled[gitExt] = request.Footer{Ext: gitExt, Submit: submitID}
	rig.storeErr = errStore

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, errStore)
	assert.Empty(t, rig.calls)
	assert.Len(t, rig.failed, 1)
}

func TestRetryRun_TheOwnerIsPulledWithTheKeyOfItsFolder(t *testing.T) {
	t.Parallel()
	rig := newRetryRig(t, nil)
	rig.pulled[gitExt] = request.Footer{Ext: gitExt, Submit: submitID}
	rig.pulled[otherExt] = request.Footer{Ext: otherExt, Submit: otherSubmit}

	_, err := rig.retry(gitExt, []extension.ID{gitExt, otherExt})

	require.NoError(t, err)
	require.Len(t, rig.pulls, 2)
	assert.Equal(t, "repo-key", rig.pulls[0].OwnerKey)
	assert.Empty(t, rig.pulls[1].OwnerKey)
}

func TestRetryRun_AContributorWithNoFooterToOfferIsPassedOver(t *testing.T) {
	t.Parallel()
	rig := newRetryRig(t, []request.Footer{{Ext: gitExt, Submit: submitID}})
	rig.pullErr = retrieval.ErrNoFooter

	_, err := rig.retry(gitExt, []extension.ID{gitExt, "lint"})

	require.NoError(t, err)
	assert.Contains(t, rig.log, "pull:lint")
	assert.NotContains(t, rig.log, "submit:lint")
	assert.Empty(t, rig.failed)
}

func TestRetryRun_AStartedThreadSubmitsAndRevivesNothing(t *testing.T) {
	t.Parallel()
	owned := []request.Footer{{Ext: gitExt, Submit: submitID}}
	tests := []struct {
		name      string
		state     string
		finishErr error
		wantErr   error
	}{
		{name: "ready", state: "ready"},
		{name: "working", state: "running"},
		{name: "already settled elsewhere", state: "ready", finishErr: problem.ErrConflict},
		{name: "a finish that cannot be written leaves the thread alone", state: "ready", finishErr: errStore, wantErr: errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rig := newRetryRig(t, owned)
			rig.thread.State = tc.state
			rig.finishErr = tc.finishErr

			_, err := rig.retry(gitExt, []extension.ID{otherExt})

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, []string{"begin", "finish"}, rig.log)
			assert.Empty(t, rig.failed)
		})
	}
}

func lapsed(
	d delivery,
) {
	d.operations.op.State = domainoperation.Lapsed
}

func broke(
	d delivery,
) {
	d.operations.op.State = domainoperation.Failed
}

type readyOperation struct {
	name    string
	folder  string
	stop    func(d delivery)
	deliver func(t *testing.T, d delivery)
}

func (c readyOperation) check(
	t *testing.T,
) {
	d := newDelivery(t, 0)
	d.threads.during = func() { c.stop(d) }
	_, err := d.create.Create(t.Context(), createRequest(inFolder(c.folder)))
	require.NoError(t, err)
	c.deliver(t, d)
	require.Equal(t, "ready", d.threads.record.State)
	require.NotEqual(t, domainoperation.Succeeded, d.operations.op.State)

	got, err := d.again(t)

	require.NoError(t, err)
	assert.Equal(t, "ready", got.State)
	assert.Equal(t, []string{"hello"}, d.threads.delivered)
	assert.Equal(t, domainoperation.Succeeded, d.operations.op.State)
}

func provisioned(
	t *testing.T,
	d delivery,
) {
	t.Helper()
	require.NoError(t, d.provision.Run(t.Context(), createRequest(inFolder(gitFolder))))
}

func TestRetry_AStartedThreadOnlyFinishesItsOperation(t *testing.T) {
	tests := []readyOperation{
		{name: "lapsed while delivering at once", folder: userDir, stop: lapsed, deliver: createAtOnce},
		{name: "failed while delivering at once", folder: userDir, stop: broke, deliver: createAtOnce},
		{name: "lapsed while delivering after provisioning", folder: gitFolder, stop: lapsed, deliver: provisioned},
		{name: "failed while delivering after provisioning", folder: gitFolder, stop: broke, deliver: provisioned},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type retryRefusalCase struct {
	name      string
	configure func(*retryRig)
	wantErr   error
	wantLog   []string
}

func TestRetryRun_Refusals(t *testing.T) {
	t.Parallel()
	tests := []retryRefusalCase{
		{name: "a cancelled setup is not retried", configure: func(r *retryRig) { r.op.State = domainoperation.Cancelled }, wantErr: retrial.ErrNotRetryable},
		{name: "a finished setup is not retried", configure: func(r *retryRig) { r.op.State = domainoperation.Succeeded }, wantErr: retrial.ErrNotRetryable},
		{name: "another kind of operation is not retried", configure: func(r *retryRig) { r.op.Kind = "folder.remove" }, wantErr: retrial.ErrNotRetryable},
		{name: "a missing operation is not found", configure: func(r *retryRig) { r.op = nil }, wantErr: problem.ErrNotFound},
		{name: "an unreadable operation is an error", configure: func(r *retryRig) { r.getErr = errStore }, wantErr: errStore},
		{name: "an attempt that cannot begin is an error", configure: func(r *retryRig) { r.beginErr = errStore }, wantErr: errStore, wantLog: []string{"begin"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c retryRefusalCase) check(t *testing.T) {
	t.Parallel()
	rig := newRetryRig(t, nil)
	c.configure(rig)

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, c.wantErr)
	assert.Equal(t, c.wantLog, rig.log)
	assert.Empty(t, rig.failed)
}
