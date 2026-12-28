package terminal

import "sync"

type settling struct {
	mutex   sync.Mutex
	waiting []chan struct{}
}

func (s *settling) ask() (answered <-chan struct{}) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	asked := make(chan struct{})
	s.waiting = append(s.waiting, asked)
	return asked
}

func (s *settling) answer() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(s.waiting) == 0 {
		return
	}
	close(s.waiting[0])
	s.waiting = s.waiting[1:]
}
