package operation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/operation"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type fakeOperations struct {
	listed []domainoperation.Operation
	err    error
}

func (f fakeOperations) List(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return f.listed, f.err
}

func heldOperation(
	id string,
	at time.Time,
) domainoperation.Operation {
	return domainoperation.Operation{ID: id, Label: id, Space: "s1", CreatedAt: at}
}

func wantedIDs(
	frames []wire.Frame,
) (
	ids []string,
) {
	for _, f := range frames {
		ids = append(ids, f.T+":"+f.ID)
	}
	return ids
}

func TestSourceOperations_ReadSnapshotsEveryOperationWithTheCursor(t *testing.T) {
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	src := operation.NewSource(
		fakeOperations{listed: []domainoperation.Operation{heldOperation("b", at.Add(time.Hour)), heldOperation("a", at)}},
		fakeHead{cursor: topic.Cursor{"operation": 3}},
	)

	snap, err := src.Read(t.Context(), "")

	require.NoError(t, err)
	assert.Equal(t, topic.Cursor{"operation": 3}, snap.Cursor)
	assert.Equal(t, []string{"entity:a", "entity:b"}, wantedIDs(snap.Frames))
	assert.Equal(t, string(wire.KindOperation), snap.Frames[0].Kind)
	assert.Contains(t, string(snap.Frames[0].Data), `"spaceId":"s1"`)
}

func TestSourceOperations_ReadFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name string
		ops  fakeOperations
		head fakeHead
	}{
		{"head fails", fakeOperations{}, fakeHead{err: boom}},
		{"list fails", fakeOperations{err: boom}, fakeHead{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := operation.NewSource(tt.ops, tt.head).Read(t.Context(), "")

			require.ErrorIs(t, err, boom)
		})
	}
}

func TestSourceOperations_UpsertedFramesTheOperation(t *testing.T) {
	src := operation.NewSource(fakeOperations{}, fakeHead{})

	delta, err := src.Upserted(heldOperation("a", time.Time{}))

	require.NoError(t, err)
	assert.Equal(t, wire.FrameEntity, delta.Frame.T)
	assert.Equal(t, string(wire.KindOperation), delta.Frame.Kind)
	assert.Equal(t, "a", delta.Frame.ID)
}
