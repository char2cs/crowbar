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
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/outbox"
)

var errBoom = errors.New("boom")

func epoch() time.Time {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
}

type source struct {
	box *adapteroutbox.Outbox
}

func (s source) ReadFrom(
	ctx context.Context,
	after int64,
	limit int,
) (
	entries []outbox.Entry,
	err error,
) {
	rows, err := s.box.ReadFrom(ctx, after, limit)
	for _, row := range rows {
		entries = append(entries, outbox.Entry(row))
	}
	return entries, err
}

func (s source) Trim(
	ctx context.Context,
	upTo int64,
) error {
	return s.box.Trim(ctx, upTo)
}

type memoryLog struct {
	facts   map[string]outbox.Fact
	appends int
	failAt  int
}

func newMemoryLog() *memoryLog {
	return &memoryLog{facts: map[string]outbox.Fact{}}
}

func (m *memoryLog) Append(
	_ context.Context,
	fact outbox.Fact,
) error {
	m.appends++
	if m.failAt > 0 && m.appends == m.failAt {
		return errBoom
	}
	m.facts[fmt.Sprintf("%s/%d", fact.Source, fact.Seq)] = fact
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
	outbox.Source
}

func (trimFails) Trim(
	context.Context,
	int64,
) error {
	return errBoom
}

type fixture struct {
	box  *adapteroutbox.Outbox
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
	sources map[string]outbox.Source,
	fixtures map[string]fixture,
	total int,
) {
	t.Helper()
	sources = map[string]outbox.Source{}
	fixtures = map[string]fixture{}
	for name, list := range facts {
		fixtures[name] = openBox(t, name)
		seed(t, fixtures[name], list...)
		sources[name] = source{box: fixtures[name].box}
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
	relay := outbox.New(log, decoder{}, map[string]outbox.Source{"agents.db": source{box: f.box}})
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
	sources := map[string]outbox.Source{"agents.db": source{box: f.box}}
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
	healthy := source{box: f.box}
	broken := map[string]outbox.Source{"agents.db": trimFails{Source: healthy}}
	require.ErrorIs(t, outbox.New(log, decoder{}, broken).Drain(context.Background()), errBoom)
	require.Len(t, log.facts, 2)
	require.Equal(t, 2, pending(t, f))

	fixed := map[string]outbox.Source{"agents.db": healthy}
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
	sources := map[string]outbox.Source{
		"folder.db": source{box: first.box},
		"agents.db": source{box: second.box},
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
			sources := map[string]outbox.Source{"agents.db": source{box: f.box}}
			ctx, cancel := tc.newCtx()
			defer cancel()
			require.ErrorIs(t, outbox.New(newMemoryLog(), decoder{}, sources).Drain(ctx), tc.want)
			require.Equal(t, 1, pending(t, f))
		})
	}
}
