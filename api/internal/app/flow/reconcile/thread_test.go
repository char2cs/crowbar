package reconcile_test

import (
	"errors"
	"testing"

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
