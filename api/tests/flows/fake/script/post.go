package script

type Post struct {
	Event string         `yaml:"event"`
	Body  map[string]any `yaml:"body"`
	Reply int            `yaml:"reply"`
	Turn  bool           `yaml:"turn"`
}

func (p Post) Validate() error {
	if err := requireNonNegative("reply", p.Reply); err != nil {
		return err
	}
	return requireText("event", p.Event)
}
