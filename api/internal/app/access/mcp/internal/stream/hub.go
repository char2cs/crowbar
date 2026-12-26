package stream

import (
	"sync"
)

const noticeBuffer = 1

type hub struct {
	mu   sync.Mutex
	open map[string]map[chan []byte]struct{}
}

func (h *hub) Join(
	server string,
) (
	notices <-chan []byte,
	leave func(),
) {
	channel := make(chan []byte, noticeBuffer)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.open[server] == nil {
		h.open[server] = map[chan []byte]struct{}{}
	}
	h.open[server][channel] = struct{}{}
	return channel, func() { h.leave(server, channel) }
}

func (h *hub) leave(
	server string,
	channel chan []byte,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, joined := h.open[server][channel]; !joined {
		return
	}
	delete(h.open[server], channel)
	if len(h.open[server]) == 0 {
		delete(h.open, server)
	}
	close(channel)
}

func (h *hub) Announce(
	server string,
	notice []byte,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for channel := range h.open[server] {
		select {
		case channel <- notice:
		default:
		}
	}
}

func NewRegistry() Registry {
	return &hub{open: map[string]map[chan []byte]struct{}{}}
}
