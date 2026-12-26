package testkit

import (
	"context"
	"sync"
)

type RecordedSleeper struct {
	mutex sync.Mutex
	Slept []int
}

func (s *RecordedSleeper) Sleep(
	_ context.Context,
	ms int,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.Slept = append(s.Slept, ms)
}
