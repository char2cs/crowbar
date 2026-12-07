package stream_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestFilter_HoldReleaseAndLen(t *testing.T) {
	f := stream.NewFilter()
	space := stream.Scope{Kind: stream.ScopeSpace, Key: "s1"}

	assert.False(t, f.Holds("space:s1"))
	f.Hold(space)
	f.Hold(space)
	assert.True(t, f.Holds("space:s1"))
	assert.Equal(t, 1, f.Len())
	f.Release("space:s1")
	assert.False(t, f.Holds("space:s1"))
	assert.Zero(t, f.Len())
}

func TestFilter_WantsOnlyFramesOfHeldScopes(t *testing.T) {
	f := stream.NewFilter()
	f.Hold(stream.Scope{Kind: stream.ScopeSpace, Key: "s1"})
	tests := []struct {
		name  string
		frame event.Frame
		want  bool
	}{
		{"held scope", event.Frame{T: event.FrameEntity, Scope: "space:s1"}, true},
		{"other space", event.Frame{T: event.FrameEntity, Scope: "space:s2"}, false},
		{"unscoped", event.Frame{T: event.FrameReady}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, f.Wants(tt.frame))
		})
	}
}
