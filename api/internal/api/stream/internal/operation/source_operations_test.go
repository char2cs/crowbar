package operation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/operation"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/domain/event"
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

type recordingPusher struct {
	mu     sync.Mutex
	limit  int
	frames []event.Frame
	live   []event.Frame
}

func (p *recordingPusher) Push(
	f event.Frame,
) (
	accepted bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.limit > 0 && len(p.frames)+len(p.live) >= p.limit {
		return false
	}
	p.frames = append(p.frames, f)
	return true
}

func (p *recordingPusher) PushLive(
	f event.Frame,
) (
	accepted bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.limit > 0 && len(p.frames)+len(p.live) >= p.limit {
		return false
	}
	p.live = append(p.live, f)
	return true
}

func (p *recordingPusher) ids() (ids []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, f := range append(append([]event.Frame{}, p.frames...), p.live...) {
		ids = append(ids, f.T+":"+f.ID)
	}
	return ids
}

func entity(
	id string,
) event.Frame {
	return event.Frame{T: event.FrameEntity, Kind: "folder", ID: id}
}

func wantedIDs(
	frames []event.Frame,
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
	src := operation.NewSourceOperations(
		fakeOperations{listed: []domainoperation.Operation{heldOperation("b", at.Add(time.Hour)), heldOperation("a", at)}},
		fakeHead{cursor: read.ReadCursor{"operation": 3}},
	)

	snap, err := src.Read(t.Context(), "")

	require.NoError(t, err)
	assert.Equal(t, read.ReadCursor{"operation": 3}, snap.Cursor)
	assert.Equal(t, []string{"entity:a", "entity:b"}, wantedIDs(snap.Frames))
	assert.Equal(t, string(event.KindOperation), snap.Frames[0].Kind)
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
			_, err := operation.NewSourceOperations(tt.ops, tt.head).Read(t.Context(), "")

			require.ErrorIs(t, err, boom)
		})
	}
}

func TestSourceOperations_UpsertedFramesTheOperation(t *testing.T) {
	src := operation.NewSourceOperations(fakeOperations{}, fakeHead{})

	delta, err := src.Upserted(heldOperation("a", time.Time{}))

	require.NoError(t, err)
	assert.Equal(t, event.FrameEntity, delta.Frame.T)
	assert.Equal(t, string(event.KindOperation), delta.Frame.Kind)
	assert.Equal(t, "a", delta.Frame.ID)
}
