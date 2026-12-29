package holdback_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainledger "github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
)

func TestHeld_FramesHeldBeyondTheBoundAreNeverDrainedTwice(
	t *testing.T,
) {
	f := ApiChild(t)
	for i := range 3 {
		f.Api(t, ChildTool(fmt.Sprintf("c%d", i)))
	}

	f.Api(t, SpawnOn(canonical.HookToolPost, "child"))
	f.Api(t, SpawnOn(canonical.HookToolPost, "child"))

	assert.Equal(t, []string{"c0", "c1", "c2"}, ChildToolIDs(t, f), "each held frame is claimed once, in arrival order")
}

func TestHeld_ARunnersFramesAreReleasedWithoutTouchingAnothersRunner(
	t *testing.T,
) {
	f := ApiChild(t)
	f.Api(t, ChildTool("c1"))

	f.Ingest.Retire(t.Context(), TestChat, "another-runner")
	assert.Zero(t, f.UnclaimedCount(t))

	f.Ingest.Retire(t.Context(), TestChat, TestRunner)
	assert.Equal(t, 1, f.UnclaimedCount(t))
}

func TestHeld_AForgottenChatReleasesItsHeldFramesSilently(
	t *testing.T,
) {
	f := ApiChild(t)
	f.Api(t, ChildTool("c1"))

	f.Ingest.ForgetChat(TestChat)
	f.Api(t, SpawnOn(canonical.HookToolPost, "child"))

	assert.Empty(t, ChildToolIDs(t, f))
	assert.Zero(t, f.UnclaimedCount(t))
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
		if r.Kind == ledger.KindToolCall && r.Scope == "child" {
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
	Chats   map[string]*ledger.State
	Rows    map[string][]ledger.Row
	letters []deadletter.Letter
}

func newChatLedger() *chatLedger {
	return &chatLedger{Chats: map[string]*ledger.State{}, Rows: map[string][]ledger.Row{}}
}

func (m *chatLedger) stateOf(
	chatID string,
) *ledger.State {
	st, ok := m.Chats[chatID]
	if !ok {
		fresh := domainledger.Fold(chatID, nil)
		st = &fresh
		m.Chats[chatID] = st
	}
	return st
}

func (m *chatLedger) Do(
	_ context.Context,
	chatID string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.stateOf(chatID)
	rows, err := decide(st.Clone())
	if err != nil {
		return nil, st.Clone(), err
	}
	committed, state := m.Commit(chatID, rows)
	return committed, state, nil
}

func (m *chatLedger) Append(
	_ context.Context,
	chatID string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	committed, state := m.Commit(chatID, rows)
	return committed, state, nil
}

func (m *chatLedger) Commit(
	chatID string,
	rows []ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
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
	ledger.State,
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
}

func (parkedDelivery) Keep() {}

func (parkedDelivery) Withdraw() {}

func (h *heldAnswers) Hold(
	prompt answerport.Prompt,
) answerport.Delivery {
	h.Prompts = append(h.Prompts, prompt)
	return parkedDelivery{}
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
		Row(t, ledger.KindRunnerStarted, "", "", runner.Started{RunnerID: fixtureRunner, Provider: TestProvider}))
	require.NoError(t, err)
	return f
}

func (f *IngestFixture) Build() {
	turns, exiting, watching, committing := transcript.NewIngest(transcript.Deps{
		Threads: f.Threads, Dirs: f.Dirs, Ledger: f.Ledger, DeadLetters: f.Ledger,
		Payloads: payload.NewStore(f.Blobs), Naming: f.Naming, Telemetry: f.RecordedTelemetry,
		Answers: f.Answers, Titles: f.Titles, Frames: f.Frames, Sigils: plainSigils{}, Refs: f.Refs,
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

func (f *IngestFixture) Rows() []ledger.Row {
	return f.Ledger.Rows[TestChat]
}

func (f *IngestFixture) State(
	t *testing.T,
) ledger.State {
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
	kind ledger.Kind,
	turnID string,
	scope string,
	body B,
) ledger.Row {
	t.Helper()
	r, err := ledger.NewRow(kind, turnID, scope, body)
	require.NoError(t, err)
	return r
}

func BodyOf[B any](
	t *testing.T,
	r ledger.Row,
) (
	body B,
) {
	t.Helper()
	body, err := ledger.DecodeBody[B](r)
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

func SpawnCall(
	kind string,
	scope string,
) canonical.Event {
	ev := ToolEvent(kind, "call-1", "Agent")
	ev.Tool.Kind, ev.Tool.SpawnsScope, ev.Tool.Title = ledgertool.KindSubagent, scope, "Read a.txt"
	return ev
}
