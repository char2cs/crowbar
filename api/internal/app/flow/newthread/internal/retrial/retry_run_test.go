package retrial_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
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
