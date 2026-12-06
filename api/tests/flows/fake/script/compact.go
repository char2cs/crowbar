package script

type Compact struct {
	Trigger string `yaml:"trigger"`
	Hold    bool   `yaml:"hold"`
	MS      int    `yaml:"ms"`
}

func (c Compact) Validate() error {
	return requireNonNegative("ms", c.MS)
}
