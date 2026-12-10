package reconcile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type fakeMoveRecovery struct {
	runs int
	err  error
}

func (f *fakeMoveRecovery) Run(
	context.Context,
) error {
	f.runs++
	return f.err
}

type fakeMoveThreads struct {
	held      map[string]agent.Thread
	getErr    error
	moveErr   error
	applyErr  error
	ready     bool
	requested map[string]ledger.Move
	applied   []string
}

func (f *fakeMoveThreads) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	held, found := f.held[id]
	if !found {
		return agent.Thread{}, problem.ErrNotFound
	}
	return held, f.getErr
}

func (f *fakeMoveThreads) Move(
	_ context.Context,
	id string,
	move ledger.Move,
) (
	bool,
	error,
) {
	if f.requested == nil {
		f.requested = map[string]ledger.Move{}
	}
	f.requested[id] = move
	return f.ready, f.moveErr
}

func (f *fakeMoveThreads) ApplyMove(
	_ context.Context,
	id string,
	requestID string,
	_ string,
) error {
	f.applied = append(f.applied, id+"@"+requestID)
	return f.applyErr
}

type fakeMoveFolders struct {
	tree domainfolder.Tree
	err  error
}

func (f fakeMoveFolders) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: f.tree}, f.err
}

func forThreadFolder(
	t *testing.T,
	id string,
	thread string,
) domainfolder.Folder {
	t.Helper()
	return domainfolder.Restore(ownedFolder(t, id, "/work/"+id, domainfolder.Ready()), domainfolder.ExtensionOwner(domain.ExtensionID(gitOwner)), domain.ThreadID(thread))
}

func movedIntoWt() map[string]ledger.Move {
	return map[string]ledger.Move{"t1": {RequestID: "boot/t1/wt", To: "wt"}}
}

func threadIn(
	state string,
) map[string]agent.Thread {
	return map[string]agent.Thread{"t1": {ID: "t1", State: state}}
}

func placedAt(
	folderID string,
) map[domain.ThreadID]domainfolder.Placement {
	return map[domain.ThreadID]domainfolder.Placement{"t1": {Folder: folderID}}
}

func TestBootMovesRun(t *testing.T) {
	wt := forThreadFolder(t, "wt", "t1")
	owned := []domainfolder.Folder{wt}
	tests := []struct {
		name        string
		tree        domainfolder.Tree
		held        map[string]agent.Thread
		ready       bool
		wantMoved   map[string]ledger.Move
		wantApplied []string
	}{
		{
			name:        "a pending thread still where it was created moves into its owner's folder at once",
			tree:        domainfolder.Load(spaceID, owned, placedAt("repo")),
			held:        threadIn("pending"),
			ready:       true,
			wantMoved:   movedIntoWt(),
			wantApplied: []string{"t1@boot/t1/wt"},
		},
		{
			name:      "a failed thread still where it was created is moved again and waits for its turn",
			tree:      domainfolder.Load(spaceID, owned, placedAt("repo")),
			held:      threadIn("failed"),
			wantMoved: movedIntoWt(),
		},
		{
			name:      "a thread with no row is moved too",
			tree:      domainfolder.Load(spaceID, owned, nil),
			held:      threadIn("pending"),
			wantMoved: movedIntoWt(),
		},
		{
			name: "a thread already in its owner's folder stays",
			tree: domainfolder.Load(spaceID, owned, placedAt("wt")),
			held: threadIn("failed"),
		},
		{
			name: "a ready thread stays",
			tree: domainfolder.Load(spaceID, owned, placedAt("repo")),
			held: threadIn("ready"),
		},
		{
			name: "a missing owning thread is never minted",
			tree: domainfolder.Load(spaceID, owned, nil),
		},
		{
			name: "an owned folder with no for-thread is skipped",
			tree: treeOf(ownedFolder(t, "plain", "/work/plain", domainfolder.Ready())),
			held: threadIn("pending"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recovery := &fakeMoveRecovery{}
			threads := &fakeMoveThreads{held: tc.held, ready: tc.ready}
			moves := reconcile.NewBootMoves(recovery, fakeSpaces{ids: []string{spaceID}}, fakeMoveFolders{tree: tc.tree}, threads)

			require.NoError(t, moves.Run(t.Context()))

			assert.Equal(t, 1, recovery.runs)
			assert.Equal(t, tc.wantMoved, threads.requested)
			assert.Equal(t, tc.wantApplied, threads.applied)
		})
	}
}

func TestBootMovesRunSecondPassChangesNothing(t *testing.T) {
	wt := forThreadFolder(t, "wt", "t1")
	moved := domainfolder.Load(spaceID, []domainfolder.Folder{wt}, placedAt("wt"))
	threads := &fakeMoveThreads{held: map[string]agent.Thread{"t1": {ID: "t1", State: "failed"}}}
	moves := reconcile.NewBootMoves(&fakeMoveRecovery{}, fakeSpaces{ids: []string{spaceID}}, fakeMoveFolders{tree: moved}, threads)

	require.NoError(t, moves.Run(t.Context()))

	assert.Empty(t, threads.requested)
}

func TestBootMovesRunReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name      string
		recovery  error
		spaces    error
		tree      error
		get       error
		move      error
		apply     error
		wantReady bool
	}{
		{name: "recovery", recovery: boom},
		{name: "space list", spaces: boom},
		{name: "tree read", tree: boom},
		{name: "thread read", get: boom},
		{name: "move request", move: boom},
		{name: "move apply", apply: boom, wantReady: true},
	}
	wt := forThreadFolder(t, "wt", "t1")
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recovery := &fakeMoveRecovery{err: tc.recovery}
			threads := pendingThreads(tc.get, tc.move, tc.apply)
			threads.ready = tc.wantReady
			tree := domainfolder.Load(spaceID, []domainfolder.Folder{wt}, nil)
			spaces := fakeSpaces{ids: []string{spaceID}, err: tc.spaces}
			moves := reconcile.NewBootMoves(recovery, spaces, fakeMoveFolders{tree: tree, err: tc.tree}, threads)

			assert.ErrorIs(t, moves.Run(t.Context()), boom)
		})
	}
}

func pendingThreads(
	get error,
	move error,
	apply error,
) *fakeMoveThreads {
	return &fakeMoveThreads{
		held:     map[string]agent.Thread{"t1": {ID: "t1", State: "pending"}},
		getErr:   get,
		moveErr:  move,
		applyErr: apply,
	}
}
