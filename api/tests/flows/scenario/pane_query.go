package scenario

type PaneQuery struct {
	Label  string `yaml:"label"`
	Expect string `yaml:"expect"`
}

func (p *PaneQuery) Validate() error {
	return requireText("label", p.Label)
}
