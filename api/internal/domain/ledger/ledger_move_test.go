package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func moveRow(
	t *testing.T,
	m ledger.Move,
) ledger.Row {
	t.Helper()
	return row(t, ledger.KindMove, "", m)
}

func TestMove_ARequestWaitsForTheRunningTurnToEnd(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, ledger.KindTurnStarted, "T1", ledger.TurnStarted{RequestID: "r1", RunnerID: "run-1"}),
		moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "ws-b", Label: "b2"}),
	))
	pending, ok := st.PendingMove()
	require.True(t, ok)
	assert.Equal(t, "ws-b", pending.To)
	_, ready := st.MoveReady()
	assert.False(t, ready, "a move never runs over a running turn")
	assert.True(t, st.HasOpenWork(), "a pending move is work the boot pass must see")

	st.Apply(withSeq(row(t, ledger.KindTurnEnded, "T1", ledger.TurnEnded{Status: "done"}), 5))
	got, ready := st.MoveReady()
	require.True(t, ready)
	assert.Equal(t, "m1", got.RequestID)
}

func TestMove_DoneLeavesTheOldFolderAndOwesTheNextPromptANote(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "ws-b"}),
		moveRow(t, ledger.Move{
			Phase: ledger.MoveDone, RequestID: "m1", From: "ws-a", To: "ws-b",
			FromDir: "/home/p", ToDir: "/wt/b2", Note: "You are on branch b2.",
		}),
	))
	_, pending := st.PendingMove()
	assert.False(t, pending)
	assert.Equal(t, []string{"/home/p"}, st.LeftDirs())
	note := st.MoveNote()
	assert.Contains(t, note, "/wt/b2")
	assert.Contains(t, note, "You are on branch b2.")
	assert.Contains(t, note, "/home/p")
	assert.Contains(t, note, "not brought over")

	st.Apply(withSeq(crowbarPrompt(t, "r1", "a", "T1"), 3))
	st.Apply(withSeq(row(t, ledger.KindTurnStarted, "T1", ledger.TurnStarted{RequestID: "r1", RunnerID: "run-1"}), 4))
	assert.Empty(t, st.MoveNote(), "the note rides one delivered prompt")
	assert.Equal(t, []string{"/home/p"}, st.LeftDirs(), "the folder stays guarded")
}

func TestMove_ComingBackToAFolderStopsGuardingIt(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		moveRow(t, ledger.Move{Phase: ledger.MoveDone, RequestID: "m1", FromDir: "/a", ToDir: "/b", To: "ws-b"}),
		moveRow(t, ledger.Move{Phase: ledger.MoveDone, RequestID: "m2", FromDir: "/b", ToDir: "/a", To: "ws-a"}),
	))
	assert.Equal(t, []string{"/b"}, st.LeftDirs())
}

func TestMove_AMoveWithoutANoteSendsOnlyTheGenericReminder(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		moveRow(t, ledger.Move{Phase: ledger.MoveDone, RequestID: "m1", FromDir: "/a", ToDir: "/b"}),
	))
	assert.NotContains(t, st.MoveNote(), "set_branch_name")
	assert.NotContains(t, st.MoveNote(), "repository")
}

func TestMove_ApplyingKeepsTheRequestPendingUntilItEnds(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "ws-b"}),
		moveRow(t, ledger.Move{Phase: ledger.MoveApplying, RequestID: "m1", To: "ws-b"}),
	))
	pending, ok := st.PendingMove()
	require.True(t, ok)
	assert.Equal(t, ledger.MoveApplying, pending.Phase)
	_, ready := st.MoveReady()
	assert.True(t, ready, "a crash after applying is repaired by applying again")

	st.Apply(withSeq(moveRow(t, ledger.Move{Phase: ledger.MoveDone, RequestID: "m1", To: "ws-b", ToDir: "/b"}), 3))
	_, ok = st.PendingMove()
	assert.False(t, ok)
	assert.Equal(t, "/b", st.MovedTo())
}

func TestMove_RowsFromBeforeTheBranchFieldsWereDroppedStillFold(t *testing.T) {
	old := []byte(`{"phase":"done","requestId":"m1","fromDir":"/a","toDir":"/wt","branchOut":true,"branch":"b","base":"abc","repo":"r"}`)
	st := ledger.Fold("c1", []ledger.Row{{Kind: ledger.KindMove, Seq: 1, Body: old}})
	assert.Equal(t, "/wt", st.MovedTo())
	assert.Equal(t, []string{"/a"}, st.LeftDirs())
	assert.Contains(t, st.MoveNote(), "/wt")
}

func TestMove_ACancelOrFailureClosesTheRequest(t *testing.T) {
	for _, phase := range []string{ledger.MoveCancelled, ledger.MoveFailed} {
		st := ledger.Fold("c1", sequenced(t,
			moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "ws-b"}),
			moveRow(t, ledger.Move{Phase: phase, RequestID: "m1", Reason: "why"}),
		))
		_, pending := st.PendingMove()
		assert.False(t, pending, phase)
		assert.Empty(t, st.LeftDirs(), phase)
		assert.Empty(t, st.MoveNote(), phase)
	}
}

func TestMove_CheckRefusesAnApplyingMoveWithoutATarget(t *testing.T) {
	require.ErrorIs(t, ledger.Check(ledger.State{}, moveRow(t, ledger.Move{Phase: ledger.MoveApplying, RequestID: "m"})), ledger.ErrMalformedRow)
	assert.NoError(t, ledger.Check(ledger.State{}, moveRow(t, ledger.Move{Phase: ledger.MoveApplying, RequestID: "m", To: "w"})))
}

func TestMove_CheckRefusesAnUnknownPhaseOrAMissingRequest(t *testing.T) {
	require.ErrorIs(t, ledger.Check(ledger.State{}, moveRow(t, ledger.Move{Phase: "maybe", RequestID: "m"})), ledger.ErrMalformedRow)
	require.ErrorIs(t, ledger.Check(ledger.State{}, moveRow(t, ledger.Move{Phase: ledger.MoveRequested})), ledger.ErrMalformedRow)
	assert.NoError(t, ledger.Check(ledger.State{}, moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m", To: "w"})))
}

func withSeq(
	r ledger.Row,
	seq int64,
) ledger.Row {
	r.ChatID, r.Seq = "c1", seq
	return r
}

func TestMove_FailedKeepsItsReasonUntilTheNextRequest(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "ws-b", Prepare: "cut", Owner: "owner", PrepareValues: `{"a":1}`}),
		moveRow(t, ledger.Move{Phase: ledger.MoveFailed, RequestID: "m1", To: "ws-b", Reason: "boom"}),
	))

	failed, ok := st.FailedMove()
	require.True(t, ok)
	assert.Equal(t, "boom", failed.Reason)
	_, pending := st.PendingMove()
	assert.False(t, pending)

	st.Apply(withSeq(moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m2", To: "ws-c"}), 9))
	_, ok = st.FailedMove()
	assert.False(t, ok)
}
