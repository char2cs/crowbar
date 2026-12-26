package filter_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/filter"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func TestFilter_HoldReleaseAndLen(t *testing.T) {
	f := filter.New()
	space := subscription.Scope{Kind: subscription.Space, Key: "s1"}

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
	f := filter.New()
	f.Hold(subscription.Scope{Kind: subscription.Space, Key: "s1"})
	tests := []struct {
		name  string
		frame wire.Frame
		want  bool
	}{
		{"held scope", wire.Frame{T: wire.FrameEntity, Scope: "space:s1"}, true},
		{"other space", wire.Frame{T: wire.FrameEntity, Scope: "space:s2"}, false},
		{"unscoped", wire.Frame{T: wire.FrameReady}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, f.Wants(tt.frame))
		})
	}
}
