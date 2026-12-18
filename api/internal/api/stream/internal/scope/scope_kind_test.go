package scope_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
)

func TestScopeKind_EveryKindParsesAndPrintsAsSpelled(t *testing.T) {
	tests := []struct {
		raw  string
		want scope.Scope
	}{
		{"space:s1", scope.Scope{Kind: scope.ScopeSpace, Key: "s1"}},
		{"spaces", scope.Scope{Kind: scope.ScopeSpaces}},
		{"chat:t1", scope.Scope{Kind: scope.ScopeChat, Key: "t1"}},
		{"operations", scope.Scope{Kind: scope.ScopeOperations}},
		{"files:t1", scope.Scope{Kind: scope.ScopeFiles, Key: "t1"}},
		{"lsp:t1", scope.Scope{Kind: scope.ScopeLsp, Key: "t1"}},
		{"doc:/h/a:b.md", scope.Scope{Kind: scope.ScopeDoc, Key: "/h/a:b.md"}},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := scope.ParseScope(tt.raw)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.raw, got.String())
		})
	}
}

func TestScopeKind_RefusedSpellings(t *testing.T) {
	tests := []struct {
		raw     string
		wantErr error
	}{
		{"projects", scope.ErrUnknownScope},
		{"projects:p1", scope.ErrUnknownScope},
		{"spaces:s1", scope.ErrUnknownScope},
		{"space", scope.ErrScopeNoKey},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			_, err := scope.ParseScope(tt.raw)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
