package eventstore

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/asynx/models"
)

const createOutboxTable = "CREATE TABLE outbox (id INTEGER PRIMARY KEY AUTOINCREMENT, payload BLOB NOT NULL)"

var (
	errProjectionFailed = errors.New("projection failed")
	errNotSQLTx         = errors.New("native is not a *sql.Tx")
)

type projection func(ctx context.Context, tx models.Tx) error

func TestTx_Append_NonConflictIsNotAPipelineFailure(t *testing.T) {
	s := openTemp(t)
	err := s.Atomically(context.Background(), func(tx models.Tx) error {
		return tx.Append(cancelledCtx(), "events:a", 1, []byte("x"))
	})
	require.Error(t, err)
	assert.NotErrorIs(t, err, models.ErrPipelineFailed)
}

func TestTx_Native_IsTheSQLTransaction(t *testing.T) {
	s := openTemp(t)
	require.NoError(t, s.Atomically(context.Background(), func(tx models.Tx) error {
		_, ok := tx.Native().(*sql.Tx)
		assert.True(t, ok)
		return nil
	}))
}

func TestTx_NativeOutboxRow_IsWrittenWithTheEventOrRolledBackWithIt(t *testing.T) {
	tests := []struct {
		name       string
		projection projection
		wantErr    error
		wantRows   int
	}{
		{name: "committed with the event", projection: writeOutboxRow, wantRows: 1},
		{name: "rolled back with the event", projection: failOutboxRow, wantErr: errProjectionFailed, wantRows: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTemp(t)
			_, err := s.db.ExecContext(ctx, createOutboxTable)
			require.NoError(t, err)

			err = appendWithProjection(ctx, s, tc.projection)
			require.ErrorIs(t, err, tc.wantErr)
			requireCounts(ctx, t, s, tc.wantRows)
		})
	}
}

func appendWithProjection(
	ctx context.Context,
	s models.Store,
	project projection,
) error {
	return s.Atomically(ctx, func(tx models.Tx) error {
		if err := tx.Append(ctx, "events:a", 1, []byte("e1")); err != nil {
			return err
		}
		return project(ctx, tx)
	})
}

func writeOutboxRow(
	ctx context.Context,
	tx models.Tx,
) error {
	native, ok := tx.Native().(*sql.Tx)
	if !ok {
		return errNotSQLTx
	}
	_, err := native.ExecContext(ctx, "INSERT INTO outbox (payload) VALUES (?)", []byte("e1"))
	return err
}

func failOutboxRow(
	ctx context.Context,
	tx models.Tx,
) error {
	if err := writeOutboxRow(ctx, tx); err != nil {
		return err
	}
	return errProjectionFailed
}

func requireCounts(
	ctx context.Context,
	t *testing.T,
	s *eventStore,
	wantRows int,
) {
	t.Helper()
	blobs, err := s.ReadFrom(ctx, "events:a", 1)
	require.NoError(t, err)
	assert.Len(t, blobs, wantRows)
	var outboxRows int
	require.NoError(t, s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM outbox").Scan(&outboxRows))
	assert.Equal(t, wantRows, outboxRows)
}
