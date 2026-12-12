package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCancelled(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d410"
	tests := []struct {
		name     string
		cancel   bool
		lookup   string
		want     bool
		wantCode problem.Code
	}{
		{name: "an open operation is not cancelled", lookup: id},
		{name: "a cancelled operation is", cancel: true, lookup: id, want: true},
		{name: "an unknown operation is refused", lookup: otherID, wantCode: problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ops, _ := newOps(t)
			clock := newClock()
			mustStart(t, ops, clock, testSpec(id))
			if tc.cancel {
				_, err := Cancel(context.Background(), ops, clock, id)
				require.NoError(t, err)
			}

			got, err := Cancelled(context.Background(), ops, tc.lookup)

			assert.Equal(t, tc.wantCode, codeOf(err))
			assert.Equal(t, tc.want, got)
		})
	}
}
