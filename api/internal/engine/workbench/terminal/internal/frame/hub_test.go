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
		target   func(c *Client) <-chan Output
		wantLeft int
		check    func(t *testing.T, c *Client)
	}{
		{
			name:     "a known channel is removed and closed",
			target:   func(c *Client) <-chan Output { return c.Frames() },
			wantLeft: 0,
			check:    assertClosed,
		},
		{
			name:     "an unknown channel is ignored",
			target:   func(*Client) <-chan Output { return NewClient().Frames() },
			wantLeft: 1,
			check:    ignoreClient,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hub := NewHub()
			c := NewClient()
			hub.Add(c)
			hub.Detach(tt.target(c))
			assert.Equal(t, tt.wantLeft, hub.Len())
			tt.check(t, c)
		})
	}
}

func ignoreClient(
	_ *testing.T,
	_ *Client,
) {
}

func assertClosed(
	t *testing.T,
	c *Client,
) {
	t.Helper()
	_, open := <-c.Frames()
	require.False(t, open)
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
