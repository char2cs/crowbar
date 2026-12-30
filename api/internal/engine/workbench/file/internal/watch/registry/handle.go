package registry

import "context"

type handle struct {
	spec   Spec
	cancel context.CancelFunc
	proc   Proc
	timer  Timer
	gen    uint64

	previous *handle

	started chan struct{}
	waiters []chan<- error
}

func (h *handle) await(
	waiter chan<- error,
) {
	if waiter == nil {
		return
	}
	select {
	case <-h.started:
		waiter <- nil
	default:
		h.waiters = append(h.waiters, waiter)
	}
}

func (h *handle) answer(
	err error,
) {
	for _, waiter := range h.waiters {
		waiter <- err
	}
	h.waiters = nil
	if err == nil {
		close(h.started)
	}
}

func (h *handle) revive() {
	if revived, ok := h.proc.(reviver); ok {
		revived.Revive()
	}
}

func (h *handle) halt() {
	h.cancel()
	h.proc.Stop()
}

func (h *handle) handOver() {
	h.proc.Retire()
	h.halt()
}

func (h *handle) replaced() (
	held []*handle,
) {
	for p := h.previous; p != nil; p = p.previous {
		held = append(held, p)
	}
	return held
}

func (h *handle) halter() func() {
	held := h.replaced()
	return func() {
		h.halt()
		for _, previous := range held {
			previous.halt()
		}
	}
}

func (h *handle) stopTimer() {
	if h.timer == nil {
		return
	}
	h.timer.Stop()
	h.timer = nil
	h.gen++
}

func (h *handle) lingeringAt(
	gen uint64,
) bool {
	return h.timer != nil && h.gen == gen
}
