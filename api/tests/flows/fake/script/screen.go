package script

type Screen struct {
	Text  string `yaml:"text"`
	Wait  bool   `yaml:"wait"`
	After string `yaml:"after"`
}

func (s Screen) Validate() error {
	return requireText("text", s.Text)
}
