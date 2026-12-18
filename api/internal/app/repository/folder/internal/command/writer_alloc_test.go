package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWriter_AllocateReplaysTheFirstPathForTheSameKey(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)

	first, err := w.writer.Allocate(ctx, testSpace, extension, "feat", "call-1")
	require.NoError(t, err)
	replay, err := w.writer.Allocate(ctx, testSpace, extension, "feat", "call-1")
	require.NoError(t, err)
	next, err := w.writer.Allocate(ctx, testSpace, extension, "feat", "call-2")
	require.NoError(t, err)

	assert.Equal(t, extDir+"feat.1", first)
	assert.Equal(t, first, replay)
	assert.Equal(t, extDir+"feat.2", next)
}

func TestWriter_RegisteredPathsCountTowardsTheNextGeneration(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	require.NoError(t, w.writer.RegisterAllocation(ctx, testSpace, extension, extDir+"feat.4"))

	path, err := w.writer.Allocate(ctx, testSpace, extension, "feat", "call-1")

	require.NoError(t, err)
	assert.Equal(t, extDir+"feat.5", path)
}

func TestWriter_AllocateRefusesAnEmptyExtension(t *testing.T) {
	_, err := openWriter(t).writer.Allocate(context.Background(), testSpace, "", "feat", "call-1")

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestWriter_RegisterRefusesAPathHeldByAnotherExtension(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	require.NoError(t, w.writer.RegisterAllocation(ctx, testSpace, extension, importedPath))

	err := w.writer.RegisterAllocation(ctx, testSpace, "flow", importedPath)

	assert.Equal(t, problem.Conflict, problem.CodeOf(err))
	held, err := w.rows.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.True(t, command.Allocated(&ledger.Aggregate{Allocations: held.Allocations}, extension, importedPath))
}
