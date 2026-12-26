package discover

type ModelDiscoverAPI struct {
	Call   string         `yaml:"call"`
	Params map[string]any `yaml:"params"`
}
