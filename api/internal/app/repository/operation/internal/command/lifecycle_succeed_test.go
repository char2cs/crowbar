package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSucceed(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d420"
	tests := []struct {
		name      string
		text      string
		lapse     bool
		wantState domainoperation.State
		wantItems int
		wantLabel string
		wantErr   error
	}{
		{name: "the outcome text is kept as an item", text: "Worktree ready", wantState: domainoperation.Succeeded, wantItems: 3, wantLabel: "Worktree ready"},
		{name: "empty text adds no item", wantState: domainoperation.Succeeded, wantItems: 2},
		{name: "a lapsed operation is stale", text: "late", lapse: true, wantState: domainoperation.Lapsed, wantErr: ErrStale},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ops, _ := newOps(t)
			clock := newClock()
			mustStart(t, ops, clock, testSpec(id))
			if tc.lapse {
				_, err := Lapse(context.Background(), ops, clock, id, "Crowbar restarted")
				require.NoError(t, err)
			}

			_, err := Succeed(context.Background(), ops, clock, id, tc.text)

			held := mustFind(t, ops, id)
			assert.Equal(t, tc.wantState, held.State)
			if tc.wantErr != nil {
				assert.Equal(t, problem.CodeOf(tc.wantErr), codeOf(err))
				return
			}
			require.NoError(t, err)
			require.Len(t, held.Items, tc.wantItems)
			if tc.wantLabel != "" {
				assert.Equal(t, tc.wantLabel, held.Items[tc.wantItems-1].Label)
			}
		})
	}
}
