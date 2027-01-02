package prompt_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/stretchr/testify/assert"
)

const (
	threadID  = "t1"
	requestID = "11111111-1111-4111-8111-111111111111"
)

type stub struct {
	records map[string]record.Record
}

func (s *stub) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	row, ok := s.records[id]
	if !ok {
		return record.Record{}, record.ErrDeleted
	}
	return row, nil
}

func (s *stub) ByThread(
	threadID string,
) (
	runner model.Runner,
	ok bool,
) {
	return runner, ok
}

func (s *stub) ByRunner(
	runnerID string,
) (
	runner model.Runner,
	ok bool,
) {
	return runner, ok
}

func (s *stub) Unending(
	runnerID string,
) (
	runner model.Runner,
	ok bool,
) {
	return runner, ok
}

func (s *stub) View(
	threadID string,
) (
	view table.View,
	ok bool,
) {
	return view, ok
}

func (s *stub) AwaitDormant(
	ctx context.Context,
	threadID string,
) (
	runner model.Runner,
	live bool,
	err error,
) {
	return runner, live, err
}

func (s *stub) InTurnOrder(
	threadID string,
	run func(),
) {
}

func (s *stub) BeginLaunch(
	runnerID string,
) (
	end func(),
) {
	return end
}

func (s *stub) Launching(
	runnerID string,
) (
	launching bool,
) {
	return launching
}

func (s *stub) Resolve(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	target submission.Target[*mapping.AliasDescriptor],
	err error,
) {
	return target, err
}

func (s *stub) Home() (
	home string,
	err error,
) {
	return home, err
}

func (s *stub) FreshPromptSteps(
	d *mapping.AliasDescriptor,
) (
	steps []spawn.Step,
	ok bool,
) {
	return steps, ok
}

func (s *stub) ResumePromptSteps(
	d *mapping.AliasDescriptor,
) (
	steps []spawn.Step,
	ok bool,
) {
	return steps, ok
}

func (s *stub) ResumeArg(
	d *mapping.AliasDescriptor,
) (
	arg string,
	ok bool,
) {
	return arg, ok
}

func (s *stub) SessionAssignArg(
	d *mapping.AliasDescriptor,
) (
	arg string,
	ok bool,
) {
	return arg, ok
}

func (s *stub) SessionPinsRelay(
	d *mapping.AliasDescriptor,
) (
	pins bool,
) {
	return pins
}

func (s *stub) RestartRequired(
	d *mapping.AliasDescriptor,
	launched selection.Selection,
	desired selection.Selection,
) (
	required bool,
) {
	return required
}

func (s *stub) AttachmentsDir(
	crowbarHome string,
	threadID string,
) (
	dir string,
) {
	return dir
}

func (s *stub) Spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	in delivery.SpawnInput,
) (
	runnerID string,
	err error,
) {
	return runnerID, err
}

func (s *stub) MarkDisplaced(
	threadID string,
) {
}

func (s *stub) QuitOutgoing(
	ctx context.Context,
	threadID string,
) (
	err error,
) {
	return err
}

func (s *stub) Push(
	ctx context.Context,
	runnerID string,
	values map[string]string,
) (
	err error,
) {
	return err
}

func (s *stub) Connected(
	runnerID string,
) (
	connected bool,
) {
	return connected
}

func (s *stub) LoseAPISession(
	ctx context.Context,
	threadID string,
	live model.Runner,
	sessionID string,
	cause error,
) {
}

func (s *stub) Await(
	context.Context,
	string,
	func(terminal.ScreenState) bool,
) error {
	return nil
}

func (s *stub) AtWork(
	*mapping.AliasDescriptor,
	string,
) bool {
	return false
}

func (s *stub) DialogShowing(
	*mapping.AliasDescriptor,
	string,
) bool {
	return false
}

func (s *stub) Settle(
	context.Context,
	string,
) {
}

func (s *stub) Attached(
	runnerID string,
) (
	attached bool,
) {
	return attached
}

func (s *stub) Guard(
	chars []string,
	escape string,
	threadID string,
	text string,
) (
	guarded string,
) {
	return guarded
}

func (s *stub) Models(
	d *mapping.AliasDescriptor,
) (
	models []string,
) {
	return models
}

func (s *stub) Efforts(
	d *mapping.AliasDescriptor,
	modelID string,
) (
	efforts []string,
) {
	return efforts
}

func (s *stub) AssembleFresh(
	ctx context.Context,
	threadID string,
) (
	conversation string,
	err error,
) {
	return conversation, err
}

func (s *stub) AssembleResumed(
	ctx context.Context,
	threadID string,
	leftAt time.Time,
) (
	conversation string,
	err error,
) {
	return conversation, err
}

func (s *stub) Turns(
	ctx context.Context,
	threadID string,
) (
	turns []ledger.Turn,
	err error,
) {
	return turns, err
}

func (s *stub) SetSelection(
	ctx context.Context,
	id string,
	modelID string,
	effort string,
) (
	err error,
) {
	return err
}

func (s *stub) RequireEnabled(
	ctx context.Context,
	id string,
) (
	err error,
) {
	return err
}

func (s *stub) MCPEnabled(
	context.Context,
	string,
) (
	bool,
	error,
) {
	return true, nil
}

func (s *stub) Keep(
	string,
	string,
	[]byte,
) (
	string,
	error,
) {
	return "", nil
}

func (s *stub) Enter(
	ctx context.Context,
	threadID string,
	current model.Phase,
) (
	leave func(),
) {
	return leave
}

func (s *stub) ReplacementPhase(
	threadID string,
) (
	phase model.Phase,
) {
	return phase
}

func (s *stub) Interrupt(
	ctx context.Context,
	runner model.Runner,
) (
	interrupted bool,
) {
	return interrupted
}

func (s *stub) MarkEnding(
	runner model.Runner,
	cause string,
) (
	retiring bool,
) {
	return retiring
}

func (s *stub) EndMarked(
	ctx context.Context,
	runner model.Runner,
) (
	err error,
) {
	return err
}

func (s *stub) RecordInjection(
	runnerID string,
	docs ...string,
) {
}

type memoryLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
}

func newLedger() *memoryLedger {
	return &memoryLedger{states: map[string]ledger.State{}}
}

func (l *memoryLedger) Do(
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

func (l *memoryLedger) Append(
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

func (l *memoryLedger) State(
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

func (l *memoryLedger) appendLocked(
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

type emptySweep struct{}

func (emptySweep) OpenChats(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (emptySweep) Release(
	string,
) {
}

func (emptySweep) CompactingChats(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (emptySweep) Forget(
	context.Context,
	string,
) error {
	return nil
}

func newPrompt(
	records map[string]record.Record,
) *prompt.Prompt {
	s := &stub{records: records}
	parks := exclusion.NewParks()
	return prompt.New(prompt.Deps{
		RequireFolder: func(string) error { return nil },
		Holds:         lease.NewHolds(exclusion.NewLocks(), parks),
		Ledger:        newLedger(),
		Sweep:         emptySweep{},
		Parks:         parks,
		Records:       s,
		Runners:       s,
		Settling:      s,
		Order:         s,
		Launches:      s,
		Agents:        s,
		Homes:         s,
		PromptPlans:   s,
		SessionArgs:   s,
		RestartPlans:  s,
		Paths:         s,
		Spawner:       s,
		Displacer:     s,
		API:           s,
		Losses:        s,
		Screens:       s,
		AtTerminal:    func(string) bool { return true },
		Dialogs:       s,
		Commands:      s,
		Attached:      s,
		Sigils:        s,
		Offers:        s,
		Handoffs:      s,
		Selections:    s,
		Providers:     s,
		Files:         s,
		Phases:        s,
		Replacements:  s,
		Interrupts:    s,
		Endings:       s,
		Injections:    s,
	})
}

func TestPromptNew_WiresEveryStage(t *testing.T) {
	assert.NotNil(t, newPrompt(nil))
}
