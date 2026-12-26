package payload

type CallStep struct {
	Call     string            `yaml:"call"`
	Send     map[string]any    `yaml:"send"`
	Capture  map[string]string `yaml:"capture"`
	Optional []string          `yaml:"optional"`
}
