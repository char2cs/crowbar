package newthread_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestRetryDrive_NoFolderYet(t *testing.T) {
	t.Parallel()
	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	rig := newRetryRig(t, []newthread.CreateFooter{owned})

	got, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, threadID, got.ID)
	assert.Equal(t, []string{"begin", "revive", "submit:git", "progress:git/git.new-thread", "place:git", "start"}, rig.log)
	assert.Equal(t, []newthread.StartInput{{Space: spaceID, Thread: threadID, Folder: "placed"}}, rig.starts)
}

func TestRetryDrive_OnlyUnsuccessfulContributorsRerun(t *testing.T) {
	t.Parallel()
	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID}
	done := newthread.CreateFooter{Ext: "docs", Submit: "docs.new-thread"}
	broken := newthread.CreateFooter{Ext: otherExt, Submit: otherSubmit, Values: json.RawMessage(`{"fix":"yes"}`)}
	rig := newRetryRig(t, []newthread.CreateFooter{owned, done, broken}, succeeded(owned), succeeded(done))
	rig.tree = placeThread(t, rig.tree)

	_, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"begin", "revive", "submit:lint", "progress:lint/lint.new-thread", "start"}, rig.log)
	call := rig.calls[0]
	assert.Equal(t, thread.ID(threadID), call.Pending)
	assert.Equal(t, idempotency.AttemptKey(threadID, 2), call.Key)
	assert.Equal(t, []newthread.StartInput{{Space: spaceID, Thread: threadID, Folder: gitFolder}}, rig.starts)
}

func TestRetryDrive_PullsADeclaredContributorThatNeverAnswered(t *testing.T) {
	t.Parallel()
	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []newthread.CreateFooter{owned}, succeeded(owned))
	rig.tree = placeThread(t, rig.tree)
	rig.pulled[otherExt] = newthread.CreateFooter{Ext: otherExt, Submit: otherSubmit}

	_, err := rig.retry(gitExt, []extension.ID{gitExt, otherExt})

	require.NoError(t, err)
	assert.Equal(t, []string{"begin", "revive", "pull:lint", "store", "submit:lint", "progress:lint/lint.new-thread", "start"}, rig.log)
}

func TestRetryDrive_WithoutAnOwnerFooterStartsInTheCreatedFolder(t *testing.T) {
	t.Parallel()
	other := newthread.CreateFooter{Ext: otherExt, Submit: otherSubmit}
	rig := newRetryRig(t, []newthread.CreateFooter{other})

	_, err := rig.retry("", nil)

	require.NoError(t, err)
	assert.Equal(t, []newthread.StartInput{{Space: spaceID, Thread: threadID, Folder: gitFolder}}, rig.starts)
}

func TestRetryDrive_AnUnplacedThreadWhoseOwnerAlreadyReturnedFails(t *testing.T) {
	t.Parallel()
	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []newthread.CreateFooter{owned}, succeeded(owned))

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, newthread.ErrNotPlaced)
	assert.Len(t, rig.failed, 1)
}

func placeThread(
	t *testing.T,
	tree tree.Tree,
) tree.Tree {
	t.Helper()
	tree, err := tree.InsertThread(threadID, domainfolder.Placement{Folder: gitFolder}, 0)
	require.NoError(t, err)
	return tree
}
