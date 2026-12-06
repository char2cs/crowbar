package script

type PlanStep struct {
	ID     string `yaml:"id"`
	Text   string `yaml:"text"`
	Detail string `yaml:"detail"`
	Status string `yaml:"status"`
}

func (p PlanStep) Validate() error {
	return requireText("id", p.ID)
}
