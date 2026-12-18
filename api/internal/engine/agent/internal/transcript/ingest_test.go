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
	modelanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	modeltelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	testWorktree  = "/work/tree"
	fixtureRunner = "run-1"
	testProvider  = "p1"
)

type chatLedger struct {
	mu      sync.Mutex
	chats   map[string]*ledger.State
	rows    map[string][]ledger.Row
	letters []port.DeadLetter
}

func newChatLedger() *chatLedger {
	return &chatLedger{chats: map[string]*ledger.State{}, rows: map[string][]ledger.Row{}}
}

func (m *chatLedger) stateOf(
	chatID string,
) *ledger.State {
	st, ok := m.chats[chatID]
	if !ok {
		fresh := ledger.Fold(chatID, nil)
		st = &fresh
		m.chats[chatID] = st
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
	committed, state := m.commit(chatID, rows)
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
	committed, state := m.commit(chatID, rows)
	return committed, state, nil
}

func (m *chatLedger) commit(
	chatID string,
	rows []ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
) {
	st := m.stateOf(chatID)
	for i := range rows {
		rows[i].ChatID, rows[i].Seq = chatID, st.Head()+1
		rows[i].At = at0().Add(time.Duration(rows[i].Seq) * time.Second)
		st.Apply(rows[i])
	}
	m.rows[chatID] = append(m.rows[chatID], rows...)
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
		if containsReason(reasons, letter.Reason) {
			n++
		}
	}
	return n, nil
}

type scriptedAgent struct {
	persists     string
	endsAtAction bool
	opens        map[string]bool
	surfaces     map[string][]string
	command      func(string) bool
	injected     func(string) bool
	sigils       []string
	escape       string
	capability   modelanswer.Capability
	capable      bool
	denial       string
	denies       bool
	rendered     []byte
	renderErr    error
	compactText  string
	telemetry    modeltelemetry.Telemetry
	telemetryErr error
}

func (a *scriptedAgent) bundle() port.HookAgent {
	return port.HookAgent{Parser: scriptedParser{}, Telemetry: a, Answers: a, Prompts: a, Turns: a, Routing: a}
}

func (a *scriptedAgent) ParseTelemetry(
	[]byte,
	time.Time,
	session.Channel,
) (
	modeltelemetry.Telemetry,
	error,
) {
	return a.telemetry, a.telemetryErr
}

func (a *scriptedAgent) AnswerCapability(
	string,
) (
	modelanswer.Capability,
	bool,
) {
	return a.capability, a.capable
}

func (a *scriptedAgent) RenderAnswer(
	string,
	[]byte,
	modelanswer.Decision,
) (
	[]byte,
	error,
) {
	return a.rendered, a.renderErr
}

func (a *scriptedAgent) ToolDenial(
	string,
) (
	string,
	bool,
) {
	return a.denial, a.denies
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
	return a.injected != nil && a.injected(text)
}

func (a *scriptedAgent) SessionPersists() string {
	return a.persists
}

func (a *scriptedAgent) AnswerEndsAtAction() bool {
	return a.endsAtAction
}

func (a *scriptedAgent) OpensTurn(
	kind string,
) bool {
	return a.opens[kind]
}

func (a *scriptedAgent) EventSurfaces(
	kind string,
) []string {
	return a.surfaces[kind]
}

func (a *scriptedAgent) OutboundCall(
	string,
	map[string]string,
) (
	string,
	map[string]string,
	bool,
) {
	if a.compactText == "" {
		return "", nil, false
	}
	return "prompt", map[string]string{"text": a.compactText}, true
}

type fakeThreads struct {
	present map[string]bool
	err     error
}

func (f fakeThreads) Present(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	return f.present[threadID], f.err
}

type fakeDirs struct {
	cwd string
	err error
}

func (f fakeDirs) Cwd(
	context.Context,
	string,
) (
	string,
	error,
) {
	return f.cwd, f.err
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
	opened   int
	released int
}

func (n *namingCounter) Naming() func() {
	n.opened++
	return func() {
		n.released++
	}
}

type heldAnswers struct {
	prompts []port.AnswerPrompt
}

func (h *heldAnswers) Hold(
	prompt port.AnswerPrompt,
) {
	h.prompts = append(h.prompts, prompt)
}

type memoryTelemetry struct {
	reports map[string]modeltelemetry.Telemetry
	gone    []string
}

func (m *memoryTelemetry) Set(
	_ context.Context,
	chatID string,
	report modeltelemetry.Telemetry,
) {
	m.reports[chatID] = report
}

func (m *memoryTelemetry) Get(
	chatID string,
) (
	modeltelemetry.Telemetry,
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
	m.gone = append(m.gone, chatID)
}

type recordedTitles struct {
	titles []string
	err    error
}

func (r *recordedTitles) RenameThread(
	_ context.Context,
	_ string,
	title string,
	_ string,
) error {
	r.titles = append(r.titles, title)
	return r.err
}

type frameSpy struct {
	deltas    []ledger.FeedDelta
	telemetry []modeltelemetry.Telemetry
	gone      []string
}

func (f *frameSpy) FeedDelta(
	_ string,
	delta ledger.FeedDelta,
) {
	f.deltas = append(f.deltas, delta)
}

func (f *frameSpy) Telemetry(
	_ string,
	report modeltelemetry.Telemetry,
) {
	f.telemetry = append(f.telemetry, report)
}

func (f *frameSpy) TelemetryGone(
	chatID string,
) {
	f.gone = append(f.gone, chatID)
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

type fakeRefs struct {
	suffix string
	err    error
}

func (f fakeRefs) RestoreDurableRefs(
	_ context.Context,
	_ string,
	text string,
) (
	string,
	error,
) {
	if f.err != nil {
		return "", f.err
	}
	return text + f.suffix, nil
}

type injectedPrefixes struct {
	prefix string
}

func (i injectedPrefixes) ConsumeInjectedPrefix(
	_ string,
	text string,
) (
	remainder string,
	found bool,
) {
	if i.prefix == "" || !strings.HasPrefix(text, i.prefix) {
		return text, false
	}
	return text[len(i.prefix):], true
}

type recorderTurns struct {
	ending  bool
	started []canonical.Event
}

func (r *recorderTurns) TurnRunner(
	_ string,
	open func(session.Runner) error,
) (
	bool,
	error,
) {
	if r.ending {
		return false, nil
	}
	return true, open(session.Runner{})
}

func (r *recorderTurns) HandleSessionStart(
	_ context.Context,
	_ session.Runner,
	ev canonical.Event,
) error {
	r.started = append(r.started, ev)
	return nil
}

type surfaceSpy struct {
	showing   bool
	onSurface bool
}

func (s *surfaceSpy) ShowingNativeView(
	string,
) bool {
	return s.showing
}

func (s *surfaceSpy) TelemetryOnChatSurface(
	context.Context,
	string,
) bool {
	return s.onSurface
}

type fakeScreens struct {
	notice terminal.Notice
	prompt terminal.Prompt
	known  bool
}

func (f fakeScreens) Screens(
	context.Context,
	string,
) (
	port.TerminalScreens,
	bool,
) {
	return f, f.known
}

func (f fakeScreens) MatchTerminalPrompt(
	screen string,
) (
	terminal.Prompt,
	bool,
) {
	return f.prompt, screen == f.prompt.Needle
}

func (f fakeScreens) MatchTerminalNotice(
	screen string,
) (
	terminal.Notice,
	bool,
) {
	return f.notice, screen == f.notice.Needle
}

type ingestFixture struct {
	ingest    *transcript.Ingest
	ledger    *chatLedger
	agent     *scriptedAgent
	runner    session.Runner
	turns     *recorderTurns
	titles    *recordedTitles
	frames    *frameSpy
	answers   *heldAnswers
	telemetry *memoryTelemetry
	surface   *surfaceSpy
	blobs     *blobShelf
	naming    *namingCounter
	threads   fakeThreads
	refs      fakeRefs
	prefixes  injectedPrefixes
	screens   fakeScreens
	dirs      fakeDirs
}

func newIngestFixture(
	t *testing.T,
) (
	f *ingestFixture,
) {
	t.Helper()
	f = &ingestFixture{
		ledger:    newChatLedger(),
		agent:     &scriptedAgent{persists: "disk", opens: map[string]bool{}, surfaces: map[string][]string{}},
		runner:    session.Runner{ID: fixtureRunner, ProviderID: testProvider, CurrentChatID: testChat},
		turns:     &recorderTurns{},
		titles:    &recordedTitles{},
		frames:    &frameSpy{},
		answers:   &heldAnswers{},
		telemetry: &memoryTelemetry{reports: map[string]modeltelemetry.Telemetry{}},
		surface:   &surfaceSpy{onSurface: true},
		blobs:     &blobShelf{data: map[string][]byte{}},
		naming:    &namingCounter{},
		threads:   fakeThreads{present: map[string]bool{testChat: true}},
		dirs:      fakeDirs{cwd: testWorktree},
	}
	f.build()
	_, _, err := f.ledger.Append(t.Context(), testChat,
		row(t, ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{RunnerID: fixtureRunner, Provider: testProvider}))
	require.NoError(t, err)
	return f
}

func (f *ingestFixture) build() {
	f.ingest = transcript.NewIngest(transcript.IngestDeps{
		Threads: f.threads, Dirs: f.dirs, Ledger: f.ledger, DeadLetters: f.ledger,
		Payloads: transcript.NewPayloads(f.blobs), Naming: f.naming, Telemetry: f.telemetry,
		Answers: f.answers, Titles: f.titles, Frames: f.frames, Sigils: plainSigils{}, Refs: f.refs,
		Prefixes: f.prefixes, Turns: f.turns, Surface: f.surface, Screens: f.screens,
	})
}

func (f *ingestFixture) dispatch(
	t *testing.T,
	ev canonical.Event,
) (
	[]byte,
	string,
	error,
) {
	t.Helper()
	return f.ingest.Dispatch(t.Context(), f.runner, f.agent.bundle(), ev, []byte(`{}`), session.ChannelHooks)
}

func (f *ingestFixture) dispatchOn(
	t *testing.T,
	channel session.Channel,
	evs ...canonical.Event,
) {
	t.Helper()
	for _, ev := range evs {
		_, _, err := f.ingest.Dispatch(t.Context(), f.runner, f.agent.bundle(), ev, []byte(`{}`), channel)
		require.NoError(t, err)
	}
}

func (f *ingestFixture) rows() []ledger.Row {
	return f.ledger.rows[testChat]
}

func (f *ingestFixture) state(
	t *testing.T,
) ledger.State {
	t.Helper()
	st, err := f.ledger.State(t.Context(), testChat)
	require.NoError(t, err)
	return st
}

func TestIngest_ForgettingAChatDropsWhatItHeldInMemory(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.agent.endsAtAction = true
	f.dispatchOn(t, session.ChannelHooks,
		canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"},
		delta(hook.MessageDelta, "m1", "partial words"),
	)
	require.NotEmpty(t, f.ingest.Snapshot(testChat, f.state(t)))

	f.ingest.ForgetChat(testChat)

	assert.Empty(t, f.ingest.Snapshot(testChat, f.state(t)))
}

func TestIngest_AMarkIsAppendedToTheRunnersChat(
	t *testing.T,
) {
	f := newIngestFixture(t)
	marker := row(t, ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerDeadLetter, Detail: "x"})

	require.NoError(t, f.ingest.Mark(t.Context(), f.runner, marker))

	last := f.rows()[len(f.rows())-1]
	assert.Equal(t, ledger.KindMarker, last.Kind)
}

func TestIngest_AMarkOfAChatGoneIsRefused(
	t *testing.T,
) {
	f := newIngestFixture(t)
	marker := row(t, ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerDeadLetter, Detail: "x"})
	f.runner.CurrentChatID = ""

	err := f.ingest.Mark(t.Context(), f.runner, marker)

	require.Error(t, err)
}
