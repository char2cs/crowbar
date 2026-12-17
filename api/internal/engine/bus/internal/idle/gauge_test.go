package idle

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGaugeEndSettlesOpenUnits(t *testing.T) {
	tests := []struct {
		name    string
		begin   int
		end     []int
		open    int
		drained bool
	}{
		{name: "nothing begun", drained: false},
		{name: "partially ended", begin: 3, end: []int{1}, open: 2, drained: true},
		{name: "ended one by one", begin: 3, end: []int{1, 1, 1}, open: 0, drained: false},
		{name: "released in bulk", begin: 3, end: []int{3}, open: 0, drained: false},
		{name: "clamped at zero", begin: 1, end: []int{5}, open: 0, drained: false},
		{name: "non-positive units ignored", begin: 2, end: []int{0, -4}, open: 2, drained: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gauge := NewGauge()
			for range tt.begin {
				gauge.Begin()
			}
			var channel chan struct{}
			if tt.begin > 0 {
				channel = gauge.drained
			}
			for _, units := range tt.end {
				gauge.End(units)
			}

			assert.Equal(t, tt.open, gauge.open)
			assert.Equal(t, tt.drained, gauge.drained != nil)
			if tt.begin > 0 && tt.open == 0 {
				assert.NotPanics(t, func() { <-channel })
			}
		})
	}
}
