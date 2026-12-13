package migration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestResolveOwningChat(t *testing.T) {
	first := time.Unix(0, 0).UTC()
	later := time.Unix(100, 0).UTC()
	tests := []struct {
		name      string
		rows      []legacyChatRecord
		wantID    string
		wantFound bool
	}{
		{name: "no rows resolve nothing"},
		{
			name: "rows that record no ownership resolve nothing",
			rows: []legacyChatRecord{{ID: "thread", CreatedAt: first}, {ID: "lead", Type: legacyChatTypeLead}},
		},
		{
			name:      "the recorded owner wins over an older thread",
			rows:      []legacyChatRecord{{ID: "thread", CreatedAt: first}, {ID: "owner", IsWorkspaceOwner: true, CreatedAt: later}},
			wantID:    "owner",
			wantFound: true,
		},
		{
			name: "two owners created together resolve to the lower id",
			rows: []legacyChatRecord{
				{ID: "b", IsWorkspaceOwner: true, CreatedAt: first},
				{ID: "a", IsWorkspaceOwner: true, CreatedAt: first},
			},
			wantID:    "a",
			wantFound: true,
		},
		{
			name: "two recorded owners resolve to the earliest whatever the order",
			rows: []legacyChatRecord{
				{ID: "a-newer", IsWorkspaceOwner: true, CreatedAt: later},
				{ID: "z-older", IsWorkspaceOwner: true, CreatedAt: first},
			},
			wantID:    "z-older",
			wantFound: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := resolveOwningChat(tt.rows)

			assert.Equal(t, tt.wantFound, found)
			assert.Equal(t, tt.wantID, got.ID)
		})
	}
}
