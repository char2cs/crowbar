package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestCheck_EveryMarkerConstantIsAKindItAccepts(t *testing.T) {
	for _, kind := range []string{
		transcript.MarkerSessionChanged, transcript.MarkerSessionConflict, transcript.MarkerDeadLetter,
		transcript.MarkerCompactionStarted, transcript.MarkerCompactionEnded, transcript.MarkerStopped,
		transcript.MarkerProviderSwitched, transcript.MarkerModelChanged, transcript.MarkerEffortChanged,
		transcript.MarkerNotification, transcript.MarkerWarning, transcript.MarkerUnreadable, transcript.MarkerFromRecord,
	} {
		r, err := transcript.NewRow(transcript.KindMarker, "", "", transcript.Marker{Kind: kind})
		require.NoError(t, err)
		assert.NoError(t, transcript.Check(transcript.State{}, r), kind)
	}
}

func TestCheck_AMarkerNeedsAKnownKind(t *testing.T) {
	changed, err := transcript.NewRow(transcript.KindMarker, "", "", transcript.Marker{Kind: transcript.MarkerSessionChanged, Detail: "S2"})
	require.NoError(t, err)
	blank, err := transcript.NewRow(transcript.KindMarker, "", "", transcript.Marker{Detail: "S2"})
	require.NoError(t, err)
	unknown, err := transcript.NewRow(transcript.KindMarker, "", "", transcript.Marker{Kind: "weather"})
	require.NoError(t, err)

	require.NoError(t, transcript.Check(transcript.State{}, changed))
	require.ErrorIs(t, transcript.Check(transcript.State{}, blank), transcript.ErrMalformedRow)
	require.ErrorIs(t, transcript.Check(transcript.State{}, unknown), transcript.ErrMalformedRow)

	st := transcript.Fold("c1", sequenced(t, changed))
	assert.Empty(t, st.Conversations(), "a marker is shown, not folded")
	assert.Equal(t, int64(1), st.Head())
}

func compaction(
	t *testing.T,
	kind,
	providerTurnID string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindMarker, "", transcript.Marker{Kind: kind, ProviderTurnID: providerTurnID})
}

func TestState_ACompactionIsOpenUntilItEnds(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t, compaction(t, transcript.MarkerCompactionStarted, "pt-1")))
	open, turn := st.Compaction()
	assert.True(t, open)
	assert.Equal(t, "pt-1", turn)

	st = transcript.Fold("c1", sequenced(t,
		compaction(t, transcript.MarkerCompactionStarted, "pt-1"), compaction(t, transcript.MarkerCompactionEnded, ""),
	))
	open, turn = st.Compaction()
	assert.False(t, open)
	assert.Equal(t, "pt-1", turn, "only its own turn's end disarms it")

	st = transcript.Fold("c1", sequenced(t,
		compaction(t, transcript.MarkerCompactionStarted, "pt-1"), compaction(t, transcript.MarkerCompactionEnded, "pt-1"),
	))
	_, turn = st.Compaction()
	assert.Empty(t, turn)
}

func TestState_AnOpenCompactionEndsBeforeARowItCannotOutlive(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t, started(t, "r1"), compaction(t, transcript.MarkerCompactionStarted, "pt-1")))
	scoped := row(t, transcript.KindTurnStarted, "T2", transcript.TurnStarted{ProviderTurnID: "pt-2"})
	scoped.Scope = "agent-1"
	cases := map[string]struct {
		next transcript.Row
		ends bool
	}{
		"its runner exits":       {exited(t, "r1", "stopped", 0), true},
		"another runner exits":   {exited(t, "r0", "stopped", 0), false},
		"a runner replaces it":   {started(t, "r2"), true},
		"another turn starts":    {row(t, transcript.KindTurnStarted, "T2", transcript.TurnStarted{ProviderTurnID: "pt-2"}), true},
		"an unnamed turn starts": {row(t, transcript.KindTurnStarted, "T2", transcript.TurnStarted{}), true},
		"its own turn starts":    {row(t, transcript.KindTurnStarted, "T1", transcript.TurnStarted{ProviderTurnID: "pt-1"}), false},
		"a subagent turn starts": {scoped, false},
		"a marker":               {compaction(t, transcript.MarkerCompactionStarted, ""), false},
	}
	for name, c := range cases {
		before, err := st.CompactionEndedBefore(c.next)
		require.NoError(t, err)
		assert.Equal(t, c.ends, len(before) == 1, name)
	}
}

func TestEndCompaction_EndsOnlyAnOpenOne(t *testing.T) {
	open := transcript.Fold("c1", sequenced(t, compaction(t, transcript.MarkerCompactionStarted, "")))

	rows, err := transcript.EndCompaction(open)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	body, err := transcript.DecodeBody[transcript.Marker](rows[0])
	require.NoError(t, err)
	assert.Equal(t, transcript.Marker{Kind: transcript.MarkerCompactionEnded}, body)

	none, err := transcript.EndCompaction(transcript.State{})
	require.NoError(t, err)
	assert.Empty(t, none)
}
