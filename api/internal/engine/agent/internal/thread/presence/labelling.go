package presence

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type labelling struct {
	byRunner sync.Map
}

func NewSurfaces() Surfaces {
	return &labelling{}
}

func (s *labelling) Set(
	runnerID string,
	surface string,
) {
	s.byRunner.Store(runnerID, surface)
}

func (s *labelling) Get(
	runnerID string,
) string {
	stored, ok := s.byRunner.Load(runnerID)
	if !ok {
		return model.SurfaceChat
	}
	surface, _ := stored.(string)
	if surface == "" {
		return model.SurfaceChat
	}
	return surface
}

func (s *labelling) Drop(
	runnerID string,
) {
	s.byRunner.Delete(runnerID)
}
