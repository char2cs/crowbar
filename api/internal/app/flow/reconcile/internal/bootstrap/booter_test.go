package bootstrap_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/lease"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/placement"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/relocation"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const spaceID = "s1"

var errPlaceBoom = errors.New("boom")

type fakeLeaseLog struct {
	steps    []string
	sweepErr error
	lapseErr error
	reasons  []string
}

func (f *fakeLeaseLog) Sweep(
	context.Context,
) error {
	f.steps = append(f.steps, "sweep")
	return f.sweepErr
}

func (f *fakeLeaseLog) LapseAllOpen(
	_ context.Context,
	reason string,
) error {
	f.steps = append(f.steps, "lapse")
	f.reasons = append(f.reasons, reason)
	return f.lapseErr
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

type fakePlaceWorld struct {
	folders    []domainfolder.Folder
	rows       map[thread.ID]domainfolder.Placement
	threads    []agent.Thread
	operations []domainoperation.Operation
	failOn     string
	writes     int
}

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
	return folder.Snapshot{Tree: tree.Load(spaceID, f.folders, maps.Clone(f.rows))}, f.fails("tree")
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
	id thread.ID,
	at domainfolder.Placement,
	_ threadview.Working,
) error {
	f.rows[id] = at
	f.writes++
	return f.fails("place")
}

func (f *fakePlaceWorld) Drop(
	_ context.Context,
	_ string,
	id thread.ID,
	_ threadview.Working,
) error {
	delete(f.rows, id)
	f.writes++
	return f.fails("drop")
}

func (f *fakePlaceWorld) RowsWithoutThread(
	_ context.Context,
	_ string,
	known []thread.ID,
) (
	[]thread.ID,
	error,
) {
	orphans := slices.DeleteFunc(slices.Sorted(maps.Keys(f.rows)), func(row thread.ID) bool {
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

type bootOpFake struct {
	steps      []string
	recoverErr error
}

func (f *bootOpFake) Unfinished(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return nil, nil
}

func (f *bootOpFake) Run(
	context.Context,
) error {
	f.steps = append(f.steps, "recover")
	return f.recoverErr
}

var errBoot = errors.New("boom")

type bootWorld struct {
	leases     *fakeLeaseLog
	recovery   *fakeMoveRecovery
	placements *fakePlaceWorld
	operations *bootOpFake
	stoppedErr error
	late       []string
	earlier    []bootEarlier
}

type bootEarlier struct {
	leases     int
	recoveries int
	operations int
}

func (w *bootWorld) record(
	name string,
) {
	w.late = append(w.late, name)
	w.earlier = append(w.earlier, bootEarlier{
		leases:     len(w.leases.steps),
		recoveries: w.recovery.runs,
		operations: len(w.operations.steps),
	})
}

func newBootWorld() *bootWorld {
	return &bootWorld{
		leases:   &fakeLeaseLog{},
		recovery: &fakeMoveRecovery{},
		placements: &fakePlaceWorld{
			rows: map[thread.ID]domainfolder.Placement{},
		},
		operations: &bootOpFake{},
	}
}

func (w *bootWorld) boot(
	extensionsErr error,
	relayErr error,
) bootstrap.Boot {
	return w.bootWith(func(context.Context) error {
		w.record("paths")
		return nil
	}, extensionsErr, relayErr)
}

func (w *bootWorld) bootWith(
	paths func(context.Context) error,
	extensionsErr error,
	relayErr error,
) bootstrap.Boot {
	extensions := func(context.Context) error {
		w.record("extensions")
		return extensionsErr
	}
	stopped := func(context.Context) error {
		w.record("stopped")
		return w.stoppedErr
	}
	removals := func(context.Context) error {
		w.record("removals")
		return nil
	}
	relay := func(context.Context) error {
		w.record("relay")
		return relayErr
	}
	return bootstrap.New(
		lease.New(w.leases, w.leases),
		relocation.New(w.recovery, fakeSpaces{}, nil, nil, nil),
		placement.New(fakeSpaces{ids: []string{spaceID}}, w.placements, fakePlaceThreads{world: w.placements}, w.placements, w.placements, w.placements, nil),
		operation.New(w.operations, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, w.operations),
		stopped,
		paths,
		extensions,
		removals,
		relay,
	)
}

func TestBootRun(t *testing.T) {
	tests := []struct {
		name          string
		prepare       func(w *bootWorld)
		extensionsErr error
		relayErr      error
		wantErr       string
	}{
		{name: "every step runs and the pass returns clean"},
		{
			name:    "a failing lease step does not skip later repairs",
			prepare: func(w *bootWorld) { w.leases.lapseErr = errBoot },
			wantErr: "reconcile: boot: leases: reconcile: leases: lapse held leases: boom",
		},
		{
			name:    "failing resume still drains the outbox",
			prepare: func(w *bootWorld) { w.operations.recoverErr = errBoot },
			wantErr: "reconcile: boot: resume: boom",
		},
		{
			name:          "failing extensions still drain the outbox",
			extensionsErr: errBoot,
			wantErr:       "reconcile: boot: extensions: boom",
		},
		{
			name:    "a failing settling of failed operations still drains the outbox",
			prepare: func(w *bootWorld) { w.stoppedErr = errBoot },
			wantErr: "reconcile: boot: stopped: boom",
		},
		{
			name:     "a failing relay is reported",
			relayErr: errBoot,
			wantErr:  "reconcile: boot: relay: boom",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertBootRun(t, tc.prepare, tc.extensionsErr, tc.relayErr, tc.wantErr)
		})
	}
}

func assertBootRun(
	t *testing.T,
	prepare func(w *bootWorld),
	extensionsErr error,
	relayErr error,
	wantErr string,
) {
	t.Helper()
	world := newBootWorld()
	if prepare != nil {
		prepare(world)
	}

	err := world.boot(extensionsErr, relayErr).Run(t.Context())

	assert.Equal(t, []string{"sweep", "lapse"}, world.leases.steps)
	assert.Equal(t, 1, world.recovery.runs)
	assert.Equal(t, []string{"recover"}, world.operations.steps)
	assert.Equal(t, []string{"paths", "extensions", "removals", "stopped", "relay"}, world.late)
	assert.Equal(t, []bootEarlier{{leases: 2, recoveries: 1}, {leases: 2, recoveries: 1}, {leases: 2, recoveries: 1, operations: 1}, {leases: 2, recoveries: 1, operations: 1}, {leases: 2, recoveries: 1, operations: 1}}, world.earlier)
	if wantErr == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, errBoot)
	assert.Contains(t, err.Error(), wantErr)
}

func TestBootRunIsRepeatable(t *testing.T) {
	world := newBootWorld()
	boot := world.boot(nil, nil)

	require.NoError(t, boot.Run(t.Context()))
	require.NoError(t, boot.Run(t.Context()))

	assert.Empty(t, world.placements.rows)
	assert.Zero(t, world.placements.writes)
	assert.Equal(t, []string{"paths", "extensions", "removals", "stopped", "relay", "paths", "extensions", "removals", "stopped", "relay"}, world.late)
}

type goneWorld struct {
	detached []string
}

func (w *goneWorld) List(
	context.Context,
) (
	[]space.Space,
	error,
) {
	return []space.Space{{ID: spaceID}}, nil
}

func (w *goneWorld) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	held, err := domainfolder.New("wt", spaceID, domainfolder.ExtensionOwner("git"), "wt-key")
	held.Path = "/work/wt"
	return folder.Snapshot{Tree: tree.Load(spaceID, []domainfolder.Folder{held}, nil)}, err
}

func (w *goneWorld) Detach(
	_ context.Context,
	_ string,
	id string,
) (
	tree.Tree,
	error,
) {
	w.detached = append(w.detached, id)
	return tree.Tree{}, nil
}

func (w *goneWorld) Exists(
	string,
) (
	bool,
	error,
) {
	return false, nil
}

func TestBootRunDetachesAFolderRemovedFromDisk(t *testing.T) {
	gone := &goneWorld{}
	follower := tracking.New(nil, nil, gone, nil, nil, nil, nil)

	require.NoError(t, newBootWorld().bootWith(follower.DetachGone, nil, nil).Run(t.Context()))

	assert.Equal(t, []string{"wt"}, gone.detached)
}

func TestBootRunReportsAPathFailureAndStillDrainsTheOutbox(t *testing.T) {
	world := newBootWorld()
	paths := func(context.Context) error { return errBoot }

	err := world.bootWith(paths, nil, nil).Run(t.Context())

	require.ErrorContains(t, err, "reconcile: boot: paths: boom")
	assert.Equal(t, []string{"extensions", "removals", "stopped", "relay"}, world.late)
}
