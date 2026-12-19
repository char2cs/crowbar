package tx_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSettleItems(t *testing.T) {
	t.Parallel()

	timedOut := problem.Problem{Code: problem.Timeout, Message: "timed out"}
	partial := problem.Problem{Code: problem.Partial, Message: "1 of 2 failed"}
	itemFailure := problem.Problem{Code: problem.Conflict, Message: "item"}
	items := []domainoperation.Item{
		{ID: "open", State: domainoperation.Running},
		{ID: "errored", State: domainoperation.Running, Error: &itemFailure},
		{ID: "done", State: domainoperation.Succeeded},
	}
	tests := []settleCase{
		{
			name:       "open operation is untouched",
			op:         domainoperation.Operation{State: domainoperation.Running, Items: items},
			wantStates: []domainoperation.State{domainoperation.Running, domainoperation.Running, domainoperation.Succeeded},
			wantReason: []string{"", "item", ""},
		},
		{
			name:       "succeeded finishes open items",
			op:         domainoperation.Operation{State: domainoperation.Succeeded, Items: items},
			wantStates: []domainoperation.State{domainoperation.Succeeded, domainoperation.Failed, domainoperation.Succeeded},
			wantReason: []string{"", "item", ""},
		},
		{
			name:       "partial finishes open items",
			op:         domainoperation.Operation{State: domainoperation.Failed, Error: &partial, Items: items},
			wantStates: []domainoperation.State{domainoperation.Succeeded, domainoperation.Failed, domainoperation.Succeeded},
			wantReason: []string{"", "item", ""},
		},
		{
			name:       "failure fails open items with its reason",
			op:         domainoperation.Operation{State: domainoperation.Lapsed, Error: &timedOut, Items: items},
			wantStates: []domainoperation.State{domainoperation.Failed, domainoperation.Failed, domainoperation.Succeeded},
			wantReason: []string{"timed out", "item", ""},
		},
		{
			name:       "cancel without an error fails open items as cancelled",
			op:         domainoperation.Operation{State: domainoperation.Cancelled, Items: items},
			wantStates: []domainoperation.State{domainoperation.Failed, domainoperation.Failed, domainoperation.Succeeded},
			wantReason: []string{tx.CancelledMessage, "item", ""},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type settleCase struct {
	name       string
	op         domainoperation.Operation
	wantStates []domainoperation.State
	wantReason []string
}

func (c settleCase) check(t *testing.T) {
	t.Parallel()

	settled := tx.SettleItems(c.op)

	assert.Equal(t, c.wantStates, spy.StatesOf(settled))
	assert.Equal(t, c.wantReason, reasonsOf(settled))
	assert.Equal(t, domainoperation.Running, c.op.Items[0].State)
}

func TestFailedItems(t *testing.T) {
	t.Parallel()

	failure := problem.Problem{Code: problem.Conflict}
	tests := []failedItemsCase{
		{name: "none"},
		{name: "failed state", items: []domainoperation.Item{{State: domainoperation.Failed}, {State: domainoperation.Succeeded}}, want: 1},
		{name: "item error", items: []domainoperation.Item{{State: domainoperation.Running, Error: &failure}}, want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type failedItemsCase struct {
	name  string
	items []domainoperation.Item
	want  int
}

func (c failedItemsCase) check(t *testing.T) {
	t.Parallel()

	assert.Equal(t, c.want, tx.FailedItems(c.items))
}

func reasonsOf(
	op domainoperation.Operation,
) (
	reasons []string,
) {
	for _, item := range op.Items {
		reasons = append(reasons, spy.MessageOf(item))
	}
	return reasons
}
