package thread

import "sync"

type LiveSurfaces struct {
	byRunner sync.Map
}

func NewLiveSurfaces() *LiveSurfaces {
	return &LiveSurfaces{}
}

func (s *LiveSurfaces) Set(
	runnerID string,
	surface string,
) {
	s.byRunner.Store(runnerID, surface)
}

func (s *LiveSurfaces) Get(
	runnerID string,
) string {
	stored, ok := s.byRunner.Load(runnerID)
	if !ok {
		return SurfaceChat
	}
	surface, _ := stored.(string)
	if surface == "" {
		return SurfaceChat
	}
	return surface
}

func (s *LiveSurfaces) Drop(
	runnerID string,
) {
	s.byRunner.Delete(runnerID)
}
