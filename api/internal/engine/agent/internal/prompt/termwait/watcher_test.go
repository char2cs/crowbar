package termwait_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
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

type fakeRunners struct {
	mu    sync.Mutex
	live  []modelsession.Runner
	calls int
}

func (f *fakeRunners) Started() []modelsession.Runner {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return append([]modelsession.Runner(nil), f.live...)
}

func (f *fakeRunners) set(
	runners ...modelsession.Runner,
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
	terminal.Prompt,
	bool,
) {
	switch {
	case strings.Contains(screen, "trust"):
		return terminal.Prompt{Kind: domain.AgentTerminalWaitTrust, Answers: []terminal.PromptAnswer{
			{ID: "yes", Label: "Yes", Keys: yesKeys},
			{ID: "no", Label: "No", Keys: "2\r"},
		}}, true
	case strings.Contains(screen, "mystery"):
		return terminal.Prompt{}, true
	}
	return terminal.Prompt{}, false
}

func (needles) MatchTerminalNotice(
	screen string,
) (
	terminal.Notice,
	bool,
) {
	switch {
	case strings.Contains(screen, "limit"):
		return terminal.Notice{Kind: terminal.NoticeUsageLimit, EndsTurn: true}, true
	case strings.Contains(screen, "banner"):
		return terminal.Notice{Kind: terminal.NoticeUsageLimit}, true
	}
	return terminal.Notice{}, false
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
	wait     domain.AgentTerminalWait
}

type termWorld struct {
	t         *testing.T
	wait      *termwait.Watcher
	runners   *fakeRunners
	screens   *fakeScreens
	ledger    *fixture.Ledger
	mu        sync.Mutex
	published []publication
	ended     []terminal.Notice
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
		ledger:   fixture.NewLedger(),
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
	wait domain.AgentTerminalWait,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.published = append(w.published, publication{threadID: threadID, wait: wait})
	w.signal <- struct{}{}
}

func (w *termWorld) endTurn(
	_ context.Context,
	_ modelsession.Runner,
	notice terminal.Notice,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.ended = append(w.ended, notice)
}

func (w *termWorld) runner(
	sessionID string,
) modelsession.Runner {
	return modelsession.Runner{ID: runnerOne, ProviderID: termProvider, CurrentChatID: threadID, TerminalSession: sessionID}
}

func (w *termWorld) publications() []publication {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]publication(nil), w.published...)
}

func (w *termWorld) endings() []terminal.Notice {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]terminal.Notice(nil), w.ended...)
}

func (w *termWorld) sweep() {
	w.t.Helper()
	w.wait.Sweep(w.t.Context())
}

func (w *termWorld) append(
	kind ledger.Kind,
	turnID string,
	body any,
) {
	w.t.Helper()
	row, err := ledger.NewRow(kind, turnID, "", body)
	require.NoError(w.t, err)
	_, _, err = w.ledger.Append(w.t.Context(), threadID, row)
	require.NoError(w.t, err)
}

func (w *termWorld) busy() {
	w.t.Helper()
	w.append(ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: termProvider})
}

func (w *termWorld) awaitingPrompt() {
	w.t.Helper()
	w.append(ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: "typed", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: runnerOne,
	})
}

func (w *termWorld) choicePending() {
	w.t.Helper()
	w.append(ledger.KindAsk, "T-1", ledger.Ask{AskID: choiceOne, Event: hook.Permission, Kind: domain.ChoiceKindPermission})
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

	assert.Equal(t, domain.AgentTerminalWait{}, w.wait.Wait("nobody"))
}

func TestTermwaitReportsTheVerdictOfTheLastSweep(t *testing.T) {
	w := newTermWorld(t)
	w.busy()
	w.showTrust()

	w.sweep()

	got := w.wait.Wait(threadID)
	assert.True(t, got.Waiting)
	assert.Equal(t, domain.AgentTerminalWaitTrust, got.Kind)
	assert.Equal(t, []domain.AgentTerminalAnswer{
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
		assert.Equal(t, domain.AgentTerminalWait{}, published[1].wait)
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
