package bus_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

const (
	waitLimit     = 5 * time.Second
	folderSource  = "folder"
	relayInterval = 50 * time.Millisecond

	threadFactJSON = `{"id":"t1","name":"thread.created","created":"2026-12-01T00:00:00Z"}`
)

type store struct {
	mu      sync.Mutex
	facts   map[string][]journal.LogFact
	floor   map[string]int64
	cursors map[string]int64
	readErr error
	letters chan event.Letter
}

func newStore() *store {
	return &store{
		facts:   map[string][]journal.LogFact{},
		floor:   map[string]int64{},
		cursors: map[string]int64{},
		letters: make(chan event.Letter, 16),
	}
}

func (s *store) appendNew(fact journal.LogFact) {
	if slices.ContainsFunc(s.facts[fact.Source], func(held journal.LogFact) bool { return held.Seq == fact.Seq }) {
		return
	}
	s.facts[fact.Source] = append(s.facts[fact.Source], fact)
}

func (s *store) Append(
	_ context.Context,
	facts ...journal.LogFact,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, fact := range facts {
		s.appendNew(fact)
	}
	return nil
}

func (s *store) Head(
	_ context.Context,
	source string,
) (
	seq int64,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.readErr != nil {
		return 0, s.readErr
	}
	seq = s.floor[source]
	for _, fact := range s.facts[source] {
		seq = max(seq, fact.Seq)
	}
	return seq, nil
}

func (s *store) ReadFrom(
	_ context.Context,
	source string,
	after int64,
	limit int,
) (
	facts []journal.LogFact,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.readErr != nil {
		return nil, s.readErr
	}
	if after < s.floor[source] {
		return nil, journal.ErrBehindRetention
	}
	for _, fact := range s.facts[source] {
		if fact.Seq > after && len(facts) < limit {
			facts = append(facts, fact)
		}
	}
	return facts, nil
}

func (s *store) Advance(
	_ context.Context,
	subscriber string,
	source string,
	seq int64,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := subscriber + "/" + source
	s.cursors[key] = max(s.cursors[key], seq)
	return nil
}

func (s *store) Cursor(
	_ context.Context,
	subscriber string,
	source string,
) (
	seq int64,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cursors[subscriber+"/"+source], nil
}

func (s *store) failReads() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readErr = errors.New("log unreadable")
}

func (s *store) Retain(
	context.Context,
	time.Time,
) error {
	return nil
}

func (s *store) Put(
	_ context.Context,
	letter event.Letter,
) error {
	s.letters <- letter
	return nil
}

func (s *store) List(
	context.Context,
	string,
) (
	letters []event.Letter,
	err error,
) {
	return nil, nil
}

func (s *store) Delete(
	context.Context,
	string,
	string,
	int64,
) error {
	return nil
}

type outboxTable struct {
	mu      sync.Mutex
	entries []journal.Entry
	last    int64
}

func (o *outboxTable) write(
	_ context.Context,
	_ any,
	fact []byte,
) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.last++
	o.entries = append(o.entries, journal.Entry{Seq: o.last, Fact: fact})
	return nil
}

func (o *outboxTable) ReadFrom(
	_ context.Context,
	after int64,
	limit int,
) (
	entries []journal.Entry,
	err error,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, entry := range o.entries {
		if entry.Seq > after && len(entries) < limit {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

func (o *outboxTable) Trim(
	_ context.Context,
	upTo int64,
) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	kept := o.entries[:0]
	for _, entry := range o.entries {
		if entry.Seq > upTo {
			kept = append(kept, entry)
		}
	}
	o.entries = kept
	return nil
}

type spaces []string

func (s spaces) Open(
	context.Context,
) (
	ids []string,
	err error,
) {
	return s, nil
}

type timer struct {
	after time.Duration
	fire  chan time.Time
}

type fakeClock struct {
	timers chan timer
}

func newClock() *fakeClock {
	return &fakeClock{timers: make(chan timer, 1024)}
}

func (c *fakeClock) After(
	d time.Duration,
) (
	fire <-chan time.Time,
) {
	ch := make(chan time.Time, 1)
	c.timers <- timer{after: d, fire: ch}
	return ch
}

func (c *fakeClock) Now() time.Time {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
}

func (c *fakeClock) release(
	t *testing.T,
	d time.Duration,
) {
	t.Helper()
	deadline := time.After(waitLimit)
	for {
		tm := c.nextTimer(t, deadline)
		if tm.after == d {
			tm.fire <- c.Now()
			return
		}
	}
}

func (c *fakeClock) nextTimer(
	t *testing.T,
	deadline <-chan time.Time,
) timer {
	t.Helper()
	select {
	case tm := <-c.timers:
		return tm
	case <-deadline:
		t.Fatal("the awaited timer was never started")
		return timer{}
	}
}

type rig struct {
	store  *store
	table  *outboxTable
	clock  *fakeClock
	spaces spaces
}

func newRig() *rig {
	return &rig{store: newStore(), table: &outboxTable{}, clock: newClock()}
}

func (r *rig) open(
	tb testing.TB,
) *bus.Bus {
	tb.Helper()
	b := bus.New(r.store, r.store, r.spaces, map[string]port.Source{folderSource: r.table}, r.table.write, r.clock)
	tb.Cleanup(func() { require.NoError(tb, b.Close()) })
	return b
}

type inbox chan event.Fact

func newInbox() inbox {
	return make(inbox, 64)
}

func (i inbox) handle(
	_ context.Context,
	fact event.Fact,
) error {
	i <- fact
	return nil
}

func (i inbox) refuse(
	ctx context.Context,
	fact event.Fact,
) error {
	if err := i.handle(ctx, fact); err != nil {
		return err
	}
	return fmt.Errorf("refused %s", fact.Name)
}

func (i inbox) next(
	tb testing.TB,
) event.Fact {
	tb.Helper()
	select {
	case fact := <-i:
		return fact
	case <-time.After(waitLimit):
		tb.Fatal("no fact was delivered")
		return event.Fact{}
	}
}

func (i inbox) ids(
	tb testing.TB,
	count int,
) (
	ids []string,
) {
	tb.Helper()
	for range count {
		ids = append(ids, i.next(tb).ID)
	}
	return ids
}

func fact(
	id string,
) event.Fact {
	return event.Fact{ID: id, Name: event.FolderChanged, Target: "folder-a", Space: "space-1"}
}

func publishAll(
	tb testing.TB,
	b *bus.Bus,
	ids ...string,
) {
	tb.Helper()
	for _, id := range ids {
		require.NoError(tb, b.Publish(context.Background(), nil, fact(id)))
	}
}

func subscribeAll(
	t *testing.T,
	b *bus.Bus,
	count int,
) (
	inboxes []inbox,
) {
	t.Helper()
	inboxes = make([]inbox, count)
	for n := range inboxes {
		inboxes[n] = newInbox()
		require.NoError(t, b.Subscribe(context.Background(), fmt.Sprintf("sub-%d", n), nil, inboxes[n].handle))
	}
	return inboxes
}

func requireEveryInbox(
	t *testing.T,
	inboxes []inbox,
	want []string,
) {
	t.Helper()
	for _, in := range inboxes {
		require.Equal(t, want, in.ids(t, len(want)))
	}
}

func TestPublishThenDrainDeliversInOrderToEverySubscriber(
	t *testing.T,
) {
	tests := []struct {
		name        string
		subscribers int
	}{
		{"one subscriber", 1},
		{"three subscribers", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			b := r.open(t)
			inboxes := subscribeAll(t, b, tt.subscribers)
			publishAll(t, b, "a", "b", "c")
			require.NoError(t, b.Drain(context.Background()))
			requireEveryInbox(t, inboxes, []string{"a", "b", "c"})
		})
	}
}

func TestCrashBeforeRelayDeliversEachFactOnceInOrderAfterReopen(
	t *testing.T,
) {
	r := newRig()
	crashed := bus.New(r.store, r.store, r.spaces, map[string]port.Source{folderSource: r.table}, r.table.write, r.clock)
	publishAll(t, crashed, "a", "b", "c")
	require.NoError(t, crashed.Close())

	reopened := r.open(t)
	first, second := newInbox(), newInbox()
	require.NoError(t, reopened.Subscribe(context.Background(), "first", nil, first.handle))
	require.NoError(t, reopened.Subscribe(context.Background(), "second", nil, second.handle))
	require.NoError(t, reopened.Drain(context.Background()))
	publishAll(t, reopened, "marker")
	require.NoError(t, reopened.Drain(context.Background()))

	require.Equal(t, []string{"a", "b", "c", "marker"}, first.ids(t, 4))
	require.Equal(t, []string{"a", "b", "c", "marker"}, second.ids(t, 4))
}

func publishFact(
	b *bus.Bus,
	f event.Fact,
) error {
	return b.Publish(context.Background(), nil, f)
}

func appendFact(
	b *bus.Bus,
	f event.Fact,
) error {
	return b.Append(context.Background(), f)
}

func TestPublishAndAppendRefuseSignals(
	t *testing.T,
) {
	tests := []struct {
		name string
		send func(b *bus.Bus, f event.Fact) error
	}{
		{"publish", publishFact},
		{"append", appendFact},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := newRig().open(t)
			err := tt.send(b, event.Fact{ID: "s", Name: event.FsChanged})
			require.ErrorIs(t, err, bus.ErrSignal)
		})
	}
}

func TestAppendDeliversPresenceFactsInOrder(
	t *testing.T,
) {
	b := newRig().open(t)
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "watcher", nil, in.handle))
	for _, id := range []string{"opened", "closed", "reopened"} {
		require.NoError(t, b.Append(context.Background(), event.Fact{ID: id, Name: event.SpaceOpened, Target: "space-1"}))
	}
	require.Equal(t, []string{"opened", "closed", "reopened"}, in.ids(t, 3))
}

func TestSignalReachesSubscribersWithoutTheLogAndFailureIsNotDeadLettered(
	t *testing.T,
) {
	tests := []struct {
		name  string
		sent  []event.Signal
		wants []string
	}{
		{name: "no payload is only the revision", sent: []event.Signal{fsSignal(3, "")}, wants: []string{`{"revision":3}`}},
		{
			name:  "an object payload keeps its fields beside the revision",
			sent:  []event.Signal{fsSignal(3, `{"path":"/a","type":"created","big":9007199254740993}`)},
			wants: []string{`{"big":9007199254740993,"path":"/a","revision":3,"type":"created"}`},
		},
		{
			name:  "every file change arrives in order",
			sent:  []event.Signal{fsSignal(1, `{"path":"/a"}`), fsSignal(2, `{"path":"/b"}`)},
			wants: []string{`{"path":"/a","revision":1}`, `{"path":"/b","revision":2}`},
		},
		{
			name:  "a payload that is not an object is dropped",
			sent:  []event.Signal{fsSignal(1, `[1]`), fsSignal(2, `null`), fsSignal(3, `{`), fsSignal(4, `{}`)},
			wants: []string{`{"revision":4}`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			b := r.open(t)
			in := newInbox()
			require.NoError(t, b.Subscribe(context.Background(), "watcher", nil, in.refuse))

			signalAll(b, tt.sent)

			requireFileSignals(t, in, tt.wants)
			require.Empty(t, r.store.facts)
			require.Empty(t, r.store.letters)
		})
	}
}

func fsSignal(
	revision uint64,
	payload string,
) event.Signal {
	return event.Signal{Name: event.FsChanged, Target: "folder-a", Revision: revision, Payload: []byte(payload)}
}

func signalAll(
	b *bus.Bus,
	sent []event.Signal,
) {
	for _, sig := range sent {
		b.Signal(sig)
	}
}

func requireFileSignals(
	t *testing.T,
	in inbox,
	wants []string,
) {
	t.Helper()
	for _, want := range wants {
		got := in.next(t)
		require.Equal(t, event.FsChanged, got.Name)
		require.Equal(t, "folder-a", got.Target)
		require.Equal(t, want, string(got.Payload))
	}
}

func TestSignalOfEveryEngineSignalNameReachesSubscribers(
	t *testing.T,
) {
	for _, name := range []event.Name{event.Diagnostics, event.DecorationsChanged, event.SlotChanged, event.Timer} {
		t.Run(name.String(), func(t *testing.T) {
			b := newRig().open(t)
			in := newInbox()
			require.NoError(t, b.Subscribe(context.Background(), "watcher", nil, in.handle))

			b.Signal(event.Signal{Name: name, Target: "/w", Revision: 1})

			require.Equal(t, name, in.next(t).Name)
		})
	}
}

func TestSubscribeFromCursorSkipsFactsAlreadySeen(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	publishAll(t, b, "a", "b", "c")
	require.NoError(t, b.Drain(context.Background()))
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "late", map[string]int64{folderSource: 2}, in.handle))
	require.Equal(t, []string{"c"}, in.ids(t, 1))
}

func TestRelayLoopDeliversWithoutExplicitDrain(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "watcher", nil, in.handle))
	publishAll(t, b, "a")
	r.clock.release(t, relayInterval)
	require.Equal(t, []string{"a"}, in.ids(t, 1))
}

func TestSubscribeRefusesEmptyNameAndClosedBus(
	t *testing.T,
) {
	r := newRig()
	b := bus.New(r.store, r.store, r.spaces, map[string]port.Source{folderSource: r.table}, r.table.write, r.clock)
	require.Error(t, b.Subscribe(context.Background(), "", nil, newInbox().handle))
	require.NoError(t, b.Close())
	require.ErrorIs(t, b.Subscribe(context.Background(), "late", nil, newInbox().handle), bus.ErrClosed)
}

func TestCloseStopsSubscriptionsAndCancelledContextEndsOne(
	t *testing.T,
) {
	b := newRig().open(t)
	ctx, cancel := context.WithCancel(context.Background())
	in := newInbox()
	require.NoError(t, b.Subscribe(ctx, "short", nil, in.handle))
	cancel()
	other := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "long", nil, other.handle))
	require.NoError(t, b.Append(context.Background(), event.Fact{ID: "x", Name: event.SpaceOpened}))
	require.Equal(t, []string{"x"}, other.ids(t, 1))
}

const (
	deliveryBudget   = 250 * time.Millisecond
	deliveryQuantile = 0.95
)

func BenchmarkPublishToDeliveryStaysWithinBudget(
	b *testing.B,
) {
	r := newRig()
	eng := r.open(b)
	in := newInbox()
	if err := eng.Subscribe(context.Background(), "bench", nil, in.handle); err != nil {
		b.Fatalf("subscribe: %v", err)
	}
	latencies := make([]time.Duration, 0, b.N)
	b.ResetTimer()
	for range b.N {
		started := time.Now()
		publishAll(b, eng, "fact")
		if err := eng.Drain(context.Background()); err != nil {
			b.Fatalf("drain: %v", err)
		}
		in.next(b)
		latencies = append(latencies, time.Since(started))
	}
	b.StopTimer()
	slices.Sort(latencies)
	p95 := latencies[int(float64(len(latencies)-1)*deliveryQuantile)]
	b.ReportMetric(float64(p95.Microseconds()), "p95-us")
	if p95 > deliveryBudget {
		b.Fatalf("p95 commit to subscriber %s exceeds %s", p95, deliveryBudget)
	}
}

var (
	_ port.Clock = (*fakeClock)(nil)
	_ port.Log   = (*store)(nil)
)

func TestHeadAndOffsetReportEachSourceLogHead(
	t *testing.T,
) {
	const threadSource = "agents"
	r := newRig()
	threads := &outboxTable{}
	b := bus.New(
		r.store, r.store, r.spaces,
		map[string]port.Source{folderSource: r.table, threadSource: threads},
		r.table.write, r.clock,
	)
	t.Cleanup(func() { require.NoError(t, b.Close()) })
	ctx := context.Background()

	empty, err := b.Head(ctx)
	require.NoError(t, err)
	require.Equal(t, journal.Cursor{"presence": 0, folderSource: 0, threadSource: 0}, empty)

	publishAll(t, b, "a", "b")
	require.NoError(t, threads.write(ctx, nil, []byte(threadFactJSON)))
	require.NoError(t, b.Drain(ctx))

	heads, err := b.Head(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(2), heads[folderSource])
	require.Equal(t, int64(1), heads[threadSource])
	offset, err := b.Offset(ctx)
	require.NoError(t, err)
	require.Equal(t, heads[threadSource], offset)
}

func TestHeadAndOffsetWrapLogFailures(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	r.store.failReads()

	_, headErr := b.Head(context.Background())
	_, offsetErr := b.Offset(context.Background())

	require.ErrorContains(t, headErr, "bus: head")
	require.ErrorContains(t, offsetErr, "bus: offset")
}
