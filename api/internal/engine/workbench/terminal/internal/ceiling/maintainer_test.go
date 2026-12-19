package ceiling

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
)

func TestMaintainer(t *testing.T) {
	tests := []struct {
		name      string
		ticks     int
		wantRows  int
		wantState string
	}{
		{name: "a tick sweeps and flushes live screens", ticks: 1, wantRows: 1, wantState: persist.RowDetached},
		{name: "no tick means no sweep", ticks: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.spawn(t, "e", entry.Owner{SpaceID: "sp", ThreadID: "t"}, false, time.Now())
			ticks := make(chan time.Time)
			var released atomic.Int32
			m := Start(r.ceiling(DefaultLimits()), ticks, func() { released.Add(1) })

			for range tt.ticks {
				ticks <- time.Now()
			}
			m.Stop()

			assert.Len(t, r.store.rows, tt.wantRows)
			if tt.wantRows > 0 {
				assert.Equal(t, tt.wantState, r.store.rows["e"].State)
			}
			assert.Equal(t, int32(1), released.Load())
		})
	}
}
