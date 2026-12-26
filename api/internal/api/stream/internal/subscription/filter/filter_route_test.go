package filter_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/filter"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func clientHolding(
	scopes ...subscription.Scope,
) (
	f *filter.Filter,
) {
	f = filter.New()
	for _, s := range scopes {
		f.Hold(s)
	}
	return f
}

func TestFilter_MatchingDeliversAFactOnlyToTheClientsOfItsScopes(t *testing.T) {
	first := clientHolding(
		subscription.Scope{Kind: subscription.Space, Key: "s1"},
		subscription.Scope{Kind: subscription.Chat, Key: "t1"},
		subscription.Scope{Kind: subscription.Spaces},
		subscription.Scope{Kind: subscription.Files, Key: "t1"},
		subscription.Scope{Kind: subscription.Doc, Key: "/h/notes.md"},
	)
	second := clientHolding(
		subscription.Scope{Kind: subscription.Space, Key: "s2"},
		subscription.Scope{Kind: subscription.Operations},
	)
	tests := []struct {
		name   string
		fact   event.Fact
		first  []string
		second []string
	}{
		{"space fact", event.Fact{Name: event.FolderChanged, Space: "s1", Target: "f1"}, []string{"space:s1"}, nil},
		{"other space fact", event.Fact{Name: event.FolderChanged, Space: "s2"}, nil, []string{"space:s2"}},
		{"thread fact reaches space and chat", event.Fact{Name: event.ThreadChanged, Space: "s1", Target: "t1"}, []string{"space:s1", "chat:t1"}, nil},
		{"thread fact of an unwatched chat", event.Fact{Name: event.ThreadChanged, Space: "s1", Target: "t9"}, []string{"space:s1"}, nil},
		{"operation lapse", event.Fact{Name: event.OperationLapsed, Target: "o1"}, nil, []string{"operations"}},
		{"operation change", event.Fact{Name: event.OperationChanged, Space: "s2", Target: "o1"}, nil, []string{"space:s2", "operations"}},
		{"decorations signal names its space as target", event.Fact{Name: event.DecorationsChanged, Target: "s1"}, []string{"space:s1"}, nil},
		{"slot signal names its space as target", event.Fact{Name: event.SlotChanged, Target: "s1"}, []string{"space:s1"}, nil},
		{"space change reaches the space and the roster", event.Fact{Name: event.SpaceChanged, Space: "s1", Target: "s1"}, []string{"space:s1", "spaces"}, nil},
		{"space deletion reaches the space and the roster", event.Fact{Name: event.SpaceDeleted, Space: "s2", Target: "s2"}, []string{"spaces"}, []string{"space:s2"}},
		{"extension change has no space", event.Fact{Name: event.ExtensionChanged, Target: "git"}, []string{"spaces"}, nil},
		{"file signal reaches the files of its target", event.Fact{Name: event.FsChanged, Target: "t1"}, []string{"files:t1"}, nil},
		{"host file signal reaches its document", event.Fact{Name: event.FsChanged, Target: "/h/notes.md"}, []string{"doc:/h/notes.md"}, nil},
		{"file signal of another target", event.Fact{Name: event.FsChanged, Target: "t9"}, nil, nil},
		{"fact of no scope", event.Fact{Name: event.SettingChanged}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.first, first.Matching(tt.fact))
			assert.Equal(t, tt.second, second.Matching(tt.fact))
		})
	}
}

func TestFilter_DiagnosticsAreOfferedToEveryHeldLspScope(t *testing.T) {
	held := clientHolding(
		subscription.Scope{Kind: subscription.Lsp, Key: "t2"},
		subscription.Scope{Kind: subscription.Space, Key: "s1"},
		subscription.Scope{Kind: subscription.Lsp, Key: "s1"},
	)

	assert.Equal(t, []string{"lsp:s1", "lsp:t2"}, held.Matching(event.Fact{Name: event.Diagnostics, Target: "/w/a"}))
}
