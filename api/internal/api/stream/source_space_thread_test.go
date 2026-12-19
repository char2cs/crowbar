package stream_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

type fakeThreadInfos struct {
	info threadview.Info
	err  error
}

func (f *fakeThreadInfos) Get(
	_ context.Context,
	id thread.ID,
) (
	threadview.Info,
	error,
) {
	held := f.info
	held.ID = id
	return held, f.err
}

func TestSpaceDeltas_AThreadWhoseInfoCannotBeReadFails(t *testing.T) {
	boom := errors.New("boom")
	tree := &fakeSpaceTree{snapshot: spaceTree()}
	deltas := stream.NewSpaceDeltas(stream.NewSourceSpace(tree, &fakeThreadInfos{err: boom}), tree)

	_, err := deltas.Deltas(t.Context(), stream.Scope{Kind: stream.ScopeSpace, Key: "s1"}, event.Fact{Name: event.ThreadChanged, Target: "t1"})

	require.ErrorIs(t, err, boom)
}

func TestSourceSpace_ReadCarriesEachThreadsInfo(t *testing.T) {
	infos := &fakeThreadInfos{info: threadview.Info{SpaceID: "s1", Title: "count to ten", State: threadview.Running}}

	snap, err := stream.NewSourceSpace(&fakeSpaceTree{snapshot: spaceTree()}, infos).Read(t.Context(), "s1")

	require.NoError(t, err)
	assert.JSONEq(t, `{"thread":"t1","spaceId":"s1","folderId":"f1","order":0,"title":"count to ten","state":"running"}`, string(snap.Frames[2].Data))
}
