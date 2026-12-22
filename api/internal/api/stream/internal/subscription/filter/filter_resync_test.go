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

func TestFilter_ResyncClosesTheFileScopesOfALookAgainSignal(t *testing.T) {
	files := subscription.Scope{Kind: subscription.Files, Key: "t1"}
	doc := subscription.Scope{Kind: subscription.Doc, Key: "t1"}
	closed := []wire.Frame{
		wire.Closed("files:t1", wire.ReasonResync, nil),
		wire.Closed("doc:t1", wire.ReasonResync, nil),
	}
	tests := []struct {
		name string
		fact event.Fact
		want []wire.Frame
	}{
		{"look again", event.Fact{Name: event.FsChanged, Target: "t1", Payload: []byte(`{"revision":4}`)}, closed},
		{"one change", event.Fact{Name: event.FsChanged, Target: "t1", Payload: []byte(`{"authority":"workspace","revision":4}`)}, nil},
		{"another target", event.Fact{Name: event.FsChanged, Target: "t2", Payload: []byte(`{"revision":4}`)}, nil},
		{"another signal", event.Fact{Name: event.Diagnostics, Target: "t1", Payload: []byte(`{"revision":4}`)}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := clientHolding(files, doc)

			assert.Equal(t, tt.want, f.Resync(tt.fact))
			assert.Equal(t, tt.want == nil, f.Holds("files:t1"))
		})
	}
}
