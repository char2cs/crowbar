package marker_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func newRow[B any](
	t *testing.T,
	kind ledgerrow.Kind,
	turnID string,
	body B,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	return r
}

func compaction(
	t *testing.T,
	kind,
	providerTurnID string,
) ledgerrow.Row {
	t.Helper()
	return newRow(t, ledgerrow.KindMarker, "", ledgermarker.Marker{Kind: kind, ProviderTurnID: providerTurnID})
}

func TestCompaction_IsOpenUntilItEnds(t *testing.T) {
	var c ledgermarker.Compaction
	c.Apply(compaction(t, ledgermarker.CompactionStarted, "pt-1"), "r1")
	open, turn := c.Open()
	assert.True(t, open)
	assert.Equal(t, "pt-1", turn)

	c.Apply(compaction(t, ledgermarker.CompactionEnded, ""), "r1")
	open, turn = c.Open()
	assert.False(t, open)
	assert.Equal(t, "pt-1", turn, "only its own turn's end disarms it")

	c.Apply(compaction(t, ledgermarker.CompactionStarted, "pt-1"), "r1")
	c.Apply(compaction(t, ledgermarker.CompactionEnded, "pt-1"), "r1")
	_, turn = c.Open()
	assert.Empty(t, turn)
}

func TestCompaction_InNamesTheTurnItStartedIn(t *testing.T) {
	var c ledgermarker.Compaction
	started := compaction(t, ledgermarker.CompactionStarted, "pt-1")
	started.TurnID = "T1"
	c.Apply(started, "r1")

	assert.True(t, c.In("T1"))
	assert.False(t, c.In("T2"))
	assert.False(t, c.In(""))
}

func TestCompaction_KeepsTheDetailItStartedWith(t *testing.T) {
	var c ledgermarker.Compaction

	c.Apply(newRow(t, ledgerrow.KindMarker, "", ledgermarker.Marker{Kind: ledgermarker.CompactionStarted, Detail: "manual"}), "r1")

	assert.Equal(t, "manual", c.Detail())
}

func TestCompaction_OutlivedByARowItCannotOutlive(t *testing.T) {
	var c ledgermarker.Compaction
	c.Apply(compaction(t, ledgermarker.CompactionStarted, "pt-1"), "r1")
	scoped := newRow(t, ledgerrow.KindTurnStarted, "T2", ledgerturn.Started{ProviderTurnID: "pt-2"})
	scoped.Scope = "agent-1"
	exit := func(runnerID string) ledgerrow.Row {
		return newRow(t, ledgerrow.KindRunnerExited, "", runner.Exited{RunnerID: runnerID, Reason: "stopped"})
	}
	cases := map[string]struct {
		next ledgerrow.Row
		ends bool
	}{
		"its runner exits":       {exit("r1"), true},
		"another runner exits":   {exit("r0"), false},
		"a runner replaces it":   {newRow(t, ledgerrow.KindRunnerStarted, "", runner.Started{RunnerID: "r2"}), true},
		"another turn starts":    {newRow(t, ledgerrow.KindTurnStarted, "T2", ledgerturn.Started{ProviderTurnID: "pt-2"}), true},
		"an unnamed turn starts": {newRow(t, ledgerrow.KindTurnStarted, "T2", ledgerturn.Started{}), true},
		"its own turn starts":    {newRow(t, ledgerrow.KindTurnStarted, "T1", ledgerturn.Started{ProviderTurnID: "pt-1"}), false},
		"a subagent turn starts": {scoped, false},
		"a marker":               {compaction(t, ledgermarker.CompactionStarted, ""), false},
	}
	for name, tc := range cases {
		assert.Equal(t, tc.ends, c.OutlivedBy(tc.next), name)
	}
}
