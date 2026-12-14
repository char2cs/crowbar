package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestCheck_EveryMarkerConstantIsAKindItAccepts(t *testing.T) {
	for _, kind := range []string{
		ledger.MarkerSessionChanged, ledger.MarkerSessionConflict, ledger.MarkerDeadLetter,
		ledger.MarkerCompactionStarted, ledger.MarkerCompactionEnded, ledger.MarkerStopped,
		ledger.MarkerProviderSwitched, ledger.MarkerModelChanged, ledger.MarkerEffortChanged,
		ledger.MarkerNotification, ledger.MarkerWarning, ledger.MarkerUnreadable, ledger.MarkerFromRecord,
	} {
		r, err := ledger.NewRow(ledger.KindMarker, "", "", ledger.Marker{Kind: kind})
		require.NoError(t, err)
		assert.NoError(t, ledger.Check(ledger.State{}, r), kind)
	}
}

func TestCheck_AMarkerNeedsAKnownKind(t *testing.T) {
	changed, err := ledger.NewRow(ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerSessionChanged, Detail: "S2"})
	require.NoError(t, err)
	blank, err := ledger.NewRow(ledger.KindMarker, "", "", ledger.Marker{Detail: "S2"})
	require.NoError(t, err)
	unknown, err := ledger.NewRow(ledger.KindMarker, "", "", ledger.Marker{Kind: "weather"})
	require.NoError(t, err)

	require.NoError(t, ledger.Check(ledger.State{}, changed))
	require.ErrorIs(t, ledger.Check(ledger.State{}, blank), ledger.ErrMalformedRow)
	require.ErrorIs(t, ledger.Check(ledger.State{}, unknown), ledger.ErrMalformedRow)

	st := ledger.Fold("c1", sequenced(t, changed))
	assert.Empty(t, st.Conversations(), "a marker is shown, not folded")
	assert.Equal(t, int64(1), st.Head())
}

func compaction(
	t *testing.T,
	kind,
	providerTurnID string,
) ledger.Row {
	t.Helper()
	return row(t, ledger.KindMarker, "", ledger.Marker{Kind: kind, ProviderTurnID: providerTurnID})
}

func TestState_ACompactionIsOpenUntilItEnds(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t, compaction(t, ledger.MarkerCompactionStarted, "pt-1")))
	open, turn := st.Compaction()
	assert.True(t, open)
	assert.Equal(t, "pt-1", turn)

	st = ledger.Fold("c1", sequenced(t,
		compaction(t, ledger.MarkerCompactionStarted, "pt-1"), compaction(t, ledger.MarkerCompactionEnded, ""),
	))
	open, turn = st.Compaction()
	assert.False(t, open)
	assert.Equal(t, "pt-1", turn, "only its own turn's end disarms it")

	st = ledger.Fold("c1", sequenced(t,
		compaction(t, ledger.MarkerCompactionStarted, "pt-1"), compaction(t, ledger.MarkerCompactionEnded, "pt-1"),
	))
	_, turn = st.Compaction()
	assert.Empty(t, turn)
}

func TestState_AnOpenCompactionEndsBeforeARowItCannotOutlive(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t, started(t, "r1"), compaction(t, ledger.MarkerCompactionStarted, "pt-1")))
	scoped := row(t, ledger.KindTurnStarted, "T2", ledger.TurnStarted{ProviderTurnID: "pt-2"})
	scoped.Scope = "agent-1"
	cases := map[string]struct {
		next ledger.Row
		ends bool
	}{
		"its runner exits":       {exited(t, "r1", "stopped", 0), true},
		"another runner exits":   {exited(t, "r0", "stopped", 0), false},
		"a runner replaces it":   {started(t, "r2"), true},
		"another turn starts":    {row(t, ledger.KindTurnStarted, "T2", ledger.TurnStarted{ProviderTurnID: "pt-2"}), true},
		"an unnamed turn starts": {row(t, ledger.KindTurnStarted, "T2", ledger.TurnStarted{}), true},
		"its own turn starts":    {row(t, ledger.KindTurnStarted, "T1", ledger.TurnStarted{ProviderTurnID: "pt-1"}), false},
		"a subagent turn starts": {scoped, false},
		"a marker":               {compaction(t, ledger.MarkerCompactionStarted, ""), false},
	}
	for name, c := range cases {
		before, err := st.CompactionEndedBefore(c.next)
		require.NoError(t, err)
		assert.Equal(t, c.ends, len(before) == 1, name)
	}
}

func TestEndCompaction_EndsOnlyAnOpenOne(t *testing.T) {
	open := ledger.Fold("c1", sequenced(t, compaction(t, ledger.MarkerCompactionStarted, "")))

	rows, err := ledger.EndCompaction(open)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	body, err := ledger.DecodeBody[ledger.Marker](rows[0])
	require.NoError(t, err)
	assert.Equal(t, ledger.Marker{Kind: ledger.MarkerCompactionEnded}, body)

	none, err := ledger.EndCompaction(ledger.State{})
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestEndCompaction_KeepsTheDetailTheCompactionStartedWith(t *testing.T) {
	started := row(t, ledger.KindMarker, "", ledger.Marker{Kind: ledger.MarkerCompactionStarted, Detail: "manual"})
	open := ledger.Fold("c1", sequenced(t, started))

	rows, err := ledger.EndCompaction(open)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	body, err := ledger.DecodeBody[ledger.Marker](rows[0])
	require.NoError(t, err)
	assert.Equal(t, ledger.Marker{Kind: ledger.MarkerCompactionEnded, Detail: "manual"}, body)
}
