package fixture

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Emitter struct {
	mu      sync.Mutex
	signals []event.Signal
}

func (f *Emitter) Signal(
	sig event.Signal,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.signals = append(f.signals, sig)
}

func (f *Emitter) Emitted() []event.Signal {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]event.Signal(nil), f.signals...)
}
