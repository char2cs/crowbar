package declaration

type Setting struct {
	Key         string `yaml:"key"`
	Section     string `yaml:"section"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Type        string `yaml:"type"`
	Default     any    `yaml:"default"`
	Scope       string `yaml:"scope"`
}
