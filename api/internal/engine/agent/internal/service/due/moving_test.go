package due_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

func (l heldLedger) note(
	t *testing.T,
	chatID string,
	move runner.Move,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", move)
	require.NoError(t, err)
	_, _, err = l.Do(t.Context(), chatID, func(
		ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return []ledger.Row{row}, nil
	})
	require.NoError(t, err)
}

func (l heldLedger) following(
	chatID string,
) []string {
	move, _ := l[chatID].LatestMove()
	return move.Following
}

func TestMovingWaiting_ListsAMoveUntilItIsUnderWay(t *testing.T) {
	moves, held := newMoves()
	held.note(t, "t1", runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f2"})
	held.note(t, "t2", runner.Move{Phase: runner.MoveApplying, RequestID: "m2", To: "f2"})

	waiting, err := moves.Waiting(t.Context(), "s1", "f2")

	require.NoError(t, err)
	require.Len(t, waiting, 1)
	assert.Equal(t, "t1", waiting[0].Thread)
}

func TestMovingLatest_IsTheOneThatWaitsOrTheOneThatLandedLast(t *testing.T) {
	moves, held := newMoves()

	_, moved, err := moves.Latest(t.Context(), "t1")
	require.NoError(t, err)
	assert.False(t, moved)

	for _, phase := range []string{runner.MoveRequested, runner.MoveApplying, "done"} {
		held.note(t, "t1", runner.Move{Phase: phase, RequestID: "m1", To: "f2"})
		latest, moved, err := moves.Latest(t.Context(), "t1")
		require.NoError(t, err)
		assert.True(t, moved, phase)
		assert.Equal(t, phase, latest.Phase)
	}
}

func TestMovingLetIn_TellsTheThreadsThatWaitForTheSameLevel(t *testing.T) {
	tests := []struct {
		name   string
		space  string
		parent string
		row    string
		move   runner.Move
		want   []string
	}{
		{"above the same row", "s1", "f2", "new", runner.Move{Phase: runner.MoveRequested, To: "f2"}, []string{"new", "y"}},
		{"under a thread", "s1", "t9", "new", runner.Move{Phase: runner.MoveRequested, To: "f2", ParentID: "t9"}, []string{"new", "y"}},
		{"another level", "s1", "f2", "new", runner.Move{Phase: runner.MoveRequested, To: "f2", ParentID: "t9"}, []string{"y"}},
		{"another space", "s2", "f2", "new", runner.Move{Phase: runner.MoveRequested, To: "f2"}, []string{"y"}},
		{"itself", "s1", "f2", "t1", runner.Move{Phase: runner.MoveRequested, To: "f2"}, []string{"y"}},
		{"a move under way", "s1", "f2", "new", runner.Move{Phase: runner.MoveApplying, To: "f2"}, []string{"y"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			moves, held := newMoves()
			tc.move.RequestID, tc.move.Following = "m1", []string{"y"}
			held.note(t, "t1", tc.move)

			require.NoError(t, moves.LetIn(t.Context(), tc.space, tc.parent, tc.row, []string{"y"}))

			assert.Equal(t, tc.want, held.following("t1"))
		})
	}
}
