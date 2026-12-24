package move_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func fold(
	t *testing.T,
	moves ...ledgermove.Move,
) (b ledgermove.Book) {
	t.Helper()
	for _, m := range moves {
		r, err := ledgerrow.NewRow(ledgerrow.KindMove, "", "", m)
		require.NoError(t, err)
		b.Apply(r)
	}
	return b
}

func TestMoveBook_DoneLeavesTheOldFolderAndOwesTheNextPromptANote(t *testing.T) {
	b := fold(t,
		ledgermove.Move{Phase: ledgermove.Requested, RequestID: "m1", To: "ws-b"},
		ledgermove.Move{
			Phase: ledgermove.Done, RequestID: "m1", From: "ws-a", To: "ws-b",
			FromDir: "/home/p", ToDir: "/wt/b2", Note: "You are on branch b2.",
		},
	)
	_, pending := b.Pending()
	assert.False(t, pending)
	assert.Equal(t, []string{"/home/p"}, b.Left())
	note := b.Note()
	assert.Contains(t, note, "/wt/b2")
	assert.Contains(t, note, "You are on branch b2.")
	assert.Contains(t, note, "/home/p")
	assert.Contains(t, note, "not brought over")

	b.NoteDelivered("")
	assert.NotEmpty(t, b.Note(), "a delivery with no request carries no note")
	b.NoteDelivered("r1")
	assert.Empty(t, b.Note(), "the note rides one delivered prompt")
	assert.Equal(t, []string{"/home/p"}, b.Left(), "the folder stays guarded")
}

func TestMoveBook_ComingBackToAFolderStopsGuardingIt(t *testing.T) {
	b := fold(t,
		ledgermove.Move{Phase: ledgermove.Done, RequestID: "m1", FromDir: "/a", ToDir: "/b", To: "ws-b"},
		ledgermove.Move{Phase: ledgermove.Done, RequestID: "m2", FromDir: "/b", ToDir: "/a", To: "ws-a"},
	)

	assert.Equal(t, []string{"/b"}, b.Left())
}

func TestMoveBook_AMoveWithoutANoteSendsOnlyTheGenericReminder(t *testing.T) {
	b := fold(t, ledgermove.Move{Phase: ledgermove.Done, RequestID: "m1", FromDir: "/a", ToDir: "/b"})

	assert.NotContains(t, b.Note(), "set_branch_name")
	assert.NotContains(t, b.Note(), "repository")
}

func TestMoveBook_AMoveWithinOneDirectoryOwesNoNote(t *testing.T) {
	b := fold(t, ledgermove.Move{Phase: ledgermove.Done, RequestID: "m1", FromDir: "/wt", ToDir: "/wt", To: "ws-a"})

	assert.Empty(t, b.Note())
	assert.Empty(t, b.Left())
	assert.Equal(t, "/wt", b.MovedTo())
}

func TestMoveBook_AThreadThatWorkedNowhereLeavesNothingAndOwesNoNote(t *testing.T) {
	b := fold(t, ledgermove.Move{Phase: ledgermove.Done, RequestID: "m1", ToDir: "/wt", To: "ws-a", Note: "You are on branch b."})

	assert.Empty(t, b.Note())
	assert.Empty(t, b.Left())
	assert.Equal(t, "/wt", b.MovedTo())
}

func TestMoveBook_ApplyingKeepsTheRequestPendingUntilItEnds(t *testing.T) {
	b := fold(t,
		ledgermove.Move{Phase: ledgermove.Requested, RequestID: "m1", To: "ws-b"},
		ledgermove.Move{Phase: ledgermove.Applying, RequestID: "m1", To: "ws-b"},
	)
	pending, ok := b.Pending()
	require.True(t, ok)
	assert.Equal(t, ledgermove.Applying, pending.Phase)

	b.Apply(mustRow(t, ledgermove.Move{Phase: ledgermove.Done, RequestID: "m1", To: "ws-b", ToDir: "/b"}))
	_, ok = b.Pending()
	assert.False(t, ok)
	assert.Equal(t, "/b", b.MovedTo())
}

func mustRow(
	t *testing.T,
	m ledgermove.Move,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindMove, "", "", m)
	require.NoError(t, err)
	return r
}

func TestMoveBook_RowsFromBeforeTheBranchFieldsWereDroppedStillFold(t *testing.T) {
	old := []byte(`{"phase":"done","requestId":"m1","fromDir":"/a","toDir":"/wt","branchOut":true,"branch":"b","base":"abc","repo":"r"}`)
	var b ledgermove.Book

	b.Apply(ledgerrow.Row{Kind: ledgerrow.KindMove, Seq: 1, Body: old})

	assert.Equal(t, "/wt", b.MovedTo())
	assert.Equal(t, []string{"/a"}, b.Left())
	assert.Contains(t, b.Note(), "/wt")
}

func TestMoveBook_ACancelOrFailureClosesTheRequest(t *testing.T) {
	for _, phase := range []string{ledgermove.Cancelled, ledgermove.Failed} {
		b := fold(t,
			ledgermove.Move{Phase: ledgermove.Requested, RequestID: "m1", To: "ws-b"},
			ledgermove.Move{Phase: phase, RequestID: "m1", Reason: "why"},
		)
		_, pending := b.Pending()
		assert.False(t, pending, phase)
		assert.Empty(t, b.Left(), phase)
		assert.Empty(t, b.Note(), phase)
	}
}

func TestMoveBook_FailedKeepsItsReasonUntilTheNextRequest(t *testing.T) {
	b := fold(t,
		ledgermove.Move{Phase: ledgermove.Requested, RequestID: "m1", To: "ws-b", Prepare: "cut", Owner: "owner", PrepareValues: `{"a":1}`},
		ledgermove.Move{Phase: ledgermove.Failed, RequestID: "m1", To: "ws-b", Reason: "boom"},
	)

	failed, ok := b.Failed()
	require.True(t, ok)
	assert.Equal(t, "boom", failed.Reason)
	_, pending := b.Pending()
	assert.False(t, pending)

	b.Apply(mustRow(t, ledgermove.Move{Phase: ledgermove.Requested, RequestID: "m2", To: "ws-c"}))
	_, ok = b.Failed()
	assert.False(t, ok)
}

func TestMoveBook_CloneIsIndependentOfTheOriginal(t *testing.T) {
	b := fold(t, ledgermove.Move{Phase: ledgermove.Done, RequestID: "m1", FromDir: "/a", ToDir: "/b"})
	clone := b.Clone()

	b.Apply(mustRow(t, ledgermove.Move{Phase: ledgermove.Done, RequestID: "m2", FromDir: "/b", ToDir: "/c"}))

	assert.Equal(t, []string{"/a"}, clone.Left())
}
