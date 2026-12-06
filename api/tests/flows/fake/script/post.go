package script

type Post struct {
	Event string         `yaml:"event"`
	Body  map[string]any `yaml:"body"`
}

func (p Post) Validate() error {
	return requireText("event", p.Event)
}
