package stream_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
)

func TestScopeKind_EveryKindParsesAndPrintsAsSpelled(t *testing.T) {
	tests := []struct {
		raw  string
		want stream.Scope
	}{
		{"space:s1", stream.Scope{Kind: stream.ScopeSpace, Key: "s1"}},
		{"spaces", stream.Scope{Kind: stream.ScopeSpaces}},
		{"chat:t1", stream.Scope{Kind: stream.ScopeChat, Key: "t1"}},
		{"operations", stream.Scope{Kind: stream.ScopeOperations}},
		{"files:t1", stream.Scope{Kind: stream.ScopeFiles, Key: "t1"}},
		{"lsp:t1", stream.Scope{Kind: stream.ScopeLsp, Key: "t1"}},
		{"doc:/h/a:b.md", stream.Scope{Kind: stream.ScopeDoc, Key: "/h/a:b.md"}},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := stream.ParseScope(tt.raw)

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
		{"projects", stream.ErrUnknownScope},
		{"projects:p1", stream.ErrUnknownScope},
		{"spaces:s1", stream.ErrUnknownScope},
		{"space", stream.ErrScopeNoKey},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			_, err := stream.ParseScope(tt.raw)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
