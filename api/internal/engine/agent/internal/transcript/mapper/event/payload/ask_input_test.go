package payload_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper"
)

func TestMap_AnElicitationCarriesWhatItSaid(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(canonical.Event{
		Kind:      canonical.HookElicitation,
		Interrupt: &canonical.InterruptEvent{Detail: "a server asks"},
	}, HooksSource())

	ask := BodyOf[session.Ask](t, rows[0])
	assert.Equal(t, "a server asks", ask.Detail)
	assert.Empty(t, ask.Kind, "offering no choice, it is no card")
}

const maxAskInput = 16 << 10

func TestMap_AnAskKeepsItsCallsInputUpToABound(
	t *testing.T,
) {
	small := `{"file_path":"a.go"}`
	big := `{"content":"` + strings.Repeat("é", maxAskInput) + `"}`
	for name, tc := range map[string]askInputCase{
		"small": {small, false}, "too big": {big, true},
		"escaped as HTML": {strings.Repeat("<", 20<<10), true}, "escaped by JSON": {strings.Repeat("\x01", 20<<10), true},
		"JSON its escapes grow past the bound": {`{"content":"` + strings.Repeat("<", 4<<10) + `"}`, true},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			assertAskInput(t, small, tc)
		})
	}
}

type askInputCase struct {
	input string
	cut   bool
}

func assertAskInput(
	t *testing.T,
	small string,
	tc askInputCase,
) {
	t.Helper()
	input, cut := tc.input, tc.cut
	c := LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(Permission(choice.Prompt{
		Kind: "tool_permission", ToolName: "Write", ToolTarget: "a.go", MCPServer: "echo", ToolInput: []byte(input),
	}), HooksSource())

	a := BodyOf[session.Ask](t, rows[0])
	assert.Equal(t, "a.go", a.ToolTarget)
	assert.Equal(t, "echo", a.MCPServer)
	assert.Equal(t, cut, a.ToolInputTruncated)
	if !cut {
		assert.JSONEq(t, small, string(a.ToolInput))
		return
	}
	var lead string
	require.NoError(t, json.Unmarshal(a.ToolInput, &lead), "a cut input is its leading text")
	assert.LessOrEqual(t, len(a.ToolInput), maxAskInput, "the bound is on the bytes kept")
	assert.NotEmpty(t, lead)
	assert.True(t, utf8.ValidString(lead), "never cut inside a character")
	assert.True(t, strings.HasPrefix(input, lead))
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
	s.Prompt = ingest.Prompt{Text: text, Origin: prompt.OriginProvider}
	c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1"}, s)
	turn, ok := c.St.RunningTurn()
	require.True(c.T, ok)
	return turn.ID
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

func ToolEvent(
	kind string,
	id string,
	name string,
) canonical.Event {
	return canonical.Event{Kind: kind, Tool: &tool.Event{ID: id, Name: name}}
}

func Permission(
	picked choice.Prompt,
) canonical.Event {
	return canonical.Event{Kind: canonical.HookPermission, Choice: &picked}
}
