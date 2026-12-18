package stream_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func BenchmarkHubFactPushLatency(b *testing.B) {
	rig := newHubRig(b, nil)
	rig.deltas.out = []read.ReadDelta{{Frame: entity("e1")}}
	client := rig.connect(b)
	client.sub(b, "space:s1")
	client.synced(b, "space:s1")
	fact := event.Fact{Name: event.FolderChanged, Space: "s1"}

	b.ReportAllocs()
	for b.Loop() {
		require.NoError(b, rig.bus.fire(b.Context(), fact))
		client.socket.frame(b)
	}
}
