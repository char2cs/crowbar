package thread_test

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var (
	_ thread.DeleteSubtree     = port.PlacementTree(nil)
	_ thread.CreateFooters     = port.FooterDeclarer(nil)
	_ thread.CreateRoots       = port.PlacementFolders(nil)
	_ thread.RecoverOperations = port.Operations(nil)
)

const (
	rootDir   = "/space"
	folderDir = "/space/wt"
	folderKey = "f1"
	ownerID   = "git"
)

type placed struct {
	space     string
	thread    domainthread.ID
	placement folder.Placement
}

type fakePlacement struct {
	mu     sync.Mutex
	fail   error
	placed []placed
	paths  map[string]string
	states map[string]folder.State
	owners map[string]string
}

func (p *fakePlacement) Place(
	_ context.Context,
	space string,
	id domainthread.ID,
	placement folder.Placement,
) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fail != nil {
		return p.fail
	}
	p.placed = append(p.placed, placed{space: space, thread: id, placement: placement})
	return nil
}

func (p *fakePlacement) Path(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	return p.paths[folderID], nil
}

func (p *fakePlacement) State(
	_ context.Context,
	folderID string,
) (
	folder.State,
	error,
) {
	if state, ok := p.states[folderID]; ok {
		return state, nil
	}
	return folder.Ready(), nil
}

func (p *fakePlacement) Owner(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	return p.owners[folderID], nil
}

type fakeLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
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

type fakeFooters map[extension.ID]bool

func (f fakeFooters) DeclaresFooter(
	_ context.Context,
	extension extension.ID,
) (
	bool,
	error,
) {
	return f[extension], nil
}

type fakeRoots struct{}

func (fakeRoots) Root(
	context.Context,
	string,
) (
	string,
	error,
) {
	return rootDir, nil
}

type fakePermissions struct {
	fallback string
	levels   []string
}

func (p fakePermissions) Default(
	context.Context,
) (
	string,
	error,
) {
	return p.fallback, nil
}

func (p fakePermissions) Levels(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return p.levels, nil
}

type fakePrompts struct {
	delivered map[string]string
	err       error
}

func (p *fakePrompts) Deliver(
	_ context.Context,
	id string,
	prompt string,
) error {
	if p.err != nil {
		return p.err
	}
	p.delivered[id] = prompt
	return nil
}

type fakeSubtree map[string][]string

func (s fakeSubtree) Subtree(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	if members, ok := s[id]; ok {
		return members, nil
	}
	return []string{id}, nil
}

type fakeStopper struct {
	running *thread.LiveRunning
	stopped []string
}

func (s *fakeStopper) Stop(
	_ context.Context,
	id string,
) error {
	s.stopped = append(s.stopped, id)
	s.running.End(id)
	return nil
}

type fakeOperations []string

func (o fakeOperations) OpenCreates(
	context.Context,
) (
	[]string,
	error,
) {
	return o, nil
}

type fakeRunners map[string]string

func (r fakeRunners) ByRunner(
	runnerID string,
) (
	runner model.Runner,
	ok bool,
) {
	threadID, ok := r[runnerID]
	return model.Runner{ID: runnerID, CurrentChatID: threadID}, ok
}

type world struct {
	h          harness
	threads    *thread.Thread
	placement  *fakePlacement
	ledger     *fakeLedger
	footers    fakeFooters
	prompts    *fakePrompts
	subtree    fakeSubtree
	stopper    *fakeStopper
	running    *thread.LiveRunning
	operations *fakeOperations
	runners    fakeRunners
}

func newWorld(
	t *testing.T,
) (
	w world,
) {
	t.Helper()
	h := open(t)
	running := thread.NewLiveRunning()
	w = world{
		h:          h,
		placement:  &fakePlacement{paths: map[string]string{folderKey: folderDir}, states: map[string]folder.State{}, owners: map[string]string{folderKey: ownerID}},
		ledger:     &fakeLedger{states: map[string]ledger.State{}},
		footers:    fakeFooters{},
		prompts:    &fakePrompts{delivered: map[string]string{}},
		subtree:    fakeSubtree{},
		stopper:    &fakeStopper{running: running},
		running:    running,
		operations: &fakeOperations{},
		runners:    fakeRunners{},
	}
	w.threads = thread.New(thread.CreateDeps{
		Records:     h.records,
		Running:     running,
		Placement:   w.placement,
		Owners:      w.placement,
		Ledger:      w.ledger,
		Footers:     w.footers,
		Roots:       fakeRoots{},
		Permissions: fakePermissions{fallback: "default", levels: []string{"default", "plan"}},
		Providers:   fakeProviders{},
		Prompts:     w.prompts,
		Subtree:     w.subtree,
		Stopper:     w.stopper,
		Operations:  w.operations,
		Runners:     w.runners,
		Now:         createdAt,
	})
	return w
}

func (w world) spec(
	id string,
) thread.CreateSpec {
	return thread.CreateSpec{ID: id, SpaceID: spaceID, Folder: folderKey, Prompt: "hello", ProviderID: "claude", Surface: thread.SurfaceChat}
}

func (w world) pending(
	t *testing.T,
	id string,
) (
	record thread.Record,
) {
	t.Helper()
	record, err := w.threads.Create(t.Context(), w.spec(id))
	require.NoError(t, err)
	return record
}

func TestThreads_StateIsRunningWhileATurnIsInProgress(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	_, err := w.threads.Start(t.Context(), threadID)
	require.NoError(t, err)

	idle, err := w.threads.State(t.Context(), threadID)
	require.NoError(t, err)
	w.running.Begin(threadID)
	busy, err := w.threads.State(t.Context(), threadID)
	require.NoError(t, err)

	assert.Equal(t, thread.StateReady, idle)
	assert.Equal(t, thread.StateRunning, busy)
}

func TestThreads_GetAndStateOfAMissingThread(t *testing.T) {
	w := newWorld(t)

	_, getErr := w.threads.Get(t.Context(), "missing")
	_, stateErr := w.threads.State(t.Context(), "missing")

	require.ErrorIs(t, getErr, thread.ErrNotFound)
	require.ErrorIs(t, stateErr, thread.ErrNotFound)
}

type fakeProviders struct{}

func (fakeProviders) RequireEnabled(
	context.Context,
	string,
) error {
	return nil
}
