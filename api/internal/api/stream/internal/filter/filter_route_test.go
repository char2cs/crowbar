package filter_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/filter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func clientHolding(
	scopes ...scope.Scope,
) (
	f *filter.Filter,
) {
	f = filter.NewFilter()
	for _, s := range scopes {
		f.Hold(s)
	}
	return f
}

func TestFilter_MatchingDeliversAFactOnlyToTheClientsOfItsScopes(t *testing.T) {
	first := clientHolding(
		scope.Scope{Kind: scope.ScopeSpace, Key: "s1"},
		scope.Scope{Kind: scope.ScopeChat, Key: "t1"},
	)
	second := clientHolding(
		scope.Scope{Kind: scope.ScopeSpace, Key: "s2"},
		scope.Scope{Kind: scope.ScopeOperations},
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
		{"fact of no scope", event.Fact{Name: event.SettingChanged}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.first, first.Matching(tt.fact))
			assert.Equal(t, tt.second, second.Matching(tt.fact))
		})
	}
}
