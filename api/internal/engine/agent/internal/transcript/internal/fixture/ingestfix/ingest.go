package ingestfix

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/hookdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/ingestrole"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/deadletterfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	TestWorktree  = "/work/tree"
	fixtureRunner = "run-1"
	TestProvider  = "p1"
)

type chatLedger struct {
	mu      sync.Mutex
	Chats   map[string]*ledger.State
	Rows    map[string][]ledger.Row
	letters []port.DeadLetter
}

func newChatLedger() *chatLedger {
	return &chatLedger{Chats: map[string]*ledger.State{}, Rows: map[string][]ledger.Row{}}
}

func (m *chatLedger) stateOf(
	chatID string,
) *ledger.State {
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
		rows[i].At = mapfix.At0().Add(time.Duration(rows[i].Seq) * time.Second)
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
	letter port.DeadLetter,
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
		if deadletterfix.ContainsReason(reasons, letter.Reason) {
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
	Capability        model.AnswerCapability
	Capable           bool
	Denial            string
	Denies            bool
	Rendered          []byte
	renderErr         error
	CompactText       string
	RecordedTelemetry model.Telemetry
	TelemetryErr      error
}

func (a *scriptedAgent) Bundle() port.HookAgent {
	return port.HookAgent{Parser: deadletterfix.ScriptedParser{}, Telemetry: a, Answers: a, Prompts: a, Turns: a, Routing: a}
}

func (a *scriptedAgent) ParseTelemetry(
	[]byte,
	time.Time,
	model.Channel,
) (
	model.Telemetry,
	error,
) {
	return a.RecordedTelemetry, a.TelemetryErr
}

func (a *scriptedAgent) AnswerCapability(
	string,
) (
	model.AnswerCapability,
	bool,
) {
	return a.Capability, a.Capable
}

func (a *scriptedAgent) RenderAnswer(
	string,
	[]byte,
	model.AnswerDecision,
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
	Prompts []port.AnswerPrompt
}

func (h *heldAnswers) Hold(
	prompt port.AnswerPrompt,
) {
	h.Prompts = append(h.Prompts, prompt)
}

type memoryTelemetry struct {
	reports map[string]model.Telemetry
	Gone    []string
}

func (m *memoryTelemetry) Set(
	_ context.Context,
	chatID string,
	report model.Telemetry,
) {
	m.reports[chatID] = report
}

func (m *memoryTelemetry) Get(
	chatID string,
) (
	model.Telemetry,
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
	Deltas            []ledger.FeedDelta
	RecordedTelemetry []model.Telemetry
	Gone              []string
}

func (f *frameSpy) FeedDelta(
	_ string,
	delta ledger.FeedDelta,
) {
	f.Deltas = append(f.Deltas, delta)
}

func (f *frameSpy) Telemetry(
	_ string,
	report model.Telemetry,
) {
	f.RecordedTelemetry = append(f.RecordedTelemetry, report)
}

func (f *frameSpy) TelemetryGone(
	chatID string,
) {
	f.Gone = append(f.Gone, chatID)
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
	Started []model.CanonicalEvent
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
	ev model.CanonicalEvent,
) error {
	r.Started = append(r.Started, ev)
	return nil
}

type surfaceSpy struct {
	Showing   bool
	OnSurface bool
}

func (s *surfaceSpy) ShowingNativeView(
	string,
) bool {
	return s.Showing
}

func (s *surfaceSpy) TelemetryOnChatSurface(
	context.Context,
	string,
) bool {
	return s.OnSurface
}

type FakeScreens struct {
	Notice model.TerminalNotice
	Prompt model.TerminalPrompt
	Known  bool
}

func (f FakeScreens) Screens(
	context.Context,
	string,
) (
	port.TerminalScreens,
	bool,
) {
	return f, f.Known
}

func (f FakeScreens) MatchTerminalPrompt(
	screen string,
) (
	model.TerminalPrompt,
	bool,
) {
	return f.Prompt, screen == f.Prompt.Needle
}

func (f FakeScreens) MatchTerminalNotice(
	screen string,
) (
	model.TerminalNotice,
	bool,
) {
	return f.Notice, screen == f.Notice.Needle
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
	Screens           FakeScreens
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
		Runner:            model.Runner{ID: fixtureRunner, ProviderID: TestProvider, CurrentChatID: draftfix.TestChat},
		Turns:             &recorderTurns{},
		Titles:            &recordedTitles{},
		Frames:            &frameSpy{},
		Answers:           &heldAnswers{},
		RecordedTelemetry: &memoryTelemetry{reports: map[string]model.Telemetry{}},
		Surface:           &surfaceSpy{OnSurface: true},
		Blobs:             &blobShelf{data: map[string][]byte{}},
		Naming:            &namingCounter{},
		Threads:           FakeThreads{StubbedPresent: map[string]bool{draftfix.TestChat: true}},
		Dirs:              FakeDirs{cwd: TestWorktree},
	}
	f.Build()
	_, _, err := f.Ledger.Append(t.Context(), draftfix.TestChat,
		mapfix.Row(t, ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{RunnerID: fixtureRunner, Provider: TestProvider}))
	require.NoError(t, err)
	return f
}

func (f *IngestFixture) Build() {
	turns, exiting, watching, committing, probing := ingest.NewIngest(ingest.Deps{
		Threads: f.Threads, Dirs: f.Dirs, Ledger: f.Ledger, DeadLetters: f.Ledger,
		Payloads: payload.NewPayloads(f.Blobs), Naming: f.Naming, Telemetry: f.RecordedTelemetry,
		Answers: f.Answers, Titles: f.Titles, Frames: f.Frames, Sigils: plainSigils{}, Refs: f.Refs,
		Prefixes: f.Prefixes, Turns: f.Turns, Surface: f.Surface, Screens: f.Screens,
	})
	f.Ingest = Ingested{IngestTurns: turns, Exiting: exiting, Watching: watching, Committing: committing, Probing: probing}
}

type Ingested struct {
	hookdep.IngestTurns
	ingestrole.Exiting
	ingestrole.Watching
	ingestrole.Committing
	ingestrole.Probing
}

func (f *IngestFixture) Dispatch(
	t *testing.T,
	ev model.CanonicalEvent,
) (
	[]byte,
	string,
	error,
) {
	t.Helper()
	return f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(), ev, []byte(`{}`), model.ChannelHooks)
}

func (f *IngestFixture) DispatchOn(
	t *testing.T,
	channel model.Channel,
	evs ...model.CanonicalEvent,
) {
	t.Helper()
	for _, ev := range evs {
		_, _, err := f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(), ev, []byte(`{}`), channel)
		require.NoError(t, err)
	}
}

func (f *IngestFixture) Rows() []ledger.Row {
	return f.Ledger.Rows[draftfix.TestChat]
}

func (f *IngestFixture) State(
	t *testing.T,
) ledger.State {
	t.Helper()
	st, err := f.Ledger.State(t.Context(), draftfix.TestChat)
	require.NoError(t, err)
	return st
}
