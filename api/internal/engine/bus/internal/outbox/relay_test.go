package outbox_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	adapteroutbox "github.com/char2cs/crowbar/api/internal/adapter/outbox"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/outbox"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

var errBoom = errors.New("boom")

func epoch() time.Time {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
}

type memoryLog struct {
	facts   map[string]journal.LogFact
	appends int
	failAt  int
	batches []string
}

func newMemoryLog() *memoryLog {
	return &memoryLog{facts: map[string]journal.LogFact{}}
}

func (m *memoryLog) Append(
	_ context.Context,
	facts ...journal.LogFact,
) error {
	first := m.appends + 1
	m.appends += len(facts)
	if m.failAt >= first && m.failAt <= m.appends {
		return errBoom
	}
	for _, fact := range facts {
		m.facts[fmt.Sprintf("%s/%d", fact.Source, fact.Seq)] = fact
	}
	m.batches = append(m.batches, fmt.Sprintf("%s:%d", facts[0].Source, len(facts)))
	return nil
}

type decoder struct{}

func (decoder) Decode(
	raw []byte,
) (
	outbox.Header,
	error,
) {
	id, rest, found := strings.Cut(string(raw), "|")
	if !found {
		return outbox.Header{}, errBoom
	}
	name, _, _ := strings.Cut(rest, "|")
	return outbox.Header{ID: id, Name: name, Created: epoch()}, nil
}

type trimFails struct {
	port.Source
}

func (trimFails) Trim(
	context.Context,
	int64,
) error {
	return errBoom
}

type fixture struct {
	box  adapteroutbox.Outbox
	path string
}

type writeTx struct {
	native any
}

func (w writeTx) Native() any {
	return w.native
}

func openBox(
	t *testing.T,
	name string,
) fixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	conn, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	box, err := adapteroutbox.New(context.Background(), conn)
	require.NoError(t, err)
	return fixture{box: box, path: path}
}

func seed(
	t *testing.T,
	f fixture,
	facts ...string,
) {
	t.Helper()
	conn, err := storesqlite.OpenDB(f.path)
	require.NoError(t, err)
	for _, fact := range facts {
		tx := conn.Begin()
		require.NoError(t, adapteroutbox.Append(context.Background(), writeTx{native: tx}, []byte(fact)))
		require.NoError(t, tx.Commit().Error)
	}
}

func pending(
	t *testing.T,
	f fixture,
) int {
	t.Helper()
	entries, err := f.box.ReadFrom(context.Background(), 0, 1<<20)
	require.NoError(t, err)
	return len(entries)
}

func manyFacts(
	n int,
) (
	facts []string,
) {
	for i := range n {
		facts = append(facts, fmt.Sprintf("id%d|thread.changed", i))
	}
	return facts
}

func requireAllEmpty(
	t *testing.T,
	fixtures map[string]fixture,
) {
	t.Helper()
	for name, f := range fixtures {
		require.Zero(t, pending(t, f), name)
	}
}

func seedAll(
	t *testing.T,
	facts map[string][]string,
) (
	sources map[string]port.Source,
	fixtures map[string]fixture,
	total int,
) {
	t.Helper()
	sources = map[string]port.Source{}
	fixtures = map[string]fixture{}
	for name, list := range facts {
		fixtures[name] = openBox(t, name)
		seed(t, fixtures[name], list...)
		sources[name] = fixtures[name].box
		total += len(list)
	}
	return sources, fixtures, total
}

func TestDrainRelaysEverySourceAndEmptiesOutboxes(t *testing.T) {
	tests := []struct {
		name  string
		facts map[string][]string
	}{
		{name: "no sources", facts: map[string][]string{}},
		{name: "one empty source", facts: map[string][]string{"folder.db": nil}},
		{name: "three sources", facts: map[string][]string{
			"folder.db":  {"a|folder.created", "b|folder.changed"},
			"agents.db":  {"c|thread.created"},
			"setting.db": {"d|setting.changed", "e|setting.changed", "f|setting.changed"},
		}},
		{name: "more than one page", facts: map[string][]string{"agents.db": manyFacts(1203)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sources, fixtures, total := seedAll(t, tc.facts)
			log := newMemoryLog()
			require.NoError(t, outbox.New(log, decoder{}, sources).Drain(context.Background()))
			require.Len(t, log.facts, total)
			requireAllEmpty(t, fixtures)
		})
	}
}

func TestDrainPreservesTheFactBytesAndHeader(t *testing.T) {
	raw := "id-1|thread.changed|trace=t-9;cause=a>b>c|\x00\xff"
	f := openBox(t, "agents.db")
	seed(t, f, raw)
	log := newMemoryLog()
	relay := outbox.New(log, decoder{}, map[string]port.Source{"agents.db": f.box})
	require.NoError(t, relay.Drain(context.Background()))
	fact := log.facts["agents.db/1"]
	require.True(t, bytes.Equal([]byte(raw), fact.Payload))
	require.Equal(t, "id-1", fact.ID)
	require.Equal(t, "thread.changed", fact.Name)
	require.Equal(t, epoch(), fact.Created)
	require.Equal(t, "agents.db", fact.Source)
}

func TestDrainResumesAfterACrashMidRelay(t *testing.T) {
	f := openBox(t, "agents.db")
	seed(t, f, "a|x", "b|x", "c|x", "d|x")
	log := newMemoryLog()
	log.failAt = 3
	sources := map[string]port.Source{"agents.db": f.box}
	require.ErrorIs(t, outbox.New(log, decoder{}, sources).Drain(context.Background()), errBoom)
	require.Equal(t, 4, pending(t, f))

	log.failAt = 0
	require.NoError(t, outbox.New(log, decoder{}, sources).Drain(context.Background()))
	require.Len(t, log.facts, 4)
	require.Zero(t, pending(t, f))
}

func TestDrainIsAtLeastOnceWhenTrimFails(t *testing.T) {
	f := openBox(t, "agents.db")
	seed(t, f, "a|x", "b|x")
	log := newMemoryLog()
	healthy := f.box
	broken := map[string]port.Source{"agents.db": trimFails{Source: healthy}}
	require.ErrorIs(t, outbox.New(log, decoder{}, broken).Drain(context.Background()), errBoom)
	require.Len(t, log.facts, 2)
	require.Equal(t, 2, pending(t, f))

	fixed := map[string]port.Source{"agents.db": healthy}
	require.NoError(t, outbox.New(log, decoder{}, fixed).Drain(context.Background()))
	require.Len(t, log.facts, 2)
	require.Equal(t, 4, log.appends)
	require.Zero(t, pending(t, f))
}

func TestDrainKeepsAnOffsetPerSource(t *testing.T) {
	first, second := openBox(t, "folder.db"), openBox(t, "agents.db")
	seed(t, first, "a|x", "b|x")
	seed(t, second, "c|x")
	log := newMemoryLog()
	sources := map[string]port.Source{
		"folder.db": first.box,
		"agents.db": second.box,
	}
	relay := outbox.New(log, decoder{}, sources)
	require.NoError(t, relay.Drain(context.Background()))
	seed(t, first, "d|x")
	require.NoError(t, relay.Drain(context.Background()))
	require.Len(t, log.facts, 4)
	require.Equal(t, 4, log.appends)
	require.Contains(t, log.facts, "folder.db/3")
	require.Contains(t, log.facts, "agents.db/1")
}

func TestDrainAppendsAPageAtOnceAndTurnsFromSourceToSource(t *testing.T) {
	sources, fixtures, _ := seedAll(t, map[string][]string{
		"agents.db": manyFacts(1203),
		"folder.db": manyFacts(2),
	})
	log := newMemoryLog()

	require.NoError(t, outbox.New(log, decoder{}, sources).Drain(context.Background()))

	require.Equal(t, []string{"agents.db:500", "folder.db:2", "agents.db:500", "agents.db:203"}, log.batches)
	requireAllEmpty(t, fixtures)
}

func TestDrainRelaysWhatComesBeforeAnUndecodableFact(t *testing.T) {
	f := openBox(t, "agents.db")
	seed(t, f, "a|x", "no-separator")
	log := newMemoryLog()

	err := outbox.New(log, decoder{}, map[string]port.Source{"agents.db": f.box}).Drain(context.Background())

	require.ErrorIs(t, err, errBoom)
	require.Contains(t, log.facts, "agents.db/1")
}

func canceledContext() (
	ctx context.Context,
	cancel context.CancelFunc,
) {
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func liveContext() (
	ctx context.Context,
	cancel context.CancelFunc,
) {
	return context.WithCancel(context.Background())
}

func TestDrainReportsFailures(t *testing.T) {
	tests := []struct {
		name   string
		newCtx func() (context.Context, context.CancelFunc)
		fact   string
		want   error
	}{
		{name: "undecodable fact", newCtx: liveContext, fact: "no-separator", want: errBoom},
		{name: "canceled context", newCtx: canceledContext, fact: "a|x", want: context.Canceled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := openBox(t, "agents.db")
			seed(t, f, tc.fact)
			sources := map[string]port.Source{"agents.db": f.box}
			ctx, cancel := tc.newCtx()
			defer cancel()
			require.ErrorIs(t, outbox.New(newMemoryLog(), decoder{}, sources).Drain(ctx), tc.want)
			require.Equal(t, 1, pending(t, f))
		})
	}
}
