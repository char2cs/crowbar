package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDismiss(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d009"
	tests := []dismissCase{
		{name: "dismisses a settled operation", id: id, settle: true, want: true},
		{name: "refused while running", id: id, wantCode: problem.OperationRunning},
		{name: "unknown operation", id: otherID, wantCode: problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type dismissCase struct {
	name     string
	id       string
	settle   bool
	want     bool
	wantCode problem.Code
}

func (c dismissCase) check(t *testing.T) {
	t.Parallel()

	const running = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d009"
	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(running))
	if c.settle {
		_, err := Finish(context.Background(), ops, clock, running)
		require.NoError(t, err)
	}

	op, err := Dismiss(context.Background(), ops, clock, c.id)

	assert.Equal(t, c.wantCode, codeOf(err))
	assert.Equal(t, c.want, op.Dismissed)
	assert.Equal(t, c.want, mustFind(t, ops, running).Dismissed)
}
