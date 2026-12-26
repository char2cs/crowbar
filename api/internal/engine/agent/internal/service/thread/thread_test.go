package thread_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/thread"
)

type stored map[string]record.Record

func (s stored) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	found, ok := s[id]
	if !ok {
		return record.Record{}, errors.New("no such thread")
	}
	return found, nil
}

func (s stored) State(
	ctx context.Context,
	id string,
) (
	string,
	error,
) {
	found, err := s.Get(ctx, id)
	return found.State, err
}

func (s stored) ListBySpace(
	_ context.Context,
	spaceID string,
) (
	listed []record.Record,
	err error,
) {
	listed = []record.Record{}
	for _, found := range s {
		if found.SpaceID == spaceID {
			listed = append(listed, found)
		}
	}
	return listed, nil
}

func (s stored) IDsBySpace(
	ctx context.Context,
	spaceID string,
) (
	ids []string,
	err error,
) {
	listed, err := s.ListBySpace(ctx, spaceID)
	for _, found := range listed {
		ids = append(ids, found.ID)
	}
	return ids, err
}

func (s stored) Deleted(
	_ context.Context,
	id string,
) (
	bool,
	error,
) {
	return id == "gone", nil
}

func (s stored) Is(
	threadID string,
) bool {
	return threadID == "t1"
}

type counted struct {
	offset int64
	err    error
}

func (c counted) Offset(
	context.Context,
) (
	int64,
	error,
) {
	return c.offset, c.err
}

func newReader(
	offset counted,
) thread.Reader {
	held := stored{"t1": {ID: "t1", SpaceID: "s1", State: "ready", Cwd: "/space"}}
	return thread.New(thread.Deps{Thread: held, Records: held, Running: held, Offset: offset})
}

func TestNew_GetAndStateReadTheStoredThread(t *testing.T) {
	reader := newReader(counted{})

	found, err := reader.Get(t.Context(), "t1")
	state, stateErr := reader.State(t.Context(), "t1")

	require.NoError(t, err)
	require.NoError(t, stateErr)
	assert.Equal(t, "t1", found.ID)
	assert.Equal(t, "ready", state)
}
