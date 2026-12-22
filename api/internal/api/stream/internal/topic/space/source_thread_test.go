package space_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/space"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type fakeThreadInfos struct {
	info threadview.Info
	err  error
}

func (f *fakeThreadInfos) Get(
	_ context.Context,
	id domainthread.ID,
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
	deltas := space.NewDeltas(space.NewSource(tree, &fakeThreadInfos{err: boom}), tree)

	_, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Space, Key: "s1"}, event.Fact{Name: event.ThreadChanged, Target: "t1"})

	require.ErrorIs(t, err, boom)
}

func TestSourceSpace_ReadCarriesEachThreadsInfo(t *testing.T) {
	infos := &fakeThreadInfos{info: threadview.Info{SpaceID: "s1", Title: "count to ten", State: threadview.Running}}

	snap, err := space.NewSource(&fakeSpaceTree{snapshot: spaceTree()}, infos).Read(t.Context(), "s1")

	require.NoError(t, err)
	assert.JSONEq(t, `{"thread":"t1","spaceId":"s1","folderId":"f1","order":0,"title":"count to ten","state":"running","createdAt":"0001-01-01T00:00:00Z"}`, string(snap.Frames[2].Data))
}
