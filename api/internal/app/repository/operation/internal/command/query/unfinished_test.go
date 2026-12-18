package query_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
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

	ops, _ := spy.Seeded(t)

	got, err := query.Unfinished(context.Background(), ops)

	require.NoError(t, err)
	assert.Equal(t, []string{spy.RunningID, spy.LapsedID, spy.CreateID, spy.LapsedNew}, idsOf(got))
}
