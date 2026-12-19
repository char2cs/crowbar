package bus_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

func TestSubscriptionReplaysStoredFactsThenFollowsLiveWithoutDuplicates(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	publishAll(t, b, "a", "b")
	require.NoError(t, b.Drain(context.Background()))
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "late", nil, in.handle))
	publishAll(t, b, "c")
	require.NoError(t, b.Drain(context.Background()))
	require.Equal(t, []string{"a", "b", "c"}, in.ids(t, 3))
}

func TestCursorBehindRetentionGetsOneResyncPerSpace(
	t *testing.T,
) {
	r := newRig()
	r.spaces = spaces{"space-1", "space-2"}
	r.store.floor[folderSource] = 5
	for seq := int64(6); seq <= 7; seq++ {
		row := journal.LogFact{
			Source:  folderSource,
			Seq:     seq,
			ID:      "kept",
			Name:    string(event.FolderChanged),
			Payload: []byte(`{"id":"kept","name":"folder.changed"}`),
		}
		require.NoError(t, r.store.Append(context.Background(), row))
	}
	b := r.open(t)
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "stale", map[string]int64{folderSource: 1}, in.handle))

	first, second := in.next(t), in.next(t)
	require.Equal(t, event.Name("resync"), first.Name)
	require.ElementsMatch(t, []string{"space-1", "space-2"}, []string{first.Space, second.Space})
	require.Equal(t, folderSource, first.Source)
}

func TestFollowResumesFromTheStoredCursorAfterReopen(
	t *testing.T,
) {
	r := newRig()
	ctx := context.Background()
	first := r.open(t)
	before := newInbox()
	require.NoError(t, first.Follow(ctx, "durable", before.handle))
	publishAll(t, first, "a", "b")
	require.NoError(t, first.Drain(ctx))
	require.Equal(t, []string{"a", "b"}, before.ids(t, 2))
	require.NoError(t, first.Close())

	second := r.open(t)
	after := newInbox()
	require.NoError(t, second.Follow(ctx, "durable", after.handle))
	publishAll(t, second, "c")
	require.NoError(t, second.Drain(ctx))

	require.Equal(t, []string{"c"}, after.ids(t, 1))
}

func TestFollowDoesNotAdvancePastAFailingFact(
	t *testing.T,
) {
	r := newRig()
	ctx := context.Background()
	first := r.open(t)
	stuck := newInbox()
	require.NoError(t, first.Follow(ctx, "durable", stuck.refuse))
	publishAll(t, first, "a")
	require.NoError(t, first.Drain(ctx))
	stuck.next(t)
	require.NoError(t, first.Close())

	second := r.open(t)
	again := newInbox()
	require.NoError(t, second.Follow(ctx, "durable", again.handle))

	require.Equal(t, []string{"a"}, again.ids(t, 1))
}

func TestSubscribeKeepsNoCursor(
	t *testing.T,
) {
	r := newRig()
	ctx := context.Background()
	first := r.open(t)
	require.NoError(t, first.Subscribe(ctx, "ephemeral", nil, newInbox().handle))
	publishAll(t, first, "a")
	require.NoError(t, first.Drain(ctx))
	require.NoError(t, first.Close())

	second := r.open(t)
	again := newInbox()
	require.NoError(t, second.Subscribe(ctx, "ephemeral", nil, again.handle))

	require.Equal(t, []string{"a"}, again.ids(t, 1))
}

func TestFollowRefusesAnEmptyName(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)

	require.Error(t, b.Follow(context.Background(), "", newInbox().handle))
}
