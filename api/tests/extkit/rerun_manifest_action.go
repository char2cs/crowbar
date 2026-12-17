package extkit

type rerunManifestAction struct {
	ID    string `yaml:"id"`
	Retry bool   `yaml:"retry"`
	Opens struct {
		NewThread map[string]any `yaml:"new-thread"`
		IDETab    string         `yaml:"ide-tab"`
		Sidebar   string         `yaml:"sidebar"`
	} `yaml:"opens"`
}
