package outbox_test

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
)

type gormTx struct {
	db *gorm.DB
}

func (g gormTx) Native() any { return g.db }

type unknownTx struct{}

func (unknownTx) Native() any { return "nope" }

func appendAll(
	t *testing.T,
	db *gorm.DB,
	payloads ...string,
) {
	t.Helper()
	for _, p := range payloads {
		require.NoError(t, outbox.Append(context.Background(), gormTx{db: db}, []byte(p)))
	}
}

func TestAppend_RollsBackWithTheCallersTransaction(t *testing.T) {
	db, box := openOutbox(t, filepath.Join(t.TempDir(), "a.db"))

	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return outbox.Append(context.Background(), gormTx{db: tx}, []byte("kept"))
	}))
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := outbox.Append(context.Background(), gormTx{db: tx}, []byte("lost")); err != nil {
			return err
		}
		return assert.AnError
	})

	require.ErrorIs(t, err, assert.AnError)
	assert.Equal(t, []string{"kept"}, facts(t, box, 0, 10))
}

func TestAppend_WritesThroughAnAsynxTransaction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agents.db")
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	if closer, ok := events.(io.Closer); ok {
		t.Cleanup(func() { _ = closer.Close() })
	}
	_, box := openOutbox(t, path)

	require.NoError(t, events.Atomically(context.Background(), func(tx models.Tx) error {
		return outbox.Append(context.Background(), tx, []byte("committed"))
	}))
	err = events.Atomically(context.Background(), func(tx models.Tx) error {
		if err := outbox.Append(context.Background(), tx, []byte("rolled back")); err != nil {
			return err
		}
		return assert.AnError
	})

	require.ErrorIs(t, err, assert.AnError)
	assert.Equal(t, []string{"committed"}, facts(t, box, 0, 10))
}

func TestAppend_AcceptsANativeTransactionDirectly(t *testing.T) {
	db, box := openOutbox(t, filepath.Join(t.TempDir(), "n.db"))
	sqlDB, err := db.DB()
	require.NoError(t, err)

	sqlTx, err := sqlDB.Begin()
	require.NoError(t, err)
	require.NoError(t, outbox.Append(context.Background(), sqlTx, []byte("from sql")))
	require.NoError(t, sqlTx.Commit())
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return outbox.Append(context.Background(), tx, []byte("from gorm"))
	}))

	assert.Equal(t, []string{"from sql", "from gorm"}, facts(t, box, 0, 10))
}

func TestAppend_RejectsAnUnsupportedTransaction(t *testing.T) {
	tests := []struct {
		name string
		tx   any
	}{
		{"native is neither gorm nor sql", unknownTx{}},
		{"not a Tx at all", "plain string"},
		{"nil", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := outbox.Append(context.Background(), tt.tx, []byte("x"))

			assert.ErrorIs(t, err, outbox.ErrUnsupportedTx)
		})
	}
}

func numbered(
	count int,
) (
	names []string,
	batch [][]byte,
) {
	names, batch = []string{}, [][]byte{}
	for index := range count {
		names = append(names, fmt.Sprintf("fact-%03d", index))
		batch = append(batch, []byte(names[index]))
	}
	return names, batch
}

func TestAppendAll_KeepsTheOrderOfEveryBatch(t *testing.T) {
	for _, count := range []int{0, 1, 100, 101, 250} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			db, box := openOutbox(t, filepath.Join(t.TempDir(), "a.db"))
			want, batch := numbered(count)

			require.NoError(t, outbox.AppendAll(context.Background(), gormTx{db: db}, batch))

			assert.Equal(t, want, append([]string{}, facts(t, box, 0, count+1)...))
		})
	}
}
