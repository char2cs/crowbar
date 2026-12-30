package fold_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestReadsTurnsACrowbarPromptIsSaidOnceItsTurnStarts(t *testing.T) {
	b := &RowBook{T: t}
	b.Add(modelledger.KindUserMessage, "T1", "", prompt.UserMessage{
		RequestID: "req-1", Text: "do it", Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryRestart,
	})
	assert.Empty(t, b.Turns())
	b.Add(modelledger.KindTurnEnded, "T1", "", ledgerturn.Ended{Status: "done", RunnerID: "run-1"})
	assert.Empty(t, b.Turns())

	b.Add(modelledger.KindTurnStarted, "T1", "", session.TurnStarted{Provider: "p1", RunnerID: "run-1", SessionID: "s-1"})

	got := b.Turns()
	require.Len(t, got, 1)
	assert.Equal(t, chat.LedgerTurn{
		ID: "req-1", Role: chat.TurnRoleUser, Provider: "p1", RunnerID: "run-1", SessionID: "s-1",
		Text: "do it", At: got[0].At, Author: background.AuthorPerson,
	}, got[0])
}

func TestReadsTurnsAHarnessPromptKeepsItsRoleAndANoteIsCrowbars(t *testing.T) {
	b := &RowBook{T: t}
	b.Add(modelledger.KindUserMessage, "T1", "", prompt.UserMessage{Text: "a subagent handed back", Origin: ledgerprompt.OriginHarness})
	b.Add(modelledger.KindTurnStarted, "T1", "", session.TurnStarted{Provider: "p1"})
	b.Add(modelledger.KindUserMessage, "N1", "", prompt.UserMessage{Text: "switched", Origin: ledgerprompt.OriginNote})

	got := b.Turns()

	require.Len(t, got, 2)
	assert.Equal(t, chat.TurnRoleHarness, got[0].Role)
	assert.Equal(t, "p1", got[0].Provider)
	assert.Equal(t, chat.TurnRoleUser, got[1].Role)
	assert.Equal(t, "crowbar", got[1].Provider)
}

func TestReadsTurnsAReplyWithNoStartIsItsRunnersProvider(t *testing.T) {
	b := &RowBook{T: t}
	b.Add(modelledger.KindRunnerStarted, "", "", runner.Started{RunnerID: "run-1", Provider: "p1"})
	b.Say("", "m1", "done thing")
	b.Add(modelledger.KindTurnEnded, "T1", "", ledgerturn.Ended{Status: "done", RunnerID: "run-1"})

	got := b.Turns()

	require.Len(t, got, 1)
	assert.Equal(t, "p1", got[0].Provider)
	assert.Equal(t, "run-1", got[0].RunnerID)
}

func TestReadsTurnsAFailedTurnIsOneNotice(t *testing.T) {
	b := &RowBook{T: t}
	b.Open("T1", "go")
	b.Add(modelledger.KindTurnFailed, "T1", "", session.TurnFailed{Reason: "rate_limited", Detail: "slow down"})
	b.Add(modelledger.KindTurnFailed, "T1", "", session.TurnFailed{Reason: "again"})
	b.Open("T2", "go on")
	b.Add(modelledger.KindTurnFailed, "T2", "", session.TurnFailed{Reason: "rate_limited"})

	got := b.Turns()

	require.Len(t, got, 4)
	assert.Equal(t, chat.TurnRoleNotice, got[1].Role)
	assert.Equal(t, "notice-T1", got[1].ID)
	assert.Equal(t, "p1", got[1].Provider)
	assert.Equal(t, "slow down", got[1].Text)
	assert.Equal(t, "rate_limited", got[3].Text)
}
