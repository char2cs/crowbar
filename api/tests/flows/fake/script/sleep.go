package script

type Sleep struct {
	MS int `yaml:"ms"`
}

func (s Sleep) Validate() error {
	return requireNonNegative("ms", s.MS)
}
