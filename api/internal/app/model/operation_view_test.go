package model_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOperationViewOf(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	agent, err := event.NewOrigin(event.OriginKindAgent, "claude")
	require.NoError(t, err)
	tests := []struct {
		name   string
		source operation.Operation
		want   model.OperationView
	}{
		{
			"minimal",
			operation.Operation{ID: "o1", Origin: event.UserOrigin()},
			model.OperationView{ID: "o1", Items: []model.OperationItemView{}, OriginKind: "user"},
		},
		{
			"full",
			operation.Operation{
				ID:        "o2",
				Kind:      operation.ThreadCreate,
				Label:     "Creating",
				Space:     "s1",
				Folder:    "f1",
				Thread:    "t1",
				State:     operation.Failed,
				Items:     []operation.Item{{ID: "i1", State: operation.Succeeded}},
				Error:     &problem.Problem{Code: problem.Timeout, Message: "late"},
				Lease:     operation.Lease{Until: now},
				Dismissed: true,
				Version:   4,
				Origin:    agent,
				Action:    &call.Action{ID: "retry"},
				Attempt:   2,
				CreatedAt: now,
				UpdatedAt: now,
			},
			model.OperationView{
				ID:         "o2",
				Kind:       "thread.create",
				Label:      "Creating",
				Space:      "s1",
				Folder:     "f1",
				Thread:     "t1",
				State:      "failed",
				Items:      []model.OperationItemView{{ID: "i1", State: "succeeded"}},
				Error:      &model.OperationProblemView{Code: "timeout", Message: "late"},
				LeaseUntil: now,
				Dismissed:  true,
				Version:    4,
				OriginKind: "agent",
				OriginName: "claude",
				ActionID:   "retry",
				Attempt:    2,
				CreatedAt:  now,
				UpdatedAt:  now,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.OperationViewOf(tc.source))
		})
	}
}

func TestOperationViewsOf(t *testing.T) {
	early := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	late := early.Add(time.Hour)
	tests := []struct {
		name    string
		sources []operation.Operation
		wantIDs []string
	}{
		{"empty", nil, []string{}},
		{
			"sorted by creation then id",
			[]operation.Operation{{ID: "c", CreatedAt: late}, {ID: "b", CreatedAt: early}, {ID: "a", CreatedAt: early}},
			[]string{"a", "b", "c"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantIDs, operationViewIDs(model.OperationViewsOf(tc.sources)))
		})
	}
}

func operationViewIDs(
	views []model.OperationView,
) (
	ids []string,
) {
	ids = make([]string, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.ID)
	}
	return ids
}
