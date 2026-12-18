package surface

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type Surfaces struct {
	byRunner sync.Map
}

func NewSurfaces() *Surfaces {
	return &Surfaces{}
}

func (s *Surfaces) Set(
	runnerID string,
	surface string,
) {
	s.byRunner.Store(runnerID, surface)
}

func (s *Surfaces) Get(
	runnerID string,
) string {
	stored, ok := s.byRunner.Load(runnerID)
	if !ok {
		return record.SurfaceChat
	}
	surface, _ := stored.(string)
	if surface == "" {
		return record.SurfaceChat
	}
	return surface
}

func (s *Surfaces) Drop(
	runnerID string,
) {
	s.byRunner.Delete(runnerID)
}
