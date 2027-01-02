package inquiry

import (
	"context"
	"sync"
)

type Flights struct {
	mu   sync.Mutex
	open map[flight]*landing
}

func NewFlights() *Flights {
	return &Flights{open: map[flight]*landing{}}
}

func (f *Flights) Enter(
	threadID string,
	requestID string,
) (
	leave func(),
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := flight{threadID: threadID, requestID: requestID}
	there, found := f.open[key]
	if !found {
		there = &landing{done: make(chan struct{})}
		f.open[key] = there
	}
	there.riders++
	return func() { f.leave(key, there) }
}

func (f *Flights) leave(
	key flight,
	there *landing,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	there.riders--
	if there.riders > 0 {
		return
	}
	delete(f.open, key)
	close(there.done)
}

func (f *Flights) Land(
	ctx context.Context,
	threadID string,
	requestID string,
) error {
	f.mu.Lock()
	there, flies := f.open[flight{threadID: threadID, requestID: requestID}]
	f.mu.Unlock()
	if !flies {
		return nil
	}
	select {
	case <-there.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
