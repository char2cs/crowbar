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
		{"space:s1", scope.Scope{Kind: scope.Space, Key: "s1"}},
		{"spaces", scope.Scope{Kind: scope.Spaces}},
		{"chat:t1", scope.Scope{Kind: scope.Chat, Key: "t1"}},
		{"operations", scope.Scope{Kind: scope.Operations}},
		{"files:t1", scope.Scope{Kind: scope.Files, Key: "t1"}},
		{"lsp:t1", scope.Scope{Kind: scope.Lsp, Key: "t1"}},
		{"doc:/h/a:b.md", scope.Scope{Kind: scope.Doc, Key: "/h/a:b.md"}},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := scope.Parse(tt.raw)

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
		{"projects", scope.ErrUnknown},
		{"projects:p1", scope.ErrUnknown},
		{"spaces:s1", scope.ErrUnknown},
		{"space", scope.ErrNoKey},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			_, err := scope.Parse(tt.raw)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
