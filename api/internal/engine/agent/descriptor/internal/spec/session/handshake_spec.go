package session

type HandshakeSpec struct {
	Call   string         `yaml:"call"`
	Params map[string]any `yaml:"params"`
	Notify string         `yaml:"notify"`
}
