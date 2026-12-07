package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSplitCopy(t *testing.T) {
	tests := []struct {
		name     string
		copy     splitCopy
		wantKey  string
		wantView bool
	}{
		{"a view table", splitCopy{source: "state/view.db", table: "projects"}, "state/view.db#projects", true},
		{"an agent table", splitCopy{source: "state/events/agent_chat.db", table: "events"}, "state/events/agent_chat.db#events", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantKey, tt.copy.key())
			assert.Equal(t, tt.wantView, tt.copy.fromViewDB())
		})
	}
}
