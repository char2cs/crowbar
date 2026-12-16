package script

type Stop struct {
	Status  string  `yaml:"status"`
	Message *string `yaml:"message"`
	After   []Step  `yaml:"after"`
}

func (s Stop) Validate() error {
	return validateSteps(s.After)
}
