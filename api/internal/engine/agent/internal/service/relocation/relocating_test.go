package relocation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

func TestRelocating_CancelApplyAndFailReachTheirOwners(t *testing.T) {
	recorded := &moves{}
	relocator := newRelocator(recorded)

	withdrawn, err := relocator.CancelMove(t.Context(), "t1", ledgermove.Withdrawal{Reason: "withdrawn"})
	require.NoError(t, err)
	assert.Equal(t, "req-1", withdrawn)
	require.NoError(t, relocator.ApplyMove(t.Context(), "t1", "req-1", ""))
	require.NoError(t, relocator.FailMove(t.Context(), "t1", "req-1", "boom"))

	assert.Equal(t, []string{"cancel t1", "apply t1", "fail t1"}, recorded.asked)
}

func TestRelocating_AMoveIsNamedAfterItsPlace(t *testing.T) {
	tests := []struct {
		name string
		move runner.Move
		want string
	}{
		{"a folder", runner.Move{To: "f1"}, "Plans"},
		{"the space itself", runner.Move{}, "Work"},
		{"a folder that is still to be made", runner.Move{To: "new", ToKey: "wt"}, "wt"},
		{"a move that has its name", runner.Move{To: "f1", Label: "Docs"}, "Docs"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorded := &moves{}

			_, err := newRelocator(recorded).Move(t.Context(), "t1", tc.move)

			require.NoError(t, err)
			assert.Equal(t, []string{tc.want}, recorded.labels)
		})
	}
}

func TestRelocating_AMoveWhosePlaceCannotBeReadIsNotAsked(t *testing.T) {
	recorded := &moves{}

	_, err := newRelocator(recorded).Move(t.Context(), "t1", runner.Move{To: "broken"})

	require.ErrorIs(t, err, errUnread)
	assert.Empty(t, recorded.asked)
}
