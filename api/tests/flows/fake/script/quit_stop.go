package script

type QuitStop struct {
	Message string `yaml:"message"`
}

func (q QuitStop) Validate() error {
	return requireText("message", q.Message)
}
