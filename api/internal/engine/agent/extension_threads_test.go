package agent_test

import (
	"encoding/json"
	"testing"

	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
)

const (
	owner      = extension.ID("owner")
	ownedKey   = folder.Key("repo")
	branchKey  = folder.Key("branch")
	prepareFor = "cut"
)

var (
	_ thread.Reader  = (*agent.ExtensionThreads)(nil)
	_ thread.Creator = (*agent.ExtensionThreads)(nil)
	_ thread.Poster  = (*agent.ExtensionThreads)(nil)
	_ thread.Mover   = (*agent.ExtensionThreads)(nil)
	_ thread.Deleter = (*agent.ExtensionThreads)(nil)
)

func (w world) ownedFolders() {
	w.owned.ids = map[folder.Key]string{ownedKey: folderKey, branchKey: targetKey}
	w.owned.keys = map[string]folder.Key{targetKey: branchKey}
}

func (w world) busy(
	t *testing.T,
	id string,
) {
	t.Helper()
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), id, started)
	require.NoError(t, err)
}

func TestExtensionThreadsCreate_StartsAReadyThreadInTheOwnedFolder(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	spec := threadview.Spec{SpaceID: spaceID, Folder: ownedKey, Provider: claude}

	id, err := w.agent.ExtensionThreads().Create(t.Context(), owner, spec)

	require.NoError(t, err)
	record, err := w.agent.Threads().Get(t.Context(), id.String())
	require.NoError(t, err)
	assert.Equal(t, "ready", record.State)
	assert.Equal(t, claude, record.ProviderID)
	assert.Equal(t, folderDir, record.Cwd)
	assert.Equal(t, []placed{{thread: id, placement: folder.Placement{Folder: folderKey}}}, w.placement.placed)
}

func TestExtensionThreadsCreate_RefusesAFolderTheExtensionDoesNotOwn(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()

	_, err := w.agent.ExtensionThreads().Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: "elsewhere"})

	require.ErrorIs(t, err, errNotOwned)
	listed, listErr := w.agent.Threads().List(t.Context(), spaceID)
	require.NoError(t, listErr)
	assert.Empty(t, listed)
}

func TestExtensionThreadsGet_ReadsTheThreadTheLedgerAndItsMove(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.threadsAt.at = map[domainthread.ID]string{"t1": folderKey}
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started, ended)
	require.NoError(t, err)
	w.requestMove(t, "t1")

	info, err := w.agent.ExtensionThreads().Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, domainthread.ID("t1"), info.ID)
	assert.Equal(t, spaceID, info.SpaceID)
	assert.Equal(t, folderKey, info.FolderID)
	assert.Equal(t, claude, info.Provider)
	assert.Equal(t, threadview.Pending, info.State)
	assert.Equal(t, branchKey, info.PendingMove)
	require.NotNil(t, info.LastTurn)
	assert.Equal(t, threadview.Turn{ID: "T-1", Status: threadview.TurnDone}, *info.LastTurn)
}

func TestExtensionThreadsGet_ReportsAWorkingThreadAsRunning(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	record, err := w.agent.ExtensionThreads().Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: ownedKey})
	require.NoError(t, err)
	w.busy(t, record.String())

	info, err := w.agent.ExtensionThreads().Get(t.Context(), record)

	require.NoError(t, err)
	assert.Equal(t, threadview.Running, info.State)
	require.NotNil(t, info.LastTurn)
	assert.Equal(t, threadview.TurnRunning, info.LastTurn.Status)
}

func TestExtensionThreadsGet_ReportsWhyAMoveFailed(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.requestMove(t, "t1")
	require.NoError(t, w.agent.Threads().FailMove(t.Context(), "t1", requestID, "boom"))

	info, err := w.agent.ExtensionThreads().Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "boom", info.MoveFailed)
	assert.Empty(t, info.PendingMove)
}

func TestExtensionThreadsGet_RefusesAThreadThatDoesNotExist(t *testing.T) {
	w := newWorld(t)

	_, err := w.agent.ExtensionThreads().Get(t.Context(), "nope")

	require.Error(t, err)
}

func TestExtensionThreadsList_ReadsTheThreadsOfTheFolderAndSkipsGoneOnes(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")
	w.threadsAt.in = map[folder.Key][]domainthread.ID{ownedKey: {"t1", "gone", "t2"}}

	infos, err := w.agent.ExtensionThreads().List(t.Context(), owner, spaceID, ownedKey)

	require.NoError(t, err)
	require.Len(t, infos, 2)
	assert.Equal(t, domainthread.ID("t1"), infos[0].ID)
	assert.Equal(t, domainthread.ID("t2"), infos[1].ID)
}

func TestExtensionThreadsMove_TheMoveAppliesWhenTheThreadIsQuiet(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")

	err := w.agent.ExtensionThreads().Move(t.Context(), owner, "t1", branchKey, "", nil)

	require.NoError(t, err)
	record, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, targetDir, record.Cwd)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, pending := state.PendingMove()
	assert.False(t, pending)
}

func TestExtensionThreadsMove_AMoveWithAnActionWaitsWithItsOwnerAndValues(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.busy(t, "t1")
	values := json.RawMessage(`{"branch":"b"}`)

	err := w.agent.ExtensionThreads().Move(t.Context(), owner, "t1", branchKey, prepareFor, values)

	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	pending, open := state.PendingMove()
	require.True(t, open)
	assert.Equal(t, targetKey, pending.To)
	assert.Equal(t, prepareFor, pending.Prepare)
	assert.Equal(t, string(values), pending.PrepareValues)
	assert.Equal(t, owner.String(), pending.Owner)
}

func TestExtensionThreadsMove_AMoveWithAnActionMayNameAKeyItsOwnerWillCreate(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.busy(t, "t1")

	err := w.agent.ExtensionThreads().Move(t.Context(), owner, "t1", "fresh", prepareFor, nil)

	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	pending, open := state.PendingMove()
	require.True(t, open)
	assert.Equal(t, owned.ReservedID(folder.ExtensionOwner(owner), spaceID, "fresh"), pending.To)
	info, err := w.agent.ExtensionThreads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, folder.Key("fresh"), info.PendingMove)
}

func TestExtensionThreadsMove_RefusesAFolderTheExtensionDoesNotOwn(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")

	err := w.agent.ExtensionThreads().Move(t.Context(), owner, "t1", "elsewhere", "", nil)

	require.ErrorIs(t, err, errNotOwned)
}

func TestExtensionThreadsPost_RefusesAThreadThatDoesNotExist(t *testing.T) {
	w := newWorld(t)

	err := w.agent.ExtensionThreads().Post(t.Context(), "nope", "hello")

	require.Error(t, err)
}

func TestExtensionThreadsDelete_RemovesAnIdleThreadAndRefusesAWorkingOne(t *testing.T) {
	w := newWorld(t)
	w.create(t, "idle")
	w.create(t, "working")
	w.busy(t, "working")

	idleErr := w.agent.ExtensionThreads().Delete(t.Context(), "idle")
	workingErr := w.agent.ExtensionThreads().Delete(t.Context(), "working")

	require.NoError(t, idleErr)
	require.Error(t, workingErr)
	_, gone := w.agent.Threads().Get(t.Context(), "idle")
	require.Error(t, gone)
	_, kept := w.agent.Threads().Get(t.Context(), "working")
	require.NoError(t, kept)
}
