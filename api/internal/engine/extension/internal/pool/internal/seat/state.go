package seat

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/model"
)

type State struct {
	Members []*Member
	Waiters []*Waiter
}

func (s *State) Idle() *Member {
	for _, m := range s.Members {
		if !m.Busy {
			return m
		}
	}
	return nil
}

func (s *State) PopWaiter() *Waiter {
	next := slices.IndexFunc(s.Waiters, func(w *Waiter) bool { return !s.Full(w.Kind) })
	if next < 0 {
		return nil
	}
	w := s.Waiters[next]
	s.Waiters = slices.Delete(s.Waiters, next, next+1)
	return w
}

func (s *State) Full(kind string) bool {
	running := 0
	for _, m := range s.Members {
		if m.Busy && m.Kind == kind {
			running++
		}
	}
	return running >= ceiling.MaxInstancesPerKind
}

func (s *State) Dequeue(w *Waiter) bool {
	i := slices.Index(s.Waiters, w)
	if i < 0 {
		return false
	}
	s.Waiters = slices.Delete(s.Waiters, i, i+1)
	return true
}

func (s *State) Remove(m *Member) {
	s.Members = slices.DeleteFunc(s.Members, func(other *Member) bool { return other == m })
}

func (s *State) Drain() (idle []*Member) {
	for _, m := range s.Members {
		if m.Busy {
			continue
		}
		m.Claim()
		idle = append(idle, m)
	}
	for _, w := range s.Waiters {
		w.Ready <- nil
	}
	s.Members, s.Waiters = nil, nil
	return idle
}

func (s *State) AddTo(stats model.Stats) model.Stats {
	for _, m := range s.Members {
		if m.Instance == nil {
			continue
		}
		stats.Instances++
		stats.Memory += m.Instance.Usage().Memory
	}
	return stats
}
