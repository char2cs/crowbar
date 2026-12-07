package session

type Screen struct {
	Input
	Geometry
	Resources
}

func (screen Screen) live() bool {
	return screen.Input != nil
}
