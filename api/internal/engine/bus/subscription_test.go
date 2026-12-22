package bus_test

import (
	"context"
	"log/slog"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

func TestSubscriptionReplaysStoredFactsThenFollowsLiveWithoutDuplicates(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	publishAll(t, b, "a", "b")
	require.NoError(t, b.Drain(context.Background()))
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "late", nil, in.handle))
	publishAll(t, b, "c")
	require.NoError(t, b.Drain(context.Background()))
	require.Equal(t, []string{"a", "b", "c"}, in.ids(t, 3))
}

func TestCursorBehindRetentionGetsOneResyncPerSpace(
	t *testing.T,
) {
	r := newRig()
	r.spaces = spaces{"space-1", "space-2"}
	r.store.floor[folderSource] = 5
	for seq := int64(6); seq <= 7; seq++ {
		row := journal.LogFact{
			Source:  folderSource,
			Seq:     seq,
			ID:      "kept",
			Name:    string(event.FolderChanged),
			Payload: []byte(`{"id":"kept","name":"folder.changed"}`),
		}
		require.NoError(t, r.store.Append(context.Background(), row))
	}
	b := r.open(t)
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "stale", map[string]int64{folderSource: 1}, in.handle))

	first, second := in.next(t), in.next(t)
	require.Equal(t, event.Name("resync"), first.Name)
	require.ElementsMatch(t, []string{"space-1", "space-2"}, []string{first.Space, second.Space})
	require.Equal(t, folderSource, first.Source)
}

func TestFollowResumesFromTheStoredCursorAfterReopen(
	t *testing.T,
) {
	r := newRig()
	ctx := context.Background()
	first := r.open(t)
	before := newInbox()
	require.NoError(t, first.Follow(ctx, "durable", before.handle))
	publishAll(t, first, "a", "b")
	require.NoError(t, first.Drain(ctx))
	require.Equal(t, []string{"a", "b"}, before.ids(t, 2))
	require.NoError(t, first.Close())

	second := r.open(t)
	after := newInbox()
	require.NoError(t, second.Follow(ctx, "durable", after.handle))
	publishAll(t, second, "c")
	require.NoError(t, second.Drain(ctx))

	require.Equal(t, []string{"c"}, after.ids(t, 1))
}

func TestFollowDoesNotAdvancePastAFailingFact(
	t *testing.T,
) {
	r := newRig()
	ctx := context.Background()
	first := r.open(t)
	stuck := newInbox()
	require.NoError(t, first.Follow(ctx, "durable", stuck.refuse))
	publishAll(t, first, "a")
	require.NoError(t, first.Drain(ctx))
	stuck.next(t)
	require.NoError(t, first.Close())

	second := r.open(t)
	again := newInbox()
	require.NoError(t, second.Follow(ctx, "durable", again.handle))

	require.Equal(t, []string{"a"}, again.ids(t, 1))
}

func TestSubscribeKeepsNoCursor(
	t *testing.T,
) {
	r := newRig()
	ctx := context.Background()
	first := r.open(t)
	require.NoError(t, first.Subscribe(ctx, "ephemeral", nil, newInbox().handle))
	publishAll(t, first, "a")
	require.NoError(t, first.Drain(ctx))
	require.NoError(t, first.Close())

	second := r.open(t)
	again := newInbox()
	require.NoError(t, second.Subscribe(ctx, "ephemeral", nil, again.handle))

	require.Equal(t, []string{"a"}, again.ids(t, 1))
}

func TestFollowRefusesAnEmptyName(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)

	require.Error(t, b.Follow(context.Background(), "", newInbox().handle))
}

type watching func(
	b *bus.Bus,
	handler func(ctx context.Context, fact event.Fact) error,
) error

func watchBySubscribe(
	b *bus.Bus,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	return b.Subscribe(context.Background(), "watcher", nil, handler)
}

func watchByFollow(
	b *bus.Bus,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	return b.Follow(context.Background(), "watcher", handler)
}

func TestALiveSignalSharingADurableNameIsDeliveredOnceAndNeverRetried(
	t *testing.T,
) {
	tests := []struct {
		name  string
		watch watching
	}{
		{"subscribe", watchBySubscribe},
		{"follow", watchByFollow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			b := r.open(t)
			in := newInbox()
			require.NoError(t, tt.watch(b, in.refuseSignals))

			b.Signal(event.Signal{Name: event.ExtensionChanged, Target: "ext-a"})
			requireDelivery(t, in, event.ExtensionChanged, "")
			b.Signal(event.Signal{Name: event.FsChanged, Target: "ext-a"})
			requireDelivery(t, in, event.FsChanged, "")

			durable := event.Fact{ID: "durable", Name: event.ExtensionChanged, Target: "ext-a"}
			require.NoError(t, b.Publish(context.Background(), nil, durable))
			require.NoError(t, b.Drain(context.Background()))
			requireDelivery(t, in, event.ExtensionChanged, "durable")
			require.NoError(t, b.Publish(context.Background(), nil, fact("after")))
			require.NoError(t, b.Drain(context.Background()))
			requireDelivery(t, in, event.FolderChanged, "after")
			require.Empty(t, r.store.letters)
		})
	}
}

func TestFollowTracksTheDurableFactThatSharesASignalName(
	t *testing.T,
) {
	r := newRig()
	ctx := context.Background()
	first := r.open(t)
	in := newInbox()
	require.NoError(t, first.Follow(ctx, "durable", in.handle))

	first.Signal(event.Signal{Name: event.ExtensionChanged, Target: "ext-a"})
	requireDelivery(t, in, event.ExtensionChanged, "")
	require.NoError(t, first.Publish(ctx, nil, event.Fact{ID: "stored", Name: event.ExtensionChanged, Target: "ext-a"}))
	require.NoError(t, first.Drain(ctx))
	requireDelivery(t, in, event.ExtensionChanged, "stored")
	require.NoError(t, first.Close())

	second := r.open(t)
	again := newInbox()
	require.NoError(t, second.Follow(ctx, "durable", again.handle))
	require.NoError(t, second.Publish(ctx, nil, fact("next")))
	require.NoError(t, second.Drain(ctx))

	require.Equal(t, []string{"next"}, again.ids(t, 1))
}

func (i inbox) refuseSignals(
	ctx context.Context,
	fact event.Fact,
) error {
	if fact.Seq == 0 {
		return i.refuse(ctx, fact)
	}
	return i.handle(ctx, fact)
}

func requireDelivery(
	t *testing.T,
	in inbox,
	name event.Name,
	id string,
) {
	t.Helper()
	got := in.next(t)
	require.Equal(t, name, got.Name)
	require.Equal(t, id, got.ID)
}

type stalledStore struct {
	*store
	stalled atomic.Bool
	entered chan struct{}
	release chan struct{}
}

func (s *stalledStore) ReadFrom(
	ctx context.Context,
	source string,
	after int64,
	limit int,
) (
	facts []journal.LogFact,
	err error,
) {
	if s.stalled.CompareAndSwap(false, true) {
		close(s.entered)
		<-s.release
	}
	return s.store.ReadFrom(ctx, source, after, limit)
}

type backlog struct {
	bus      *bus.Bus
	observed inbox
}

func (b backlog) signal(
	t *testing.T,
	name event.Name,
	target string,
	revision uint64,
	payload string,
) {
	t.Helper()
	sig := event.Signal{Name: name, Target: target, Revision: revision}
	if payload != "" {
		sig.Payload = []byte(payload)
	}
	b.bus.Signal(sig)
	b.awaitSignal(t, target)
}

func (b backlog) awaitSignal(
	t *testing.T,
	target string,
) {
	t.Helper()
	for {
		if got := b.observed.next(t); got.Seq == 0 && got.Target == target {
			return
		}
	}
}

func (b backlog) observe(
	_ context.Context,
	fact event.Fact,
) error {
	if fact.Seq == 0 {
		b.observed <- fact
	}
	return nil
}

func TestASubscriberFarBehindKeepsEveryFactAndSignalTarget(
	t *testing.T,
) {
	const published = 4200
	r := newRig()
	stalled := &stalledStore{store: r.store, entered: make(chan struct{}), release: make(chan struct{})}
	held := bus.New(stalled, r.store, r.spaces, map[string]port.Source{folderSource: r.table}, r.table.write, r.clock)
	t.Cleanup(func() { require.NoError(t, held.Close()) })
	slow := make(inbox, published+16)
	require.NoError(t, held.Subscribe(context.Background(), "slow", nil, slow.handle))
	<-stalled.entered
	feed := backlog{bus: held, observed: newInbox()}
	require.NoError(t, held.Subscribe(context.Background(), "observer", nil, feed.observe))

	feed.signal(t, event.ExtensionChanged, "queued", 1, "")
	feed.signal(t, event.FsChanged, "twice", 2, `{"path":"a"}`)
	for n := range published {
		publishAll(t, held, strconv.Itoa(n))
	}
	require.NoError(t, held.Drain(context.Background()))
	feed.signal(t, event.ExtensionChanged, "queued", 3, "")
	feed.signal(t, event.FsChanged, "twice", 4, `{"path":"b"}`)
	feed.signal(t, event.FsChanged, "once", 5, `{"path":"c"}`)
	close(stalled.release)

	facts := map[string]int{}
	signals := map[string][]string{}
	for range published + 3 {
		got := slow.next(t)
		if got.Seq == 0 {
			signals[got.Target] = append(signals[got.Target], string(got.Payload))
			continue
		}
		facts[got.ID]++
	}
	require.Len(t, facts, published)
	require.Equal(t, map[string][]string{
		"queued": {`{"revision":3}`},
		"twice":  {`{"revision":4}`},
		"once":   {`{"path":"c","revision":5}`},
	}, signals)
}

type logged chan slog.Record

func (l logged) Enabled(
	context.Context,
	slog.Level,
) bool {
	return true
}

func (l logged) Handle(
	_ context.Context,
	record slog.Record,
) error {
	l <- record.Clone()
	return nil
}

func (l logged) WithAttrs(
	[]slog.Attr,
) slog.Handler {
	return l
}

func (l logged) WithGroup(
	string,
) slog.Handler {
	return l
}

func TestAFailedSignalHandlerIsLoggedAndNotRetried(
	t *testing.T,
) {
	records := make(logged, 16)
	before := slog.Default()
	slog.SetDefault(slog.New(records))
	t.Cleanup(func() { slog.SetDefault(before) })
	r := newRig()
	b := r.open(t)
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "watcher", nil, in.refuse))

	b.Signal(event.Signal{Name: event.ExtensionChanged, Target: "ext-a"})
	requireDelivery(t, in, event.ExtensionChanged, "")

	var got slog.Record
	select {
	case got = <-records:
	case <-time.After(waitLimit):
		t.Fatal("the failure was not logged")
	}
	require.Equal(t, slog.LevelError, got.Level)
	attrs := map[string]string{}
	got.Attrs(func(attr slog.Attr) bool {
		attrs[attr.Key] = attr.Value.String()
		return true
	})
	require.Equal(t, "watcher", attrs["subscriber"])
	require.Equal(t, "extension.changed", attrs["name"])
	require.Equal(t, "ext-a", attrs["target"])
	require.Equal(t, "refused extension.changed", attrs["err"])
	require.Empty(t, r.store.letters)
}
