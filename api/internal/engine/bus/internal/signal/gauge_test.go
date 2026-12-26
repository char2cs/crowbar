package signal_test

import (
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func TestGaugeSurvivesConcurrentBeginAndEnd(t *testing.T) {
	const workers = 8
	gauge := signal.NewGauge()
	var group sync.WaitGroup
	for range workers {
		group.Go(func() {
			gauge.Begin()
			gauge.End(1)
			gauge.End(0)
			gauge.End(2)
		})
	}
	group.Wait()
}
