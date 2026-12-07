package adapter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOwner(t *testing.T) {
	tests := []struct {
		owner       Owner
		file        string
		eventSource bool
	}{
		{owner: Space, file: "space.db"},
		{owner: Folder, file: "folder.db", eventSource: true},
		{owner: Client, file: "client.db"},
		{owner: Setting, file: "setting.db"},
		{owner: Operation, file: "operation.db"},
		{owner: Agents, file: "agents.db", eventSource: true},
		{owner: Terminal, file: "terminal.db"},
		{owner: Extension, file: "extension.db"},
		{owner: Bus, file: "bus.db"},
	}
	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			assert.Equal(t, tc.file, tc.owner.file())
			assert.Equal(t, tc.eventSource, tc.owner.eventSourced())
		})
	}
}
