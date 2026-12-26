package tracking_test

import (
	"errors"
	"testing"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func threadDeleted() event.Fact {
	return event.Fact{Name: event.ThreadDeleted, Target: "t1", Space: spaceID}
}

func TestThreadDeletedCancelsItsOpenOperations(t *testing.T) {
	r := newRig(t, treeOf())
	r.operations.held = []domainoperation.Operation{
		{ID: "create", Thread: "t1", State: domainoperation.Running},
		{ID: "owner", Thread: "t1", State: domainoperation.Accepted},
		{ID: "done", Thread: "t1", State: domainoperation.Succeeded},
		{ID: "other", Thread: "t2", State: domainoperation.Running},
		{ID: "none", State: domainoperation.Running},
	}

	require.NoError(t, r.deliver(t, threadDeleted()))

	assert.Equal(t, []string{"create", "owner"}, r.operations.cancelled)
	assert.Equal(t, []string{spaceID + "/thread/t1"}, r.decorations.deleted)
	assert.Equal(t, []thread.ID{"t1"}, r.folders.dropped)
}

func TestThreadDeletedToleratesAnOperationSettledMeanwhile(t *testing.T) {
	r := newRig(t, treeOf())
	r.operations.held = []domainoperation.Operation{{ID: "create", Thread: "t1", State: domainoperation.Running}}
	r.operations.cancelErr = map[string]error{"create": problem.ErrConflict}

	assert.NoError(t, r.deliver(t, threadDeleted()))
}

func TestThreadDeletedReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		setup func(r *rig)
	}{
		{name: "operation list", setup: func(r *rig) { r.operations.snapshotErr = boom }},
		{name: "operation cancel", setup: func(r *rig) {
			r.operations.held = []domainoperation.Operation{{ID: "create", Thread: "t1", State: domainoperation.Running}}
			r.operations.cancelErr = map[string]error{"create": boom}
		}},
		{name: "placement lift", setup: func(r *rig) { r.folders.dropErr = boom }},
		{name: "decoration delete", setup: func(r *rig) { r.decorations.deleteErr = boom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf())
			tc.setup(&r)

			assert.Error(t, r.deliver(t, threadDeleted()))
		})
	}
}

func TestThreadDeletedRetiresItsFailedCreate(t *testing.T) {
	r := newRig(t, treeOf())
	r.operations.held = []domainoperation.Operation{{
		ID: "t1", Kind: domainoperation.ThreadCreate, Thread: "t1", State: domainoperation.Failed,
	}}

	require.NoError(t, r.deliver(t, threadDeleted()))

	assert.Equal(t, []string{"t1"}, r.operations.reopened)
	assert.Equal(t, []string{"t1"}, r.operations.cancelled)
}

func TestThreadDeletedRemovesOnlyTheFailedFolderItLeftBehind(t *testing.T) {
	r := newRig(t, tree.Load(spaceID, []domainfolder.Folder{
		leftover("failed", "", domainfolder.Failed("held"), "t1"),
		leftover("on-disk", "/work/kept", domainfolder.Failed("held"), "t1"),
		leftover("ready", "", domainfolder.Ready(), "t1"),
		leftover("other", "", domainfolder.Failed("held"), "t2"),
	}, map[thread.ID]domainfolder.Placement{"t2": {Folder: "other"}}))
	r.paths.present["/work/kept"] = true

	require.NoError(t, r.deliver(t, threadDeleted()))

	assert.Equal(t, []domainfolder.Key{"failed-key"}, r.folders.removed)
}

func TestThreadDeletedRemovesTheFailedFolderOfADeletedParent(
	t *testing.T,
) {
	r := newRig(t, treeOf(leftover("parents", "", domainfolder.Failed("held"), "parent")))

	require.NoError(t, r.deliver(t, threadDeleted()))

	assert.Equal(t, []domainfolder.Key{"parents-key"}, r.folders.removed)
}

func leftover(
	id string,
	path string,
	state domainfolder.State,
	forThread thread.ID,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, OwnerKey: id + "-key", Path: path, State: state},
		domainfolder.ExtensionOwner("git"),
		forThread,
	)
}
