package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLegacyHomePlacements_ServeTheHomeRows(t *testing.T) {
	tests := []struct {
		name string
		home LegacyHome
	}{
		{name: "empty", home: LegacyHome{}},
		{name: "rows", home: LegacyHome{
			Nodes:       []legacyNode{{ID: "f1", Kind: legacyNodeKindFolder}},
			Chats:       []LegacyChat{{ID: "c1"}},
			UnreadChats: []string{"c1"},
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			placements := NewLegacyHomePlacements(tc.home)

			chats, unread, chatErr := placements.Chats(t.Context())
			nodes, nodeErr := placements.Nodes(t.Context())

			require.NoError(t, chatErr)
			require.NoError(t, nodeErr)
			assert.Equal(t, tc.home.Chats, chats)
			assert.Equal(t, tc.home.UnreadChats, unread)
			assert.Equal(t, tc.home.Nodes, nodes)
		})
	}
}
