package subscription_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
)

func TestScopeKind_EveryKindParsesAndPrintsAsSpelled(t *testing.T) {
	tests := []struct {
		raw  string
		want subscription.Scope
	}{
		{"space:s1", subscription.Scope{Kind: subscription.Space, Key: "s1"}},
		{"spaces", subscription.Scope{Kind: subscription.Spaces}},
		{"chat:t1", subscription.Scope{Kind: subscription.Chat, Key: "t1"}},
		{"operations", subscription.Scope{Kind: subscription.Operations}},
		{"files:t1", subscription.Scope{Kind: subscription.Files, Key: "t1"}},
		{"lsp:t1", subscription.Scope{Kind: subscription.Lsp, Key: "t1"}},
		{"doc:/h/a:b.md", subscription.Scope{Kind: subscription.Doc, Key: "/h/a:b.md"}},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := subscription.Parse(tt.raw)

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
		{"projects", subscription.ErrUnknown},
		{"projects:p1", subscription.ErrUnknown},
		{"spaces:s1", subscription.ErrUnknown},
		{"space", subscription.ErrNoKey},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			_, err := subscription.Parse(tt.raw)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
