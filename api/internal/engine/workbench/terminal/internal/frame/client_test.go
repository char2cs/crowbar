package frame

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClient_QueueDeliversFramesInOrder(t *testing.T) {
	tests := []struct {
		name   string
		frames []Output
	}{
		{name: "one frame", frames: []Output{{SessionID: "s", Data: []byte("a")}}},
		{
			name:   "several frames keep their order",
			frames: []Output{{SessionID: "s", Data: []byte("a"), Snapshot: true}, {SessionID: "s", Data: []byte("b")}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertDeliveredInOrder(t, tt.frames) })
	}
}

func assertDeliveredInOrder(
	t *testing.T,
	frames []Output,
) {
	t.Helper()
	c := NewClient()
	for _, f := range frames {
		c.Queue(f)
	}
	for _, want := range frames {
		assert.Equal(t, want, <-c.Frames())
	}
}
