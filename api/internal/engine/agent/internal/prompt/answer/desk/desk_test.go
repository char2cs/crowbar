package desk_test

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/desk"
	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

var _ answerport.Desk = (*desk.Desk)(nil)

const (
	threadID    = "t1"
	runnerOne   = "r1"
	choiceOne   = "choice-1"
	choiceTwo   = "choice-2"
	runnerTwo   = "r2"
	threadTwo   = "t2"
	allowKey    = "allow"
	allowOption = "opt-allow"
	denyOption  = "opt-deny"
	answered    = "allow-stdout"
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

type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	budget chan time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Unix(1_700_000_000, 0), budget: make(chan time.Time, 1)}
}

func (c *fakeClock) clock() desk.Clock {
	return desk.Clock{Now: c.Now, After: c.After}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) After(
	time.Duration,
) <-chan time.Time {
	return c.budget
}

func (c *fakeClock) advance(
	by time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(by)
}

func (c *fakeClock) expire() {
	c.budget <- c.Now()
}

type deskWorld struct {
	t      *testing.T
	desk   *desk.Desk
	ledger *memoryLedger
	clock  *fakeClock
}

func newDeskWorld(
	t *testing.T,
) *deskWorld {
	t.Helper()
	return newDeskWorldOver(t, wrapNothing)
}

func wrapNothing(
	store *memoryLedger,
) ledgerport.Ledger {
	return store
}

func newDeskWorldOver(
	t *testing.T,
	over func(*memoryLedger) ledgerport.Ledger,
) (
	w *deskWorld,
) {
	t.Helper()
	w = &deskWorld{t: t, ledger: newLedger(), clock: newFakeClock()}
	w.desk = desk.NewDesk(over(w.ledger), w.clock.clock())
	return w
}

type gatedLedger struct {
	ledgerport.Ledger
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func newGatedLedger() *gatedLedger {
	return &gatedLedger{entered: make(chan struct{}), release: make(chan struct{})}
}

func (g *gatedLedger) over(
	store *memoryLedger,
) ledgerport.Ledger {
	g.Ledger = store
	return g
}

func (g *gatedLedger) Do(
	ctx context.Context,
	chatID string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	g.once.Do(func() { close(g.entered) })
	<-g.release
	return g.Ledger.Do(ctx, chatID, decide)
}

func (g *gatedLedger) waitEntered() {
	<-g.entered
}

func (g *gatedLedger) open() {
	close(g.release)
}

func (w *deskWorld) ask(
	threadID string,
	choiceID string,
) {
	w.t.Helper()
	row, err := modelledger.NewRow(modelledger.KindAsk, "T-1", "", session.Ask{AskID: choiceID, Event: canonical.HookPermission, Kind: "permission"})
	require.NoError(w.t, err)
	_, _, err = w.ledger.Append(w.t.Context(), threadID, row)
	require.NoError(w.t, err)
}

func (w *deskWorld) hold(
	threadID string,
	choiceID string,
	runnerID string,
) {
	w.t.Helper()
	w.ask(threadID, choiceID)
	keep, _ := w.desk.Hold(answerport.Prompt{
		ChoiceID: choiceID,
		ChatID:   threadID,
		RunnerID: runnerID,
		Event:    canonical.HookPermission,
		Keys:     answer.Capability{Wait: time.Minute, Keys: []string{allowKey}},
	})
	keep()
}

func (w *deskWorld) unresolved() bool {
	w.t.Helper()
	state, err := w.ledger.State(w.t.Context(), threadID)
	require.NoError(w.t, err)
	for _, pending := range state.PendingAsks() {
		if pending.AskID == choiceOne {
			return true
		}
	}
	return false
}

type awaited struct {
	stdout []byte
	err    error
}

func (w *deskWorld) await(
	ctx context.Context,
) (
	out chan awaited,
) {
	out = make(chan awaited, 1)
	go func() {
		stdout, err := w.desk.Await(ctx, choiceOne)
		out <- awaited{stdout: stdout, err: err}
	}()
	return out
}

func (w *deskWorld) answerOne() error {
	return w.desk.Answer(w.t.Context(), threadID, choiceOne, []byte(answered), []string{allowOption})
}

type pendingCase struct {
	name     string
	decided  bool
	threadID string
	choiceID string
	want     bool
}

func (tc pendingCase) check(
	t *testing.T,
) {
	w := newDeskWorld(t)
	w.hold(threadID, choiceOne, runnerOne)
	if tc.decided {
		require.NoError(t, w.answerOne())
	}

	held, ok := w.desk.Pending(tc.choiceID, tc.threadID)

	assert.Equal(t, tc.want, ok)
	assert.Equal(t, tc.want, held.RunnerID == runnerOne)
}

func TestAnswerDeskPendingNamesOnlyUndecidedPromptsOfItsThread(t *testing.T) {
	cases := []pendingCase{
		{name: "a held prompt", threadID: threadID, choiceID: choiceOne, want: true},
		{name: "another thread", threadID: threadTwo, choiceID: choiceOne},
		{name: "another choice", threadID: threadID, choiceID: choiceTwo},
		{name: "a decided prompt", decided: true, threadID: threadID, choiceID: choiceOne},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestAnswerDeskHoldsAPromptUntilItIsDropped(t *testing.T) {
	w := newDeskWorld(t)
	assert.False(t, w.desk.Holds(choiceOne))

	w.hold(threadID, choiceOne, runnerOne)
	assert.True(t, w.desk.Holds(choiceOne))

	w.desk.ReleaseRunner(runnerOne)
	assert.False(t, w.desk.Holds(choiceOne))
}

func TestAnswerDeskHoldingAPromptAgainReleasesTheRelayHoldingTheFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		w.hold(threadID, choiceOne, runnerOne)
		first := w.await(t.Context())
		synctest.Wait()

		w.hold(threadID, choiceOne, runnerOne)
		synctest.Wait()

		got := <-first
		require.NoError(t, got.err)
		assert.Empty(t, got.stdout)
		assert.True(t, w.desk.Holds(choiceOne))
	})
}

func TestAnswerDeskReleaseRunnerFreesOnlyThatRunnersPrompts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		w.hold(threadID, choiceOne, runnerOne)
		w.hold(threadTwo, choiceTwo, runnerTwo)
		mine := w.await(t.Context())
		synctest.Wait()

		w.desk.ReleaseRunner(runnerOne)
		synctest.Wait()

		got := <-mine
		require.NoError(t, got.err)
		assert.Empty(t, got.stdout)
		assert.False(t, w.desk.Holds(choiceOne))
		assert.True(t, w.desk.Holds(choiceTwo))
		assert.True(t, w.unresolved(), "a dead runner's release writes nothing")
	})
}

type withdrawCase struct {
	name            string
	earlier         bool
	released        bool
	releasedEarlier bool
	wantHeld        bool
}

func (tc withdrawCase) check(
	t *testing.T,
) {
	w := newDeskWorld(t)
	if tc.earlier {
		w.hold(threadID, choiceOne, runnerOne)
	}
	_, withdraw := w.desk.Hold(answerport.Prompt{ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerTwo})
	if tc.released {
		w.desk.ReleaseRunner(runnerTwo)
	}
	if tc.releasedEarlier {
		w.desk.ReleaseRunner(runnerOne)
	}

	withdraw()

	held, waiting := w.desk.Pending(choiceOne, threadID)
	assert.Equal(t, tc.wantHeld, waiting)
	assert.Equal(t, tc.wantHeld, held.RunnerID == runnerOne)
}

func TestAnswerDeskWithdrawingAHoldLeavesThePromptAsItWas(t *testing.T) {
	cases := []withdrawCase{
		{name: "a first hold leaves nothing"},
		{name: "a replaced hold comes back", earlier: true, wantHeld: true},
		{name: "a hold released meanwhile stays released", earlier: true, released: true},
		{name: "a replaced hold released meanwhile stays released", earlier: true, releasedEarlier: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type earlierRelayCase struct {
	name           string
	answeredWithin bool
}

func (tc earlierRelayCase) check(
	t *testing.T,
) {
	w := newDeskWorld(t)
	w.hold(threadID, choiceOne, runnerOne)
	waiting := w.await(t.Context())
	synctest.Wait()
	_, withdraw := w.desk.Hold(answerport.Prompt{ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerOne})
	if tc.answeredWithin {
		require.NoError(t, w.answerOne())
	}

	withdraw()
	if !tc.answeredWithin {
		require.NoError(t, w.answerOne())
	}

	got := <-waiting
	require.NoError(t, got.err)
	assert.Equal(t, answered, string(got.stdout))
}

func TestAnswerDeskWithdrawingAHoldKeepsTheEarlierRelayWaiting(t *testing.T) {
	cases := []earlierRelayCase{
		{name: "an answer after the withdrawal"},
		{name: "an answer before the withdrawal", answeredWithin: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, tc.check)
		})
	}
}

type abandonCase struct {
	name        string
	decided     bool
	released    bool
	wantPending bool
}

func (tc abandonCase) check(
	t *testing.T,
) {
	w := newDeskWorld(t)
	w.hold(threadID, choiceOne, runnerOne)
	if tc.decided {
		require.NoError(t, w.answerOne())
	}
	if tc.released {
		w.desk.ReleaseRunner(runnerOne)
	}

	w.desk.Abandon(t.Context(), choiceOne)

	assert.False(t, w.desk.Holds(choiceOne))
	assert.Equal(t, tc.wantPending, w.unresolved())
}

func TestAnswerDeskAbandon(t *testing.T) {
	cases := []abandonCase{
		{name: "an undecided prompt closes as proceeded"},
		{name: "a decided prompt is already closed", decided: true},
		{name: "a prompt nobody holds is left alone", released: true, wantPending: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestAnswerDeskAwaitReturnsAnAnswerThatCameFirst(t *testing.T) {
	w := newDeskWorld(t)
	w.hold(threadID, choiceOne, runnerOne)
	require.NoError(t, w.answerOne())

	stdout, err := w.desk.Await(t.Context(), choiceOne)

	require.NoError(t, err)
	assert.Equal(t, answered, string(stdout))
	assert.False(t, w.desk.Holds(choiceOne))
}

func TestAnswerDeskAwaitWakesWhenTheAnswerArrives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		w.hold(threadID, choiceOne, runnerOne)
		waiting := w.await(t.Context())
		synctest.Wait()

		require.NoError(t, w.answerOne())

		got := <-waiting
		require.NoError(t, got.err)
		assert.Equal(t, answered, string(got.stdout))
	})
}

func TestAnswerDeskAwaitIsEmptyForAPromptNobodyHolds(t *testing.T) {
	w := newDeskWorld(t)

	stdout, err := w.desk.Await(t.Context(), choiceOne)

	require.NoError(t, err)
	assert.Empty(t, stdout)
}

func TestAnswerDeskAwaitForgetsAnAnswerOnceItsRetentionPassed(t *testing.T) {
	w := newDeskWorld(t)
	w.hold(threadID, choiceOne, runnerOne)
	require.NoError(t, w.answerOne())
	w.clock.advance(2 * time.Minute)

	stdout, err := w.desk.Await(t.Context(), choiceOne)

	require.NoError(t, err)
	assert.Empty(t, stdout)
}

func TestAnswerDeskAwaitClosesThePromptAsProceededWhenItsBudgetRunsOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		w.hold(threadID, choiceOne, runnerOne)
		waiting := w.await(t.Context())
		synctest.Wait()

		w.clock.expire()

		got := <-waiting
		require.NoError(t, got.err)
		assert.Empty(t, got.stdout)
		assert.False(t, w.desk.Holds(choiceOne))
		assert.False(t, w.unresolved())
	})
}

func TestAnswerDeskAwaitAbandonsThePromptWhenItsCallerGoesAway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newDeskWorld(t)
		w.hold(threadID, choiceOne, runnerOne)
		ctx, cancel := context.WithCancel(t.Context())
		waiting := w.await(ctx)
		synctest.Wait()

		cancel()

		got := <-waiting
		require.ErrorIs(t, got.err, context.Canceled)
		assert.False(t, w.desk.Holds(choiceOne))
		assert.False(t, w.unresolved())
	})
}

func TestAnswerDeskAwaitWaitsForAnAnswerBeingRecordedWhenItsBudgetRunsOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newGatedLedger()
		w := newDeskWorldOver(t, gate.over)
		w.hold(threadID, choiceOne, runnerOne)
		waiting := w.await(t.Context())
		answering := make(chan error, 1)
		go func() {
			answering <- w.answerOne()
		}()
		gate.waitEntered()
		synctest.Wait()

		w.clock.expire()
		synctest.Wait()
		gate.open()

		require.NoError(t, <-answering)
		got := <-waiting
		require.NoError(t, got.err)
		assert.Equal(t, answered, string(got.stdout))
	})
}
