package reconcile_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type fakePlaceWorld struct {
	folders    []domainfolder.Folder
	rows       map[domain.ThreadID]domainfolder.Placement
	threads    []agent.Thread
	operations []domainoperation.Operation
	failOn     string
	writes     int
}

var errPlaceBoom = errors.New("boom")

func (f *fakePlaceWorld) fails(
	step string,
) error {
	if f.failOn == step {
		return errPlaceBoom
	}
	return nil
}

func (f *fakePlaceWorld) Snapshot(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return f.operations, f.fails("operations")
}

func (f *fakePlaceWorld) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: domainfolder.Load(spaceID, f.folders, maps.Clone(f.rows))}, f.fails("tree")
}

func (f *fakePlaceWorld) FolderByPath(
	_ context.Context,
	_ string,
	path string,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	at := slices.IndexFunc(f.folders, func(candidate domainfolder.Folder) bool {
		return candidate.Path == path
	})
	if at < 0 {
		return domainfolder.Folder{}, false, f.fails("locate")
	}
	return f.folders[at], true, f.fails("locate")
}

func (f *fakePlaceWorld) Place(
	_ context.Context,
	_ string,
	thread domain.ThreadID,
	at domainfolder.Placement,
	_ domainfolder.Working,
) error {
	f.rows[thread] = at
	f.writes++
	return f.fails("place")
}

func (f *fakePlaceWorld) Drop(
	_ context.Context,
	_ string,
	thread domain.ThreadID,
	_ domainfolder.Working,
) error {
	delete(f.rows, thread)
	f.writes++
	return f.fails("drop")
}

func (f *fakePlaceWorld) RowsWithoutThread(
	_ context.Context,
	_ string,
	known []domain.ThreadID,
) (
	[]domain.ThreadID,
	error,
) {
	orphans := slices.DeleteFunc(slices.Sorted(maps.Keys(f.rows)), func(row domain.ThreadID) bool {
		return slices.Contains(known, row)
	})
	return orphans, f.fails("orphans")
}

type fakePlaceThreads struct {
	world *fakePlaceWorld
}

func (f fakePlaceThreads) List(
	_ context.Context,
	_ string,
) (
	[]agent.Thread,
	error,
) {
	return f.world.threads, f.world.fails("threads")
}

type fakeIdle struct {
	busy []domain.ThreadID
}

func (f fakeIdle) IsWorking(
	thread domain.ThreadID,
) bool {
	return slices.Contains(f.busy, thread)
}

func newPlacements(
	world *fakePlaceWorld,
) *reconcile.BootPlacements {
	return reconcile.NewBootPlacements(
		fakeSpaces{ids: []string{spaceID}},
		world,
		fakePlaceThreads{world: world},
		world,
		world,
		world,
		fakeIdle{},
	)
}

func TestBootPlacementsRun(t *testing.T) {
	wt := ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())
	create := domainoperation.Operation{ID: "op1", Kind: domainoperation.ThreadCreate, Thread: "t1", Folder: "wt"}
	tests := []struct {
		name       string
		thread     agent.Thread
		operations []domainoperation.Operation
		rows       map[domain.ThreadID]domainfolder.Placement
		want       map[domain.ThreadID]domainfolder.Placement
	}{
		{
			name:   "a thread with no row goes to the folder whose path is its cwd",
			thread: agent.Thread{ID: "t1", Cwd: "/work/wt"},
			rows:   map[domain.ThreadID]domainfolder.Placement{},
			want:   map[domain.ThreadID]domainfolder.Placement{"t1": {Folder: "wt"}},
		},
		{
			name:   "a cwd no folder owns places the thread at Space level",
			thread: agent.Thread{ID: "t1", Cwd: "/elsewhere"},
			rows:   map[domain.ThreadID]domainfolder.Placement{},
			want:   map[domain.ThreadID]domainfolder.Placement{"t1": {Order: 1}},
		},
		{
			name:       "a pending thread goes to the folder its thread.create operation recorded",
			thread:     agent.Thread{ID: "t1", State: "pending"},
			operations: []domainoperation.Operation{create},
			rows:       map[domain.ThreadID]domainfolder.Placement{},
			want:       map[domain.ThreadID]domainfolder.Placement{"t1": {Folder: "wt"}},
		},
		{
			name:       "a recorded folder that is gone places the pending thread at Space level",
			thread:     agent.Thread{ID: "t1", State: "pending"},
			operations: []domainoperation.Operation{{ID: "op1", Kind: domainoperation.ThreadCreate, Thread: "t1", Folder: "gone"}},
			rows:       map[domain.ThreadID]domainfolder.Placement{},
			want:       map[domain.ThreadID]domainfolder.Placement{"t1": {Order: 1}},
		},
		{
			name:       "a pending thread with no operation is placed at Space level",
			thread:     agent.Thread{ID: "t1", State: "pending"},
			operations: []domainoperation.Operation{{ID: "op2", Kind: domainoperation.ThreadCreate, Thread: "t2", Folder: "wt"}},
			rows:       map[domain.ThreadID]domainfolder.Placement{},
			want:       map[domain.ThreadID]domainfolder.Placement{"t1": {Order: 1}},
		},
		{
			name:   "a thread that already has a row stays where it is",
			thread: agent.Thread{ID: "t1", Cwd: "/work/wt"},
			rows:   map[domain.ThreadID]domainfolder.Placement{"t1": {}},
			want:   map[domain.ThreadID]domainfolder.Placement{"t1": {}},
		},
		{
			name:   "a row with no thread is deleted",
			thread: agent.Thread{ID: "t1", Cwd: "/work/wt"},
			rows:   map[domain.ThreadID]domainfolder.Placement{"t1": {}, "ghost": {Folder: "wt"}},
			want:   map[domain.ThreadID]domainfolder.Placement{"t1": {}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			world := &fakePlaceWorld{folders: []domainfolder.Folder{wt}, rows: tc.rows, threads: []agent.Thread{tc.thread}, operations: tc.operations}
			placements := newPlacements(world)

			require.NoError(t, placements.Run(t.Context()))
			writes := world.writes
			require.NoError(t, placements.Run(t.Context()))

			assert.Equal(t, tc.want, world.rows)
			assert.Equal(t, writes, world.writes)
		})
	}
}

func TestBootPlacementsRunReportsFailures(t *testing.T) {
	wt := ownedFolder(t, "wt", "/work/wt", domainfolder.Ready())
	tests := []struct {
		name   string
		failOn string
	}{
		{name: "operations", failOn: "operations"},
		{name: "threads", failOn: "threads"},
		{name: "tree", failOn: "tree"},
		{name: "folder lookup", failOn: "locate"},
		{name: "placing", failOn: "place"},
		{name: "orphan lookup", failOn: "orphans"},
		{name: "orphan drop", failOn: "drop"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			world := &fakePlaceWorld{
				folders: []domainfolder.Folder{wt},
				rows:    map[domain.ThreadID]domainfolder.Placement{"ghost": {}},
				threads: []agent.Thread{{ID: "t1", Cwd: "/work/wt"}},
				failOn:  tc.failOn,
			}

			assert.Error(t, newPlacements(world).Run(t.Context()))
		})
	}
}

func TestBootPlacementsRunReportsSpaceListFailure(t *testing.T) {
	world := &fakePlaceWorld{}
	placements := reconcile.NewBootPlacements(fakeSpaces{err: errPlaceBoom}, world, fakePlaceThreads{world: world}, world, world, world, fakeIdle{})

	assert.Error(t, placements.Run(t.Context()))
}
