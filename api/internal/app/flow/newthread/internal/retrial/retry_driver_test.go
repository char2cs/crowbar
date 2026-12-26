package retrial_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestRetryDrive_NoFolderYet(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	rig := newRetryRig(t, []request.Footer{owned})

	got, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, threadID, got.ID)
	assert.Equal(t, []string{"begin", "revive", "submit:git", "progress:git/git.new-thread", "place:git", "start"}, rig.log)
	assert.Equal(t, []input.Launch{{Space: spaceID, Thread: threadID, Folder: "placed", Attempt: 2}}, rig.starts)
}

func TestRetryDrive_OnlyUnsuccessfulContributorsRerun(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID}
	done := request.Footer{Ext: "docs", Submit: "docs.new-thread"}
	broken := request.Footer{Ext: otherExt, Submit: otherSubmit, Values: json.RawMessage(`{"fix":"yes"}`)}
	rig := newRetryRig(t, []request.Footer{owned, done, broken}, succeeded(owned), succeeded(done))
	rig.tree = placeThread(t, rig.tree)

	_, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"begin", "revive", "submit:lint", "progress:lint/lint.new-thread", "start"}, rig.log)
	sent := rig.calls[0]
	assert.Equal(t, thread.ID(threadID), sent.Pending)
	assert.Equal(t, idempotency.AttemptKey(threadID, 2), sent.Key)
	assert.Equal(t, []input.Launch{{Space: spaceID, Thread: threadID, Folder: gitFolder, Attempt: 2}}, rig.starts)
}

func TestRetryDrive_PullsADeclaredContributorThatNeverAnswered(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []request.Footer{owned}, succeeded(owned))
	rig.tree = placeThread(t, rig.tree)
	rig.pulled[otherExt] = request.Footer{Ext: otherExt, Submit: otherSubmit}

	_, err := rig.retry(gitExt, []extension.ID{gitExt, otherExt})

	require.NoError(t, err)
	assert.Equal(t, []string{"begin", "revive", "pull:lint", "store", "submit:lint", "progress:lint/lint.new-thread", "start"}, rig.log)
}

func TestRetryDrive_WithoutAnOwnerFooterStartsInTheCreatedFolder(t *testing.T) {
	t.Parallel()
	other := request.Footer{Ext: otherExt, Submit: otherSubmit}
	rig := newRetryRig(t, []request.Footer{other})

	_, err := rig.retry("", nil)

	require.NoError(t, err)
	assert.Equal(t, []input.Launch{{Space: spaceID, Thread: threadID, Folder: gitFolder, Attempt: 2}}, rig.starts)
}

func TestRetryDrive_AnUnplacedThreadWhoseOwnerAlreadyReturnedFails(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []request.Footer{owned}, succeeded(owned))

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, request.ErrNotPlaced)
	assert.Len(t, rig.failed, 1)
}

func TestRetryDrive_ASetupThatSucceededNoLongerCountsAsFailed(
	t *testing.T,
) {
	t.Parallel()
	tests := []struct {
		name  string
		state domainfolder.State
		want  domainoperation.State
	}{
		{"its folder is ready", domainfolder.Ready(), domainoperation.Succeeded},
		{"its folder is still failed", domainfolder.Failed("held"), domainoperation.Failed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			owned := request.Footer{Ext: gitExt, Submit: submitID}
			rig := newRetryRig(t, []request.Footer{owned}, succeeded(owned), request.SetupItem(domainoperation.Failed))
			drawn := ownedFolder(t, drawnID, gitFolder, "drawn-key", tc.state)
			rig.tree = insertFolder(t, rig.tree, domainfolder.Restore(drawn, domainfolder.ExtensionOwner(otherExt), threadID), 1)
			rig.tree = placeThread(t, rig.tree)

			_, err := rig.retry(gitExt, nil)

			require.NoError(t, err)
			assert.Equal(t, tc.want, rig.op.Items[len(rig.op.Items)-1].State)
		})
	}
}

func placeThread(
	t *testing.T,
	layout tree.Tree,
) tree.Tree {
	t.Helper()
	layout, err := layout.InsertThread(threadID, domainfolder.Placement{Folder: gitFolder}, 0)
	require.NoError(t, err)
	return layout
}

type returnedFolderCase struct {
	name      string
	forThread thread.ID
	state     domainfolder.State
	submits   bool
}

func (c returnedFolderCase) check(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	rig := newRetryRig(t, []request.Footer{owned}, succeeded(owned))
	drawn := ownedFolder(t, drawnID, gitFolder, "drawn-key", c.state)
	drawn = domainfolder.Restore(drawn, domainfolder.ExtensionOwner(gitExt), c.forThread)
	rig.tree = insertFolder(t, rig.tree, drawn, 1)
	placed, err := rig.tree.InsertThread(threadID, domainfolder.Placement{Folder: drawnID}, 0)
	require.NoError(t, err)
	rig.tree = placed
	rig.placeFolder = drawnID

	_, err = rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, []input.Launch{{Space: spaceID, Thread: threadID, Folder: drawnID, Attempt: 2}}, rig.starts)
	if !c.submits {
		assert.Empty(t, rig.calls)
		return
	}
	require.Len(t, rig.calls, 1)
	assert.Equal(t, idempotency.AttemptKey(threadID, 2), rig.calls[0].Key)
	assert.JSONEq(t, `{"where":"new"}`, string(rig.calls[0].Values))
	assert.Empty(t, rig.pulls)
}

func TestRetryDrive_AnOwnerIsSubmittedAgainOnlyWhenTheFolderItReturnedFailed(t *testing.T) {
	t.Parallel()
	busy := domainfolder.Busy(threadID)
	tests := []returnedFolderCase{
		{name: "a failed folder made for the thread", forThread: threadID, state: domainfolder.Failed("boom"), submits: true},
		{name: "a failed folder the owner already held", state: domainfolder.Failed("boom"), submits: true},
		{name: "a ready folder", forThread: threadID, state: domainfolder.Ready()},
		{name: "a folder busy on the operation", forThread: threadID, state: busy},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}
