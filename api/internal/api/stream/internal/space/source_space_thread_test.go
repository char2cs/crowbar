package space_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/space"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type fakeThreadInfos struct {
	info folder.ThreadInfo
	err  error
}

func (f *fakeThreadInfos) Get(
	_ context.Context,
	id domain.ThreadID,
) (
	folder.ThreadInfo,
	error,
) {
	held := f.info
	held.ID = id
	return held, f.err
}

func TestSpaceDeltas_AThreadWhoseInfoCannotBeReadFails(t *testing.T) {
	boom := errors.New("boom")
	tree := &fakeSpaceTree{snapshot: spaceTree()}
	deltas := space.NewSpaceDeltas(space.NewSourceSpace(tree, &fakeThreadInfos{err: boom}), tree)

	_, err := deltas.Deltas(t.Context(), scope.Scope{Kind: scope.ScopeSpace, Key: "s1"}, event.Fact{Name: event.ThreadChanged, Target: "t1"})

	require.ErrorIs(t, err, boom)
}

func TestSourceSpace_ReadCarriesEachThreadsInfo(t *testing.T) {
	infos := &fakeThreadInfos{info: folder.ThreadInfo{SpaceID: "s1", Title: "count to ten", State: folder.ThreadRunning}}

	snap, err := space.NewSourceSpace(&fakeSpaceTree{snapshot: spaceTree()}, infos).Read(t.Context(), "s1")

	require.NoError(t, err)
	assert.JSONEq(t, `{"thread":"t1","spaceId":"s1","folderId":"f1","order":0,"title":"count to ten","state":"running"}`, string(snap.Frames[2].Data))
}
