package extkit

type rerunManifest struct {
	ID          string `yaml:"id"`
	Version     string `yaml:"version"`
	Contributes struct {
		Folders struct {
			Remove string `yaml:"remove"`
		} `yaml:"folders"`
		Actions []rerunManifestAction `yaml:"actions"`
	} `yaml:"contributes"`
	Events struct {
		Subscribe []string `yaml:"subscribe"`
	} `yaml:"events"`
}

type rerunManifestAction struct {
	ID    string `yaml:"id"`
	Retry bool   `yaml:"retry"`
	Opens struct {
		NewThread map[string]any `yaml:"new-thread"`
		IDETab    string         `yaml:"ide-tab"`
		Sidebar   string         `yaml:"sidebar"`
	} `yaml:"opens"`
}

func (a rerunManifestAction) opensCoreTarget() (opens bool) {
	return len(a.Opens.NewThread) > 0 || a.Opens.IDETab != "" || a.Opens.Sidebar != ""
}
