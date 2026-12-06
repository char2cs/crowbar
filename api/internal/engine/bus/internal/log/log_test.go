package log_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	adapterlog "github.com/char2cs/crowbar/api/internal/adapter/log"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
)

const (
	sourceFolder = "folder.db"
	sourceThread = "agents.db"
	pageLimit    = 100
)

var errBoom = errors.New("boom")

func epoch() time.Time {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
}

type store struct {
	log *adapterlog.Log
	mu  sync.Mutex
	top map[string]int64
}

func (s *store) Append(
	ctx context.Context,
	fact log.Fact,
) error {
	s.mu.Lock()
	s.top[fact.Source] = max(s.top[fact.Source], fact.Seq)
	s.mu.Unlock()
	return s.log.Append(ctx, adapterlog.Fact(fact))
}

func (s *store) ReadFrom(
	ctx context.Context,
	source string,
	after int64,
	limit int,
) (
	facts []log.Fact,
	err error,
) {
	rows, err := s.log.ReadFrom(ctx, source, after, limit)
	if errors.Is(err, adapterlog.ErrBehindRetention) {
		return nil, log.ErrBehindRetention
	}
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		facts = append(facts, log.Fact(row))
	}
	return facts, nil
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
	return s.top[source], nil
}

func (s *store) Retain(
	ctx context.Context,
	now time.Time,
) error {
	return s.log.Retain(ctx, now)
}

type spaces struct {
	ids []string
	err error
}

func (s spaces) Open(
	context.Context,
) (
	[]string,
	error,
) {
	return s.ids, s.err
}

type failing struct {
	log.Facts
	err error
}

func (f failing) Append(
	context.Context,
	log.Fact,
) error {
	return f.err
}

func (f failing) ReadFrom(
	context.Context,
	string,
	int64,
	int,
) (
	[]log.Fact,
	error,
) {
	return nil, f.err
}

func (f failing) Head(
	context.Context,
	string,
) (
	int64,
	error,
) {
	return 0, f.err
}

func (f failing) Retain(
	context.Context,
	time.Time,
) error {
	return f.err
}

func openStore(
	t *testing.T,
	path string,
) *store {
	t.Helper()
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})
	inner, err := adapterlog.New(db)
	require.NoError(t, err)
	return &store{log: inner, top: map[string]int64{}}
}

func newLog(
	t *testing.T,
	open []string,
) *log.Log {
	t.Helper()
	s := openStore(t, filepath.Join(t.TempDir(), "bus.db"))
	return log.New(s, s, spaces{ids: open})
}

func fact(
	source string,
	seq int64,
	name string,
	created time.Time,
) log.Fact {
	return log.Fact{
		Source:  source,
		Seq:     seq,
		ID:      source + "-event",
		Name:    name,
		Payload: []byte("{}"),
		Created: created,
	}
}

func TestNewWiresPorts(t *testing.T) {
	l := newLog(t, nil)
	require.NotNil(t, l)
}

func appendNames(
	t *testing.T,
	l *log.Log,
	source string,
	names []string,
) {
	t.Helper()
	for i, name := range names {
		require.NoError(t, l.Append(context.Background(), fact(source, int64(i+1), name, epoch())))
	}
}

func namesOf(
	batch log.Batch,
) (
	names []string,
) {
	for _, f := range batch.Facts {
		names = append(names, f.Name)
	}
	return names
}

func seqsOf(
	batch log.Batch,
) (
	seqs []int64,
) {
	for _, f := range batch.Facts {
		seqs = append(seqs, f.Seq)
	}
	return seqs
}

func appendSource(
	t *testing.T,
	l *log.Log,
	source string,
	count int64,
) {
	t.Helper()
	for seq := int64(1); seq <= count; seq++ {
		require.NoError(t, l.Append(context.Background(), fact(source, seq, "thread.created", epoch())))
	}
}
