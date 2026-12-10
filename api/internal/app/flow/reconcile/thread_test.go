package reconcile_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func threadDeleted(
	id string,
	folder string,
) event.Fact {
	payload := `{"folder":"` + folder + `"}`
	return event.Fact{Name: event.ThreadDeleted, Target: id, Space: spaceID, Payload: []byte(payload)}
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

	require.NoError(t, r.deliver(t, threadDeleted("t1", "")))

	assert.Equal(t, []string{"create", "owner"}, r.operations.cancelled)
	assert.Equal(t, []string{spaceID + "/thread/t1"}, r.decorations.deleted)
}

func TestThreadDeletedToleratesAnOperationSettledMeanwhile(t *testing.T) {
	r := newRig(t, treeOf())
	r.operations.held = []domainoperation.Operation{{ID: "create", Thread: "t1", State: domainoperation.Running}}
	r.operations.cancelErr = map[string]error{"create": problem.ErrConflict}

	assert.NoError(t, r.deliver(t, threadDeleted("t1", "")))
}

func TestThreadDeletedReportsFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		fact  event.Fact
		setup func(r *rig)
	}{
		{name: "operation list", fact: threadDeleted("t1", ""), setup: func(r *rig) { r.operations.snapshotErr = boom }},
		{name: "operation cancel", fact: threadDeleted("t1", ""), setup: func(r *rig) {
			r.operations.held = []domainoperation.Operation{{ID: "create", Thread: "t1", State: domainoperation.Running}}
			r.operations.cancelErr = map[string]error{"create": boom}
		}},
		{name: "decoration delete", fact: threadDeleted("t1", ""), setup: func(r *rig) { r.decorations.deleteErr = boom }},
		{name: "bad payload", fact: event.Fact{Name: event.ThreadDeleted, Target: "t1", Payload: []byte("{")}, setup: func(*rig) {}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf())
			tc.setup(&r)

			assert.Error(t, r.deliver(t, tc.fact))
		})
	}
}
