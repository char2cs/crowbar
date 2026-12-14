package migration

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func countingImpl(
	counts migrate.Counts,
	err error,
	ran *int,
) migrate.Impl {
	return migrate.Impl{Apply: func(
		context.Context,
		migrate.Env,
		*migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		*ran++
		return counts, err
	}}
}

func TestChainImpls_SumsTheCountsOfEveryImpl(t *testing.T) {
	var ran int
	chained := chainImpls(
		countingImpl(migrate.Counts{"a": 1, "b": 2}, nil, &ran),
		countingImpl(migrate.Counts{"a": 3}, nil, &ran),
	)

	total, err := chained.Apply(t.Context(), migrate.Env{}, nil)

	require.NoError(t, err)
	assert.Equal(t, migrate.Counts{"a": 4, "b": 2}, total)
	assert.Equal(t, 2, ran)
}

func TestChainImpls_StopsAtTheFirstFailure(t *testing.T) {
	var ran int
	failure := errors.New("boom")
	chained := chainImpls(
		countingImpl(nil, failure, &ran),
		countingImpl(migrate.Counts{"a": 1}, nil, &ran),
	)

	total, err := chained.Apply(t.Context(), migrate.Env{}, nil)

	require.ErrorIs(t, err, failure)
	assert.Nil(t, total)
	assert.Equal(t, 1, ran)
}
