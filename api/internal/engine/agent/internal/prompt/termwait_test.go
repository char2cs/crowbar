package prompt_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/activity"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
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
	model.TerminalPrompt,
	bool,
) {
	switch {
	case strings.Contains(screen, "trust"):
		return model.TerminalPrompt{Kind: terminal.WaitTrust, Answers: []model.TerminalPromptAnswer{
			{ID: "yes", Label: "Yes", Keys: yesKeys},
			{ID: "no", Label: "No", Keys: "2\r"},
		}}, true
	case strings.Contains(screen, "mystery"):
		return model.TerminalPrompt{}, true
	}
	return model.TerminalPrompt{}, false
}

func (needles) MatchTerminalNotice(
	screen string,
) (
	model.TerminalNotice,
	bool,
) {
	switch {
	case strings.Contains(screen, "limit"):
		return model.TerminalNotice{Kind: model.TerminalNoticeUsageLimit, EndsTurn: true}, true
	case strings.Contains(screen, "banner"):
		return model.TerminalNotice{Kind: model.TerminalNoticeUsageLimit}, true
	}
	return model.TerminalNotice{}, false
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
	wait      *prompt.Termwait
	runners   *fakeRunners
	screens   *fakeScreens
	ledger    *memLedger
	mu        sync.Mutex
	published []publication
	ended     []model.TerminalNotice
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
		ledger:   &memLedger{states: map[string]ledger.State{}},
		provider: providerScreens{known: map[string]bool{termProvider: true}},
		signal:   make(chan struct{}, 16),
	}
	w.runners.set(w.runner(termSession))
	w.screens.set(termSession, idleText)
	w.wait = prompt.NewTermwait(w.deps(0))
	return w
}

func (w *termWorld) deps(
	interval time.Duration,
) prompt.TermwaitDeps {
	return prompt.TermwaitDeps{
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
	notice model.TerminalNotice,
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

func (w *termWorld) endings() []model.TerminalNotice {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]model.TerminalNotice(nil), w.ended...)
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
	w.append(ledger.KindAsk, "T-1", ledger.Ask{AskID: choiceOne, Event: model.HookPermission, Kind: activity.ChoiceKindPermission})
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
