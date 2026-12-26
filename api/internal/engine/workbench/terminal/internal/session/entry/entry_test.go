package entry

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEntry_StateNameLocked(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  string
	}{
		{name: "suspended", state: Suspended, want: "suspended"},
		{name: "exited has no name", state: Exited, want: ""},
		{name: "removed has no name", state: Removed, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ent := &Entry{State: tt.state}
			assert.Equal(t, tt.want, ent.StateNameLocked())
		})
	}
}
