package splitviewdb

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSplitCopy(t *testing.T) {
	tests := []struct {
		name     string
		copy     Copy
		wantKey  string
		wantView bool
	}{
		{"a view table", Copy{Source: "state/view.db", Table: "projects"}, "state/view.db#projects", true},
		{"an agent table", Copy{Source: "state/events/agent_chat.db", Table: "events"}, "state/events/agent_chat.db#events", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantKey, tt.copy.Key())
			assert.Equal(t, tt.wantView, tt.copy.fromViewDB())
		})
	}
}
