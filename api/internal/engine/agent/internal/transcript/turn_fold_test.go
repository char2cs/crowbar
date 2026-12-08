package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestReadsTurnsACrowbarPromptIsSaidOnceItsTurnStarts(t *testing.T) {
	b := &rowBook{t: t}
	b.add(ledger.KindUserMessage, "T1", "", ledger.UserMessage{
		RequestID: "req-1", Text: "do it", Origin: ledger.OriginCrowbar, Delivery: ledger.DeliveryRestart,
	})
	assert.Empty(t, b.turns())
	b.add(ledger.KindTurnEnded, "T1", "", ledger.TurnEnded{Status: "done", RunnerID: "run-1"})
	assert.Empty(t, b.turns())

	b.add(ledger.KindTurnStarted, "T1", "", ledger.TurnStarted{Provider: "p1", RunnerID: "run-1", SessionID: "s-1"})

	got := b.turns()
	require.Len(t, got, 1)
	assert.Equal(t, domain.LedgerTurn{
		ID: "req-1", Role: domain.TurnRoleUser, Provider: "p1", RunnerID: "run-1", SessionID: "s-1",
		Text: "do it", At: got[0].At,
	}, got[0])
}

func TestReadsTurnsAHarnessPromptKeepsItsRoleAndANoteIsCrowbars(t *testing.T) {
	b := &rowBook{t: t}
	b.add(ledger.KindUserMessage, "T1", "", ledger.UserMessage{Text: "a subagent handed back", Origin: ledger.OriginHarness})
	b.add(ledger.KindTurnStarted, "T1", "", ledger.TurnStarted{Provider: "p1"})
	b.add(ledger.KindUserMessage, "N1", "", ledger.UserMessage{Text: "switched", Origin: ledger.OriginNote})

	got := b.turns()

	require.Len(t, got, 2)
	assert.Equal(t, domain.TurnRoleHarness, got[0].Role)
	assert.Equal(t, "p1", got[0].Provider)
	assert.Equal(t, domain.TurnRoleUser, got[1].Role)
	assert.Equal(t, "crowbar", got[1].Provider)
}

func TestReadsTurnsAReplyWithNoStartIsItsRunnersProvider(t *testing.T) {
	b := &rowBook{t: t}
	b.add(ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{RunnerID: "run-1", Provider: "p1"})
	b.say("", "m1", "done thing")
	b.add(ledger.KindTurnEnded, "T1", "", ledger.TurnEnded{Status: "done", RunnerID: "run-1"})

	got := b.turns()

	require.Len(t, got, 1)
	assert.Equal(t, "p1", got[0].Provider)
	assert.Equal(t, "run-1", got[0].RunnerID)
}

func TestReadsTurnsAFailedTurnIsOneNotice(t *testing.T) {
	b := &rowBook{t: t}
	b.open("T1", "go")
	b.add(ledger.KindTurnFailed, "T1", "", ledger.TurnFailed{Reason: "rate_limited", Detail: "slow down"})
	b.add(ledger.KindTurnFailed, "T1", "", ledger.TurnFailed{Reason: "again"})
	b.open("T2", "go on")
	b.add(ledger.KindTurnFailed, "T2", "", ledger.TurnFailed{Reason: "rate_limited"})

	got := b.turns()

	require.Len(t, got, 4)
	assert.Equal(t, domain.TurnRoleNotice, got[1].Role)
	assert.Equal(t, "notice-T1", got[1].ID)
	assert.Equal(t, "p1", got[1].Provider)
	assert.Equal(t, "slow down", got[1].Text)
	assert.Equal(t, "rate_limited", got[3].Text)
}
