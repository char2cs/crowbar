package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEmptyLegacyTree(t *testing.T) {
	tests := []struct {
		name    string
		project string
	}{
		{name: "named project", project: "p1"},
		{name: "unplaced", project: legacyUnplaced},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := emptyLegacyTree(tc.project)

			assert.Equal(t, tc.project, got.ProjectID)
			assert.NotNil(t, got.Nodes)
			assert.NotNil(t, got.Folders)
			assert.NotNil(t, got.Chats)
			assert.Empty(t, got.Nodes)
		})
	}
}
