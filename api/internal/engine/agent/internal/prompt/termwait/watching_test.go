package termwait_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	modelprovider "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	threadID     = "t1"
	runnerOne    = "r1"
	requestA     = "11111111-1111-4111-8111-111111111111"
	choiceOne    = "choice-1"
	trustText    = "Do you trust this folder?\n1. Yes\n2. No"
	mysteryText  = "mystery dialog"
	idleText     = "> "
	limitText    = "usage limit reached"
	bannerText   = "usage banner"
	termSession  = "pty-9"
	otherSession = "pty-10"
	termProvider = "claude"
	yesKeys      = "1\r"
)

type memoryLedger struct {
	mu     sync.Mutex
	states map[string]modelledger.State
	seq    int64
}

func newLedger() *memoryLedger {
	return &memoryLedger{states: map[string]modelledger.State{}}
}

func (l *memoryLedger) Do(
	_ context.Context,
	id string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, modelledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) Append(
	_ context.Context,
	id string,
	rows ...modelledger.Row,
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) State(
	_ context.Context,
	id string,
) (
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *memoryLedger) appendLocked(
	id string,
	rows []modelledger.Row,
) modelledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.states[id] = state
	return state
}

type fakeRunners struct {
	mu    sync.Mutex
	live  []model.Runner
	calls int
}

func (f *fakeRunners) Started() []model.Runner {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return append([]model.Runner(nil), f.live...)
}

func (f *fakeRunners) set(
	runners ...model.Runner,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.live = runners
}

func (f *fakeRunners) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

type fakeScreens struct {
	mu      sync.Mutex
	text    map[string]string
	gen     map[string]uint64
	renders int
}

func newFakeScreens() *fakeScreens {
	return &fakeScreens{text: map[string]string{}, gen: map[string]uint64{}}
}

func (f *fakeScreens) set(
	sessionID string,
	text string,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.text[sessionID] = text
	f.gen[sessionID]++
}

func (f *fakeScreens) repaint(
	sessionID string,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.gen[sessionID]++
}

func (f *fakeScreens) renderCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.renders
}

func (f *fakeScreens) Screen(
	sessionID string,
	since uint64,
) (
	string,
	uint64,
	bool,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	gen := f.gen[sessionID]
	if gen == 0 || gen == since {
		return "", gen, false
	}
	f.renders++
	return f.text[sessionID], gen, true
}

type needles struct{}

func (needles) MatchTerminalPrompt(
	screen string,
) (
	modelprovider.TerminalPrompt,
	bool,
) {
	switch {
	case strings.Contains(screen, "trust"):
		return modelprovider.TerminalPrompt{Kind: terminal.WaitTrust, Answers: []modelprovider.TerminalPromptAnswer{
			{ID: "yes", Label: "Yes", Keys: yesKeys},
			{ID: "no", Label: "No", Keys: "2\r"},
		}}, true
	case strings.Contains(screen, "mystery"):
		return modelprovider.TerminalPrompt{}, true
	}
	return modelprovider.TerminalPrompt{}, false
}

func (needles) MatchTerminalNotice(
	screen string,
) (
	modelprovider.TerminalNotice,
	bool,
) {
	switch {
	case strings.Contains(screen, "limit"):
		return modelprovider.TerminalNotice{Kind: modelprovider.TerminalNoticeUsageLimit, EndsTurn: true}, true
	case strings.Contains(screen, "banner"):
		return modelprovider.TerminalNotice{Kind: modelprovider.TerminalNoticeUsageLimit}, true
	}
	return modelprovider.TerminalNotice{}, false
}

type providerScreens struct{ known map[string]bool }

func (p providerScreens) Screens(
	_ context.Context,
	providerID string,
) (
	port.TerminalScreens,
	bool,
) {
	return needles{}, p.known[providerID]
}

type publication struct {
	threadID string
	wait     terminal.Wait
}

type termWorld struct {
	t         *testing.T
	wait      termwait.Watcher
	runners   *fakeRunners
	screens   *fakeScreens
	ledger    *memoryLedger
	mu        sync.Mutex
	published []publication
	ended     []modelprovider.TerminalNotice
	provider  providerScreens
	signal    chan struct{}
}

func newTermWorld(
	t *testing.T,
) (
	w *termWorld,
) {
	t.Helper()
	w = &termWorld{
		t:        t,
		runners:  &fakeRunners{},
		screens:  newFakeScreens(),
		ledger:   newLedger(),
		provider: providerScreens{known: map[string]bool{termProvider: true}},
		signal:   make(chan struct{}, 16),
	}
	w.runners.set(w.runner(termSession))
	w.screens.set(termSession, idleText)
	w.wait = termwait.NewWatcher(w.deps(0))
	return w
}

func (w *termWorld) deps(
	interval time.Duration,
) termwait.Deps {
	return termwait.Deps{
		Runners:   w.runners,
		Ledger:    w.ledger,
		Screens:   w.screens,
		Providers: w.provider,
		Publish:   w.publish,
		OnNotice:  w.endTurn,
		Interval:  interval,
	}
}

func (w *termWorld) publish(
	threadID string,
	wait terminal.Wait,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.published = append(w.published, publication{threadID: threadID, wait: wait})
	w.signal <- struct{}{}
}

func (w *termWorld) endTurn(
	_ context.Context,
	_ model.Runner,
	notice modelprovider.TerminalNotice,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.ended = append(w.ended, notice)
}

func (w *termWorld) runner(
	sessionID string,
) model.Runner {
	return model.Runner{ID: runnerOne, ProviderID: termProvider, CurrentChatID: threadID, TerminalSession: sessionID}
}

func (w *termWorld) publications() []publication {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]publication(nil), w.published...)
}

func (w *termWorld) endings() []modelprovider.TerminalNotice {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]modelprovider.TerminalNotice(nil), w.ended...)
}

func (w *termWorld) sweep() {
	w.t.Helper()
	w.wait.Sweep(w.t.Context())
}

func (w *termWorld) append(
	kind modelledger.Kind,
	turnID string,
	body any,
) {
	w.t.Helper()
	row, err := modelledger.NewRow(kind, turnID, "", body)
	require.NoError(w.t, err)
	_, _, err = w.ledger.Append(w.t.Context(), threadID, row)
	require.NoError(w.t, err)
}

func (w *termWorld) busy() {
	w.t.Helper()
	w.append(modelledger.KindTurnStarted, "T-1", session.TurnStarted{RunnerID: runnerOne, Provider: termProvider})
}

func (w *termWorld) awaitingPrompt() {
	w.t.Helper()
	w.append(modelledger.KindUserMessage, "U-1", prompt.UserMessage{
		RequestID: requestA, Text: "typed", Origin: prompt.OriginCrowbar,
		Delivery: prompt.DeliveryRestart, RunnerID: runnerOne,
	})
}

func (w *termWorld) choicePending() {
	w.t.Helper()
	w.append(modelledger.KindAsk, "T-1", session.Ask{AskID: choiceOne, Event: canonical.HookPermission, Kind: modelchoice.KindToolPermission})
}

func (w *termWorld) showTrust() {
	w.screens.set(termSession, trustText)
}

func (w *termWorld) showMystery() {
	w.screens.set(termSession, mysteryText)
}

func (w *termWorld) showIdle() {
	w.screens.set(termSession, idleText)
}

func (w *termWorld) showLimit() {
	w.screens.set(termSession, limitText)
}

func (w *termWorld) showBanner() {
	w.screens.set(termSession, bannerText)
}

func (w *termWorld) unknownProvider() {
	w.provider.known[termProvider] = false
}

func (w *termWorld) noTerminal() {
	w.runners.set(w.runner(""))
}

func (w *termWorld) noChat() {
	displaced := w.runner(termSession)
	displaced.CurrentChatID = ""
	w.runners.set(displaced)
}

func (w *termWorld) noRunner() {
	w.runners.set()
}

func (w *termWorld) replaceRunner() {
	w.screens.set(otherSession, limitText)
	w.runners.set(w.runner(otherSession))
}

func TestTermwaitReportsNothingForAnUnknownThread(t *testing.T) {
	w := newTermWorld(t)

	assert.Equal(t, terminal.Wait{}, w.wait.Wait("nobody"))
}

func TestTermwaitReportsTheVerdictOfTheLastSweep(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showTrust()

	w.sweep()

	got := w.wait.Wait(threadID)
	assert.True(t, got.Waiting)
	assert.Equal(t, terminal.WaitTrust, got.Kind)
	assert.Equal(t, []terminal.Answer{
		{ID: "yes", Label: "Yes", Keys: yesKeys},
		{ID: "no", Label: "No", Keys: "2\r"},
	}, got.Answers)
	assert.Equal(t, []publication{{threadID: threadID, wait: got}}, w.publications())
}

const runInterval = time.Millisecond

func TestTermwaitRunSweepsAtOnceAndThenOnTheClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newTermWorld(t)
		w.showTrust()
		wait := termwait.NewWatcher(w.deps(runInterval))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		wait.Run(ctx)
		<-w.signal
		require.Len(t, w.publications(), 1)
		assert.True(t, w.publications()[0].wait.Waiting)

		w.showIdle()
		<-w.signal

		published := w.publications()
		require.Len(t, published, 2)
		assert.Equal(t, terminal.Wait{}, published[1].wait)
		cancel()
	})
}

func TestTermwaitRunParksWhileNoRunnerIsLiveAndWakesOnDemand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newTermWorld(t)
		w.noRunner()
		wait := termwait.NewWatcher(w.deps(runInterval))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		wait.Run(ctx)
		synctest.Wait()
		assert.Equal(t, 1, w.runners.callCount())

		w.runners.set(w.runner(termSession))
		wait.Wake()
		synctest.Wait()

		assert.Greater(t, w.runners.callCount(), 1)
		cancel()
	})
}

func TestTermwaitRunStopsWithItsContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newTermWorld(t)
		wait := termwait.NewWatcher(w.deps(runInterval))
		ctx, cancel := context.WithCancel(t.Context())

		wait.Run(ctx)
		synctest.Wait()
		cancel()
		synctest.Wait()
		calls := w.runners.callCount()
		wait.Wake()
		synctest.Wait()

		assert.Equal(t, calls, w.runners.callCount())
	})
}

type verdictCase struct {
	name     string
	steps    []func(*termWorld)
	waiting  bool
	wantKind string
}

func (tc verdictCase) check(
	t *testing.T,
) {
	w := newTermWorld(t)
	for _, step := range tc.steps {
		step(w)
	}

	w.sweep()

	got := w.wait.Wait(threadID)
	assert.Equal(t, tc.waiting, got.Waiting)
	assert.Equal(t, tc.wantKind, got.Kind)
}

func TestTermwaitSweepVerdicts(t *testing.T) {
	trust := terminal.WaitTrust
	cases := []verdictCase{
		{"a busy chat behind a recognised dialog", []func(*termWorld){(*termWorld).busy, (*termWorld).showTrust}, true, trust},
		{"an idle chat behind a recognised dialog", []func(*termWorld){(*termWorld).showTrust}, true, trust},
		{"a dialog no kind names", []func(*termWorld){(*termWorld).showMystery}, true, ""},
		{"a busy chat with no dialog", []func(*termWorld){(*termWorld).busy}, false, ""},
		{"an idle chat with a question already asked", []func(*termWorld){(*termWorld).choicePending, (*termWorld).showTrust}, false, ""},
		{"a busy chat with a question already asked", []func(*termWorld){(*termWorld).busy, (*termWorld).choicePending, (*termWorld).showTrust}, false, ""},
		{"a provider with no screens", []func(*termWorld){(*termWorld).unknownProvider, (*termWorld).showTrust}, false, ""},
		{"a runner with no terminal", []func(*termWorld){(*termWorld).noTerminal, (*termWorld).showTrust}, false, ""},
		{"a runner that names no chat", []func(*termWorld){(*termWorld).noChat, (*termWorld).showTrust}, false, ""},
		{"a chat with no live runner", []func(*termWorld){(*termWorld).noRunner, (*termWorld).showTrust}, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestTermwaitSweepPublishesOnlyOnChange(t *testing.T) {
	w := newTermWorld(t)
	w.showTrust()

	w.sweep()
	w.sweep()
	assert.Len(t, w.publications(), 1)

	w.showIdle()
	w.sweep()

	published := w.publications()
	require.Len(t, published, 2)
	assert.False(t, published[1].wait.Waiting)
}

type departureCase struct {
	name      string
	show      func(*termWorld)
	wantFresh int
}

func (tc departureCase) check(
	t *testing.T,
) {
	w := newTermWorld(t)
	tc.show(w)
	w.sweep()
	before := len(w.publications())

	w.noRunner()
	w.sweep()

	assert.Equal(t, terminal.Wait{}, w.wait.Wait(threadID))
	assert.Equal(t, tc.wantFresh, len(w.publications())-before)
}

func TestTermwaitSweepClearsTheVerdictOfAChatWhoseRunnerIsGone(t *testing.T) {
	cases := []departureCase{
		{"a chat that was waiting", (*termWorld).showTrust, 1},
		{"a chat that was not waiting", (*termWorld).showIdle, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestTermwaitSweepDoesNotRenderAnUnmovedScreenTwice(t *testing.T) {
	w := newTermWorld(t)
	w.sweep()
	rendered := w.screens.renderCount()

	w.sweep()

	assert.Equal(t, rendered, w.screens.renderCount())
}

func TestTermwaitSweepKeepsTheVerdictThroughARepaintOfTheSameText(t *testing.T) {
	w := newTermWorld(t)
	w.showTrust()
	w.sweep()

	w.screens.repaint(termSession)
	w.sweep()

	assert.True(t, w.wait.Wait(threadID).Waiting)
	assert.Len(t, w.publications(), 1)
}

func TestTermwaitSweepRereadsTheScreenOfAReplacedRunner(t *testing.T) {
	w := newTermWorld(t)
	w.showTrust()
	w.sweep()

	w.screens.set(otherSession, idleText)
	w.runners.set(w.runner(otherSession))
	w.sweep()

	assert.False(t, w.wait.Wait(threadID).Waiting)
}

func TestTermwaitSweepHandsEndedTurnsToTheNoticeCallback(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showLimit()

	w.sweep()

	assert.Equal(t, []provider.TerminalNotice{{Kind: provider.TerminalNoticeUsageLimit, EndsTurn: true}}, w.endings())
}

type endingCase struct {
	name  string
	steps []func(*termWorld)
	want  int
}

func (tc endingCase) check(
	t *testing.T,
) {
	w := newTermWorld(t)
	for _, step := range tc.steps {
		step(w)
	}

	w.sweep()

	assert.Len(t, w.endings(), tc.want)
}

func TestTermwaitEvaluateEndsATurnOnlyForARealNotice(t *testing.T) {
	cases := []endingCase{
		{"a notice over a running turn", []func(*termWorld){(*termWorld).busy, (*termWorld).showLimit}, 1},
		{"a notice over a prompt still awaiting its turn", []func(*termWorld){(*termWorld).awaitingPrompt, (*termWorld).showLimit}, 1},
		{"a notice over an idle chat", []func(*termWorld){(*termWorld).showLimit}, 0},
		{"a notice that does not end turns", []func(*termWorld){(*termWorld).busy, (*termWorld).showBanner}, 0},
		{"a notice while a question is open", []func(*termWorld){(*termWorld).busy, (*termWorld).choicePending, (*termWorld).showLimit}, 0},
		{"a provider with no screens", []func(*termWorld){(*termWorld).busy, (*termWorld).unknownProvider, (*termWorld).showLimit}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestTermwaitEvaluateReportsAStayingNoticeOnce(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showLimit()

	w.sweep()
	w.sweep()
	w.screens.repaint(termSession)
	w.sweep()

	assert.Len(t, w.endings(), 1)
}

func TestTermwaitEvaluateReportsANoticeAgainOnceItScrolledAway(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showLimit()
	w.sweep()

	w.showIdle()
	w.sweep()
	w.showLimit()
	w.sweep()

	assert.Len(t, w.endings(), 2)
}

func TestTermwaitEvaluateReportsANoticeAgainOnAReplacedRunnersScreen(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showLimit()
	w.sweep()

	w.replaceRunner()
	w.sweep()

	assert.Len(t, w.endings(), 2)
}
