package script

type Draft struct {
	Text      string `yaml:"text"`
	CaretHome bool   `yaml:"caret_home"`
}

func (d Draft) Validate() error {
	return requireText("text", d.Text)
}
