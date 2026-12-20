package store_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/runstate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
)

type fakeRecords struct {
	mu      sync.Mutex
	records map[string]modelrecord.Record
	gets    int
	Err     error
}

func (f *fakeRecords) Get(
	_ context.Context,
	threadID string,
) (
	modelrecord.Record,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.gets++
	if f.Err != nil {
		return modelrecord.Record{}, f.Err
	}
	record, ok := f.records[threadID]
	if !ok {
		return modelrecord.Record{}, modelrecord.ErrNotFound
	}
	return record, nil
}

type fakeViews struct {
	states map[string]ledger.State
	errs   map[string]error
	onRead func()
	reads  map[string]int
}

func (f *fakeViews) View(
	_ context.Context,
	threadID string,
	fn func(ledger.State) error,
) error {
	if f.reads == nil {
		f.reads = map[string]int{}
	}
	f.reads[threadID]++
	if f.onRead != nil {
		f.onRead()
	}
	if err := f.errs[threadID]; err != nil {
		return err
	}
	st, ok := f.states[threadID]
	if !ok {
		st = ledger.State{ChatID: threadID}
	}
	return fn(st)
}

type fakeRuntime struct {
	mu       sync.Mutex
	phases   map[string]model.Phase
	Live     map[string]model.Runner
	sessions map[string]string
	waits    map[string]terminal.Wait
}

func newFakeRuntime() *fakeRuntime {
	return &fakeRuntime{
		phases:   map[string]model.Phase{},
		Live:     map[string]model.Runner{},
		sessions: map[string]string{},
		waits:    map[string]terminal.Wait{},
	}
}

func (r *fakeRuntime) place(
	runner model.Runner,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Live[runner.CurrentChatID] = runner
}

func (r *fakeRuntime) Of(
	threadID string,
) model.Phase {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.phases[threadID]
}

func (r *fakeRuntime) TerminalWait(
	threadID string,
) terminal.Wait {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.waits[threadID]
}

func (r *fakeRuntime) ByThread(
	threadID string,
) (
	model.Runner,
	bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	runner, ok := r.Live[threadID]
	return runner, ok
}

func (r *fakeRuntime) TerminalSession(
	runnerID string,
) (
	string,
	bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	session, ok := r.sessions[runnerID]
	return session, ok
}

type recordingAnnouncer struct {
	mu            sync.Mutex
	announcements []state.Announcement
}

func (r *recordingAnnouncer) Announce(
	announcement state.Announcement,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.announcements = append(r.announcements, announcement)
}

func (r *recordingAnnouncer) last(
	t *testing.T,
) state.Announcement {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	require.NotEmpty(t, r.announcements)
	return r.announcements[len(r.announcements)-1]
}

func (r *recordingAnnouncer) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.announcements)
}

type owner struct {
	threads store.Threads
	changes store.Changes
	records *fakeRecords
	views   *fakeViews
	runtime *fakeRuntime
	rec     *recordingAnnouncer
}

func newOwner(
	records ...modelrecord.Record,
) (
	o owner,
) {
	o = owner{
		records: &fakeRecords{records: map[string]modelrecord.Record{}},
		views:   &fakeViews{states: map[string]ledger.State{}, errs: map[string]error{}},
		runtime: newFakeRuntime(),
		rec:     &recordingAnnouncer{},
	}
	for _, record := range records {
		o.records.records[record.ID] = record
	}
	o.threads, o.changes = store.NewThreads(1000, o.records, o.views, runstate.Runtime{
		Phases: o.runtime, Waits: o.runtime, Runners: o.runtime, Terminals: o.runtime,
	}, o.rec)
	return o
}

func liveRunnerOf() model.Runner {
	return model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "claude", StartedAt: threadfix.TestTime()}
}

func TestThreadsGetBuildsTheViewFromRecordLedgerAndRuntime(t *testing.T) {
	o := newOwner(modelrecord.Record{ID: "t1", SpaceID: "s1", ProviderID: "claude"})
	o.views.states["t1"] = threadfix.BoundTo(t, [2]string{"claude", "S1"})
	o.runtime.place(liveRunnerOf())
	o.runtime.sessions["r1"] = "term-1"
	o.runtime.phases["t1"] = model.PhaseSwitching
	o.runtime.waits["t1"] = terminal.Wait{Waiting: true, Kind: terminal.WaitTrust}

	got, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "s1", got.Record.SpaceID)
	assert.Equal(t, liveRunnerOf(), *got.Live)
	assert.Equal(t, model.PhaseSwitching, got.Phase)
	assert.Equal(t, "term-1", got.AttachedSessionID)
	assert.True(t, got.TerminalWait.Waiting)
	session, ok := got.Conversation()
	require.True(t, ok)
	assert.Equal(t, "S1", session.SessionID)
}

func TestThreadsGetPhaseWithoutARunnerIsDormant(t *testing.T) {
	o := newOwner(modelrecord.Record{ID: "t1"})

	got, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, model.PhaseDormant, got.Phase)
	assert.Nil(t, got.Live)
}

func TestThreadsGetPhaseWithARunnerIsLive(t *testing.T) {
	o := newOwner(modelrecord.Record{ID: "t1"})
	o.runtime.place(liveRunnerOf())

	got, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, model.PhaseLive, got.Phase)
}

func TestThreadsGetUnknownThreadIsNotFoundAndLeavesNoState(t *testing.T) {
	o := newOwner()

	_, err := o.threads.Get(t.Context(), "nope")

	require.Error(t, err)
	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
	_, err = o.threads.Get(t.Context(), "nope")
	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestThreadsGetRecordStoreFailureIsReturned(t *testing.T) {
	o := newOwner(modelrecord.Record{ID: "t1"})
	o.records.Err = errors.New("disk gone")

	_, err := o.threads.Get(t.Context(), "t1")

	require.ErrorIs(t, err, o.records.Err)
}

func TestThreadsGetReadsEachSourceOnce(t *testing.T) {
	o := newOwner(modelrecord.Record{ID: "t1"})

	first, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	o.views.errs["t1"] = errors.New("disk gone")
	second, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err, "facts once held are not read again")
	assert.Equal(t, first.Version, second.Version)
	assert.Equal(t, 1, o.views.reads["t1"])
	assert.Equal(t, 1, o.records.gets)
}

func TestThreadsGetDeletedThreadIsNotFound(t *testing.T) {
	o := newOwner(modelrecord.Record{ID: "t1"})
	o.changes.Changed(t.Context(), state.ThreadChange{ThreadID: "t1", Forgotten: true})

	_, err := o.threads.Get(t.Context(), "t1")

	require.ErrorIs(t, err, frame.ErrThreadDeleted)
	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestThreadsGetUnreadableLedgerLeavesOnlyItsThreadWithoutFacts(t *testing.T) {
	o := newOwner(modelrecord.Record{ID: "t1", ProviderID: "p1"}, modelrecord.Record{ID: "t2"}, modelrecord.Record{ID: "t3"})
	o.views.errs["t2"] = fmt.Errorf("scan: %w", ledger.ErrUnreadableRow)
	o.views.errs["t3"] = errors.New("disk gone")
	o.views.states["t1"] = threadfix.BoundTo(t, [2]string{"p1", "S1"})

	for range 2 {
		first, err := o.threads.Get(t.Context(), "t1")
		require.NoError(t, err)
		session, ok := first.Conversation()
		require.True(t, ok)
		assert.Equal(t, "S1", session.SessionID)
		second, err := o.threads.Get(t.Context(), "t2")
		require.NoError(t, err)
		assert.Equal(t, state.LedgerFacts{}, second.Ledger)
	}
	assert.Equal(t, 1, o.views.reads["t2"])

	_, err := o.threads.Get(t.Context(), "t3")
	require.Error(t, err)
}
