package sequence

type Stop struct {
	Status  string  `yaml:"status"`
	Message *string `yaml:"message"`
	After   []Step  `yaml:"after"`
}

func (s Stop) Validate() error {
	return ValidateSteps(s.After)
}
