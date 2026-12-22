package stream

import (
	"sync"
)

const noticeBuffer = 1

type Registry interface {
	Join(
		server string,
	) (
		notices <-chan []byte,
		leave func(),
	)
	Announce(
		server string,
		notice []byte,
	)
}

type registry struct {
	mu   sync.Mutex
	open map[string]map[chan []byte]struct{}
}

func (s *registry) Join(
	server string,
) (
	notices <-chan []byte,
	leave func(),
) {
	channel := make(chan []byte, noticeBuffer)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open[server] == nil {
		s.open[server] = map[chan []byte]struct{}{}
	}
	s.open[server][channel] = struct{}{}
	return channel, func() { s.leave(server, channel) }
}

func (s *registry) leave(
	server string,
	channel chan []byte,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, joined := s.open[server][channel]; !joined {
		return
	}
	delete(s.open[server], channel)
	if len(s.open[server]) == 0 {
		delete(s.open, server)
	}
	close(channel)
}

func (s *registry) Announce(
	server string,
	notice []byte,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for channel := range s.open[server] {
		select {
		case channel <- notice:
		default:
		}
	}
}

func NewRegistry() Registry {
	return &registry{open: map[string]map[chan []byte]struct{}{}}
}
