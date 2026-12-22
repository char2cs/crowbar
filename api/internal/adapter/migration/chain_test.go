package migration

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratesavepoint "github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func countingImpl(
	counts migratetally.Counts,
	err error,
	ran *int,
) migrateapply.Routine {
	return migrateapply.Routine{Apply: func(
		context.Context,
		migratestep.Env,
		*migratesavepoint.Checkpoints,
	) (
		migratetally.Counts,
		error,
	) {
		*ran++
		return counts, err
	}}
}

func TestChainImpls_SumsTheCountsOfEveryImpl(t *testing.T) {
	var ran int
	chained := chained(
		countingImpl(migratetally.Counts{"a": 1, "b": 2}, nil, &ran),
		countingImpl(migratetally.Counts{"a": 3}, nil, &ran),
	)

	total, err := chained.Apply(t.Context(), migratestep.Env{}, nil)

	require.NoError(t, err)
	assert.Equal(t, migratetally.Counts{"a": 4, "b": 2}, total)
	assert.Equal(t, 2, ran)
}

func TestChainImpls_StopsAtTheFirstFailure(t *testing.T) {
	var ran int
	failure := errors.New("boom")
	chained := chained(
		countingImpl(nil, failure, &ran),
		countingImpl(migratetally.Counts{"a": 1}, nil, &ran),
	)

	total, err := chained.Apply(t.Context(), migratestep.Env{}, nil)

	require.ErrorIs(t, err, failure)
	assert.Nil(t, total)
	assert.Equal(t, 1, ran)
}
