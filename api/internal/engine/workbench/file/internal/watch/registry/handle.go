package registry

import "context"

type handle struct {
	spec   Spec
	cancel context.CancelFunc
	proc   Proc
	timer  Timer
	gen    uint64
}

func (h *handle) halt() {
	h.cancel()
	h.proc.Stop()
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
