package relocation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/space"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/relocation"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	spaceID  = "s1"
	gitOwner = "git"
)

type fakeSpaces struct {
	ids []string
	err error
}

func (f fakeSpaces) List(
	context.Context,
) (
	held []space.Space,
	err error,
) {
	for _, id := range f.ids {
		held = append(held, space.Space{ID: id})
	}
	return held, f.err
}

func ownedFolder(
	t *testing.T,
	id string,
	path string,
	state domainfolder.State,
) domainfolder.Folder {
	t.Helper()
	owner := domainfolder.ExtensionOwner(extension.ID(gitOwner))
	made, err := domainfolder.New(id, spaceID, owner, id+"-key")
	require.NoError(t, err)
	made.Path = path
	made.State = state
	made.Rev = 3
	return made
}

func treeOf(
	folders ...domainfolder.Folder,
) tree.Tree {
	return tree.Load(spaceID, folders, nil)
}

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
	failErr   error
	requested map[string]ledgermove.Move
	applied   []string
	failed    []string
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
	move ledgermove.Move,
) (
	bool,
	error,
) {
	if f.requested == nil {
		f.requested = map[string]ledgermove.Move{}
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

func (f *fakeMoveThreads) FailMove(
	_ context.Context,
	id string,
	requestID string,
	reason string,
) error {
	f.failed = append(f.failed, id+"@"+requestID+": "+reason)
	return f.failErr
}

type fakeMoveFolders struct {
	tree tree.Tree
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
) domainfolder.Folder {
	t.Helper()
	return domainfolder.Restore(ownedFolder(t, "wt", "/work/wt", domainfolder.Ready()), domainfolder.ExtensionOwner(extension.ID(gitOwner)), "t1")
}

func movedIntoWt() map[string]ledgermove.Move {
	return map[string]ledgermove.Move{"t1": {RequestID: "boot/t1/wt", To: "wt"}}
}

func threadIn(
	state string,
) map[string]agent.Thread {
	return map[string]agent.Thread{"t1": {ID: "t1", State: state}}
}

func placedAt(
	folderID string,
) map[thread.ID]domainfolder.Placement {
	return map[thread.ID]domainfolder.Placement{"t1": {Folder: folderID}}
}

func TestBootMovesRun(t *testing.T) {
	wt := forThreadFolder(t)
	owned := []domainfolder.Folder{wt}
	tests := []struct {
		name        string
		tree        tree.Tree
		held        map[string]agent.Thread
		ready       bool
		wantMoved   map[string]ledgermove.Move
		wantApplied []string
	}{
		{
			name:        "a pending member still where it was created moves into its owner's folder at once",
			tree:        tree.Load(spaceID, owned, placedAt("repo")),
			held:        threadIn("pending"),
			ready:       true,
			wantMoved:   movedIntoWt(),
			wantApplied: []string{"t1@boot/t1/wt"},
		},
		{
			name:      "a failed member still where it was created is moved again and waits for its turn",
			tree:      tree.Load(spaceID, owned, placedAt("repo")),
			held:      threadIn("failed"),
			wantMoved: movedIntoWt(),
		},
		{
			name:      "a member with no row is moved too",
			tree:      tree.Load(spaceID, owned, nil),
			held:      threadIn("pending"),
			wantMoved: movedIntoWt(),
		},
		{
			name: "a member already in its owner's folder stays",
			tree: tree.Load(spaceID, owned, placedAt("wt")),
			held: threadIn("failed"),
		},
		{
			name: "a ready member stays",
			tree: tree.Load(spaceID, owned, placedAt("repo")),
			held: threadIn("ready"),
		},
		{
			name: "a member whose folder failed waits outside for its retry",
			tree: tree.Load(spaceID, []domainfolder.Folder{inState(wt, domainfolder.Failed("the branch exists"))}, placedAt("repo")),
			held: threadIn("failed"),
		},
		{
			name: "a failed member waits outside a folder still being made",
			tree: tree.Load(spaceID, []domainfolder.Folder{inState(wt, domainfolder.Busy("add"))}, placedAt("repo")),
			held: threadIn("failed"),
		},
		{
			name:        "a pending member moves into a folder still being made",
			tree:        tree.Load(spaceID, []domainfolder.Folder{inState(wt, domainfolder.Busy("add"))}, placedAt("repo")),
			held:        threadIn("pending"),
			ready:       true,
			wantMoved:   movedIntoWt(),
			wantApplied: []string{"t1@boot/t1/wt"},
		},
		{
			name: "a missing owning member is never minted",
			tree: tree.Load(spaceID, owned, nil),
		},
		{
			name: "an owned folder with no for-member is skipped",
			tree: treeOf(ownedFolder(t, "plain", "/work/plain", domainfolder.Ready())),
			held: threadIn("pending"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recovery := &fakeMoveRecovery{}
			threads := &fakeMoveThreads{held: tc.held, ready: tc.ready}
			moves := relocation.New(recovery, fakeSpaces{ids: []string{spaceID}}, fakeMoveFolders{tree: tc.tree}, threads, threads)

			require.NoError(t, moves.Run(t.Context()))

			assert.Equal(t, 1, recovery.runs)
			assert.Equal(t, tc.wantMoved, threads.requested)
			assert.Equal(t, tc.wantApplied, threads.applied)
		})
	}
}

func inState(
	held domainfolder.Folder,
	state domainfolder.State,
) domainfolder.Folder {
	held.State = state
	return held
}

func TestBootMovesRunClosesAMoveThatIsRefused(t *testing.T) {
	refusal := problem.New(problem.FailedDependency, "move target failed")
	wt := forThreadFolder(t)
	threads := pendingThreads(nil, nil, refusal)
	threads.ready = true
	layout := tree.Load(spaceID, []domainfolder.Folder{wt}, nil)
	moves := relocation.New(&fakeMoveRecovery{}, fakeSpaces{ids: []string{spaceID}}, fakeMoveFolders{tree: layout}, threads, threads)

	require.NoError(t, moves.Run(t.Context()))

	assert.Equal(t, []string{"t1@boot/t1/wt: move target failed"}, threads.failed)
}

func TestBootMovesRunSecondPassChangesNothing(t *testing.T) {
	wt := forThreadFolder(t)
	moved := tree.Load(spaceID, []domainfolder.Folder{wt}, placedAt("wt"))
	threads := &fakeMoveThreads{held: map[string]agent.Thread{"t1": {ID: "t1", State: "failed"}}}
	moves := relocation.New(&fakeMoveRecovery{}, fakeSpaces{ids: []string{spaceID}}, fakeMoveFolders{tree: moved}, threads, threads)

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
		fail      error
		wantReady bool
	}{
		{name: "recovery", recovery: boom},
		{name: "space list", spaces: boom},
		{name: "tree read", tree: boom},
		{name: "thread read", get: boom},
		{name: "move request", move: boom},
		{name: "move apply", apply: boom, wantReady: true},
		{name: "closing a refused move", apply: problem.ErrNotFound, fail: boom, wantReady: true},
	}
	wt := forThreadFolder(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recovery := &fakeMoveRecovery{err: tc.recovery}
			threads := pendingThreads(tc.get, tc.move, tc.apply)
			threads.ready, threads.failErr = tc.wantReady, tc.fail
			layout := tree.Load(spaceID, []domainfolder.Folder{wt}, nil)
			spaces := fakeSpaces{ids: []string{spaceID}, err: tc.spaces}
			moves := relocation.New(recovery, spaces, fakeMoveFolders{tree: layout, err: tc.tree}, threads, threads)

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
