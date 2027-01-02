package space_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/space"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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

func (f *fakeThreadInfos) InSpace(
	ctx context.Context,
	_ string,
) (
	[]threadview.Info,
	error,
) {
	info, err := f.Get(ctx, "t1")
	if problem.CodeOf(err) == problem.NotFound {
		return nil, nil
	}
	return []threadview.Info{info}, err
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

type wholeSpaceOnly struct{ fakeThreadInfos }

func (w *wholeSpaceOnly) Get(
	context.Context,
	domainthread.ID,
) (
	threadview.Info,
	error,
) {
	return threadview.Info{}, errors.New("a thread was read on its own")
}

func TestSourceSpace_ReadAsksForAllThreadsAtOnce(t *testing.T) {
	snap, err := space.NewSource(&fakeSpaceTree{snapshot: spaceTree()}, &wholeSpaceOnly{}).Read(t.Context(), "s1")

	require.NoError(t, err)
	assert.Equal(t, []string{"entity:f1", "entity:f2", "entity:t1"}, wantedIDs(snap.Frames))
}

func TestSpaceDeltas_AThreadThatIsGoneIsRemoved(t *testing.T) {
	gone := fmt.Errorf("read: %w", problem.New(problem.NotFound, "thread: not found"))
	tree := &fakeSpaceTree{snapshot: spaceTree()}
	source := space.NewSource(tree, &fakeThreadInfos{err: gone})
	deltas := space.NewDeltas(source, tree)
	fact := event.Fact{Name: event.ThreadChanged, Target: "t1", Source: "agents", Seq: 9}

	got, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Space, Key: "s1"}, fact)

	require.NoError(t, err)
	assert.Equal(t, []deltaSummary{{id: "t1", gone: true, source: "agents", seq: 9}}, summaries(got))

	snap, err := source.Read(t.Context(), "s1")

	require.NoError(t, err)
	assert.Equal(t, []string{"entity:f1", "entity:f2"}, wantedIDs(snap.Frames))
}
