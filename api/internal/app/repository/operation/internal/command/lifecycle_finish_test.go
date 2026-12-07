package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestFinish(t *testing.T) {
	t.Parallel()

	failedItem := domainoperation.Item{ID: "b", Label: "B", State: domainoperation.Failed}
	tests := []finishCase{
		{
			name:      "settles every open item as succeeded",
			wantState: domainoperation.Succeeded,
			wantItems: []domainoperation.State{domainoperation.Succeeded, domainoperation.Succeeded},
		},
		{
			name:        "a failed item makes it partial",
			progress:    failedItem,
			failing:     true,
			wantState:   domainoperation.Failed,
			wantMessage: "1 of 2 failed",
			wantItems:   []domainoperation.State{domainoperation.Succeeded, domainoperation.Failed},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type finishCase struct {
	name        string
	progress    domainoperation.Item
	failing     bool
	wantState   domainoperation.State
	wantMessage string
	wantItems   []domainoperation.State
}

func (c finishCase) check(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d005"
	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(id))
	if c.failing {
		_, err := Progress(context.Background(), ops, clock, id, c.progress)
		require.NoError(t, err)
	}

	op, err := Finish(context.Background(), ops, clock, id)

	require.NoError(t, err)
	assert.Equal(t, c.wantState, op.State)
	assert.Equal(t, c.wantItems, statesOf(op))
	assert.Equal(t, c.wantMessage != "", op.Error != nil)
	assert.Equal(t, c.wantMessage, errorMessage(op))
}

func TestFinishRefusesASettledOperation(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d006"
	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(id))
	_, err := Finish(context.Background(), ops, clock, id)
	require.NoError(t, err)

	_, err = Finish(context.Background(), ops, clock, id)

	assert.Equal(t, problem.Conflict, codeOf(err))
}

func statesOf(
	op domainoperation.Operation,
) (
	states []domainoperation.State,
) {
	for _, item := range op.Items {
		states = append(states, item.State)
	}
	return states
}

func errorMessage(
	op domainoperation.Operation,
) string {
	if op.Error == nil {
		return ""
	}
	return op.Error.Message
}
