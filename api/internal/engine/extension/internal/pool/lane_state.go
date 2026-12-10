package pool

import "slices"

type laneState struct {
	members []*member
	waiters []*waiter
}

func (s *laneState) idle() *member {
	for _, m := range s.members {
		if !m.busy {
			return m
		}
	}
	return nil
}

func (s *laneState) popWaiter() *waiter {
	if len(s.waiters) == 0 {
		return nil
	}
	w := s.waiters[0]
	s.waiters = s.waiters[1:]
	return w
}

func (s *laneState) dequeue(w *waiter) bool {
	i := slices.Index(s.waiters, w)
	if i < 0 {
		return false
	}
	s.waiters = slices.Delete(s.waiters, i, i+1)
	return true
}

func (s *laneState) remove(m *member) {
	s.members = slices.DeleteFunc(s.members, func(other *member) bool { return other == m })
}

func (s *laneState) drain() (idle []*member) {
	for _, m := range s.members {
		if m.busy {
			continue
		}
		m.claim()
		idle = append(idle, m)
	}
	for w := s.popWaiter(); w != nil; w = s.popWaiter() {
		w.ready <- nil
	}
	s.members = nil
	return idle
}

func (s *laneState) addTo(stats Stats) Stats {
	for _, m := range s.members {
		if m.instance == nil {
			continue
		}
		stats.Instances++
		stats.Memory += m.instance.Usage().Memory
	}
	return stats
}
