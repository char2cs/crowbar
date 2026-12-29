package tool_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/tool"
)

func TestLimits_LeavesOut(t *testing.T) {
	tests := []struct {
		name   string
		limits tool.Limits
		place  int
		want   bool
	}{
		{name: "the last place that fits beside the core server", limits: tool.Limits{Servers: 16}, place: 14},
		{name: "the first place that does not fit", limits: tool.Limits{Servers: 16}, place: 15, want: true},
		{name: "room for the core server alone", limits: tool.Limits{Servers: 1}, want: true},
		{name: "no declared limit", place: 100},
		{name: "an extension without a place", limits: tool.Limits{Servers: 1}, place: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.limits.LeavesOut(tt.place))
		})
	}
}
