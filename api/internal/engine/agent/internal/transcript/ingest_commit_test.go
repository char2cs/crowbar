package transcript_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/desk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
)

func TestIngestCommit_APromptOpensATurnAndTitlesTheChat(
	t *testing.T,
) {
	f := NewIngestFixture(t)

	_, _, err := f.Dispatch(t, canonical.Event{Kind: canonical.HookUserPrompt, Message: "\n  fix the build\nplease"})

	require.NoError(t, err)
	turn, running := f.State(t).RunningTurn()
	require.True(t, running)
	assert.Equal(t, TestRunner, turn.RunnerID)
	assert.Equal(t, []string{"fix the build"}, f.Titles.Titles, "a title the chat's words derive, best-effort")
}

func TestIngestCommit_ATitleThatCannotBeSetDoesNotFailTheHook(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Titles.Err = errors.New("titles are not kept here")

	_, _, err := f.Dispatch(t, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})

	require.NoError(t, err)
	assert.Equal(t, []string{"go"}, f.Titles.Titles)
}

func TestIngestCommit_AnEndOnAnEndingRunnerIsRecordedUnheld(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})
	f.Turns.Ending = true

	_, _, err := f.Dispatch(t, canonical.Event{Kind: canonical.HookTurnStop, Message: "done"})

	require.NoError(t, err)
	_, running := f.State(t).RunningTurn()
	assert.False(t, running)
}

func TestIngestCommit_APromptOfAnEndingRunnerOpensNoTurn(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Turns.Ending = true

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})

	_, running := f.State(t).RunningTurn()
	assert.False(t, running)
}

func TestIngestCommit_AnEventUnderATurnTheChatNeverHadOpensItOnlyWhereTheDescriptorSaysSo(
	t *testing.T,
) {
	for name, opens := range map[string]bool{"a descriptor that names it": true, "one that does not": false} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := NewIngestFixture(t)
			f.Agent.Opens["tool_pre"] = opens

			f.DispatchOn(t, model.ChannelHooks, withTurn(ToolEvent(canonical.HookToolPre, "t1", "Bash"), "pt-9"))

			_, running := f.State(t).RunningTurn()
			assert.Equal(t, opens, running)
		})
	}
}

func withTurn(
	ev canonical.Event,
	turnID string,
) canonical.Event {
	ev.TurnID = turnID
	return ev
}

func TestIngestCommit_AStreamedDeltaIsPublishedAndForgottenWhenTheTurnEnds(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks,
		canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		Delta(canonical.HookMessageDelta, "m1", "hel"),
	)
	require.Len(t, f.Frames.Deltas, 1)
	assert.Equal(t, "hel", f.Frames.Deltas[0].Text)
	assert.Len(t, f.Ingest.Snapshot(TestChat, f.State(t)), 1)

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1"})

	assert.Empty(t, f.Ingest.Snapshot(TestChat, f.State(t)))
	assert.Equal(t, []string{"hel"}, said(f.Rows()), "what streamed and was never completed is kept at the end")
}

func TestIngestPrepare_AnInjectedEchoSaysNothing(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Prefixes = InjectedPrefixes{Prefix: "handoff blob"}
	f.Build()

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "handoff blob"})

	assert.Equal(t, []modelledger.Kind{modelledger.KindRunnerStarted, modelledger.KindTurnStarted}, Kinds(f.Rows()))
	assert.Empty(t, f.Titles.Titles)
}

func TestIngestPrepare_AnInjectedPrefixIsStrippedFromWhatIsLeft(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Prefixes = InjectedPrefixes{Prefix: "context: "}
	f.Build()

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "context: fix it"})

	message := BodyOf[prompt.UserMessage](t, f.Rows()[1])
	assert.Equal(t, "fix it", message.Text)
	assert.Equal(t, ledgerprompt.OriginProvider, message.Origin)
}

func TestIngestPrepare_APromptTheHarnessInjectedIsHarnessNotUser(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.Injected = func(
		text string,
	) bool {
		return strings.HasPrefix(text, "<harness>")
	}

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "<harness> note"})

	assert.Equal(t, ledgerprompt.OriginHarness, BodyOf[prompt.UserMessage](t, f.Rows()[1]).Origin)
	assert.Empty(t, f.Titles.Titles, "only the user's words title a chat")
}

func TestIngestPrepare_APromptsAttachmentRefsAreRestoredWhenTheyCanBe(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		Refs FakeRefs
		want string
	}{
		"restored":         {FakeRefs{Suffix: " +ref"}, "go +ref"},
		"restore not able": {FakeRefs{Err: errors.New("no home")}, "go"},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := NewIngestFixture(t)
			f.Refs = tc.Refs
			f.Build()

			f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})

			assert.Equal(t, tc.want, BodyOf[prompt.UserMessage](t, f.Rows()[1]).Text)
		})
	}
}

func raiseAsk(
	t *testing.T,
	f *IngestFixture,
	raw []byte,
	channel model.Channel,
) (
	held answerport.Waiter,
) {
	t.Helper()
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})
	return deliverAsk(t, f, raw, channel)
}

func deliverAsk(
	t *testing.T,
	f *IngestFixture,
	raw []byte,
	channel model.Channel,
) (
	held answerport.Waiter,
) {
	t.Helper()
	_, held, err := f.DispatchRaw(t, canonical.Event{
		Kind:   canonical.HookPermission,
		Choice: &choice.Prompt{Kind: "tool_permission", ToolName: "Bash", ToolInput: raw},
	}, raw, channel)
	require.NoError(t, err)
	return held
}

func TestIngestPrepare_AHeldAskIsParkedOnTheDesk(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.Capable = true
	f.Agent.Capability = answer.Capability{Keys: []string{"allow", "deny"}}

	waiter := raiseAsk(t, f, []byte(`{}`), model.ChannelHooks)

	require.NotNil(t, waiter)
	require.Len(t, f.Answers.Prompts, 1)
	held := f.Answers.Prompts[0]
	assert.Equal(t, f.State(t).PendingAsks()[0].AskID, held.ChoiceID)
	assert.Equal(t, TestRunner, held.RunnerID)
	assert.Equal(t, canonical.HookPermission, held.Event)
	assert.Equal(t, f.Agent.Capability, held.Keys)
}

func TestIngestCommit_AnAskIsAnswerableAsSoonAsItIsPublished(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.Capable = true
	answers := desk.NewDesk(f.Ledger, desk.Clock{Now: time.Now, After: time.After})
	f.Desk = answers
	f.Build()
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})
	var answered []error
	f.Ledger.Published = func(state modelledger.State) {
		f.Ledger.Published = nil
		for _, pending := range state.PendingAsks() {
			answered = append(answered, answers.Answer(t.Context(), TestChat, pending.AskID, []byte("ok"), nil))
		}
	}

	_, held, err := f.DispatchRaw(t, canonical.Event{
		Kind:   canonical.HookPermission,
		Choice: &choice.Prompt{Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(`{}`)},
	}, []byte(`{}`), model.ChannelHooks)

	require.NoError(t, err)
	require.NotNil(t, held)
	require.Len(t, answered, 1)
	require.NoError(t, answered[0])
}

func TestRegression_AnAskDeliveredTwiceIsAnsweredOnTheDeliveryThatStillWaits(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.Capable = true
	answers := desk.NewDesk(f.Ledger, desk.Clock{Now: time.Now, After: time.After})
	f.Desk = answers
	f.Build()
	first := raiseAsk(t, f, []byte(`{}`), model.ChannelHooks)
	second := deliverAsk(t, f, []byte(`{}`), model.ChannelHooks)
	pending := f.State(t).PendingAsks()
	require.Len(t, pending, 1)
	gone, leave := context.WithCancel(t.Context())
	leave()

	_, _ = first.Await(gone)

	require.NoError(t, answers.Answer(t.Context(), TestChat, pending[0].AskID, []byte("ok"), nil))
	stdout, err := second.Await(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "ok", string(stdout))
}

func TestIngestCommit_AnAskThatCouldNotBeWrittenIsNotLeftHeld(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.Capable = true
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})
	f.Ledger.CommitErr = errors.New("disk full")

	_, held, err := f.DispatchRaw(t, canonical.Event{
		Kind:   canonical.HookPermission,
		Choice: &choice.Prompt{Kind: "tool_permission", ToolName: "Bash", ToolInput: []byte(`{}`)},
	}, []byte(`{}`), model.ChannelHooks)

	require.ErrorIs(t, err, f.Ledger.CommitErr)
	assert.Nil(t, held)
	assert.Empty(t, f.Answers.Prompts)
}

func TestIngestPrepare_AnAskThatCannotBeAnsweredIsNeverParked(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		Capable bool
		Showing bool
	}{
		"a descriptor that cannot answer it": {false, false},
		"the native view is showing":         {true, true},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := NewIngestFixture(t)
			f.Agent.Capable = tc.Capable
			f.Surface.Showing = tc.Showing

			waiter := raiseAsk(t, f, []byte(`{}`), model.ChannelHooks)

			assert.Nil(t, waiter)
			assert.Empty(t, f.Answers.Prompts)
			require.Len(t, f.State(t).PendingAsks(), 1)
			assert.False(t, f.State(t).PendingAsks()[0].Answerable)
		})
	}
}

func TestIngestPrepare_AnOversizeAPIAskIsRecordedRefusedNotLeftPending(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.Capable = true
	raw := []byte(`{"command":"` + strings.Repeat("x", answerport.MaxAnswerPayload) + `"}`)

	waiter := raiseAsk(t, f, raw, model.ChannelAPI)

	assert.Nil(t, waiter, "nothing holds it")
	assert.Empty(t, f.State(t).PendingAsks(), "no card waits on an answer its CLI was refused")
	rows := f.Rows()
	require.Equal(t, []modelledger.Kind{modelledger.KindAsk, modelledger.KindAskResolved}, Kinds(rows[len(rows)-2:]))
	assert.Equal(t, ledgerask.ResolutionRefused, BodyOf[session.AskResolved](t, rows[len(rows)-1]).Resolution)
	assert.True(t, BodyOf[session.Ask](t, rows[len(rows)-2]).ToolInputTruncated, "its input is cut, not dropped")
}

func TestIngestPrepare_ATurnStopRecordsWhatWasStreamedOnlyWhenTheProviderEndsAtAnAction(
	t *testing.T,
) {
	for name, endsAtAction := range map[string]bool{"ending at an action": true, "not": false} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := NewIngestFixture(t)
			f.Agent.EndsAtAction = endsAtAction
			f.DispatchOn(t, model.ChannelHooks,
				canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1", Message: "go"},
				Answer("a1", "before the call"),
				ToolEvent(canonical.HookToolPre, "t1", "Bash"),
			)

			assert.Equal(t, endsAtAction, len(said(f.Rows())) == 1)
		})
	}
}

func TestIngestPrepare_ACompactionIsMarkedWithItsCommandOnTheTurnStop(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.CompactText = " /compact "
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1", Message: "go"})

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookCompactPre, TurnID: "pt-1"})

	rows := f.Rows()
	assert.Equal(t, session.MarkerCompactionStarted, BodyOf[session.Marker](t, rows[len(rows)-1]).Kind)
}

type ScriptedParser struct {
	Parsed canonical.Event
	Err    error
}

func (p ScriptedParser) ParseHook(
	string,
	[]byte,
	model.Channel,
) (
	canonical.Event,
	error,
) {
	return p.Parsed, p.Err
}

func ContainsReason(
	reasons []string,
	reason string,
) bool {
	for _, candidate := range reasons {
		if candidate == reason {
			return true
		}
	}
	return false
}

const (
	TestChat   = "chat-1"
	TestRunner = "run-1"
)

func BindMain(
	t *testing.T,
	f *IngestFixture,
) {
	t.Helper()
	bound, err := runner.Announce(f.State(t), TestProvider, "main", "", "", nil)
	require.NoError(t, err)
	_, _, err = f.Ledger.Append(t.Context(), TestChat, bound...)
	require.NoError(t, err)
}

func (f *IngestFixture) DispatchRaw(
	t *testing.T,
	ev canonical.Event,
	raw []byte,
	channel model.Channel,
) (
	[]byte,
	answerport.Waiter,
	error,
) {
	t.Helper()
	return f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(), ev, raw, channel)
}

func ToolPre(
	kind string,
	target string,
	cwd string,
) canonical.Event {
	return canonical.Event{
		Kind: canonical.HookToolPre,
		Tool: &tool.Event{Kind: kind, Target: target, Cwd: cwd},
	}
}

func ApiChild(
	t *testing.T,
) (
	f *IngestFixture,
) {
	t.Helper()
	f = NewIngestFixture(t)
	BindMain(t, f)
	f.Api(t, canonical.Event{Kind: canonical.HookUserPrompt, SessionID: "main", Message: "delegate", TurnID: "pt-1"})
	f.Api(t, SpawnOn(canonical.HookToolPre, ""))
	return f
}

func (f *IngestFixture) Api(
	t *testing.T,
	ev canonical.Event,
) {
	t.Helper()
	f.DispatchOn(t, model.ChannelAPI, ev)
}

func SpawnOn(
	kind string,
	scope string,
) canonical.Event {
	ev := SpawnCall(kind, scope)
	ev.SessionID = "main"
	return ev
}

func ChildTool(
	id string,
) canonical.Event {
	return canonical.Event{
		Kind: canonical.HookToolPre, SessionID: "child", Tool: &tool.Event{ID: id, Name: "Bash"},
	}
}

func (f *IngestFixture) UnclaimedCount(
	t *testing.T,
) int {
	t.Helper()
	n, err := f.Ledger.DeadLetterCount(t.Context(), "unclaimed_scope")
	require.NoError(t, err)
	return n
}

func ChildToolIDs(
	t *testing.T,
	f *IngestFixture,
) (
	ids []string,
) {
	t.Helper()
	for _, r := range f.Rows() {
		if r.Kind == modelledger.KindToolCall && r.Scope == "child" {
			ids = append(ids, BodyOf[session.ToolCall](t, r).ToolID)
		}
	}
	return ids
}

const (
	TestWorktree  = "/work/tree"
	fixtureRunner = "run-1"
	TestProvider  = "p1"
)

type chatLedger struct {
	mu      sync.Mutex
	Chats   map[string]*modelledger.State
	Rows    map[string][]modelledger.Row
	letters []deadletter.Letter

	Published func(state modelledger.State)
	CommitErr error
}

func newChatLedger() *chatLedger {
	return &chatLedger{Chats: map[string]*modelledger.State{}, Rows: map[string][]modelledger.Row{}}
}

func (m *chatLedger) stateOf(
	chatID string,
) *modelledger.State {
	st, ok := m.Chats[chatID]
	if !ok {
		fresh := ledger.Fold(chatID, nil)
		st = &fresh
		m.Chats[chatID] = st
	}
	return st
}

func (m *chatLedger) Do(
	_ context.Context,
	chatID string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	committed, state, err := m.decideAndCommit(chatID, decide)
	published := err == nil && len(committed) > 0
	if published && m.Published != nil {
		m.Published(state)
	}
	return committed, state, err
}

func (m *chatLedger) decideAndCommit(
	chatID string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.stateOf(chatID)
	rows, err := decide(st.Clone())
	if err != nil {
		return nil, st.Clone(), err
	}
	if m.CommitErr != nil {
		return nil, st.Clone(), m.CommitErr
	}
	committed, state := m.Commit(chatID, rows)
	return committed, state, nil
}

func (m *chatLedger) Append(
	_ context.Context,
	chatID string,
	rows ...modelledger.Row,
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	committed, state := m.Commit(chatID, rows)
	return committed, state, nil
}

func (m *chatLedger) Commit(
	chatID string,
	rows []modelledger.Row,
) (
	[]modelledger.Row,
	modelledger.State,
) {
	st := m.stateOf(chatID)
	for i := range rows {
		rows[i].ChatID, rows[i].Seq = chatID, st.Head()+1
		rows[i].At = At0().Add(time.Duration(rows[i].Seq) * time.Second)
		st.Apply(rows[i])
	}
	m.Rows[chatID] = append(m.Rows[chatID], rows...)
	return rows, st.Clone()
}

func (m *chatLedger) State(
	_ context.Context,
	chatID string,
) (
	modelledger.State,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stateOf(chatID).Clone(), nil
}

func (m *chatLedger) DeadLetter(
	_ context.Context,
	letter deadletter.Letter,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.letters = append(m.letters, letter)
	return nil
}

func (m *chatLedger) DeadLetterCount(
	_ context.Context,
	reasons ...string,
) (
	n int,
	err error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, letter := range m.letters {
		if ContainsReason(reasons, letter.Reason) {
			n++
		}
	}
	return n, nil
}

type scriptedAgent struct {
	persists          string
	EndsAtAction      bool
	Opens             map[string]bool
	Surfaces          map[string][]string
	command           func(string) bool
	Injected          func(string) bool
	sigils            []string
	escape            string
	Capability        answer.Capability
	Capable           bool
	Denial            string
	Denies            bool
	Rendered          []byte
	renderErr         error
	CompactText       string
	RecordedTelemetry telemetry.Telemetry
	TelemetryErr      error
}

func (a *scriptedAgent) Bundle() port.HookAgent {
	return port.HookAgent{Parser: ScriptedParser{}, Telemetry: a, Answers: a, Prompts: a, Turns: a, Routing: a}
}

func (a *scriptedAgent) ParseTelemetry(
	[]byte,
	time.Time,
	model.Channel,
) (
	telemetry.Telemetry,
	error,
) {
	return a.RecordedTelemetry, a.TelemetryErr
}

func (a *scriptedAgent) AnswerCapability(
	string,
) (
	answer.Capability,
	bool,
) {
	return a.Capability, a.Capable
}

func (a *scriptedAgent) RenderAnswer(
	string,
	[]byte,
	answer.Decision,
) (
	[]byte,
	error,
) {
	return a.Rendered, a.renderErr
}

func (a *scriptedAgent) ToolDenial(
	string,
) (
	string,
	bool,
) {
	return a.Denial, a.Denies
}

func (a *scriptedAgent) PromptIsCommand(
	text string,
) bool {
	return a.command != nil && a.command(text)
}

func (a *scriptedAgent) PromptLeadingSigils() (
	[]string,
	string,
) {
	return a.sigils, a.escape
}

func (a *scriptedAgent) MatchInjectedPrompt(
	text string,
) bool {
	return a.Injected != nil && a.Injected(text)
}

func (a *scriptedAgent) SessionPersists() string {
	return a.persists
}

func (a *scriptedAgent) AnswerEndsAtAction() bool {
	return a.EndsAtAction
}

func (a *scriptedAgent) OpensTurn(
	kind string,
) bool {
	return a.Opens[kind]
}

func (a *scriptedAgent) EventSurfaces(
	kind string,
) []string {
	return a.Surfaces[kind]
}

func (a *scriptedAgent) OutboundCall(
	string,
	map[string]string,
) (
	string,
	map[string]string,
	bool,
) {
	if a.CompactText == "" {
		return "", nil, false
	}
	return "prompt", map[string]string{"text": a.CompactText}, true
}

type FakeThreads struct {
	StubbedPresent map[string]bool
	Err            error
}

func (f FakeThreads) Present(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	return f.StubbedPresent[threadID], f.Err
}

type FakeDirs struct {
	cwd string
	Err error
}

func (f FakeDirs) Cwd(
	context.Context,
	string,
) (
	string,
	error,
) {
	return f.cwd, f.Err
}

type blobShelf struct {
	mu   sync.Mutex
	data map[string][]byte
}

func (b *blobShelf) Put(
	data []byte,
) (
	string,
	error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	ref := "blob-" + string(rune('a'+len(b.data)))
	b.data[ref] = data
	return ref, nil
}

func (b *blobShelf) Get(
	ref string,
) (
	[]byte,
	error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	data, ok := b.data[ref]
	if !ok {
		return nil, errors.New("no such blob")
	}
	return data, nil
}

type namingCounter struct {
	Opened   int
	Released int
}

func (n *namingCounter) Naming() func() {
	n.Opened++
	return func() {
		n.Released++
	}
}

type heldAnswers struct {
	Prompts []answerport.Prompt
}

type parkedDelivery struct {
	answerport.Waiter
	desk   *heldAnswers
	before []answerport.Prompt
}

func (parkedDelivery) Keep() {}

func (d parkedDelivery) Withdraw() {
	d.desk.Prompts = d.before
}

func (h *heldAnswers) Hold(
	sentPrompt answerport.Prompt,
) (
	delivery answerport.Delivery,
) {
	delivery = parkedDelivery{desk: h, before: h.Prompts}
	h.Prompts = append(h.Prompts, sentPrompt)
	return delivery
}

type memoryTelemetry struct {
	reports map[string]telemetry.Telemetry
	Gone    []string
}

func (m *memoryTelemetry) Set(
	_ context.Context,
	chatID string,
	report telemetry.Telemetry,
) {
	m.reports[chatID] = report
}

func (m *memoryTelemetry) Get(
	chatID string,
) (
	telemetry.Telemetry,
	bool,
) {
	report, ok := m.reports[chatID]
	return report, ok
}

func (m *memoryTelemetry) Forget(
	_ context.Context,
	chatID string,
) {
	delete(m.reports, chatID)
	m.Gone = append(m.Gone, chatID)
}

type recordedTitles struct {
	Titles []string
	Err    error
}

func (r *recordedTitles) RenameThread(
	_ context.Context,
	_ string,
	title string,
	_ string,
) error {
	r.Titles = append(r.Titles, title)
	return r.Err
}

type frameSpy struct {
	Deltas []session.FeedDelta
}

func (f *frameSpy) FeedDelta(
	_ string,
	delta session.FeedDelta,
) {
	f.Deltas = append(f.Deltas, delta)
}

type plainSigils struct{}

func (plainSigils) Strip(
	_ []string,
	_ string,
	_ string,
	text string,
) string {
	return text
}

type FakeRefs struct {
	Suffix string
	Err    error
}

func (f FakeRefs) RestoreDurableRefs(
	_ context.Context,
	_ string,
	text string,
) (
	string,
	error,
) {
	if f.Err != nil {
		return "", f.Err
	}
	return text + f.Suffix, nil
}

type InjectedPrefixes struct {
	Prefix string
}

func (i InjectedPrefixes) ConsumeInjectedPrefix(
	_ string,
	text string,
) (
	remainder string,
	found bool,
) {
	if i.Prefix == "" || !strings.HasPrefix(text, i.Prefix) {
		return text, false
	}
	return text[len(i.Prefix):], true
}

type recorderTurns struct {
	Ending  bool
	Started []canonical.Event
}

func (r *recorderTurns) TurnRunner(
	_ string,
	open func(model.Runner) error,
) (
	bool,
	error,
) {
	if r.Ending {
		return false, nil
	}
	return true, open(model.Runner{})
}

func (r *recorderTurns) HandleSessionStart(
	_ context.Context,
	_ model.Runner,
	ev canonical.Event,
) error {
	r.Started = append(r.Started, ev)
	return nil
}

type surfaceSpy struct {
	Showing bool
}

func (s *surfaceSpy) ShowingNativeView(
	string,
) bool {
	return s.Showing
}

type IngestFixture struct {
	Ingest            Ingested
	Ledger            *chatLedger
	Agent             *scriptedAgent
	Runner            model.Runner
	Turns             *recorderTurns
	Titles            *recordedTitles
	Frames            *frameSpy
	Answers           *heldAnswers
	RecordedTelemetry *memoryTelemetry
	Surface           *surfaceSpy
	Blobs             *blobShelf
	Naming            *namingCounter
	Threads           FakeThreads
	Refs              FakeRefs
	Prefixes          InjectedPrefixes
	Dirs              FakeDirs
	Desk              answerport.Desk
}

func NewIngestFixture(
	t *testing.T,
) (
	f *IngestFixture,
) {
	t.Helper()
	f = &IngestFixture{
		Ledger:            newChatLedger(),
		Agent:             &scriptedAgent{persists: "disk", Opens: map[string]bool{}, Surfaces: map[string][]string{}},
		Runner:            model.Runner{ID: fixtureRunner, ProviderID: TestProvider, CurrentChatID: TestChat},
		Turns:             &recorderTurns{},
		Titles:            &recordedTitles{},
		Frames:            &frameSpy{},
		Answers:           &heldAnswers{},
		RecordedTelemetry: &memoryTelemetry{reports: map[string]telemetry.Telemetry{}},
		Surface:           &surfaceSpy{},
		Blobs:             &blobShelf{data: map[string][]byte{}},
		Naming:            &namingCounter{},
		Threads:           FakeThreads{StubbedPresent: map[string]bool{TestChat: true}},
		Dirs:              FakeDirs{cwd: TestWorktree},
	}
	f.Build()
	_, _, err := f.Ledger.Append(t.Context(), TestChat,
		Row(t, modelledger.KindRunnerStarted, "", "", runner.Started{RunnerID: fixtureRunner, Provider: TestProvider}))
	require.NoError(t, err)
	return f
}

func (f *IngestFixture) Build() {
	var answers answerport.Desk = f.Answers
	if f.Desk != nil {
		answers = f.Desk
	}
	turns, exiting, watching, committing := transcript.NewIngest(transcript.Deps{
		Threads: f.Threads, Dirs: f.Dirs, Ledger: f.Ledger, DeadLetters: f.Ledger,
		Payloads: payload.NewStore(f.Blobs), Naming: f.Naming, Telemetry: f.RecordedTelemetry,
		Answers: answers, Titles: f.Titles, Frames: f.Frames, Sigils: plainSigils{}, Refs: f.Refs,
		Prefixes: f.Prefixes, Turns: f.Turns, Surface: f.Surface,
	})
	f.Ingest = Ingested{IngestTurns: turns, Exiting: exiting, Watching: watching, Committing: committing}
}

type Ingested struct {
	ledgerlock.IngestTurns
	intake.Exiting
	intake.Watching
	intake.Committing
}

func (f *IngestFixture) Dispatch(
	t *testing.T,
	ev canonical.Event,
) (
	[]byte,
	answerport.Waiter,
	error,
) {
	t.Helper()
	return f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(), ev, []byte(`{}`), model.ChannelHooks)
}

func (f *IngestFixture) DispatchOn(
	t *testing.T,
	channel model.Channel,
	evs ...canonical.Event,
) {
	t.Helper()
	for _, ev := range evs {
		_, _, err := f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(), ev, []byte(`{}`), channel)
		require.NoError(t, err)
	}
}

func (f *IngestFixture) Rows() []modelledger.Row {
	return f.Ledger.Rows[TestChat]
}

func (f *IngestFixture) State(
	t *testing.T,
) modelledger.State {
	t.Helper()
	st, err := f.Ledger.State(t.Context(), TestChat)
	require.NoError(t, err)
	return st
}

func At0() time.Time {
	return time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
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

func Delta(
	kind string,
	messageID string,
	text string,
) canonical.Event {
	return canonical.Event{Kind: kind, Delta: &canonical.MessageDelta{MessageID: messageID, Text: text}}
}

func ToolEvent(
	kind string,
	id string,
	name string,
) canonical.Event {
	return canonical.Event{Kind: kind, Tool: &tool.Event{ID: id, Name: name}}
}

func Answer(
	messageID string,
	text string,
) canonical.Event {
	return Delta(canonical.HookMessageDelta, messageID, text)
}

func SpawnCall(
	kind string,
	scope string,
) canonical.Event {
	ev := ToolEvent(kind, "call-1", "Agent")
	ev.Tool.Kind, ev.Tool.SpawnsScope, ev.Tool.Title = ledgertool.KindSubagent, scope, "Read a.txt"
	return ev
}

func TestIngestCommit_ACommandThatOutlivesItsTurnIsEndedByItsLateCompletion(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	BindMain(t, f)
	command := func(kind string) canonical.Event {
		return canonical.Event{
			Kind: kind, SessionID: "main", TurnID: "pt-1",
			Tool: &tool.Event{ID: "c1", Name: "runProgram", Kind: "execute", Target: "serve"},
		}
	}
	f.Api(t, canonical.Event{Kind: canonical.HookUserPrompt, SessionID: "main", Message: "go", TurnID: "pt-1"})
	f.Api(t, command(canonical.HookToolPre))
	f.Api(t, canonical.Event{Kind: canonical.HookTurnStop, SessionID: "main", TurnID: "pt-1", LeavesRunning: []string{"runProgram"}})
	_, running := f.State(t).RunningTurn()
	require.False(t, running)
	require.Equal(t, []string{"c1"}, f.State(t).LiveShells())

	f.Api(t, command(canonical.HookToolPost))

	assert.Empty(t, f.State(t).LiveShells())
}

func helperEvent(
	kind string,
	id string,
	status string,
) canonical.Event {
	agentType := "explorer"
	if id == "" || status == "untyped" {
		agentType = ""
	}
	return canonical.Event{
		Kind: kind, SessionID: "main", OwesTurn: true,
		Subagent: &subagent.Event{ID: id, AgentType: agentType},
	}
}

func turnEnd(
	stillRunning ...string,
) canonical.Event {
	return canonical.Event{
		Kind: canonical.HookTurnStop, SessionID: "main", TurnID: "pt-1", OwesTurn: true,
		Tasks: &subagent.TaskReport{Running: stillRunning},
	}
}

func TestIngestCommit_ATurnIsOwedWhenAHelperEndsWhileNoTurnRuns(
	t *testing.T,
) {
	const pre, post = canonical.HookSubagentPre, canonical.HookSubagentPost
	idle := canonical.Event{Kind: canonical.HookIdle, SessionID: "main", PaysTurn: true}
	next := canonical.Event{Kind: canonical.HookUserPrompt, SessionID: "main", Message: "the helper says", TurnID: "pt-2"}
	tests := []struct {
		name string
		then []canonical.Event
		owed bool
	}{
		{name: "a helper ends after its turn", then: []canonical.Event{helperEvent(pre, "a1", ""), turnEnd("a1"), helperEvent(post, "a1", "")}, owed: true},
		{name: "the turn it starts pays", then: []canonical.Event{helperEvent(pre, "a1", ""), turnEnd("a1"), helperEvent(post, "a1", ""), next}},
		{name: "the provider saying it is idle pays", then: []canonical.Event{helperEvent(pre, "a1", ""), turnEnd("a1"), helperEvent(post, "a1", ""), idle}},
		{name: "a helper ends while the turn is busy", then: []canonical.Event{helperEvent(pre, "a1", ""), helperEvent(post, "a1", ""), turnEnd()}},
		{name: "one ends while busy and the list still shows another", then: []canonical.Event{helperEvent(pre, "a1", ""), helperEvent(pre, "a2", ""), helperEvent(post, "a1", ""), turnEnd("a2")}, owed: true},
		{name: "two end together", then: []canonical.Event{helperEvent(pre, "a1", ""), helperEvent(pre, "a2", ""), turnEnd("a1", "a2"), helperEvent(post, "a1", ""), helperEvent(post, "a2", "")}, owed: true},
		{name: "a stop that lists work whose start was missed", then: []canonical.Event{turnEnd("a9")}, owed: true},
		{name: "a report that lists nothing", then: []canonical.Event{turnEnd()}},
		{name: "an end that belongs to no helper", then: []canonical.Event{turnEnd(), helperEvent(post, "a7", "untyped")}},
		{name: "an idle with nothing owed", then: []canonical.Event{turnEnd(), idle}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(
			t *testing.T,
		) {
			assert.Equal(t, tc.owed, owedAfter(t, tc.then))
		})
	}
}

func owedAfter(
	t *testing.T,
	events []canonical.Event,
) bool {
	t.Helper()
	f := NewIngestFixture(t)
	BindMain(t, f)
	f.Api(t, canonical.Event{Kind: canonical.HookUserPrompt, SessionID: "main", Message: "delegate", TurnID: "pt-1"})
	for _, ev := range events {
		f.Api(t, ev)
	}
	return f.State(t).TurnOwed()
}
