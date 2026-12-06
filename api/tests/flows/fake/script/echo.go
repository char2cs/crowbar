package script

type Echo struct {
	Prefix   string `yaml:"prefix"`
	Chunk    int    `yaml:"chunk"`
	EveryMS  int    `yaml:"every_ms"`
	Stream   *bool  `yaml:"stream"`
	Complete *bool  `yaml:"complete"`
}

func (e Echo) Validate() error {
	return nil
}
