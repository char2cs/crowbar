package prompt_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	corepaths "github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

const (
	threadID  = "t1"
	requestA  = "11111111-1111-4111-8111-111111111111"
	requestB  = "22222222-2222-4222-8222-222222222222"
	runnerOne = "r1"
	session   = "pty-1"
)

type memLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
}

func (l *memLedger) Do(
	_ context.Context,
	id string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, ledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *memLedger) Append(
	_ context.Context,
	id string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *memLedger) State(
	_ context.Context,
	id string,
) (
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *memLedger) appendLocked(
	id string,
	rows []ledger.Row,
) ledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.states[id] = state
	return state
}

type records struct {
	mu   sync.Mutex
	rows map[string]threadrecord.Record
}

func (r *records) Get(
	_ context.Context,
	id string,
) (
	threadrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.rows[id]
	if !ok {
		return threadrecord.Record{}, fault.ErrDeleted
	}
	return record, nil
}

func (r *records) SetSelection(
	_ context.Context,
	id string,
	model string,
	effort string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	record := r.rows[id]
	record.Model, record.Effort = model, effort
	r.rows[id] = record
	return nil
}

type agents struct {
	byProvider map[string]*descriptor.Descriptor
	err        error
}

func (a *agents) Resolve(
	_ context.Context,
	_ string,
	providerID string,
) (
	prompt.Target,
	error,
) {
	if a.err != nil {
		return prompt.Target{}, a.err
	}
	return prompt.Target{Descriptor: a.byProvider[providerID], Cwd: "/work"}, nil
}

type homes struct{ dir string }

func (h homes) Home() (
	string,
	error,
) {
	return h.dir, nil
}

type api struct {
	mu        sync.Mutex
	connected map[string]bool
	pushed    []map[string]string
	err       error
}

func (a *api) Push(
	_ context.Context,
	_ string,
	values map[string]string,
) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pushed = append(a.pushed, values)
	return a.err
}

func (a *api) Connected(
	runnerID string,
) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.connected[runnerID]
}

type terminalFake struct {
	mu     sync.Mutex
	writes []string
	err    error
}

func (t *terminalFake) CreateCommand(
	context.Context,
	string,
	string,
	[]string,
	[]string,
	func(int, string),
) (
	string,
	error,
) {
	return "", nil
}

func (t *terminalFake) TerminateGraceful(
	context.Context,
	string,
) error {
	return nil
}

func (t *terminalFake) Write(
	_ context.Context,
	_ string,
	data []byte,
) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.writes = append(t.writes, string(data))
	return t.err
}

type screens struct{ screen prompt.Screen }

func (s *screens) Screen(
	string,
) (
	prompt.Screen,
	error,
) {
	return s.screen, nil
}

type attached map[string]bool

func (a attached) Attached(
	runnerID string,
) bool {
	return a[runnerID]
}

type sigils struct{}

func (sigils) Guard(
	_ []string,
	_ string,
	_ string,
	text string,
) string {
	return text
}

type offers struct{ models, efforts []string }

func (o offers) Models(
	*descriptor.Descriptor,
) []string {
	return o.models
}

func (o offers) Efforts(
	*descriptor.Descriptor,
	string,
) []string {
	return o.efforts
}

type handoffs struct {
	conversation string
	turns        []domain.LedgerTurn
	assembled    int
	resuming     bool
	leftAt       time.Time
}

func (h *handoffs) AssembleFresh(
	context.Context,
	string,
) (
	string,
	error,
) {
	h.assembled++
	h.resuming = false
	return h.conversation, nil
}

func (h *handoffs) AssembleResumed(
	_ context.Context,
	_ string,
	leftAt time.Time,
) (
	string,
	error,
) {
	h.assembled++
	h.resuming, h.leftAt = true, leftAt
	return h.conversation, nil
}

type plans struct{}

func (plans) FreshPromptSteps(
	d *descriptor.Descriptor,
) (
	[]modelspawn.Step,
	bool,
) {
	return spawn.FreshPromptSteps(d)
}

func (plans) ResumePromptSteps(
	d *descriptor.Descriptor,
) (
	[]modelspawn.Step,
	bool,
) {
	return spawn.ResumePromptSteps(d)
}

func (plans) ResumeArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawn.ResumeArg(d)
}

func (plans) SessionAssignArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawn.SessionAssignArg(d)
}

func (plans) SessionPinsRelay(
	d *descriptor.Descriptor,
) bool {
	return spawn.SessionPinsRelay(d)
}

func (plans) RestartRequired(
	d *descriptor.Descriptor,
	launched selection.Selection,
	desired selection.Selection,
) bool {
	return discovery.RestartRequired(d, discovery.Selection(launched), discovery.Selection(desired))
}

type paths struct{}

func (paths) AttachmentsDir(
	crowbarHome string,
	threadID string,
) string {
	return corepaths.AttachmentsDir(crowbarHome, threadID)
}

func (h *handoffs) Turns(
	context.Context,
	string,
) (
	[]domain.LedgerTurn,
	error,
) {
	return h.turns, nil
}

type providers struct{ err error }

func (p *providers) RequireEnabled(
	context.Context,
	string,
) error {
	return p.err
}

type snapshots struct{}

func (snapshots) Touch(
	context.Context,
	string,
) {
}

type sweep struct{ threads []string }

func (s sweep) OpenChats(
	context.Context,
) (
	[]string,
	error,
) {
	return s.threads, nil
}

func (s sweep) CompactingChats(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (s sweep) Forget(
	context.Context,
	string,
) error {
	return nil
}

type spawner struct {
	live    *table.Table[struct{}]
	api     *api
	viaAPI  bool
	inputs  []prompt.SpawnInput
	err     error
	session string
}

func (s *spawner) Spawn(
	_ context.Context,
	threadID string,
	providerID string,
	in prompt.SpawnInput,
) (
	string,
	error,
) {
	s.inputs = append(s.inputs, in)
	if s.err != nil {
		return "", s.err
	}
	if s.viaAPI {
		s.api.mu.Lock()
		s.api.connected[in.RunnerID] = true
		s.api.mu.Unlock()
	}
	err := s.live.Add(modelsession.Runner{
		ID: in.RunnerID, ProviderID: providerID, CurrentChatID: threadID, TerminalSession: s.session,
	})
	return in.RunnerID, err
}

type displacer struct {
	live    *table.Table[struct{}]
	keep    bool
	marked  []string
	quitted []string
}

func (d *displacer) MarkDisplaced(
	threadID string,
) {
	d.marked = append(d.marked, threadID)
}

func (d *displacer) QuitOutgoing(
	_ context.Context,
	threadID string,
) error {
	d.quitted = append(d.quitted, threadID)
	if runner, ok := d.live.ByThread(threadID); ok && !d.keep {
		d.live.Remove(runner.ID)
	}
	return nil
}

type losses struct{ lost []string }

func (l *losses) LoseAPISession(
	_ context.Context,
	threadID string,
	_ modelsession.Runner,
	sessionID string,
	_ error,
) {
	l.lost = append(l.lost, threadID+"/"+sessionID)
}

type interrupts struct{ ok bool }

func (i interrupts) Interrupt(
	context.Context,
	modelsession.Runner,
) bool {
	return i.ok
}

type endings struct {
	marked []string
	ended  []string
}

func (e *endings) MarkEnding(
	_ modelsession.Runner,
	cause string,
) bool {
	e.marked = append(e.marked, cause)
	return true
}

func (e *endings) EndMarked(
	_ context.Context,
	runner modelsession.Runner,
) error {
	e.ended = append(e.ended, runner.ID)
	return nil
}

type world struct {
	prompt     *prompt.Prompt
	ledger     *memLedger
	records    *records
	live       *table.Table[struct{}]
	api        *api
	term       *terminalFake
	screens    *screens
	spawner    *spawner
	displacer  *displacer
	losses     *losses
	endings    *endings
	handoffs   *handoffs
	agents     *agents
	attached   attached
	injections *prompt.Injections
	home       string
	interrupts *interrupts
	offers     *offers
	providers  *providers
}

func descriptorOf(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(t.Context(), id, nil)
	require.NoError(t, err)
	return d
}

func newWorld(
	t *testing.T,
	provider string,
) (
	w *world,
) {
	t.Helper()
	live := table.NewTable[struct{}]()
	parks := hold.NewParks()
	w = &world{
		ledger:     &memLedger{states: map[string]ledger.State{}},
		records:    &records{rows: map[string]threadrecord.Record{threadID: {ID: threadID, ProviderID: provider}}},
		live:       live,
		api:        &api{connected: map[string]bool{}},
		term:       &terminalFake{},
		screens:    &screens{},
		spawner:    &spawner{live: live, session: "pty-2"},
		displacer:  &displacer{live: live},
		losses:     &losses{},
		endings:    &endings{},
		handoffs:   &handoffs{conversation: "earlier talk"},
		attached:   attached{},
		injections: prompt.NewInjections(),
		home:       t.TempDir(),
		interrupts: &interrupts{},
		offers:     &offers{},
		providers:  &providers{},
		agents: &agents{byProvider: map[string]*descriptor.Descriptor{
			"claude": descriptorOf(t, "claude"),
			"codex":  descriptorOf(t, "codex"),
			"hermes": descriptorOf(t, "hermes"),
		}},
	}
	w.spawner.api = w.api
	require.NoError(t, live.Add(modelsession.Runner{
		ID: runnerOne, ProviderID: provider, CurrentChatID: threadID, TerminalSession: session,
	}))
	live.MarkStarted(runnerOne)
	w.prompt = prompt.New(prompt.Deps{
		Holds:        hold.NewHolds(hold.NewLocks(), parks),
		Parks:        parks,
		Ledger:       w.ledger,
		Sweep:        sweep{threads: []string{threadID}},
		Terminal:     w.term,
		Records:      w.records,
		Runners:      live,
		Settling:     live,
		Order:        live,
		Launches:     live,
		Agents:       w.agents,
		Homes:        homes{dir: w.home},
		PromptPlans:  plans{},
		SessionArgs:  plans{},
		RestartPlans: plans{},
		Paths:        paths{},
		Spawner:      w.spawner,
		Displacer:    w.displacer,
		API:          w.api,
		Losses:       w.losses,
		Screens:      w.screens,
		Attached:     w.attached,
		Sigils:       sigils{},
		Offers:       w.offers,
		Handoffs:     w.handoffs,
		Selections:   w.records,
		Providers:    w.providers,
		Phases:       phase.NewPhases(snapshots{}),
		Replacements: live,
		Interrupts:   w.interrupts,
		Endings:      w.endings,
		Injections:   w.injections,
	})
	return w
}

func (w *world) append(
	t *testing.T,
	kind ledger.Kind,
	turnID string,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func (w *world) untouched(
	t *testing.T,
) {
	t.Helper()
}

func (w *world) turned(
	t *testing.T,
) {
	t.Helper()
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: "claude"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)
}

func (w *world) runningTurn(
	t *testing.T,
) {
	t.Helper()
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: "claude"})
}

func (w *world) pendingReceipt(
	t *testing.T,
) {
	t.Helper()
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestB, Text: "earlier", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: runnerOne,
	})
}

func (w *world) apiConnected(
	t *testing.T,
) {
	t.Helper()
	w.api.connected[runnerOne] = true
}

func (w *world) settledPrompt(
	t *testing.T,
) {
	t.Helper()
	rows, err := ledger.Settle(w.state(t), anyPending, ledger.ReasonRetracted)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, rows...)
	require.NoError(t, err)
}

func anyPending(
	ledger.Prompt,
) bool {
	return true
}

func (w *world) state(
	t *testing.T,
) ledger.State {
	t.Helper()
	st, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	return st
}

func (w *world) idleComposer(
	t *testing.T,
) {
	t.Helper()
	w.screens.screen = composerRecording(t, "idle-fresh-80x24")
}

func (w *world) pending(
	t *testing.T,
) ledger.Prompt {
	t.Helper()
	got, ok := w.state(t).Receipt(requestA)
	require.True(t, ok, "no receipt for %s", requestA)
	return got
}

func TestSendRestartsTheProviderWithTheCarrier(t *testing.T) {
	w := newWorld(t, "claude")
	w.screens.screen = prompt.Screen{Text: "draft", BracketedPaste: true}

	got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	in := w.spawner.inputs[0]
	assert.Equal(t, got.RunnerID, in.RunnerID)
	assert.Equal(t, "pty-2", got.TerminalSessionID)
	assert.Equal(t, "hello", in.PromptMessage)
	assert.Equal(t, "earlier talk", in.Conversation)
	assert.NotEmpty(t, in.FinalSteps)
	assert.Equal(t, []string{threadID}, w.displacer.marked)
	assert.Equal(t, []string{threadID}, w.displacer.quitted)
	recorded := w.pending(t)
	assert.Equal(t, ledger.DeliveryRestart, recorded.Delivery)
	assert.Equal(t, got.RunnerID, recorded.RunnerID)
}

func TestSendIsAssignedAFreshSessionWhenTheProviderPinsOne(t *testing.T) {
	w := newWorld(t, "claude")
	w.screens.screen = prompt.Screen{Text: "draft", BracketedPaste: true}

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	launch := w.spawner.inputs[0].Launch
	require.NotNil(t, launch)
	assert.NotNil(t, launch.Assign)
	assert.Empty(t, launch.ResumeID)
}

func TestSendResumesTheBoundSessionOnceItHasTurned(t *testing.T) {
	w := newWorld(t, "claude")
	w.screens.screen = prompt.Screen{Text: "draft", BracketedPaste: true}
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	in := w.spawner.inputs[0]
	assert.Equal(t, "s-1", in.Launch.ResumeID)
	assert.True(t, in.Resuming)
}
