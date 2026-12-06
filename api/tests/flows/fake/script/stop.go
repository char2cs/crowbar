package script

type Stop struct {
	Status  string  `yaml:"status"`
	Message *string `yaml:"message"`
}

func (s Stop) Validate() error {
	return nil
}
