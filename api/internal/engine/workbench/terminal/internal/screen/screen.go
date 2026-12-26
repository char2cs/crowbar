package screen

type Screen struct {
	Input
	Geometry
	Resources
	Titled
}

func (screen Screen) Live() bool {
	return screen.Input != nil
}
