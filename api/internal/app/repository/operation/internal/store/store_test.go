package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestNewIsRepeatable(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)

	_, first := New(context.Background(), db)
	_, second := New(context.Background(), db)

	assert.NoError(t, first)
	assert.NoError(t, second)
}

func TestDecodeAllOrdersByUpdate(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	var rows []row
	for _, spec := range []struct {
		id string
		at time.Duration
	}{{"late", 2 * time.Hour}, {"early", 0}, {"middle", time.Hour}} {
		mapped, err := fromOperation(operationAt(spec.id, domainoperation.Running, base.Add(spec.at)))
		require.NoError(t, err)
		rows = append(rows, mapped)
	}

	ops, err := decodeAll(rows)

	require.NoError(t, err)
	var ids []string
	for _, op := range ops {
		ids = append(ids, op.ID)
	}
	assert.Equal(t, []string{"early", "middle", "late"}, ids)
}

func TestDecodeAllRefusesACorruptRow(t *testing.T) {
	t.Parallel()

	_, err := decodeAll([]row{{ID: "bad", Items: "{"}})

	assert.Error(t, err)
}
