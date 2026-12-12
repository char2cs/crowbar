package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const cancelledID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d410"

func TestCancelled(t *testing.T) {
	t.Parallel()

	tests := []cancelledCase{
		{name: "an open operation is not cancelled", lookup: cancelledID},
		{name: "a cancelled operation is", cancel: true, lookup: cancelledID, want: true},
		{name: "an unknown operation is refused", lookup: otherID, wantCode: problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type cancelledCase struct {
	name     string
	cancel   bool
	lookup   string
	want     bool
	wantCode problem.Code
}

func (c cancelledCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(cancelledID))
	if c.cancel {
		_, err := Cancel(context.Background(), ops, clock, cancelledID)
		require.NoError(t, err)
	}

	got, err := Cancelled(context.Background(), ops, c.lookup)

	assert.Equal(t, c.wantCode, codeOf(err))
	assert.Equal(t, c.want, got)
}
