package script

type Diff struct {
	Text string `yaml:"text"`
}

func (d Diff) Validate() error {
	return requireText("text", d.Text)
}
