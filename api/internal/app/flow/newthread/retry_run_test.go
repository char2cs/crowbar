package newthread_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

func TestRetryRun_FirstAttemptCallCarriesTheStoredOriginAndConsent(t *testing.T) {
	t.Parallel()
	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	rig := newRetryRig(t, []newthread.CreateFooter{owned})

	_, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	call := rig.calls[0]
	assert.Equal(t, thread.ID(threadID), call.Pending)
	assert.Empty(t, call.RetryOf)
	assert.Empty(t, call.RetryState)
	assert.Equal(t, idempotency.AttemptKey(threadID, 2), call.Key)
	assert.Equal(t, origin.UserOrigin(), call.Origin)
	assert.Equal(t, consent.DiscardWorkAtRisk, call.Consent)
	assert.JSONEq(t, `{"where":"new"}`, string(call.Values))
}

func TestRetryRun_FolderAlreadyMadeRetriesItWithoutAPendingThread(t *testing.T) {
	t.Parallel()
	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []newthread.CreateFooter{owned})
	drawn := ownedFolder(t, drawnID, gitFolder, "drawn-key", domainfolder.Failed("boom"))
	rig.tree = insertFolder(t, rig.tree, domainfolder.Restore(drawn, domainfolder.ExtensionOwner(gitExt), threadID), 1)

	_, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	call := rig.calls[0]
	assert.Empty(t, call.Pending)
	assert.Equal(t, "drawn-key", call.RetryOf)
	assert.JSONEq(t, `{"step":"added"}`, string(call.RetryState))
	assert.JSONEq(t, `{}`, string(call.Values))
}

func TestRetryRun_AnUnreadableTreeFailsTheThread(t *testing.T) {
	t.Parallel()
	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []newthread.CreateFooter{owned})
	rig.treeErr = errStore

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, errStore)
	assert.Empty(t, rig.calls)
	assert.Len(t, rig.failed, 1)
}
