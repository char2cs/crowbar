package snapshot_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	threadsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const testEpoch = 1_000

func testTime() time.Time { return time.Unix(testEpoch, 0).UTC() }

type fakeRecords struct {
	mu      sync.Mutex
	records map[string]threadrecord.Record
	gets    int
	err     error
}

func (f *fakeRecords) Get(
	_ context.Context,
	threadID string,
) (
	threadrecord.Record,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.gets++
	if f.err != nil {
		return threadrecord.Record{}, f.err
	}
	record, ok := f.records[threadID]
	if !ok {
		return threadrecord.Record{}, fault.ErrNotFound
	}
	return record, nil
}

type fakeViews struct {
	states map[string]transcript.AliasLedgerState
	errs   map[string]error
	onRead func()
	reads  map[string]int
}

func (f *fakeViews) View(
	_ context.Context,
	threadID string,
	fn func(transcript.AliasLedgerState) error,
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
		st = transcript.AliasLedgerState{ChatID: threadID}
	}
	return fn(st)
}

type fakeRuntime struct {
	mu       sync.Mutex
	phases   map[string]phase.Phase
	live     map[string]threadsession.Runner
	sessions map[string]string
	waits    map[string]transcript.AliasAgentTerminalWait
}

func newFakeRuntime() *fakeRuntime {
	return &fakeRuntime{
		phases:   map[string]phase.Phase{},
		live:     map[string]threadsession.Runner{},
		sessions: map[string]string{},
		waits:    map[string]transcript.AliasAgentTerminalWait{},
	}
}

func (r *fakeRuntime) place(
	runner threadsession.Runner,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.live[runner.CurrentChatID] = runner
}

func (r *fakeRuntime) Of(
	threadID string,
) phase.Phase {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.phases[threadID]
}

func (r *fakeRuntime) TerminalWait(
	threadID string,
) transcript.AliasAgentTerminalWait {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.waits[threadID]
}

func (r *fakeRuntime) ByThread(
	threadID string,
) (
	threadsession.Runner,
	bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	runner, ok := r.live[threadID]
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
	announcements []snapshot.Announcement
}

func (r *recordingAnnouncer) Announce(
	announcement snapshot.Announcement,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.announcements = append(r.announcements, announcement)
}

func (r *recordingAnnouncer) last(
	t *testing.T,
) snapshot.Announcement {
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
	threads *snapshot.Threads
	records *fakeRecords
	views   *fakeViews
	runtime *fakeRuntime
	rec     *recordingAnnouncer
}

func newOwner(
	records ...threadrecord.Record,
) (
	o owner,
) {
	o = owner{
		records: &fakeRecords{records: map[string]threadrecord.Record{}},
		views:   &fakeViews{states: map[string]transcript.AliasLedgerState{}, errs: map[string]error{}},
		runtime: newFakeRuntime(),
		rec:     &recordingAnnouncer{},
	}
	for _, record := range records {
		o.records.records[record.ID] = record
	}
	o.threads = snapshot.NewThreads(1000, o.records, o.views, snapshot.Runtime{
		Phases: o.runtime, Waits: o.runtime, Runners: o.runtime, Terminals: o.runtime,
	}, o.rec)
	return o
}

func boundTo(
	t *testing.T,
	sessions ...[2]string,
) (
	st transcript.AliasLedgerState,
) {
	t.Helper()
	st = transcript.AliasLedgerState{ChatID: "t1"}
	for i, ps := range sessions {
		row, err := ledger.Assign(st, ps[0], ps[1])
		require.NoError(t, err)
		row.Seq, row.At = int64(i+1), testTime()
		st.Apply(row)
	}
	return st
}

func liveRunnerOf() threadsession.Runner {
	return threadsession.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "claude", StartedAt: testTime()}
}

func TestThreadsGetBuildsTheViewFromRecordLedgerAndRuntime(t *testing.T) {
	o := newOwner(threadrecord.Record{ID: "t1", SpaceID: "s1", ProviderID: "claude"})
	o.views.states["t1"] = boundTo(t, [2]string{"claude", "S1"})
	o.runtime.place(liveRunnerOf())
	o.runtime.sessions["r1"] = "term-1"
	o.runtime.phases["t1"] = phase.PhaseSwitching
	o.runtime.waits["t1"] = transcript.AliasAgentTerminalWait{Waiting: true, Kind: domain.AgentTerminalWaitTrust}

	got, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "s1", got.Record.SpaceID)
	assert.Equal(t, liveRunnerOf(), *got.Live)
	assert.Equal(t, phase.PhaseSwitching, got.Phase)
	assert.Equal(t, "term-1", got.AttachedSessionID)
	assert.True(t, got.TerminalWait.Waiting)
	session, ok := got.Conversation()
	require.True(t, ok)
	assert.Equal(t, "S1", session.SessionID)
}

func TestThreadsGetPhaseWithoutARunnerIsDormant(t *testing.T) {
	o := newOwner(threadrecord.Record{ID: "t1"})

	got, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, phase.PhaseDormant, got.Phase)
	assert.Nil(t, got.Live)
}

func TestThreadsGetPhaseWithARunnerIsLive(t *testing.T) {
	o := newOwner(threadrecord.Record{ID: "t1"})
	o.runtime.place(liveRunnerOf())

	got, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, phase.PhaseLive, got.Phase)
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
	o := newOwner(threadrecord.Record{ID: "t1"})
	o.records.err = errors.New("disk gone")

	_, err := o.threads.Get(t.Context(), "t1")

	require.ErrorIs(t, err, o.records.err)
}

func TestThreadsGetReadsEachSourceOnce(t *testing.T) {
	o := newOwner(threadrecord.Record{ID: "t1"})

	first, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	o.views.errs["t1"] = errors.New("disk gone")
	second, err := o.threads.Get(t.Context(), "t1")

	require.NoError(t, err, "facts once held are not read again")
	assert.Equal(t, first.Version, second.Version)
	assert.Equal(t, 1, o.views.reads["t1"])
	assert.Equal(t, 1, o.records.gets)
}

func TestThreadsGetManySkipsUnknownThreadsAndKeepsOrder(t *testing.T) {
	o := newOwner(threadrecord.Record{ID: "t1"}, threadrecord.Record{ID: "t2"})

	got, err := o.threads.GetMany(t.Context(), []string{"t2", "nope", "t1"})

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, []string{"t2", "t1"}, []string{got[0].Record.ID, got[1].Record.ID})
}

func TestThreadsGetManyFailsOnAStoreError(t *testing.T) {
	o := newOwner(threadrecord.Record{ID: "t1"})
	o.records.err = errors.New("disk gone")

	_, err := o.threads.GetMany(t.Context(), []string{"t1"})

	require.ErrorIs(t, err, o.records.err)
}

func TestThreadsGetDeletedThreadIsNotFound(t *testing.T) {
	o := newOwner(threadrecord.Record{ID: "t1"})
	o.threads.Changed(t.Context(), snapshot.ThreadChange{ThreadID: "t1", Forgotten: true})

	_, err := o.threads.Get(t.Context(), "t1")

	require.ErrorIs(t, err, snapshot.ErrThreadDeleted)
	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestThreadsGetUnreadableLedgerLeavesOnlyItsThreadWithoutFacts(t *testing.T) {
	o := newOwner(threadrecord.Record{ID: "t1", ProviderID: "p1"}, threadrecord.Record{ID: "t2"}, threadrecord.Record{ID: "t3"})
	o.views.errs["t2"] = fmt.Errorf("scan: %w", transcript.ErrLedgerUnreadableRow)
	o.views.errs["t3"] = errors.New("disk gone")
	o.views.states["t1"] = boundTo(t, [2]string{"p1", "S1"})

	for range 2 {
		got, err := o.threads.GetMany(t.Context(), []string{"t1", "t2"})
		require.NoError(t, err)
		require.Len(t, got, 2)
		session, ok := got[0].Conversation()
		require.True(t, ok)
		assert.Equal(t, "S1", session.SessionID)
		assert.Equal(t, snapshot.LedgerFacts{}, got[1].Ledger)
	}
	assert.Equal(t, 1, o.views.reads["t2"])

	_, err := o.threads.GetMany(t.Context(), []string{"t1", "t3"})
	require.Error(t, err)
}
