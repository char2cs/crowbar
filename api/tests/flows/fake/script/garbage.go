package script

type Garbage struct {
	Event string `yaml:"event"`
	Raw   string `yaml:"raw"`
}

func (g Garbage) Validate() error {
	return requireText("event", g.Event)
}
