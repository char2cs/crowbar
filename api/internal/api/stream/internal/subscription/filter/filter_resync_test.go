package filter_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func TestFilter_ResyncClosesTheHeldSpaceOnce(t *testing.T) {
	f := clientHolding(subscription.Scope{Kind: subscription.Space, Key: "s1"})
	marker := event.Fact{Name: event.Resync, Space: "s1", Target: "s1"}

	first := f.Resync(marker)
	second := f.Resync(marker)

	assert.Equal(t, []wire.Frame{wire.Closed("space:s1", wire.ReasonResync, nil)}, first)
	assert.Empty(t, second)
	assert.False(t, f.Holds("space:s1"))
}

func TestFilter_ResyncIgnoresWhatIsNotItsToClose(t *testing.T) {
	tests := []struct {
		name string
		fact event.Fact
	}{
		{"another space", event.Fact{Name: event.Resync, Space: "s2"}},
		{"not a resync", event.Fact{Name: event.FolderChanged, Space: "s1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := clientHolding(subscription.Scope{Kind: subscription.Space, Key: "s1"})

			assert.Empty(t, f.Resync(tt.fact))
			assert.True(t, f.Holds("space:s1"))
		})
	}
}
