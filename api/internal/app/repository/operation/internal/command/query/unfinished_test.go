package query_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func idsOf(
	ops []domainoperation.Operation,
) (
	ids []string,
) {
	ids = make([]string, 0, len(ops))
	for _, op := range ops {
		ids = append(ids, op.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestUnfinished(t *testing.T) {
	t.Parallel()

	ops, _ := Seeded(t)

	got, err := query.Unfinished(context.Background(), ops)

	require.NoError(t, err)
	assert.Equal(t, []string{RunningID, LapsedID, CreateID, LapsedNew}, idsOf(got))
}

func TestUnfinishedSeesOneStateOfAnOperationThatMovesWhileItReads(t *testing.T) {
	t.Parallel()

	ops, db := NewOps(t)
	spec := SpecOf(CreateID)
	spec.Kind = domainoperation.ThreadCreate
	MustStart(t, ops, NewClock(), spec)
	reads := 0
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("move", func(*gorm.DB) {
		reads++
		if reads == 2 {
			moved := db.Exec("UPDATE operations SET state = ? WHERE id = ?", domainoperation.Failed, CreateID)
			require.NoError(t, moved.Error)
		}
	}))

	got, err := query.Unfinished(context.Background(), ops)

	require.NoError(t, err)
	assert.Equal(t, []string{CreateID}, idsOf(got))
}
