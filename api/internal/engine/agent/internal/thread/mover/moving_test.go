package mover_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/mover"

	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	spaceID   = "s1"
	threadID  = "t1"
	folderDir = "/space/wt"
	rootDir   = "/space"
	targetKey = "f2"
	targetDir = "/space/wt2"
	requestID = "req-1"
)

type faults map[string]func() error

func (f faults) at(
	step string,
) error {
	fault, broken := f[step]
	if !broken {
		return nil
	}
	delete(f, step)
	return fault()
}

type memory struct {
	rows   map[string]record.Record
	faults faults
}

func (m *memory) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	if err := m.faults.at("record"); err != nil {
		return record.Record{}, err
	}
	row, ok := m.rows[id]
	if !ok {
		return record.Record{}, record.ErrNotFound
	}
	return row, nil
}

func (m *memory) Apply(
	_ context.Context,
	c asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	if err := m.faults.at("cwd"); err != nil {
		return record.Record{}, err
	}
	var current *record.Record
	if row, ok := m.rows[c.AggregateID()]; ok {
		current = &row
	}
	if err := c.Validate(current); err != nil {
		return record.Record{}, err
	}
	next := c.EmitEvent(current)
	m.rows[c.AggregateID()] = next
	return next, nil
}

type fakeLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
	faults faults
}

func (l *fakeLedger) Do(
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
	if err := l.faults.at("begin"); err != nil {
		return nil, ledger.State{}, err
	}
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, ledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *fakeLedger) Append(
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
	if err := l.faults.at("finish"); err != nil {
		return nil, ledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *fakeLedger) State(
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

func (l *fakeLedger) appendLocked(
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

type placed struct {
	Space     string
	Thread    domainthread.ID
	Placement folder.Placement
	Following []string
}

type placement struct {
	paths  map[string]string
	states map[string]folder.State
	placed []placed
	put    []placed
	at     *folder.Placement
	faults faults
}

func (p *placement) Standing(
	context.Context,
	domainthread.ID,
) (
	*folder.Placement,
	error,
) {
	return p.at, p.faults.at("standing")
}

func (p *placement) Place(
	_ context.Context,
	space string,
	id domainthread.ID,
	at folder.Placement,
) error {
	if err := p.faults.at("place"); err != nil {
		return err
	}
	p.placed = append(p.placed, placed{Space: space, Thread: id, Placement: at})
	p.at = &at
	return nil
}

func (p *placement) Put(
	_ context.Context,
	space string,
	id domainthread.ID,
	drop folder.Drop,
) error {
	if err := p.faults.at("place"); err != nil {
		return err
	}
	p.put = append(p.put, placed{Space: space, Thread: id, Placement: drop.At, Following: drop.Following})
	p.at = &drop.At
	return nil
}

func (p *placement) Path(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	if folderID == "" {
		return "", errNoSuchFolder
	}
	return p.paths[folderID], p.faults.at("path")
}

func (p *placement) State(
	_ context.Context,
	folderID string,
) (
	folder.State,
	error,
) {
	if folderID == "" {
		return folder.State{}, errNoSuchFolder
	}
	if err := p.faults.at("target"); err != nil {
		return folder.State{}, err
	}
	if state, ok := p.states[folderID]; ok {
		return state, nil
	}
	return folder.Ready(), nil
}

type world struct {
	faults    faults
	records   *memory
	ledger    *fakeLedger
	placement *placement
	moving    mover.Mover
}

var errNoSuchFolder = errors.New("no such folder")

func newWorld(
	state string,
) (
	w *world,
) {
	broken := faults{}
	w = &world{
		faults:    broken,
		records:   &memory{rows: map[string]record.Record{threadID: {ID: threadID, SpaceID: spaceID, Cwd: folderDir, State: state}}, faults: broken},
		ledger:    &fakeLedger{states: map[string]ledger.State{}, faults: broken},
		placement: &placement{paths: map[string]string{targetKey: targetDir}, states: map[string]folder.State{}, faults: broken},
	}
	w.moving = mover.New(
		w.ledger,
		w.placement,
		w.records,
		func(
			context.Context,
			string,
		) (
			string,
			error,
		) {
			return rootDir, nil
		},
	)
	return w
}

func requestUnorderedMove(
	t *testing.T,
	w *world,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{
		Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, ParentID: "parent", ToDir: targetDir,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func requestMove(
	t *testing.T,
	w *world,
	phase string,
) {
	t.Helper()
	order := 3
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{
		Phase: phase, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: targetDir,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func TestMoverNew_BuildsAMoverOverItsCollaborators(t *testing.T) {
	w := newWorld(record.StatePending)

	err := w.moving.FailMove(t.Context(), threadID, requestID, "nothing pending")

	require.ErrorIs(t, err, record.ErrNoPendingMove)
}
