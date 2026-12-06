package scenario

type PaneEval struct {
	Label  string `yaml:"label"`
	Script string `yaml:"script"`
}

func (p *PaneEval) Validate() error {
	if err := requireText("label", p.Label); err != nil {
		return err
	}
	return requireText("script", p.Script)
}
