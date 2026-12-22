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
)

func TestRetryDrive_NoFolderYet(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	rig := newRetryRig(t, []request.Footer{owned})

	got, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, threadID, got.ID)
	assert.Equal(t, []string{"begin", "revive", "submit:git", "progress:git/git.new-thread", "place:git", "start"}, rig.log)
	assert.Equal(t, []input.Launch{{Space: spaceID, Thread: threadID, Folder: "placed"}}, rig.starts)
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
	assert.Equal(t, []input.Launch{{Space: spaceID, Thread: threadID, Folder: gitFolder}}, rig.starts)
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
	assert.Equal(t, []input.Launch{{Space: spaceID, Thread: threadID, Folder: gitFolder}}, rig.starts)
}

func TestRetryDrive_AnUnplacedThreadWhoseOwnerAlreadyReturnedFails(t *testing.T) {
	t.Parallel()
	owned := request.Footer{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []request.Footer{owned}, succeeded(owned))

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, request.ErrNotPlaced)
	assert.Len(t, rig.failed, 1)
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
