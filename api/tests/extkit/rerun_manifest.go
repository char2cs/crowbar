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
