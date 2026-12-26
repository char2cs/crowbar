package operation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/operation"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type fakeOperationReader struct {
	held domainoperation.Operation
	err  error
}

func (f fakeOperationReader) Get(
	context.Context,
	string,
) (
	*domainoperation.Operation,
	error,
) {
	return &f.held, f.err
}

type fakeHead struct {
	cursor topic.Cursor
	err    error
}

func (f fakeHead) Head(
	context.Context,
) (
	cursor topic.Cursor,
	err error,
) {
	return f.cursor, f.err
}

func TestOperationDeltas_ALapsedOperationIsUpserted(t *testing.T) {
	reader := fakeOperationReader{held: heldOperation("op1", time.Time{})}
	deltas := operation.NewDeltas(operation.NewSource(fakeOperations{}, fakeHead{}), reader)

	got, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Operations}, event.Fact{Name: event.OperationLapsed, Target: "op1"})

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "op1", got[0].Frame.ID)
	assert.Equal(t, string(wire.KindOperation), got[0].Frame.Kind)
}

func TestOperationDeltas_AChangedOperationIsUpserted(t *testing.T) {
	reader := fakeOperationReader{held: heldOperation("op1", time.Time{})}
	deltas := operation.NewDeltas(operation.NewSource(fakeOperations{}, fakeHead{}), reader)

	got, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Operations}, event.Fact{Name: event.OperationChanged, Target: "op1"})

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "op1", got[0].Frame.ID)
}

func TestOperationDeltas_OtherFactsYieldNothing(t *testing.T) {
	deltas := operation.NewDeltas(operation.NewSource(fakeOperations{}, fakeHead{}), fakeOperationReader{})

	got, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Operations}, event.Fact{Name: event.FolderChanged})

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestOperationDeltas_AnUnreadableOperationFails(t *testing.T) {
	boom := errors.New("boom")
	deltas := operation.NewDeltas(operation.NewSource(fakeOperations{}, fakeHead{}), fakeOperationReader{err: boom})

	_, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Operations}, event.Fact{Name: event.OperationLapsed, Target: "op1"})

	require.ErrorIs(t, err, boom)
}
