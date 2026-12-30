package alarm

import (
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
	"time"
)

type kernelTimer struct {
	kernel  kernel
	fired   chan struct{}
	ended   chan struct{}
	guard   sync.Mutex
	closed  bool
	failure error
}

func newKernelTimer(
	opened kernel,
) (timer *kernelTimer) {
	timer = &kernelTimer{
		kernel: opened,
		fired:  make(chan struct{}, 1),
		ended:  make(chan struct{}),
	}
	go timer.listen()
	return timer
}

func (t *kernelTimer) Arm(
	at time.Time,
) (err error) {
	t.guard.Lock()
	defer t.guard.Unlock()
	if err = t.unusable(); err != nil {
		return fmt.Errorf("alarm: arm: %w", err)
	}
	err = t.kernel.Set(bounded(at))
	if errors.Is(err, errClockSet) {
		t.ring()
		return nil
	}
	if err != nil {
		return fmt.Errorf("alarm: arm: %w", err)
	}
	return nil
}

func (t *kernelTimer) Fired() (wakes <-chan struct{}) {
	return t.fired
}

func (t *kernelTimer) Close() (err error) {
	t.guard.Lock()
	defer t.guard.Unlock()
	if t.closed {
		return nil
	}
	t.closed = true
	if err = t.kernel.Close(); err != nil {
		return fmt.Errorf("alarm: close: %w", err)
	}
	<-t.ended
	return nil
}

func (t *kernelTimer) unusable() (err error) {
	if t.closed {
		return os.ErrClosed
	}
	select {
	case <-t.ended:
		return t.failure
	default:
		return nil
	}
}

func (t *kernelTimer) listen() {
	defer close(t.ended)
	for t.failure == nil {
		t.failure = t.kernel.Wait()
		if errors.Is(t.failure, os.ErrClosed) {
			return
		}
		t.ring()
	}
}

func (t *kernelTimer) ring() {
	select {
	case t.fired <- struct{}{}:
	default:
	}
}

func bounded(
	at time.Time,
) (within time.Time) {
	first, last := time.Unix(0, 1), time.Unix(0, math.MaxInt64)
	if at.Before(first) {
		return first
	}
	if at.After(last) {
		return last
	}
	return at
}
