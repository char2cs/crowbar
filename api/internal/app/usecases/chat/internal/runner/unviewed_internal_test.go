package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func watchedRunner(t *testing.T, running bool) *Runners {
	t.Helper()
	rs := retiring(t, &Runners{
		apiConns:   newAPIConnRegistry(),
		attached:   newAttachRegistry(),
		ws:         stubWorkspaceForInterrupt{crowbarHome: t.TempDir()},
		agents:     stubAgentsForInterrupt{},
		parks:      newParks(),
		turns:      noopTurns{},
		term:       &fakeTermForAttach{},
		background: newBackgroundWork(),
		unviewed:   newUnviewedChats(),
	})
	runnerStarted(t, rs, running)
	return rs
}

func endTurn(t *testing.T, rs *Runners) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindTurnEnded, "T-1", "", ledger.TurnEnded{
		Status: string(ledger.TurnStatusDone), RunnerID: "runner-1",
	})
	require.NoError(t, err)
	_, st, err := rs.ledger.Append(t.Context(), "chat-1", row)
	require.NoError(t, err)
	rs.LedgerChanged("chat-1", st)
	rs.background.wg.Wait()
}

func TestUnviewed_EndsAnIdleAgent(t *testing.T) {
	rs := watchedRunner(t, false)

	rs.Unviewed(t.Context(), "chat-1")
	rs.background.wg.Wait()

	assert.Equal(t, domain.AgentExitUnviewed, retiredAs(t, rs))
}

func TestUnviewed_KeepsAWorkingAgentUntilItsTurnEnds(t *testing.T) {
	rs := watchedRunner(t, true)

	rs.Unviewed(t.Context(), "chat-1")
	rs.background.wg.Wait()
	require.Empty(t, retiredAs(t, rs), "a working agent runs on with nobody watching")

	endTurn(t, rs)
	assert.Equal(t, domain.AgentExitUnviewed, retiredAs(t, rs))
}

func TestUnviewed_AReturningViewerKeepsTheAgent(t *testing.T) {
	rs := watchedRunner(t, true)

	rs.Unviewed(t.Context(), "chat-1")
	rs.Viewed("chat-1")
	endTurn(t, rs)

	assert.Empty(t, retiredAs(t, rs))
}

func TestUnviewed_ANeverWatchedAgentOutlivesItsTurn(t *testing.T) {
	rs := watchedRunner(t, true)

	endTurn(t, rs)

	assert.Empty(t, retiredAs(t, rs))
}
