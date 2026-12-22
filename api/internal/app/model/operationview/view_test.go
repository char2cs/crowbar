package operationview_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/operationview"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOperationViewOf(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	agent, err := event.NewOrigin(event.OriginKindAgent, "claude")
	require.NoError(t, err)
	percent := uint8(40)
	needs := problem.Problem{Code: problem.NeedsApproval, Message: "approve it", Extension: "git"}
	needsView := operationview.ProblemView{Code: "needs_approval", Message: "approve it", Extension: "git"}
	tests := []struct {
		name   string
		source operation.Operation
		want   operationview.View
	}{
		{
			"minimal",
			operation.Operation{ID: "o1", Origin: event.UserOrigin()},
			operationview.View{ID: "o1", Items: []operationview.ItemView{}, OriginKind: "user"},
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
			operationview.View{
				ID:         "o2",
				Kind:       "thread.create",
				Label:      "Creating",
				Space:      "s1",
				Folder:     "f1",
				Thread:     "t1",
				State:      "failed",
				Items:      []operationview.ItemView{{ID: "i1", State: "succeeded"}},
				Error:      &operationview.ProblemView{Code: "timeout", Message: "late"},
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
		{
			"progress and a needs_approval problem",
			operation.Operation{
				ID:       "o3",
				Origin:   event.UserOrigin(),
				Progress: operation.Progress{Percent: &percent, Text: "cloning"},
				Items:    []operation.Item{{ID: "i1", Error: &needs}},
				Error:    &needs,
			},
			operationview.View{
				ID:         "o3",
				OriginKind: "user",
				Progress:   &operationview.ProgressView{Percent: &percent, Text: "cloning"},
				Items:      []operationview.ItemView{{ID: "i1", Error: &needsView}},
				Error:      &needsView,
			},
		},
		{
			"progress text without percent",
			operation.Operation{ID: "o4", Origin: event.UserOrigin(), Progress: operation.Progress{Text: "waiting"}},
			operationview.View{
				ID:         "o4",
				OriginKind: "user",
				Items:      []operationview.ItemView{},
				Progress:   &operationview.ProgressView{Text: "waiting"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, operationview.ViewOf(tc.source))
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
			assert.Equal(t, tc.wantIDs, operationViewIDs(operationview.ViewsOf(tc.sources)))
		})
	}
}

func operationViewIDs(
	views []operationview.View,
) (
	ids []string,
) {
	ids = make([]string, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.ID)
	}
	return ids
}
