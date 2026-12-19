package frame

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHub_BroadcastReachesEveryClient(t *testing.T) {
	hub := NewHub()
	first, second := NewClient(), NewClient()
	hub.Add(first)
	hub.Add(second)
	hub.Broadcast(Output{SessionID: "s", Data: []byte("x")})
	for _, c := range []*Client{first, second} {
		assert.Equal(t, "x", string((<-c.Frames()).Data))
	}
	assert.Equal(t, 2, hub.Len())
}

func TestHub_BroadcastDropsAClientWhoseBufferIsFull(t *testing.T) {
	hub := NewHub()
	slow := NewClient()
	hub.Add(slow)
	for range clientBuffer {
		slow.Queue(Output{})
	}
	hub.Broadcast(Output{Data: []byte("overflow")})
	assert.Equal(t, 0, hub.Len())
	for range clientBuffer {
		<-slow.Frames()
	}
	_, open := <-slow.Frames()
	assert.False(t, open)
}

func TestHub_Detach(t *testing.T) {
	tests := []struct {
		name     string
		known    bool
		wantLeft int
	}{
		{name: "a known channel is removed and closed", known: true, wantLeft: 0},
		{name: "an unknown channel is ignored", known: false, wantLeft: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hub := NewHub()
			c := NewClient()
			hub.Add(c)
			target := NewClient().Frames()
			if tt.known {
				target = c.Frames()
			}
			hub.Detach(target)
			assert.Equal(t, tt.wantLeft, hub.Len())
			if tt.known {
				_, open := <-c.Frames()
				require.False(t, open)
			}
		})
	}
}

func TestHub_CloseAll(t *testing.T) {
	hub := NewHub()
	c := NewClient()
	hub.Add(c)
	hub.CloseAll()
	_, open := <-c.Frames()
	assert.False(t, open)
	assert.Equal(t, 0, hub.Len())
}
