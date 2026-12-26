package log_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/page"

	"github.com/stretchr/testify/require"

	adapterlog "github.com/char2cs/crowbar/api/internal/adapter/log"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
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
	log.Store
	err error
}

func (f failing) Append(
	context.Context,
	...journal.LogFact,
) error {
	return f.err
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

func (f failing) ReadFrom(
	context.Context,
	string,
	int64,
	int,
) (
	[]journal.LogFact,
	error,
) {
	return nil, f.err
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
) adapterlog.Log {
	t.Helper()
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})
	inner, err := adapterlog.New(db, db)
	require.NoError(t, err)
	return inner
}

func newLog(
	t *testing.T,
	open []string,
) *log.Log {
	t.Helper()
	return newLogAt(t, filepath.Join(t.TempDir(), "bus.db"), open)
}

func newLogAt(
	t *testing.T,
	path string,
	open []string,
) *log.Log {
	t.Helper()
	s := openStore(t, path)
	return log.New(s, spaces{ids: open})
}

func fact(
	source string,
	seq int64,
	name string,
	created time.Time,
) journal.LogFact {
	return journal.LogFact{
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
	batch page.Batch,
) (
	names []string,
) {
	for _, f := range batch.Facts {
		names = append(names, f.Name)
	}
	return names
}

func seqsOf(
	batch page.Batch,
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
