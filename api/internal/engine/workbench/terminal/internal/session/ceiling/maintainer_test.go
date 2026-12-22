package ceiling

import (
	"sync/atomic"
	"testing"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/persist"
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
			r.spawnShell(t, "e", domainterminal.Owner{SpaceID: "sp", ThreadID: "t"}, time.Now())
			ticks := make(chan time.Time)
			var released releaseCounter
			maintainer := Start(r.ceiling(DefaultLimits()), ticks, released.release)

			sendTicks(ticks, tt.ticks)
			maintainer.Stop()

			assertRows(t, r.store, tt.wantRows, tt.wantState)
			assert.Equal(t, int32(1), released.count.Load())
		})
	}
}

type releaseCounter struct {
	count atomic.Int32
}

func (c *releaseCounter) release() {
	c.count.Add(1)
}

func sendTicks(
	ticks chan<- time.Time,
	n int,
) {
	for range n {
		ticks <- time.Now()
	}
}
