package bus_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	buslog "github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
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
		row := buslog.Fact{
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
