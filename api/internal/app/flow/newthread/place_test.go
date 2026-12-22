package newthread_test

import (
	"context"
	"testing"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const (
	parentThread = thread.ID("parent-thread")
	readyKey     = "wt-ready"
	busyKey      = "wt-busy"
	drawnID      = "wt-drawn"
	readyID      = "wt-ready-id"
	busyID       = "wt-busy-id"
)

type placeFolders struct {
	tree tree.Tree
	err  error
}

func (f placeFolders) Tree(
	_ context.Context,
	_ string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: f.tree}, f.err
}

type placeThreads struct {
	moves    map[string]ledgermove.Move
	applied  []string
	notReady bool
	moveErr  error
	applyErr error
}

func (p *placeThreads) Move(
	_ context.Context,
	id string,
	move ledgermove.Move,
) (
	bool,
	error,
) {
	if p.moveErr != nil {
		return false, p.moveErr
	}
	p.moves[id] = move
	return !p.notReady, nil
}

func (p *placeThreads) ApplyMove(
	_ context.Context,
	id string,
	requestID string,
	_ string,
) error {
	if p.applyErr != nil {
		return p.applyErr
	}
	p.applied = append(p.applied, id+"@"+requestID)
	return nil
}

type placeCase struct {
	name       string
	returned   string
	drawn      bool
	inDrawn    bool
	parent     thread.ID
	treeErr    error
	notReady   bool
	moveErr    error
	applyErr   error
	wantFolder string
	wantTo     string
	wantParent string
	wantApply  bool
	wantErr    error
}

func TestPlaceResolve(t *testing.T) {
	t.Parallel()

	tests := []placeCase{
		{name: "an upsert that already placed the thread moves nothing", drawn: true, inDrawn: true, wantFolder: drawnID},
		{name: "an upsert whose move did not apply yet is issued", drawn: true, wantFolder: drawnID, wantTo: drawnID, wantApply: true},
		{name: "a returned ready folder takes the thread", returned: readyKey, wantFolder: readyID, wantTo: readyID, wantApply: true},
		{name: "a returned folder the thread already sits in is still moved so its cwd is set", returned: "repo-key", wantFolder: gitFolder, wantTo: gitFolder, wantApply: true},
		{name: "a thread opened on a thread row keeps its parent", returned: readyKey, parent: parentThread, wantFolder: readyID, wantTo: readyID, wantParent: parentThread.String(), wantApply: true},
		{name: "a move that is not ready applies later", returned: readyKey, notReady: true, wantFolder: readyID, wantTo: readyID},
		{name: "a returned busy folder is refused", returned: busyKey, wantErr: newthread.ErrFolderNotReady},
		{name: "a returned folder the owner does not own is refused", returned: "elsewhere", wantErr: newthread.ErrUnknownFolder},
		{name: "no upsert and no folder is refused", wantErr: newthread.ErrNotPlaced},
		{name: "an unreadable tree is an error", treeErr: errStore, wantErr: errStore},
		{name: "a failed move is an error", returned: readyKey, moveErr: errStore, wantErr: errStore},
		{name: "a failed apply is an error", returned: readyKey, applyErr: errStore, wantErr: errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c placeCase) check(t *testing.T) {
	t.Parallel()

	threads := &placeThreads{moves: map[string]ledgermove.Move{}, notReady: c.notReady, moveErr: c.moveErr, applyErr: c.applyErr}
	place := newthread.NewPlace(placeFolders{tree: placeTree(t, c), err: c.treeErr}, threads)

	got, err := place.Resolve(context.Background(), newthread.PlaceInput{
		Space:    spaceID,
		Thread:   threadID,
		Owner:    gitExt,
		Returned: c.returned,
	})

	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
		assert.Empty(t, threads.applied)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, c.wantFolder, got)
	assert.Equal(t, c.wantTo != "", len(threads.moves) == 1)
	assert.Equal(t, c.wantTo, threads.moves[threadID].To)
	assert.Equal(t, c.wantParent, threads.moves[threadID].ParentID)
	assert.Equal(t, c.wantApply, len(threads.applied) == 1)
}

func placeTree(
	t *testing.T,
	c placeCase,
) tree.Tree {
	t.Helper()
	tree := tree.Empty(spaceID)
	tree = insertFolder(t, tree, ownedFolder(t, gitFolder, "", "repo-key", domainfolder.Ready()), 0)
	tree = insertFolder(t, tree, ownedFolder(t, readyID, gitFolder, readyKey, domainfolder.Ready()), 0)
	tree = insertFolder(t, tree, ownedFolder(t, busyID, gitFolder, busyKey, domainfolder.Busy("op")), 1)
	if c.drawn {
		drawn := ownedFolder(t, drawnID, gitFolder, "drawn-key", domainfolder.Busy("op"))
		tree = insertFolder(t, tree, domainfolder.Restore(drawn, domainfolder.ExtensionOwner(gitExt), threadID), 2)
	}
	return insertThreads(t, tree, c)
}

func insertThreads(
	t *testing.T,
	tree tree.Tree,
	c placeCase,
) tree.Tree {
	t.Helper()
	at := domainfolder.Placement{Folder: gitFolder}
	if c.inDrawn {
		at = domainfolder.Placement{Folder: drawnID}
	}
	if c.parent != "" {
		var err error
		tree, err = tree.InsertThread(c.parent, domainfolder.Placement{Folder: gitFolder}, 0)
		require.NoError(t, err)
		at.ParentThread = c.parent
	}
	tree, err := tree.InsertThread(threadID, at, 0)
	require.NoError(t, err)
	return tree
}

func insertFolder(
	t *testing.T,
	tree tree.Tree,
	held domainfolder.Folder,
	index int,
) tree.Tree {
	t.Helper()
	tree, err := tree.InsertFolder(held, index)
	require.NoError(t, err)
	return tree
}

func ownedFolder(
	t *testing.T,
	id string,
	parent string,
	key string,
	state domainfolder.State,
) domainfolder.Folder {
	t.Helper()
	held, err := domainfolder.New(id, spaceID, domainfolder.ExtensionOwner(gitExt), key)
	require.NoError(t, err)
	held.Parent = parent
	held.State = state
	return held
}
