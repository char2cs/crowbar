package terminal_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestDefaultLimits(t *testing.T) {
	tests := []struct {
		name string
		want terminal.Limits
	}{
		{
			name: "documented defaults",
			want: terminal.Limits{
				SoftPerOwner:    10,
				MaxSessions:     100,
				MaxModelBytes:   256 << 20,
				MaintenanceTick: 10 * time.Second,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, terminal.DefaultLimits()) })
	}
}
