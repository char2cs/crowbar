package stop_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper"
)

func TestMap_AFailureKeepsItsReasonAndItsReply(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")

	rows, fx := c.Mapped(canonical.Event{
		Kind: canonical.HookTurnFailed, Message: "I could not",
		Failure: &turn.Failure{Reason: "usage_limit", Detail: "out of credit", Kind: "limit"},
	}, HooksSource())

	require.Equal(t, []modelledger.Kind{ledgerrow.KindAssistantText, modelledger.KindTurnFailed}, Kinds(rows))
	assert.Equal(t, "I could not", BodyOf[message.AssistantText](t, rows[0]).Text)
	failed := BodyOf[session.TurnFailed](t, rows[1])
	assert.Equal(t, "usage_limit", failed.Reason)
	assert.Equal(t, "out of credit", failed.Detail)
	assert.Equal(t, "limit", failed.Kind)
	assert.NotEmpty(t, fx.Ended)

	c2 := LiveChatRows(t)
	c2.Typed("go")
	rows, _ = c2.Mapped(canonical.Event{Kind: canonical.HookTurnFailed, Message: "boom"}, HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindTurnFailed}, Kinds(rows), "with no detail, the message is the detail")
	assert.Equal(t, session.TurnFailed{Reason: ledgerturn.ReasonTurnFailed, Detail: "boom"}, BodyOf[session.TurnFailed](t, rows[0]))
}

func TestMap_AFailureWithNothingRunningSettlesTheCarriedPrompts(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Commit(CrowbarPrompt(t, "req-2", "hello", prompt.DeliveryRestart))
	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnFailed, TurnID: "p-1", Message: "401"}, HooksSource())
	require.Equal(t, []modelledger.Kind{modelledger.KindTurnFailed, ledgerrow.KindPromptSettled}, Kinds(rows))
	assert.Equal(t, ledgerturn.ReasonTurnFailed, BodyOf[ledgerprompt.Settled](t, rows[1]).Reason)

	late := LiveChatRows(t)
	late.Typed("go")
	late.Mapped(canonical.Event{Kind: canonical.HookTurnStop}, HooksSource())
	late.Commit(CrowbarPrompt(t, "req-3", "next", prompt.DeliveryRestart))
	rows, _ = late.Mapped(canonical.Event{Kind: canonical.HookTurnFailed, Message: "late"}, HooksSource())
	assert.Equal(t, []modelledger.Kind{modelledger.KindTurnFailed}, Kinds(rows))
}

const (
	TestChat   = "chat-1"
	TestRunner = "run-1"
)

func At0() time.Time {
	return time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
}

type ChatRows struct {
	T  *testing.T
	St modelledger.State
}

func NewChatRows(
	t *testing.T,
	rows ...modelledger.Row,
) (
	c *ChatRows,
) {
	t.Helper()
	c = &ChatRows{T: t, St: ledger.Fold(TestChat, nil)}
	c.Commit(rows...)
	return c
}

func LiveChatRows(
	t *testing.T,
) *ChatRows {
	t.Helper()
	return NewChatRows(t, Row(t, modelledger.KindRunnerStarted, "", "", runner.Started{RunnerID: "run-1", Provider: "p1"}))
}

func (c *ChatRows) Commit(
	rows ...modelledger.Row,
) {
	for _, r := range rows {
		r.ChatID, r.Seq = TestChat, c.St.Head()+1
		r.At = At0().Add(time.Duration(r.Seq) * time.Second)
		c.St.Apply(r)
	}
}

func (c *ChatRows) Mapped(
	ev canonical.Event,
	src ingest.Source,
) (
	[]modelledger.Row,
	ingest.Effects,
) {
	c.T.Helper()
	rows, fx, err := mapper.Map(c.St, ev, src, ingest.Refs{})
	require.NoError(c.T, err)
	c.Commit(rows...)
	return rows, fx
}

func (c *ChatRows) Typed(
	text string,
) string {
	c.T.Helper()
	s := HooksSource()
	s.Prompt = ingest.Prompt{Text: text, Origin: ledgerprompt.OriginProvider}
	c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1"}, s)
	endedTurn, ok := c.St.RunningTurn()
	require.True(c.T, ok)
	return endedTurn.ID
}

func HooksSource() ingest.Source {
	return ingest.Source{RunnerID: "run-1", Provider: "p1", Held: true, Answerable: true, Channel: model.ChannelHooks}
}

func Row[B any](
	t *testing.T,
	kind modelledger.Kind,
	turnID string,
	scope string,
	body B,
) modelledger.Row {
	t.Helper()
	r, err := modelledger.NewRow(kind, turnID, scope, body)
	require.NoError(t, err)
	return r
}

func Kinds(
	rows []modelledger.Row,
) (
	out []modelledger.Kind,
) {
	out = make([]modelledger.Kind, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Kind)
	}
	return out
}

func BodyOf[B any](
	t *testing.T,
	r modelledger.Row,
) (
	body B,
) {
	t.Helper()
	body, err := modelledger.DecodeBody[B](r)
	require.NoError(t, err)
	return body
}

func CrowbarPrompt(
	t *testing.T,
	requestID string,
	text string,
	delivery string,
) modelledger.Row {
	t.Helper()
	return Row(t, modelledger.KindUserMessage, "T-"+requestID, "", prompt.UserMessage{
		RequestID: requestID, Text: text, Origin: prompt.OriginCrowbar, Delivery: delivery, RunnerID: "run-1",
	})
}

func Permission(
	choice modelchoice.Prompt,
) canonical.Event {
	return canonical.Event{Kind: canonical.HookPermission, Choice: &choice}
}
